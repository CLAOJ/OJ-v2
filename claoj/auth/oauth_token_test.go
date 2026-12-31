package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const (
	fullOAuthToken    = "a.b.c.d.full"
	profileOAuthToken = "a.b.c.d.profile"
)

func useOAuthTokens(t *testing.T) models.AuthUser {
	t.Helper()
	user := seedAPITokenUser(t)
	old := OAuthToken
	t.Cleanup(func() { OAuthToken = old })
	OAuthToken = func(_ context.Context, token string) (models.AuthUser, bool, bool) {
		switch token {
		case fullOAuthToken:
			return user, true, true
		case profileOAuthToken:
			return user, false, true
		}
		return models.AuthUser{}, false, false
	}
	return user
}

// callWith runs one middleware at a route and reports the status and what the
// handler saw, or nil when it was not reached.
func callWith(middleware gin.HandlerFunc, method, route, token string) (int, *gin.Context) {
	gin.SetMode(gin.TestMode)
	var seen *gin.Context
	r := gin.New()
	r.Handle(method, route, middleware, func(c *gin.Context) { seen = c.Copy(); c.Status(http.StatusOK) })
	req := httptest.NewRequest(method, route, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code, seen
}

func TestOAuthTokenActsAsTheUser(t *testing.T) {
	user := useOAuthTokens(t)
	for name, middleware := range map[string]gin.HandlerFunc{"required": RequiredMiddleware(), "optional": OptionalMiddleware()} {
		status, c := callWith(middleware, http.MethodGet, "/api/problems", fullOAuthToken)
		require.Equal(t, http.StatusOK, status, name)
		require.Equal(t, user.ID, c.GetUint("user_id"), name)
		require.Equal(t, user.Username, c.GetString("username"), name)
		// submit.go refuses a live contest's problems on this flag.
		require.True(t, c.GetBool("via_api_token"), name)
		require.True(t, c.GetBool("via_oauth"), name)
	}
}

func TestProfileTokenIsRefusedByTheAPI(t *testing.T) {
	useOAuthTokens(t)
	for name, middleware := range map[string]gin.HandlerFunc{"required": RequiredMiddleware(), "optional": OptionalMiddleware()} {
		status, c := callWith(middleware, http.MethodGet, "/api/problems", profileOAuthToken)
		require.Equal(t, http.StatusForbidden, status, name)
		require.Nil(t, c, name)
	}
}

func TestUnknownOAuthToken(t *testing.T) {
	useOAuthTokens(t)
	status, _ := callWith(RequiredMiddleware(), http.MethodGet, "/api/problems", "a.b.c.d.e")
	require.Equal(t, http.StatusUnauthorized, status)
	status, c := callWith(OptionalMiddleware(), http.MethodGet, "/api/problems", "a.b.c.d.e")
	require.Equal(t, http.StatusOK, status)
	require.Zero(t, c.GetUint("user_id"))

	OAuthToken = nil // the provider never started
	status, _ = callWith(RequiredMiddleware(), http.MethodGet, "/api/problems", fullOAuthToken)
	require.Equal(t, http.StatusUnauthorized, status)
}

func TestOAuthTokenRoutes(t *testing.T) {
	useOAuthTokens(t)
	for _, c := range []struct {
		method, route string
		want          int
	}{
		{"POST", "/api/auth/password/change", 403},
		{"GET", "/api/oauth/requests/:id", 403},
		{"GET", "/api/user/api-token", 403},
		{"POST", "/api/admin/impersonate/:userId", 403},
		{"GET", "/api/admin/oauth-apps", 403},
		{"POST", "/api/admin/user/:id/password", 403},
		{"POST", "/api/admin/user/:id/security", 403},
		{"PUT", "/api/admin/user/:id/groups", 403},
		{"PUT", "/api/admin/user/:id/permissions", 403},
		{"POST", "/api/admin/groups", 403},
		{"PATCH", "/api/admin/group/:id", 403},
		{"PUT", "/api/admin/user/:id/access", 403},
		{"PUT", "/api/admin/name-style/:key/groups", 403},
		{"POST", "/api/admin/users", 403},
		{"GET", "/api/admin/users", 200},
		{"GET", "/api/admin/groups", 200},
		{"PATCH", "/api/admin/user/:id", 200},
		{"POST", "/api/admin/user/:id/ban", 200},
		{"POST", "/api/admin/problem-groups", 200},
		{"GET", "/api/user/me", 200},
	} {
		status, _ := callWith(RequiredMiddleware(), c.method, c.route, fullOAuthToken)
		require.Equal(t, c.want, status, "%s %s", c.method, c.route)
	}
}

func TestRestrictedUserMayRemoveAnApp(t *testing.T) {
	require.True(t, timedFullAllowed(http.MethodDelete, "/api/oauth/grants/:id"))
	require.False(t, timedFullAllowed(http.MethodPost, "/api/oauth/requests/:id"))
}
