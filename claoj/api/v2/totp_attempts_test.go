package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"
)

// Knowing the password must not allow a search of the 10^6 TOTP code space:
// wrong second-factor codes are counted and then refused, even with a fresh
// challenge (audit finding totp.verify.no-attempt-accounting).
func TestTotpVerify_BoundsWrongCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	startAdminTestRedis(t)
	db.DB = setupLoginTestDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.BackupCode{}))
	user := createTestUser(t, db.DB, "mfa", "RightPass1", true)
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "t", AccountName: "mfa"})
	require.NoError(t, err)
	enc, err := encryptSecret(key.Secret())
	require.NoError(t, err)
	require.NoError(t, db.DB.Create(&models.TotpDevice{UserID: user.ID, Secret: enc, Confirmed: true, CreatedAt: time.Now()}).Error)

	r := gin.New()
	r.POST("/verify", TotpVerify)
	r.POST("/backup", TotpBackupVerify)
	send := func(path, code string) int {
		body := `{"username":"mfa","code":"` + code + `","totp_token":"` + auth.TOTPChallenge(user.ID) + `"}`
		return doRequest(r, http.MethodPost, path, body).Code
	}

	for i := 0; i < 10; i++ {
		require.Equal(t, http.StatusUnauthorized, send("/verify", "000000"))
	}
	good, err := totp.GenerateCode(key.Secret(), time.Now())
	require.NoError(t, err)
	require.Equal(t, http.StatusTooManyRequests, send("/verify", good), "correct code after the attempt budget must still be refused")
	require.Equal(t, http.StatusTooManyRequests, send("/backup", "12345678"), "backup codes share the budget")
}
