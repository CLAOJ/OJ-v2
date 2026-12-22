package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/stretchr/testify/require"
)

const (
	appsPath = "/api/admin/oauth-apps"
	newApp   = `{"name":"Wiki","website":"https://wiki.example.com","redirect_uris":["https://wiki.example.com/cb"],"allow_email":false,"enabled":true}`
)

func TestOnlySuperusersManageApps(t *testing.T) {
	s := newOAuthSite(t)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("id = ?", s.user.ID).Update("is_staff", true).Error)
	for _, call := range [][3]string{
		{"GET", appsPath, ""}, {"POST", appsPath, newApp}, {"PATCH", appsPath + "/quiz", newApp},
		{"DELETE", appsPath + "/quiz", ""}, {"POST", appsPath + "/quiz/secret", ""},
	} {
		status, _ := s.browser(call[0], call[1], call[2])
		require.Equal(t, http.StatusForbidden, status, call)
	}
	var apps int64
	require.NoError(t, db.DB.Model(&models.OAuthClient{}).Count(&apps).Error)
	require.EqualValues(t, 2, apps)
}

func TestReturnAddressRules(t *testing.T) {
	s := newOAuthSite(t)
	_, s.session = s.admin()
	for address, good := range map[string]bool{
		"https://a.example.com/cb":            true,
		"https://a.example.com:8443/cb?x=1":   true,
		"http://localhost:3000/cb":            true,
		"http://127.0.0.1/cb":                 true,
		"http://[::1]:9/cb":                   true,
		"http://a.example.com/cb":             false,
		"http://localhost.evil.example.com/c": false,
		"https://a.example.com/cb#x":          false,
		"https://a.example.com/cb#":           false,
		"https://user@a.example.com/cb":       false,
		"https://*.example.com/cb":            false,
		"/cb":                                 false,
		"https:///cb":                         false,
		"javascript:alert(1)":                 false,
		"app://callback":                      false,
		"":                                    false,
	} {
		body, _ := json.Marshal(map[string]any{"name": "A", "website": "https://a.example.com", "redirect_uris": []string{address}, "enabled": true})
		status, out := s.browser(http.MethodPost, appsPath, string(body))
		require.Equal(t, good, status == http.StatusCreated, "%q: %d %v", address, status, out)
	}
}

func TestAppFieldRules(t *testing.T) {
	s := newOAuthSite(t)
	_, s.session = s.admin()
	eleven := strings.TrimSuffix(strings.Repeat(`"https://a.example.com/cb",`, 11), ",")
	for _, body := range []string{
		`{"name":" ","website":"https://a.example.com","redirect_uris":["https://a.example.com/cb"]}`,
		`{"name":"` + strings.Repeat("é", 101) + `","website":"https://a.example.com","redirect_uris":["https://a.example.com/cb"]}`,
		`{"name":"A","website":"javascript:alert(1)","redirect_uris":["https://a.example.com/cb"]}`,
		`{"name":"A","website":"","redirect_uris":["https://a.example.com/cb"]}`,
		`{"name":"A","website":"https://a.example.com","redirect_uris":[]}`,
		`{"name":"A","website":"https://a.example.com","redirect_uris":[` + eleven + `]}`,
	} {
		status, _ := s.browser(http.MethodPost, appsPath, body)
		require.Equal(t, http.StatusBadRequest, status, body)
	}
}

// signIn runs a whole sign-in with the app and returns the token answer's status.
func (s *oauthSite) signIn(id, secret, back string) int {
	s.t.Helper()
	code := s.allow(s.start(id, back, "openid")).Get("code")
	status, _ := s.post("/api/oauth/token", url.Values{"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {back}, "code_verifier": {oauthVerifier}}, id, secret)
	return status
}

func TestSecretIsShownOnceAndCanBeReplaced(t *testing.T) {
	s := newOAuthSite(t)
	user := s.session
	_, admin := s.admin()
	s.session = admin
	status, out := s.browser(http.MethodPost, appsPath, newApp)
	require.Equal(t, http.StatusCreated, status, out)
	id, secret := out["id"].(string), out["secret"].(string)
	require.Len(t, id, 32)
	require.Len(t, secret, 64)

	req, _ := http.NewRequest(http.MethodGet, s.URL+appsPath, nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: admin})
	status, _, body := s.do(req)
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, body, id)
	require.NotContains(t, body, "secret")
	require.NotContains(t, body, oidcprovider.HashSecret(secret))

	back := "https://wiki.example.com/cb"
	s.session = user
	require.Equal(t, http.StatusOK, s.signIn(id, secret, back))

	s.session = admin
	status, out = s.browser(http.MethodPost, appsPath+"/"+id+"/secret", "")
	require.Equal(t, http.StatusOK, status)
	fresh := out["secret"].(string)
	require.NotEqual(t, secret, fresh)
	s.session = user
	require.Equal(t, http.StatusUnauthorized, s.signIn(id, secret, back))
	require.Equal(t, http.StatusOK, s.signIn(id, fresh, back))

	s.session = admin
	status, out = s.browser(http.MethodPatch, appsPath+"/"+id,
		`{"name":"Wiki 2","website":"https://wiki.example.com","redirect_uris":["https://wiki.example.com/new"],"allow_email":true,"enabled":true}`)
	require.Equal(t, http.StatusOK, status, out)
	require.NotContains(t, out, "secret")
	require.Equal(t, "Wiki 2", out["name"])
	s.session = user
	require.Equal(t, http.StatusOK, s.signIn(id, fresh, "https://wiki.example.com/new"))
}

func TestTurningOffEndsAccess(t *testing.T) {
	for name, c := range map[string]struct{ method, body string }{
		"off":     {http.MethodPatch, `{"name":"Quiz Site","website":"https://quiz.example.com","redirect_uris":["` + oauthQuizCB + `"],"enabled":false}`},
		"deleted": {http.MethodDelete, ""},
	} {
		s := newOAuthSite(t)
		require.Equal(t, http.StatusOK, s.signIn("quiz", "quiz-secret", oauthQuizCB), name)
		_, s.session = s.admin()
		status, out := s.browser(c.method, appsPath+"/quiz", c.body)
		require.Equal(t, http.StatusOK, status, "%s %v", name, out)
		for _, table := range []any{&models.OAuthGrant{}, &models.OAuthToken{}} {
			var left int64
			require.NoError(t, db.DB.Model(table).Count(&left).Error)
			require.Zero(t, left, name)
		}
		status, _, _ = s.get(authorizeQuery("quiz", oauthQuizCB, "openid"))
		require.Equal(t, http.StatusBadRequest, status, name)
	}
}

func TestUnknownApp(t *testing.T) {
	s := newOAuthSite(t)
	_, s.session = s.admin()
	for _, call := range [][3]string{{"PATCH", "/nobody", newApp}, {"DELETE", "/nobody", ""}, {"POST", "/nobody/secret", ""}} {
		status, _ := s.browser(call[0], appsPath+call[1], call[2])
		require.Equal(t, http.StatusNotFound, status, call)
	}
}

func TestBuiltinAppIsOnlySwitched(t *testing.T) {
	s := newOAuthSite(t)
	user := s.session
	access := s.mcpTokens()["access_token"].(string)
	_, s.session = s.admin()
	path := appsPath + "/" + oidcprovider.BuiltinMCP
	for _, call := range [][3]string{
		{"PATCH", path, `{"enabled":true,"redirect_uris":["https://evil.example.com/cb"]}`},
		{"PATCH", path, `{"enabled":true,"name":"Other"}`},
		{"PATCH", path, `{}`},
		{"DELETE", path, ""}, {"POST", path + "/secret", ""},
	} {
		status, _ := s.browser(call[0], call[1], call[2])
		require.Equal(t, http.StatusBadRequest, status, call)
	}
	status, out := s.browser(http.MethodPatch, path, `{"enabled":false}`)
	require.Equal(t, http.StatusOK, status, out)
	status, _ = s.api(http.MethodGet, "/api/user/me", "", access)
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = s.browser(http.MethodPatch, path, `{"enabled":true}`)
	require.Equal(t, http.StatusOK, status)
	s.session = user
	s.mcpTokens()
}

func TestUserSeesAndRemovesOnlyTheirOwnApps(t *testing.T) {
	s := newOAuthSite(t)
	access := s.mcpTokens()["access_token"].(string)
	status, out := s.browser(http.MethodGet, "/api/oauth/grants", "")
	require.Equal(t, http.StatusOK, status)
	grants := out["data"].([]any)
	require.Len(t, grants, 1)
	grant := grants[0].(map[string]any)
	require.NotEmpty(t, grant["app"].(map[string]any)["name"])
	require.Contains(t, grant["scopes"], "claoj:full")
	require.NotEmpty(t, grant["created_at"])
	require.NotEmpty(t, grant["last_used"])
	path := "/api/oauth/grants/" + strconv.Itoa(int(grant["id"].(float64)))

	bob := models.AuthUser{Username: "bob", IsActive: true}
	require.NoError(t, db.DB.Create(&bob).Error)
	require.NoError(t, db.DB.Create(&models.Profile{UserID: bob.ID}).Error)
	alice := s.session
	var err error
	s.session, _, _, err = auth.GenerateTokens(bob.ID, "bob", false, "", false)
	require.NoError(t, err)
	status, out = s.browser(http.MethodGet, "/api/oauth/grants", "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, []any{}, out["data"])
	status, _ = s.browser(http.MethodDelete, path, "")
	require.Equal(t, http.StatusNotFound, status)
	status, _ = s.api(http.MethodGet, "/api/user/me", "", access)
	require.Equal(t, http.StatusOK, status)

	s.session = alice
	status, _ = s.browser(http.MethodDelete, path, "")
	require.Equal(t, http.StatusOK, status)
	status, _ = s.api(http.MethodGet, "/api/user/me", "", access)
	require.Equal(t, http.StatusUnauthorized, status)
}
