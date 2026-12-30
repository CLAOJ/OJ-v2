package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// OAuthToken resolves an access token given to an app: whose it is, and whether
// it covers the whole API. oidcprovider.Init sets it, because this package
// cannot import that one.
var OAuthToken func(ctx context.Context, token string) (user models.AuthUser, full, ok bool)

// isOAuthFormat tells an app's token (five parts) from a session's (three).
func isOAuthFormat(token string) bool { return strings.Count(token, ".") == 4 }

// useOAuthToken signs the request in as the token's user. It answers 403 itself
// when the token is good but may not do this. ok is false for an unknown token.
func useOAuthToken(c *gin.Context, token string) (ok bool) {
	if OAuthToken == nil {
		return false
	}
	user, full, ok := OAuthToken(c.Request.Context(), token)
	if !ok {
		return false
	}
	if !full {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "this app may only read who you are"})
		return true
	}
	if oauthRefused(c.Request.Method, c.FullPath()) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "this action needs you to sign in on the site"})
		return true
	}
	c.Set("user_id", user.ID)
	c.Set("username", user.Username)
	c.Set("is_admin", user.IsSuperuser)
	c.Set("via_api_token", true) // a script, not a contestant at the keyboard
	c.Set("via_oauth", true)
	touchLastAccess(user.ID)
	return true
}

// A stolen token must not become the account, or another account. The site keeps
// these for a signed-in browser. claoj-mcp refuses the same ones on its side.
var (
	oauthRefusedRoutes = []string{
		"/api/auth/", "/api/oauth/", "/api/user/api-token",
		"/api/admin/impersonate", "/api/admin/oauth-apps",
		"/api/admin/user/:id/password", "/api/admin/user/:id/security",
	}
	oauthRefusedWrites = []string{
		"/api/admin/users", "/api/admin/group",
		"/api/admin/user/:id/groups", "/api/admin/user/:id/permissions",
		"/api/admin/user/:id/access", "/api/admin/name-style/",
	}
)

// oauthRefused matches the route pattern, so a crafted URL cannot slip past.
func oauthRefused(method, route string) bool {
	refused := oauthRefusedRoutes
	if method != http.MethodGet && method != http.MethodHead {
		refused = append(refused[:len(refused):len(refused)], oauthRefusedWrites...)
	}
	for _, prefix := range refused {
		if strings.HasPrefix(route, prefix) {
			return true
		}
	}
	return false
}
