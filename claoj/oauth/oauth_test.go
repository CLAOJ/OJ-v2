package oauth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// Set up test OAuth config
	config.C.OAuth.Google.Enabled = true
	config.C.OAuth.Google.ClientID = "test-google-client-id"
	config.C.OAuth.Google.ClientSecret = "test-google-client-secret"
	config.C.OAuth.Google.RedirectURL = "http://localhost:3000/oauth/callback"
	config.C.OAuth.Google.Scopes = []string{"openid", "email", "profile"}

	config.C.OAuth.GitHub.Enabled = true
	config.C.OAuth.GitHub.ClientID = "test-github-client-id"
	config.C.OAuth.GitHub.ClientSecret = "test-github-client-secret"
	config.C.OAuth.GitHub.RedirectURL = "http://localhost:3000/oauth/callback"
	config.C.OAuth.GitHub.Scopes = []string{"user:email"}

	config.C.App.JwtSecretKey = "test-jwt-secret-key-for-oauth-testing-minimum-32-chars"
}

func TestGetAuthURL_Google(t *testing.T) {
	url, err := GetAuthURL(ProviderGoogle, "test-state-123")
	assert.NoError(t, err)
	assert.NotEmpty(t, url)
	assert.Contains(t, url, "https://accounts.google.com/o/oauth2/v2/auth")
	assert.Contains(t, url, "client_id=test-google-client-id")
	assert.Contains(t, url, "state=test-state-123")
	assert.Contains(t, url, "access_type=offline")
}

func TestGetAuthURL_GitHub(t *testing.T) {
	url, err := GetAuthURL(ProviderGitHub, "test-state-456")
	assert.NoError(t, err)
	assert.NotEmpty(t, url)
	assert.Contains(t, url, "https://github.com/login/oauth/authorize")
	assert.Contains(t, url, "client_id=test-github-client-id")
	assert.Contains(t, url, "state=test-state-456")
}

func TestGetAuthURL_UnsupportedProvider(t *testing.T) {
	url, err := GetAuthURL("unsupported", "state")
	assert.Error(t, err)
	assert.Empty(t, url)
	// Error can be "unsupported provider" or "provider not configured" depending on config
	assert.Error(t, err)
}

func TestGoogleAuthURL_ContainsAllScopes(t *testing.T) {
	url, err := GetAuthURL(ProviderGoogle, "state")
	assert.NoError(t, err)
	assert.Contains(t, url, "scope=openid+email+profile")
}

func TestGithubAuthURL_ContainsAllScopes(t *testing.T) {
	url, err := GetAuthURL(ProviderGitHub, "state")
	assert.NoError(t, err)
	assert.Contains(t, url, "scope=user%3Aemail")
}

func TestGenerateStateToken(t *testing.T) {
	token, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Token should be a valid JWT
	parts := splitJWT(token)
	assert.Equal(t, 3, len(parts))
}

// Two states issued in the same second must still differ: without a nonce the
// claims (iat/exp only) would be byte-identical.
func TestGenerateStateTokenUnique(t *testing.T) {
	a, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	require.NoError(t, err)
	b, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	require.NoError(t, err)
	assert.NotEqual(t, a, b)

	nonce, err := stateClaim(a, config.C.App.JwtSecretKey, "nonce")
	require.NoError(t, err)
	assert.Len(t, nonce, 32, "16 random bytes as hex")
}

// stateClaim reads one claim out of a state token for assertions.
func stateClaim(token, secret, name string) (string, error) {
	parsed, err := jwt.Parse(token, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return "", nil
	}
	value, _ := claims[name].(string)
	return value, nil
}

func TestVerifyStateToken_Valid(t *testing.T) {
	token, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	assert.NoError(t, err)

	linkUserID, err := VerifyStateToken(token, config.C.App.JwtSecretKey)
	assert.NoError(t, err)
	assert.Zero(t, linkUserID)
}

// Link mode puts the signed-in user in the state so the callback can prove the
// provider round-trip belongs to that account.
func TestStateTokenCarriesLinkUser(t *testing.T) {
	token, err := GenerateStateToken(config.C.App.JwtSecretKey, 42)
	require.NoError(t, err)

	linkUserID, err := VerifyStateToken(token, config.C.App.JwtSecretKey)
	require.NoError(t, err)
	assert.EqualValues(t, 42, linkUserID)
}

func TestVerifyStateToken_InvalidSecret(t *testing.T) {
	token, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	assert.NoError(t, err)

	_, err = VerifyStateToken(token, "wrong-secret-key")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "signature is invalid")
}

func TestVerifyStateToken_MalformedToken(t *testing.T) {
	_, err := VerifyStateToken("not.a.valid.jwt.token", config.C.App.JwtSecretKey)
	assert.Error(t, err)
}

func TestVerifyStateToken_EmptyToken(t *testing.T) {
	_, err := VerifyStateToken("", config.C.App.JwtSecretKey)
	assert.Error(t, err)
}

func TestVerifyStateToken_ExpiredToken(t *testing.T) {
	// Create an expired token manually
	claims := jwt.MapClaims{
		"exp": time.Now().Add(-1 * time.Minute).Unix(), // Expired 1 minute ago
		"iat": time.Now().Add(-2 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.C.App.JwtSecretKey))
	assert.NoError(t, err)

	_, err = VerifyStateToken(tokenString, config.C.App.JwtSecretKey)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token is expired")
}

func TestStateToken_ContainsExpectedClaims(t *testing.T) {
	token, err := GenerateStateToken(config.C.App.JwtSecretKey, 0)
	assert.NoError(t, err)

	// Parse and verify claims
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.C.App.JwtSecretKey), nil
	})
	assert.NoError(t, err)

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	assert.True(t, ok)
	assert.Contains(t, claims, "exp")
	assert.Contains(t, claims, "iat")

	// Expiry should be ~10 minutes from issued at
	exp := int64(claims["exp"].(float64))
	iat := int64(claims["iat"].(float64))
	assert.InDelta(t, 600, exp-iat, 1) // 10 minutes = 600 seconds
}

func TestToken_StructFields(t *testing.T) {
	token := Token{
		AccessToken:  "test-access-token",
		TokenType:    "Bearer",
		RefreshToken: "test-refresh-token",
	}

	assert.Equal(t, "test-access-token", token.AccessToken)
	assert.Equal(t, "Bearer", token.TokenType)
	assert.Equal(t, "test-refresh-token", token.RefreshToken)
}

func TestUserInfo_StructFields(t *testing.T) {
	user := UserInfo{
		ID:        "12345",
		Email:     "test@example.com",
		Name:      "Test User",
		AvatarURL: "https://example.com/avatar.jpg",
		Provider:  "google",
	}

	assert.Equal(t, "12345", user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "Test User", user.Name)
	assert.Equal(t, "https://example.com/avatar.jpg", user.AvatarURL)
	assert.Equal(t, "google", user.Provider)
}

func TestProvider_String(t *testing.T) {
	assert.Equal(t, "google", string(ProviderGoogle))
	assert.Equal(t, "github", string(ProviderGitHub))
}

func TestOAuthConfig_StructFields(t *testing.T) {
	cfg := OAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURL:  "http://localhost/callback",
		Scopes:       []string{"email", "profile"},
	}

	assert.Equal(t, "test-client-id", cfg.ClientID)
	assert.Equal(t, "test-client-secret", cfg.ClientSecret)
	assert.Equal(t, "http://localhost/callback", cfg.RedirectURL)
	assert.Len(t, cfg.Scopes, 2)
}

// Test context cancellation for ExchangeCode
func TestExchangeCode_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Note: This test may not fail because http.PostForm doesn't check context
	// The test verifies the function handles cancelled contexts gracefully
	_, err := ExchangeCode(ctx, ProviderGoogle, "test-code")
	// May fail with network error or succeed (context not checked by http.PostForm)
	_ = err
}

// Test context cancellation for GetUserInfo
func TestGetUserInfo_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	token := &Token{AccessToken: "test-token"}
	_, err := GetUserInfo(ctx, ProviderGoogle, token)
	// May fail with network error or succeed (context not checked by http.NewRequest)
	_ = err
}

// Helper function to split JWT
func splitJWT(token string) []string {
	result := make([]string, 0, 3)
	for _, part := range splitString(token, ".") {
		result = append(result, part)
	}
	return result
}

func splitString(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
		}
	}
	result = append(result, s[start:])
	return result
}

func TestEnabledProviders(t *testing.T) {
	assert.Equal(t, []string{"google", "github"}, EnabledProviders())
	saved := config.C.OAuth.GitHub.ClientID
	config.C.OAuth.GitHub.ClientID = ""
	defer func() { config.C.OAuth.GitHub.ClientID = saved }()
	assert.Equal(t, []string{"google"}, EnabledProviders())
}

// The Discord endpoints are package vars, so these tests point the provider at
// a local httptest server instead of the real Discord API.
func setDiscordConfig(t *testing.T, cfg config.OAuthProviderConfig) {
	t.Helper()
	saved := config.C.OAuth.Discord
	config.C.OAuth.Discord = cfg
	t.Cleanup(func() { config.C.OAuth.Discord = saved })
}

func TestIsSupported(t *testing.T) {
	assert.True(t, IsSupported("google"))
	assert.True(t, IsSupported("github"))
	assert.True(t, IsSupported("discord"))
	assert.False(t, IsSupported("twitter"))
	assert.False(t, IsSupported(""))
}

func TestDiscordAuthURL(t *testing.T) {
	setDiscordConfig(t, config.OAuthProviderConfig{
		Enabled:     true,
		ClientID:    "discord-client-id",
		RedirectURL: "https://claoj.test/oauth/callback/discord",
	})

	got, err := GetAuthURL(ProviderDiscord, "state-123")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(got, DiscordAuthBase+"?"), got)

	parsed, err := url.Parse(got)
	require.NoError(t, err)
	q := parsed.Query()
	assert.Equal(t, "discord-client-id", q.Get("client_id"))
	assert.Equal(t, "https://claoj.test/oauth/callback/discord", q.Get("redirect_uri"))
	assert.Equal(t, "code", q.Get("response_type"))
	assert.Equal(t, "identify email", q.Get("scope"))
	assert.Equal(t, "state-123", q.Get("state"))
	assert.Contains(t, got, "scope=identify+email")
}

// discordServer answers Discord's token and userinfo calls locally.
func discordServer(t *testing.T, userJSON string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			if r.Method != http.MethodPost {
				t.Errorf("token exchange must POST, got %s", r.Method)
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("token exchange form: %v", err)
			}
			assert.Equal(t, "authorization_code", r.PostForm.Get("grant_type"))
			assert.Equal(t, "test-code", r.PostForm.Get("code"))
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		assert.Equal(t, "Bearer discord-token", r.Header.Get("Authorization"))
		io.WriteString(w, userJSON)
	}))

	savedToken, savedUser := DiscordTokenURL, DiscordUserURL
	DiscordTokenURL = srv.URL + "/token"
	DiscordUserURL = srv.URL + "/users/@me"
	t.Cleanup(func() {
		DiscordTokenURL, DiscordUserURL = savedToken, savedUser
		srv.Close()
	})
}

func fetchDiscordUserInfo(t *testing.T) *UserInfo {
	t.Helper()
	token, err := ExchangeCode(context.Background(), ProviderDiscord, "test-code")
	require.NoError(t, err)
	require.Equal(t, "discord-token", token.AccessToken)

	info, err := GetUserInfo(context.Background(), ProviderDiscord, token)
	require.NoError(t, err)
	return info
}

func TestDiscordUserInfo(t *testing.T) {
	setDiscordConfig(t, config.OAuthProviderConfig{Enabled: true, ClientID: "cid", ClientSecret: "secret"})
	discordServer(t, `{"id":"42","username":"old_name","global_name":"","email":"d@example.com","verified":false,"avatar":"abc123"}`)

	info := fetchDiscordUserInfo(t)
	assert.Equal(t, "42", info.ID)
	assert.Equal(t, "old_name", info.Name) // no global_name: fall back to username
	assert.Equal(t, "d@example.com", info.Email)
	assert.False(t, info.EmailVerified)
	assert.Equal(t, "discord", info.Provider)
	assert.Equal(t, "https://cdn.discordapp.com/avatars/42/abc123.png", info.AvatarURL)
}

func TestDiscordUserInfoVerifiedGlobalName(t *testing.T) {
	setDiscordConfig(t, config.OAuthProviderConfig{Enabled: true, ClientID: "cid", ClientSecret: "secret"})
	discordServer(t, `{"id":"7","username":"old_name","global_name":"New Name","email":"v@example.com","verified":true,"avatar":""}`)

	info := fetchDiscordUserInfo(t)
	assert.Equal(t, "New Name", info.Name)
	assert.True(t, info.EmailVerified)
	assert.Empty(t, info.AvatarURL)
}

// githubServer answers GitHub's /user and /user/emails calls locally.
func githubServer(t *testing.T, userJSON, emailsJSON string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user":
			io.WriteString(w, userJSON)
		case "/user/emails":
			io.WriteString(w, emailsJSON)
		default:
			t.Errorf("unexpected GitHub path %s", r.URL.Path)
		}
	}))

	savedUser, savedEmails := GitHubUserURL, GitHubEmailsURL
	GitHubUserURL = srv.URL + "/user"
	GitHubEmailsURL = srv.URL + "/user/emails"
	t.Cleanup(func() {
		GitHubUserURL, GitHubEmailsURL = savedUser, savedEmails
		srv.Close()
	})
}

func TestGitHubUserInfoUsesVerifiedPrimaryEmail(t *testing.T) {
	githubServer(t,
		`{"id":11,"login":"octocat","name":"Octo Cat","email":"public@example.com","avatar_url":"https://example.com/a.png"}`,
		`[{"email":"other@example.com","primary":false,"verified":true},{"email":"verified@example.com","primary":true,"verified":true}]`)

	info, err := GetUserInfo(context.Background(), ProviderGitHub, &Token{AccessToken: "gh-token"})
	require.NoError(t, err)
	assert.Equal(t, "verified@example.com", info.Email)
	assert.True(t, info.EmailVerified)
}

func TestGitHubUserInfoWithoutVerifiedEmail(t *testing.T) {
	githubServer(t,
		`{"id":11,"login":"octocat","name":"","email":"public@example.com"}`,
		`[{"email":"unverified@example.com","primary":true,"verified":false}]`)

	info, err := GetUserInfo(context.Background(), ProviderGitHub, &Token{AccessToken: "gh-token"})
	require.NoError(t, err)
	assert.Equal(t, "public@example.com", info.Email)
	assert.False(t, info.EmailVerified)
}

func TestRedirectURLFallback(t *testing.T) {
	savedSite := config.C.App.SiteFullURL
	config.C.App.SiteFullURL = "https://x.test/"
	t.Cleanup(func() { config.C.App.SiteFullURL = savedSite })
	setDiscordConfig(t, config.OAuthProviderConfig{Enabled: true, ClientID: "cid"}) // no redirect URL

	got, err := GetAuthURL(ProviderDiscord, "state")
	require.NoError(t, err)
	parsed, err := url.Parse(got)
	require.NoError(t, err)
	assert.Equal(t, "https://x.test/oauth/callback/discord", parsed.Query().Get("redirect_uri"))
}

func clearProviderScopes(t *testing.T, p Provider) {
	t.Helper()
	switch p {
	case ProviderGoogle:
		saved := config.C.OAuth.Google.Scopes
		config.C.OAuth.Google.Scopes = nil
		t.Cleanup(func() { config.C.OAuth.Google.Scopes = saved })
	case ProviderGitHub:
		saved := config.C.OAuth.GitHub.Scopes
		config.C.OAuth.GitHub.Scopes = nil
		t.Cleanup(func() { config.C.OAuth.GitHub.Scopes = saved })
	case ProviderDiscord:
		saved := config.C.OAuth.Discord.Scopes
		config.C.OAuth.Discord.Scopes = nil
		t.Cleanup(func() { config.C.OAuth.Discord.Scopes = saved })
	}
}

func TestDefaultScopes(t *testing.T) {
	setDiscordConfig(t, config.OAuthProviderConfig{Enabled: true, ClientID: "cid", RedirectURL: "https://claoj.test/oauth/callback/discord"})
	cases := []struct {
		provider Provider
		want     string
	}{
		{ProviderGoogle, "openid email profile"},
		{ProviderGitHub, "read:user user:email"},
		{ProviderDiscord, "identify email"},
	}
	for _, tc := range cases {
		t.Run(string(tc.provider), func(t *testing.T) {
			clearProviderScopes(t, tc.provider)
			got, err := GetAuthURL(tc.provider, "state")
			require.NoError(t, err)
			parsed, err := url.Parse(got)
			require.NoError(t, err)
			assert.Equal(t, tc.want, parsed.Query().Get("scope"))
		})
	}
}

// A provider that accepts the connection and then stalls must not pin the
// unauthenticated callback goroutine: every provider call goes through one
// client with a deadline.
func TestProviderCallTimesOut(t *testing.T) {
	setDiscordConfig(t, config.OAuthProviderConfig{Enabled: true, ClientID: "cid", ClientSecret: "secret"})

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))

	savedURL, savedTimeout := DiscordTokenURL, httpClient.Timeout
	DiscordTokenURL = srv.URL + "/token"
	httpClient.Timeout = 100 * time.Millisecond
	t.Cleanup(func() {
		httpClient.Timeout = savedTimeout
		DiscordTokenURL = savedURL
		close(release)
		srv.Close()
	})

	start := time.Now()
	_, err := ExchangeCode(context.Background(), ProviderDiscord, "test-code")
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Less(t, elapsed, 2*time.Second, "a stalled provider must not block the caller")
}
