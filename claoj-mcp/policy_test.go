package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlocked(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		path    string
		blocked bool
	}{
		// Everything under /api/auth/.
		{"password change", "POST", "/api/auth/password/change", true},
		{"totp status", "GET", "/api/auth/totp/status", true},
		{"login", "POST", "/api/auth/login", true},
		{"account delete", "POST", "/api/auth/account/delete", true},
		// The token itself and impersonation.
		{"api token", "POST", "/api/user/api-token", true},
		{"impersonate", "POST", "/api/admin/impersonate/5", true},
		{"impersonate exit", "POST", "/api/admin/impersonate/exit", true},
		{"impersonate template", "POST", "/api/admin/impersonate/{userId}", true},
		// Password and security of another account.
		{"user password", "POST", "/api/admin/user/5/password", true},
		{"user security", "POST", "/api/admin/user/5/security", true},
		{"user password template", "POST", "/api/admin/user/{id}/password", true},
		// Giving other apps access.
		{"oauth allow", "POST", "/api/oauth/requests/abc", true},
		{"oauth token", "POST", "/api/oauth/token", true},
		{"oauth apps", "GET", "/api/admin/oauth-apps", true},
		{"oauth app secret", "POST", "/api/admin/oauth-apps/{id}/secret", true},
		// Granting power.
		{"group patch", "PATCH", "/api/admin/group/2", true},
		{"groups create", "POST", "/api/admin/groups", true},
		{"group members", "DELETE", "/api/admin/group/2/members/7", true},
		{"user groups put", "PUT", "/api/admin/user/5/groups", true},
		{"user group delete", "DELETE", "/api/admin/user/5/groups/1", true},
		{"user permissions", "PUT", "/api/admin/user/5/permissions", true},
		// Things an assistant cannot use.
		{"events", "GET", "/api/events", true},
		{"metrics", "GET", "/metrics", true},
		{"judge queues", "GET", "/internal/judge/queues", true},
		{"judge event", "POST", "/internal/judge/event", true},
		// Matching ignores letter case, repeated slashes and a trailing slash.
		{"upper case path", "PATCH", "/API/Admin/GROUPS", true},
		{"repeated slashes", "POST", "/api/admin//user/5//groups", true},
		{"trailing slash", "POST", "/api/admin/groups/", true},
		{"lowercase method", "post", "/api/admin/groups", true},
		// Reads stay open, and look-alike segments are not group routes.
		{"read groups", "GET", "/api/admin/groups", false},
		{"read group", "GET", "/api/admin/group/2", false},
		{"read group members", "GET", "/api/admin/group/2/members", false},
		{"read user groups", "GET", "/api/admin/user/5/groups", false},
		{"read permissions", "GET", "/api/admin/permissions", false},
		{"patch user", "PATCH", "/api/admin/user/5", false},
		{"ban user", "POST", "/api/admin/user/5/ban", false},
		{"restrict user", "POST", "/api/admin/user/5/restrictions", false},
		{"problem group delete", "DELETE", "/api/admin/problem-group/3", false},
		{"problem groups read", "GET", "/api/admin/problem-groups", false},
		{"problem group create", "POST", "/api/admin/problem-groups", false},
		{"health", "GET", "/health", false},
		{"submit template", "POST", "/api/problem/{code}/submit", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.blocked, Blocked(tc.method, tc.path), "%s %s", tc.method, tc.path)
		})
	}
}

func TestBlockedField(t *testing.T) {
	userPaths := []string{"/api/admin/users", "/api/admin/users/", "/api/admin/user/5", "/api/admin/user/{id}", "/API/Admin/Users"}
	blockedBodies := []struct {
		name string
		body any
	}{
		{"is_staff", map[string]any{"is_staff": true}},
		{"IS_STAFF", map[string]any{"IS_STAFF": true}},
		{"is_superuser", map[string]any{"is_superuser": 1}},
		{"Email", map[string]any{"Email": "someone@example.com"}},
		{"nested in an object", map[string]any{"profile": map[string]any{"is_staff": true}}},
		{"nested in a list", map[string]any{"rows": []any{map[string]any{"is_superuser": true}}}},
		{"nested twice", map[string]any{"rows": []any{map[string]any{"meta": map[string]any{"email": "a@b.c"}}}}},
	}
	for _, path := range userPaths {
		for _, body := range blockedBodies {
			t.Run(path+" "+body.name, func(t *testing.T) {
				assert.NotEmpty(t, BlockedField(path, body.body), "field %s on %s", body.name, path)
			})
		}
	}

	t.Run("decoded json body", func(t *testing.T) {
		var body any
		require.NoError(t, json.Unmarshal([]byte(`{"username":"bob","IS_STAFF":true}`), &body))
		assert.Equal(t, "IS_STAFF", BlockedField("/api/admin/users", body))
	})

	t.Run("the field is named back as written", func(t *testing.T) {
		assert.Equal(t, "Email", BlockedField("/api/admin/user/5", map[string]any{"email": "a@b.c", "Email": "c@d.e"}))
	})

	allowed := []struct {
		name string
		path string
		body any
	}{
		{"email elsewhere", "/api/contests", map[string]any{"email": "a@b.c"}},
		{"email on a problem", "/api/admin/problem/{code}", map[string]any{"is_staff": true}},
		{"staff on another admin route", "/api/admin/judges", map[string]any{"is_superuser": true}},
		{"no body", "/api/admin/users", nil},
		{"plain body", "/api/admin/users", map[string]any{"username": "bob"}},
		{"scalar body", "/api/admin/user/5", "text"},
		{"list without objects", "/api/admin/users", []any{"a", 1}},
		{"look-alike path", "/api/admin/user-groups", map[string]any{"is_staff": true}},
	}
	for _, tc := range allowed {
		t.Run("allowed "+tc.name, func(t *testing.T) {
			assert.Empty(t, BlockedField(tc.path, tc.body), "%s", tc.path)
		})
	}
}
