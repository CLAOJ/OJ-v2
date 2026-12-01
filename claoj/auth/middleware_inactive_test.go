package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const inactiveToken = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// seedInactiveWithToken creates a deactivated staff account holding an API token.
func seedInactiveWithToken(t *testing.T) models.AuthUser {
	t.Helper()
	setupPermsDB(t)
	u := models.AuthUser{Username: "gone", IsActive: true, IsStaff: true}
	require.NoError(t, db.DB.Create(&u).Error)
	require.NoError(t, db.DB.Model(&u).Update("is_active", false).Error)
	tok := inactiveToken
	require.NoError(t, db.DB.Create(&models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1, ApiToken: &tok}).Error)
	return u
}

func TestRequiredMiddleware_RejectsInactiveAPIToken(t *testing.T) {
	seedInactiveWithToken(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", inactiveToken)
	RequiredMiddleware()(c)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	_, set := c.Get("user_id")
	require.False(t, set)
}

func TestOptionalMiddleware_InactiveAPITokenIsAnonymous(t *testing.T) {
	seedInactiveWithToken(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.AddCookie(&http.Cookie{Name: "access_token", Value: inactiveToken})
	OptionalMiddleware()(c)
	_, set := c.Get("user_id")
	require.False(t, set)
}

// The global OptionalMiddleware must accept a Bearer API token, not only the
// cookie: admin routes depend on it alone to set user_id.
func TestOptionalMiddleware_BearerAPIToken(t *testing.T) {
	u := seedInactiveWithToken(t)
	require.NoError(t, db.DB.Model(&u).Update("is_active", true).Error)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", "Bearer "+inactiveToken)
	OptionalMiddleware()(c)
	uid, set := c.Get("user_id")
	require.True(t, set)
	require.Equal(t, u.ID, uid)
}

func TestAdminGate_DeniesInactiveStaff(t *testing.T) {
	u := seedInactiveWithToken(t)
	require.NotEqual(t, http.StatusOK, runAdminGate(t, u.ID, true))
}
