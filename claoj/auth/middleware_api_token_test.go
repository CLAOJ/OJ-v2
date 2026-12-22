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

const activeToken = "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

// seedAPITokenUser creates an active account whose profile holds an API token,
// the way a user who copied the token from the profile page would.
func seedAPITokenUser(t *testing.T) models.AuthUser {
	t.Helper()
	setupPermsDB(t)
	u := models.AuthUser{Username: "tokenuser", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	tok := activeToken
	require.NoError(t, db.DB.Create(&models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1, ApiToken: &tok}).Error)
	return u
}

func jwtAccess(t *testing.T, u models.AuthUser) string {
	t.Helper()
	access, _, _, err := GenerateTokens(u.ID, u.Username, false, "", false)
	require.NoError(t, err)
	return access
}

// The MCP client authenticates with an API token. Handlers must be able to tell
// a token request from a browser session, because a token submit is refused in
// a live contest; both middlewares set "via_api_token".
func TestRequiredMiddleware_APITokenIsFlagged(t *testing.T) {
	u := seedAPITokenUser(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", activeToken)

	RequiredMiddleware()(c)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	uid, set := c.Get("user_id")
	require.True(t, set)
	require.Equal(t, u.ID, uid)
	require.True(t, c.GetBool("via_api_token"))
}

func TestRequiredMiddleware_JWTIsNotFlagged(t *testing.T) {
	u := seedAPITokenUser(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.AddCookie(&http.Cookie{Name: "access_token", Value: jwtAccess(t, u)})

	RequiredMiddleware()(c)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.False(t, c.GetBool("via_api_token"))
}

func TestOptionalMiddleware_APITokenIsFlagged(t *testing.T) {
	u := seedAPITokenUser(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", "Bearer "+activeToken)

	OptionalMiddleware()(c)

	uid, set := c.Get("user_id")
	require.True(t, set)
	require.Equal(t, u.ID, uid)
	require.True(t, c.GetBool("via_api_token"))
}

func TestOptionalMiddleware_JWTIsNotFlagged(t *testing.T) {
	u := seedAPITokenUser(t)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.AddCookie(&http.Cookie{Name: "access_token", Value: jwtAccess(t, u)})

	OptionalMiddleware()(c)

	uid, set := c.Get("user_id")
	require.True(t, set)
	require.Equal(t, u.ID, uid)
	require.False(t, c.GetBool("via_api_token"))
}