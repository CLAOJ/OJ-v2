package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/csrf"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/oidc/v3/pkg/client/rp"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	oauthVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	oauthQuizCB   = "https://quiz.example.com/cb"
	oauthMCPCB    = "http://127.0.0.1:45678/callback"
	oauthAPIKey   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// oauthSite is the whole API on a real port, with one user and one app.
type oauthSite struct {
	*httptest.Server
	t       *testing.T
	user    models.AuthUser
	session string
	http    *http.Client // follows no redirect
}

func newOAuthSite(t *testing.T) *oauthSite {
	t.Helper()
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg := db.DB, config.C
	t.Cleanup(func() { db.DB, config.C = oldDB, oldCfg })

	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "t.db")+"?_busy_timeout=5000"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.UserRestriction{},
		&models.OAuthClient{}, &models.OAuthGrant{}, &models.OAuthToken{}, &models.OAuthKey{}))
	db.DB = database
	config.C.App.SecretKey = "oauth-test-secret"
	config.C.App.JwtSecretKey = "oauth-test-jwt-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"

	s := &oauthSite{t: t, http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	s.Server = httptest.NewServer(NewRouter())
	t.Cleanup(s.Close)
	config.C.App.SiteFullURL = s.URL

	redisClient := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { redisClient.Close() })
	require.NoError(t, oidcprovider.Init(database, redisClient))
	t.Cleanup(oidcprovider.Stop)

	s.user = models.AuthUser{Username: "alice", Email: "alice@example.com", IsActive: true}
	require.NoError(t, database.Create(&s.user).Error)
	key := oauthAPIKey
	require.NoError(t, database.Create(&models.Profile{UserID: s.user.ID, ApiToken: &key}).Error)
	require.NoError(t, database.Create(&models.OAuthClient{ID: "quiz", Name: "Quiz Site", Website: "https://quiz.example.com",
		SecretHash: oidcprovider.HashSecret("quiz-secret"), RedirectURIs: []string{oauthQuizCB}, AllowEmail: true, Enabled: true, CreatedAt: time.Now()}).Error)
	s.session, _, _, err = auth.GenerateTokens(s.user.ID, "alice", false, "", false)
	require.NoError(t, err)
	return s
}

func (s *oauthSite) do(req *http.Request) (int, http.Header, string) {
	s.t.Helper()
	resp, err := s.http.Do(req)
	require.NoError(s.t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(s.t, err)
	return resp.StatusCode, resp.Header, string(body)
}

func (s *oauthSite) get(path string) (int, http.Header, string) {
	req, _ := http.NewRequest(http.MethodGet, s.URL+path, nil)
	return s.do(req)
}

func (s *oauthSite) post(path string, form url.Values, basic ...string) (int, map[string]any) {
	req, _ := http.NewRequest(http.MethodPost, s.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if len(basic) == 2 {
		req.SetBasicAuth(basic[0], basic[1])
	}
	status, _, body := s.do(req)
	out := map[string]any{}
	_ = json.Unmarshal([]byte(body), &out)
	return status, out
}

// browser calls the API the way the Allow page does.
func (s *oauthSite) browser(method, path, body string, change ...func(*http.Request)) (int, map[string]any) {
	req, _ := http.NewRequest(method, s.URL+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(csrf.CSRFTokenHeader, "pair")
	req.AddCookie(&http.Cookie{Name: csrf.CSRFTokenCookie, Value: "pair"})
	req.AddCookie(&http.Cookie{Name: "access_token", Value: s.session})
	for _, c := range change {
		c(req)
	}
	status, _, raw := s.do(req)
	out := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &out)
	return status, out
}

func authorizeQuery(client, back, scope string, change ...string) string {
	q := url.Values{"client_id": {client}, "redirect_uri": {back}, "response_type": {"code"}, "scope": {scope},
		"state": {"st"}, "nonce": {"no"}, "code_challenge": {oidc.NewSHACodeChallenge(oauthVerifier)}, "code_challenge_method": {"S256"}}
	for i := 0; i+1 < len(change); i += 2 {
		q.Set(change[i], change[i+1])
	}
	return "/api/oauth/authorize?" + q.Encode()
}

// start opens a sign-in and returns its id.
func (s *oauthSite) start(client, back, scope string, change ...string) string {
	s.t.Helper()
	status, header, body := s.get(authorizeQuery(client, back, scope, change...))
	require.Equal(s.t, http.StatusFound, status, body)
	page, err := url.Parse(header.Get("Location"))
	require.NoError(s.t, err)
	require.Equal(s.t, s.URL+"/oauth/authorize", page.Scheme+"://"+page.Host+page.Path)
	return page.Query().Get("request")
}

// allow answers a sign-in and returns where the browser goes.
func (s *oauthSite) allow(id string) url.Values {
	s.t.Helper()
	status, out := s.browser(http.MethodPost, "/api/oauth/requests/"+id, `{"allow":true}`)
	require.Equal(s.t, http.StatusOK, status, out)
	back, err := url.Parse(out["redirect_url"].(string))
	require.NoError(s.t, err)
	return back.Query()
}

func (s *oauthSite) mcpTokens() map[string]any {
	s.t.Helper()
	back := s.allow(s.start(oidcprovider.BuiltinMCP, oauthMCPCB, "openid claoj:full offline_access"))
	require.Equal(s.t, "st", back.Get("state"))
	status, out := s.post("/api/oauth/token", url.Values{"grant_type": {"authorization_code"}, "code": {back.Get("code")},
		"redirect_uri": {oauthMCPCB}, "client_id": {oidcprovider.BuiltinMCP}, "code_verifier": {oauthVerifier}})
	require.Equal(s.t, http.StatusOK, status, out)
	return out
}

func TestOAuthWholeSignIn(t *testing.T) {
	s := newOAuthSite(t)
	ctx := context.Background()
	site, err := rp.NewRelyingPartyOIDC(ctx, s.URL+"/api/oauth", "quiz", "quiz-secret", oauthQuizCB, []string{"openid", "profile"})
	require.NoError(t, err)

	page, err := url.Parse(rp.AuthURL("st", site, rp.WithCodeChallenge(oidc.NewSHACodeChallenge(oauthVerifier))))
	require.NoError(t, err)
	status, header, body := s.get(page.RequestURI())
	require.Equal(t, http.StatusFound, status, body)
	allowPage, err := url.Parse(header.Get("Location"))
	require.NoError(t, err)
	id := allowPage.Query().Get("request")

	status, info := s.browser(http.MethodGet, "/api/oauth/requests/"+id, "")
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, map[string]any{
		"app":         map[string]any{"id": "quiz", "name": "Quiz Site", "website": "https://quiz.example.com"},
		"return_host": "quiz.example.com", "scopes": []any{"openid", "profile"}, "full": false, "needs_consent": true,
	}, info)

	back := s.allow(id)
	require.Equal(t, "st", back.Get("state"))
	tokens, err := rp.CodeExchange[*oidc.IDTokenClaims](ctx, back.Get("code"), site, rp.WithCodeVerifier(oauthVerifier))
	require.NoError(t, err)
	require.Empty(t, tokens.RefreshToken)
	require.InDelta(t, 3600, tokens.ExpiresIn, 5)
	sub := strconv.Itoa(int(s.user.ID))
	require.Equal(t, sub, tokens.IDTokenClaims.Subject)
	require.Empty(t, tokens.IDTokenClaims.PreferredUsername)

	req, _ := http.NewRequest(http.MethodGet, s.URL+"/api/oauth/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	status, _, body = s.do(req)
	require.Equal(t, http.StatusOK, status)
	require.JSONEq(t, `{"sub":"`+sub+`","preferred_username":"alice","name":"alice"}`, body)

	// An ID token is not an access token.
	req.Header.Set("Authorization", "Bearer "+tokens.IDToken)
	status, _, _ = s.do(req)
	require.NotEqual(t, http.StatusOK, status)
}

func TestOAuthConsentIsRememberedForSites(t *testing.T) {
	s := newOAuthSite(t)
	needs := func(client, back, scope string, change ...string) any {
		status, info := s.browser(http.MethodGet, "/api/oauth/requests/"+s.start(client, back, scope, change...), "")
		require.Equal(t, http.StatusOK, status)
		return info["needs_consent"]
	}
	require.Equal(t, true, needs("quiz", oauthQuizCB, "openid profile"))
	s.allow(s.start("quiz", oauthQuizCB, "openid profile"))
	require.Equal(t, false, needs("quiz", oauthQuizCB, "openid profile"))
	require.Equal(t, true, needs("quiz", oauthQuizCB, "openid profile", "prompt", "consent"))
	require.Equal(t, true, needs("quiz", oauthQuizCB, "openid profile email"))

	s.mcpTokens()
	require.Equal(t, true, needs(oidcprovider.BuiltinMCP, oauthMCPCB, "openid claoj:full"))
}

func TestOAuthEmailIsShownOnlyWhenAsked(t *testing.T) {
	s := newOAuthSite(t)
	_, info := s.browser(http.MethodGet, "/api/oauth/requests/"+s.start("quiz", oauthQuizCB, "openid email"), "")
	require.Equal(t, "alice@example.com", info["email"])
	_, info = s.browser(http.MethodGet, "/api/oauth/requests/"+s.start("quiz", oauthQuizCB, "openid profile"), "")
	require.NotContains(t, info, "email")
}

func TestOAuthMCPSignIn(t *testing.T) {
	s := newOAuthSite(t)
	out := s.mcpTokens()
	status, again := s.post("/api/oauth/token", url.Values{"grant_type": {"refresh_token"},
		"refresh_token": {out["refresh_token"].(string)}, "client_id": {oidcprovider.BuiltinMCP}})
	require.Equal(t, http.StatusOK, status, again)
	require.NotEqual(t, out["access_token"], again["access_token"])
	require.NotEqual(t, out["refresh_token"], again["refresh_token"])

	status, _ = s.post("/api/oauth/revoke", url.Values{"token": {again["refresh_token"].(string)}, "client_id": {oidcprovider.BuiltinMCP}})
	require.Equal(t, http.StatusOK, status)
	status, _ = s.post("/api/oauth/token", url.Values{"grant_type": {"refresh_token"},
		"refresh_token": {again["refresh_token"].(string)}, "client_id": {oidcprovider.BuiltinMCP}})
	require.Equal(t, http.StatusBadRequest, status)
}

func TestOAuthWrongVerifierOrSecret(t *testing.T) {
	s := newOAuthSite(t)
	form := func(code, verifier string) url.Values {
		return url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {oauthQuizCB}, "code_verifier": {verifier}}
	}
	status, _ := s.post("/api/oauth/token", form(s.allow(s.start("quiz", oauthQuizCB, "openid")).Get("code"), strings.Repeat("x", 43)), "quiz", "quiz-secret")
	require.Equal(t, http.StatusBadRequest, status)
	status, _ = s.post("/api/oauth/token", form(s.allow(s.start("quiz", oauthQuizCB, "openid")).Get("code"), oauthVerifier), "quiz", "wrong")
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = s.post("/api/oauth/token", form(s.allow(s.start("quiz", oauthQuizCB, "openid")).Get("code"), oauthVerifier), "quiz", "quiz-secret")
	require.Equal(t, http.StatusOK, status)
}

// Whoever started a sign-in knows its id. They must not get the code of the
// user who allowed it.
func TestOAuthCallbackRouteIsNotMounted(t *testing.T) {
	s := newOAuthSite(t)
	id := s.start(oidcprovider.BuiltinMCP, oauthMCPCB, "openid claoj:full")
	s.allow(id)
	for _, path := range []string{"/api/oauth/authorize/callback?id=" + id, "/api/oauth/callback?id=" + id} {
		status, header, _ := s.get(path)
		require.Equal(t, http.StatusNotFound, status, path)
		require.Empty(t, header.Get("Location"))
	}
}

func TestOAuthAllowNeedsABrowserSession(t *testing.T) {
	s := newOAuthSite(t)
	impersonated, _, _, err := auth.GenerateTokensAs(s.user.ID, "alice", false, "", false, 99)
	require.NoError(t, err)
	dropCookies := func(r *http.Request) {
		r.Header.Del("Cookie")
		r.AddCookie(&http.Cookie{Name: csrf.CSRFTokenCookie, Value: "pair"})
	}
	for name, c := range map[string]struct {
		change func(*http.Request)
		want   int
	}{
		"guest":   {dropCookies, http.StatusUnauthorized},
		"api key": {func(r *http.Request) { dropCookies(r); r.Header.Set("Authorization", "Bearer "+oauthAPIKey) }, http.StatusForbidden},
		"impersonating": {func(r *http.Request) {
			dropCookies(r)
			r.AddCookie(&http.Cookie{Name: "access_token", Value: impersonated})
		}, http.StatusForbidden},
		"no csrf": {func(r *http.Request) { r.Header.Del(csrf.CSRFTokenHeader) }, http.StatusForbidden},
	} {
		id := s.start("quiz", oauthQuizCB, "openid")
		status, out := s.browser(http.MethodPost, "/api/oauth/requests/"+id, `{"allow":true}`, c.change)
		require.Equal(t, c.want, status, name)
		require.NotContains(t, out, "redirect_url", name)
	}
}

func TestOAuthSecondAllowFails(t *testing.T) {
	s := newOAuthSite(t)
	id := s.start("quiz", oauthQuizCB, "openid")
	s.allow(id)
	status, _ := s.browser(http.MethodPost, "/api/oauth/requests/"+id, `{"allow":true}`)
	require.Equal(t, http.StatusNotFound, status)
	status, _ = s.browser(http.MethodGet, "/api/oauth/requests/"+id, "")
	require.Equal(t, http.StatusNotFound, status)
}

func TestOAuthCancel(t *testing.T) {
	s := newOAuthSite(t)
	id := s.start("quiz", oauthQuizCB, "openid")
	status, _ := s.browser(http.MethodPost, "/api/oauth/requests/"+id, `{}`)
	require.Equal(t, http.StatusBadRequest, status, "the answer must be explicit")
	status, out := s.browser(http.MethodPost, "/api/oauth/requests/"+id, `{"allow":false}`)
	require.Equal(t, http.StatusOK, status)
	back, err := url.Parse(out["redirect_url"].(string))
	require.NoError(t, err)
	require.Equal(t, oauthQuizCB, back.Scheme+"://"+back.Host+back.Path)
	require.Equal(t, "access_denied", back.Query().Get("error"))
	require.Equal(t, "st", back.Query().Get("state"))
	require.Empty(t, back.Query().Get("code"))
}

func TestOAuthBadAppOrReturnAddressNeverRedirects(t *testing.T) {
	s := newOAuthSite(t)
	for name, path := range map[string]string{
		"unknown app":       authorizeQuery("nobody", oauthQuizCB, "openid"),
		"other address":     authorizeQuery("quiz", "https://evil.example.com/cb", "openid"),
		"longer path":       authorizeQuery("quiz", oauthQuizCB+"/x", "openid"),
		"mcp to a site":     authorizeQuery(oidcprovider.BuiltinMCP, "https://evil.example.com/callback", "openid"),
		"mcp user part":     authorizeQuery(oidcprovider.BuiltinMCP, "http://127.0.0.1@evil.example.com/callback", "openid"),
		"mcp other path":    authorizeQuery(oidcprovider.BuiltinMCP, "http://127.0.0.1:1/other", "openid"),
		"no return address": "/api/oauth/authorize?client_id=quiz",
	} {
		status, header, _ := s.get(path)
		require.Equal(t, http.StatusBadRequest, status, name)
		require.Empty(t, header.Get("Location"), name)
	}
}

func TestOAuthPlainPKCEGoesBackAsAnError(t *testing.T) {
	s := newOAuthSite(t)
	status, header, _ := s.get(authorizeQuery("quiz", oauthQuizCB, "openid", "code_challenge_method", "plain"))
	require.Equal(t, http.StatusFound, status)
	require.True(t, strings.HasPrefix(header.Get("Location"), oauthQuizCB+"?"), header.Get("Location"))
	require.Contains(t, header.Get("Location"), "error=invalid_request")
}

func TestOAuthTokenInURLIsRefused(t *testing.T) {
	s := newOAuthSite(t)
	access := s.mcpTokens()["access_token"].(string)
	status, _, _ := s.get("/api/oauth/userinfo?access_token=" + url.QueryEscape(access))
	require.Equal(t, http.StatusUnauthorized, status)
	status, _ = s.post("/api/oauth/token?grant_type=refresh_token&refresh_token=x&client_id=claoj-mcp", nil)
	require.Equal(t, http.StatusBadRequest, status)
}

func TestOAuthClosedDoors(t *testing.T) {
	s := newOAuthSite(t)
	for _, grant := range []string{"urn:ietf:params:oauth:grant-type:jwt-bearer", "client_credentials",
		"urn:ietf:params:oauth:grant-type:device_code", "urn:ietf:params:oauth:grant-type:token-exchange", "password"} {
		status, out := s.post("/api/oauth/token", url.Values{"grant_type": {grant}, "assertion": {"a.b.c"}, "scope": {"openid"}}, "quiz", "quiz-secret")
		require.Equal(t, http.StatusBadRequest, status, grant)
		require.NotContains(t, out, "access_token", grant)
		if !strings.HasSuffix(grant, "jwt-bearer") { // refused as an invalid assertion
			require.Equal(t, "unsupported_grant_type", out["error"], grant)
		}
	}
	for _, path := range []string{"/oauth/introspect", "/introspect", "/end_session", "/device_authorization", "/healthz", "/ready"} {
		status, _, _ := s.get("/api/oauth" + path)
		require.Equal(t, http.StatusNotFound, status, path)
	}
}

func TestOAuthDiscoveryNamesOnlyWhatWorks(t *testing.T) {
	s := newOAuthSite(t)
	status, _, body := s.get("/api/oauth/.well-known/openid-configuration")
	require.Equal(t, http.StatusOK, status)
	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &doc))
	require.Equal(t, s.URL+"/api/oauth", doc["issuer"])
	require.Equal(t, s.URL+"/api/oauth/token", doc["token_endpoint"])
	require.Equal(t, []any{"code"}, doc["response_types_supported"])
	require.Equal(t, []any{"query"}, doc["response_modes_supported"])
	require.Equal(t, []any{"authorization_code", "refresh_token"}, doc["grant_types_supported"])
	require.Equal(t, []any{"openid", "profile", "email"}, doc["scopes_supported"])
	require.Equal(t, []any{"S256"}, doc["code_challenge_methods_supported"])
	require.Equal(t, []any{"client_secret_basic", "client_secret_post", "none"}, doc["token_endpoint_auth_methods_supported"])
	for _, gone := range []string{"introspection_endpoint", "end_session_endpoint", "device_authorization_endpoint"} {
		require.NotContains(t, doc, gone)
	}
	for _, name := range []string{"jwks_uri"} {
		address, err := url.Parse(doc[name].(string))
		require.NoError(t, err)
		status, _, body = s.get(address.Path)
		require.Equal(t, http.StatusOK, status)
		require.NotContains(t, body, `"d"`, "only the public half")
	}
}

// A school is one address.
func TestOAuthSchoolBehindOneAddress(t *testing.T) {
	s := newOAuthSite(t)
	for range 200 {
		code := s.allow(s.start("quiz", oauthQuizCB, "openid profile")).Get("code")
		status, out := s.post("/api/oauth/token", url.Values{"grant_type": {"authorization_code"}, "code": {code},
			"redirect_uri": {oauthQuizCB}, "code_verifier": {oauthVerifier}}, "quiz", "quiz-secret")
		require.Equal(t, http.StatusOK, status, out)
	}
	limited := false
	for range 400 {
		status, _, _ := s.get(authorizeQuery("quiz", oauthQuizCB, "openid"))
		limited = limited || status == http.StatusTooManyRequests
	}
	require.True(t, limited)
}

func TestOAuthNoSiteURL(t *testing.T) {
	s := newOAuthSite(t)
	oidcprovider.Stop()
	config.C.App.SiteFullURL = ""
	redisClient := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer redisClient.Close()
	require.Error(t, oidcprovider.Init(db.DB, redisClient))
	for _, path := range []string{"/api/oauth/.well-known/openid-configuration", "/api/oauth/authorize", "/api/oauth/keys"} {
		status, _, _ := s.get(path)
		require.Equal(t, http.StatusServiceUnavailable, status, path)
	}
	status, _ := s.browser(http.MethodGet, "/api/oauth/requests/x", "")
	require.Equal(t, http.StatusServiceUnavailable, status)
	status, _, _ = s.get("/health")
	require.Equal(t, http.StatusOK, status)
}
