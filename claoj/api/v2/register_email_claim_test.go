package v2

import (
	"net/http"
	"testing"
	"time"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// An unproven registration must not hold an address for good, the address must
// be a real email, and case variants are the same mailbox
// (audit finding register.go:unverified-email-claim-reserves-address).
func TestRegister_EmailClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setupAdminUserCreateDB(t)
	authHandlers.OneTimeTokens = tokenstore.NewMemoryOneTime()
	oldSend := sendVerificationEmail
	sendVerificationEmail = func(string, string, string) error { return nil }
	t.Cleanup(func() { sendVerificationEmail = oldSend })

	r := gin.New()
	r.POST("/register", Register)
	reg := func(user, email string) int {
		return doRequest(r, http.MethodPost, "/register",
			`{"username":"`+user+`","email":"`+email+`","password":"GoodPass1"}`).Code
	}

	require.Equal(t, http.StatusBadRequest, reg("bad", "not-an-email"))
	require.Equal(t, http.StatusCreated, reg("squatter", "owner@example.com"))
	require.Equal(t, http.StatusBadRequest, reg("owner", "Owner@Example.com"), "case variant is the same mailbox")

	// Once the squatter's verification link has expired the claim lapses.
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username = ?", "squatter").
		Update("date_joined", time.Now().Add(-48*time.Hour)).Error)
	require.Equal(t, http.StatusCreated, reg("owner", "owner@example.com"))
	var n int64
	db.DB.Model(&models.AuthUser{}).Where("LOWER(email) = ?", "owner@example.com").Count(&n)
	require.EqualValues(t, 1, n)
}
