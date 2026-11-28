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
	"gorm.io/gorm/clause"
)

// A banned account is inactive too, but it is not awaiting verification: neither
// resend nor verify may turn it back on (audit finding VerifyEmail-reactivates-disabled).
func TestVerifyEmail_DoesNotReactivateBannedAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db.DB = setupVerifyTestDB(t)
	sent := 0
	oldSend := sendVerificationEmail
	sendVerificationEmail = func(string, string, string) error { sent++; return nil }
	t.Cleanup(func() { sendVerificationEmail = oldSend })

	u := models.AuthUser{Username: "banned", Email: "banned@example.com", DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&u).Error)
	require.NoError(t, db.DB.Model(&u).Update("is_active", false).Error)
	reason := "cheating"
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: u.ID, Timezone: "UTC", BanReason: &reason}).Error)

	router := gin.New()
	router.POST("/resend", ResendVerification)
	router.POST("/verify", VerifyEmail)

	doRequest(router, http.MethodPost, "/resend", `{"email":"banned@example.com"}`)
	has, err := authHandlers.OneTimeTokens.HasOutstanding(tokenstore.KindEmailVerify, u.ID)
	require.NoError(t, err)
	require.False(t, has, "resend issued a token to a banned account")

	// A token issued before the ban must not reactivate it either.
	require.NoError(t, authHandlers.OneTimeTokens.Issue(tokenstore.KindEmailVerify, "pre-ban-token", u.ID, time.Hour))
	w := doRequest(router, http.MethodPost, "/verify", `{"token":"pre-ban-token"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)

	var after models.AuthUser
	require.NoError(t, db.DB.First(&after, u.ID).Error)
	require.False(t, after.IsActive, "banned account was reactivated")
}
