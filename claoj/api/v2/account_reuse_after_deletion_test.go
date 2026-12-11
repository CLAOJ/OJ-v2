package v2

import (
	"net/http"
	"testing"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// "Delete account" must free the identity it was using: the row is renamed to
// deleted_<id> and its email is emptied, so the same person can sign up again
// with the same username and the same address.
func TestRegister_ReusesUsernameAndEmailAfterDeletion(t *testing.T) {
	setupAdminUserCreateDB(t)
	authHandlers.OneTimeTokens = tokenstore.NewMemoryOneTime()
	require.NoError(t, db.DB.AutoMigrate(&authHandlers.OAuthUserLink{}))
	prevAudit := auditlog.Default
	auditlog.Default = auditlog.NewMemoryStore()
	t.Cleanup(func() { auditlog.Default = prevAudit })
	oldSend := sendVerificationEmail
	sendVerificationEmail = func(string, string, string) error { return nil }
	t.Cleanup(func() { sendVerificationEmail = oldSend })

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/register", Register)
	reg := func() int {
		return doRequest(r, http.MethodPost, "/register",
			`{"username":"reuser","email":"reuse@example.com","password":"GoodPass1"}`).Code
	}

	require.Equal(t, http.StatusCreated, reg())
	var first models.AuthUser
	require.NoError(t, db.DB.Where("username = ?", "reuser").First(&first).Error)

	// The settings-page deletion, as the auth middleware would call it.
	r.POST("/auth/account/delete", func(c *gin.Context) {
		c.Set("user_id", first.ID)
		authHandlers.DeleteAccount(c)
	})
	w := doRequest(r, http.MethodPost, "/auth/account/delete",
		`{"password":"GoodPass1","confirm":"reuser"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var deleted models.AuthUser
	require.NoError(t, db.DB.First(&deleted, first.ID).Error)
	require.Equal(t, "deleted_"+itoa(first.ID), deleted.Username)
	require.Equal(t, "", deleted.Email)
	require.False(t, deleted.IsActive)

	// Same username, same address, brand new account.
	require.Equal(t, http.StatusCreated, reg(), "the deleted account's username or email is still taken")

	var again models.AuthUser
	require.NoError(t, db.DB.Where("username = ?", "reuser").First(&again).Error)
	require.NotEqual(t, first.ID, again.ID)
	require.Equal(t, "reuse@example.com", again.Email)

	// Both rows exist - the old one anonymized, the new one live - so rankings
	// and submission history keep resolving.
	var n int64
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("LOWER(email) = ?", "reuse@example.com").Count(&n).Error)
	require.EqualValues(t, 1, n)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("id = ?", first.ID).Count(&n).Error)
	require.EqualValues(t, 1, n)
}
