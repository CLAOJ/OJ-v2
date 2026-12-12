package oauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/golang-jwt/jwt/v5"
)

// OAuthConfig holds provider configuration
type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

// Provider type
type Provider string

const (
	ProviderGoogle  Provider = "google"
	ProviderGitHub  Provider = "github"
	ProviderDiscord Provider = "discord"
)

// IsSupported reports whether provider is one this package can talk to.
func IsSupported(provider string) bool {
	switch Provider(provider) {
	case ProviderGoogle, ProviderGitHub, ProviderDiscord:
		return true
	}
	return false
}

// Provider endpoints. They are variables, not constants, so tests can point a
// provider at an httptest server instead of the real API.
var (
	GoogleAuthBase    = "https://accounts.google.com/o/oauth2/v2/auth"
	GoogleTokenURL    = "https://oauth2.googleapis.com/token"
	GoogleUserURL     = "https://www.googleapis.com/oauth2/v3/userinfo"
	GitHubAuthBase    = "https://github.com/login/oauth/authorize"
	GitHubTokenURL    = "https://github.com/login/oauth/access_token"
	GitHubUserURL     = "https://api.github.com/user"
	GitHubEmailsURL   = "https://api.github.com/user/emails"
	DiscordAuthBase   = "https://discord.com/oauth2/authorize"
	DiscordTokenURL   = "https://discord.com/api/oauth2/token"
	DiscordUserURL    = "https://discord.com/api/users/@me"
	DiscordAvatarBase = "https://cdn.discordapp.com/avatars"
)

// httpClient is the only client used for provider calls. The callback route is
// unauthenticated, so a provider that accepts the connection and then stalls
// would otherwise pin a goroutine and a socket per request for the whole
// outage. The timeout is a variable so tests can shorten it.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// providerPost sends a form POST to a provider endpoint with the caller's
// context and the deadline-bounded client.
func providerPost(ctx context.Context, endpoint string, data url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return httpClient.Do(req)
}

// providerResponseFailed reports whether a provider response is outside 2xx.
// It must be checked before the body is believed: GitHub answers a rejected
// code with 200 and error=bad_verification_code, and a userinfo endpoint that
// refuses the token answers 401 with a body that parses into an empty user.
func providerResponseFailed(resp *http.Response) bool {
	return resp.StatusCode < 200 || resp.StatusCode > 299
}

// maxProviderErrorBody caps how much of a failed provider response is quoted in
// an error. The callback is unauthenticated, so the body is attacker-influenced
// and can be arbitrarily large; the prefix is enough to diagnose an outage.
const maxProviderErrorBody = 200

// providerError builds the error for a failed provider call, quoting a capped
// prefix of the body.
func providerError(what string, resp *http.Response, body []byte) error {
	snippet := strings.TrimSpace(string(body))
	if len(snippet) > maxProviderErrorBody {
		snippet = snippet[:maxProviderErrorBody] + "..."
	}
	if snippet == "" {
		return fmt.Errorf("%s failed: %s", what, resp.Status)
	}
	return fmt.Errorf("%s failed: %s: %s", what, resp.Status, snippet)
}

// requireAccessToken rejects a token response with no access token: an empty
// one would go on to produce a userinfo call that identifies nobody.
func requireAccessToken(what, accessToken string) error {
	if accessToken == "" {
		return fmt.Errorf("%s: provider returned no access token", what)
	}
	return nil
}

// Token represents an OAuth token
type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
}

// UserInfo represents authenticated user info
type UserInfo struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Provider  string `json:"provider"`
	// EmailVerified is the provider's word that the user owns Email. Only a
	// verified address may be used to match or create a local account.
	EmailVerified bool `json:"email_verified"`
}

// GetAuthURL returns the OAuth authorization URL for the provider
func GetAuthURL(provider Provider, state string) (string, error) {
	cfg := getProviderConfig(provider)
	if cfg == nil {
		return "", errors.New("provider not configured")
	}

	switch provider {
	case ProviderGoogle:
		return googleAuthURL(cfg, state), nil
	case ProviderGitHub:
		return githubAuthURL(cfg, state), nil
	case ProviderDiscord:
		return discordAuthURL(cfg, state), nil
	default:
		return "", errors.New("unsupported provider")
	}
}

func googleAuthURL(cfg *OAuthConfig, state string) string {
	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", cfg.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(cfg.Scopes, " "))
	params.Set("state", state)
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")

	return GoogleAuthBase + "?" + params.Encode()
}

func githubAuthURL(cfg *OAuthConfig, state string) string {
	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", cfg.RedirectURL)
	params.Set("scope", strings.Join(cfg.Scopes, " "))
	params.Set("state", state)

	return GitHubAuthBase + "?" + params.Encode()
}

// discordAuthURL builds the authorization URL. Discord wants the same code
// flow as GitHub, with an explicit response_type.
func discordAuthURL(cfg *OAuthConfig, state string) string {
	params := url.Values{}
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", cfg.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(cfg.Scopes, " "))
	params.Set("state", state)

	return DiscordAuthBase + "?" + params.Encode()
}

// ExchangeCode exchanges the authorization code for a token
func ExchangeCode(ctx context.Context, provider Provider, code string) (*Token, error) {
	cfg := getProviderConfig(provider)
	if cfg == nil {
		return nil, errors.New("provider not configured")
	}

	switch provider {
	case ProviderGoogle:
		return googleExchange(ctx, cfg, code)
	case ProviderGitHub:
		return githubExchange(ctx, cfg, code)
	case ProviderDiscord:
		return discordExchange(ctx, cfg, code)
	default:
		return nil, errors.New("unsupported provider")
	}
}

func googleExchange(ctx context.Context, cfg *OAuthConfig, code string) (*Token, error) {
	data := url.Values{}
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	data.Set("redirect_uri", cfg.RedirectURL)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)

	resp, err := providerPost(ctx, GoogleTokenURL, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("google token exchange", resp, body)
	}

	// An error field on a 200 is also a refusal.
	var googleResp struct {
		Token
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &googleResp); err != nil {
		return nil, err
	}
	if googleResp.Error != "" {
		return nil, providerError("google token exchange", resp, body)
	}
	token := googleResp.Token
	if err := requireAccessToken("google token exchange", token.AccessToken); err != nil {
		return nil, err
	}

	token.Expiry = time.Now().Add(time.Duration(token.Expiry.Second()) * time.Second)
	return &token, nil
}

func githubExchange(ctx context.Context, cfg *OAuthConfig, code string) (*Token, error) {
	data := url.Values{}
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", cfg.RedirectURL)

	resp, err := providerPost(ctx, GitHubTokenURL, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("github token exchange", resp, body)
	}

	// GitHub returns URL-encoded response
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, err
	}
	// 200 with error=bad_verification_code is how GitHub rejects the code.
	if values.Get("error") != "" {
		return nil, providerError("github token exchange", resp, body)
	}

	token := &Token{
		AccessToken: values.Get("access_token"),
		TokenType:   values.Get("token_type"),
	}
	if err := requireAccessToken("github token exchange", token.AccessToken); err != nil {
		return nil, err
	}

	return token, nil
}

// discordExchange posts the single-use code to Discord's token endpoint and
// reads the JSON response.
func discordExchange(ctx context.Context, cfg *OAuthConfig, code string) (*Token, error) {
	data := url.Values{}
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	data.Set("grant_type", "authorization_code")
	data.Set("code", code)
	data.Set("redirect_uri", cfg.RedirectURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, DiscordTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("discord token exchange", resp, body)
	}

	var token struct {
		Token
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, err
	}
	if token.Error != "" {
		return nil, providerError("discord token exchange", resp, body)
	}
	if err := requireAccessToken("discord token exchange", token.AccessToken); err != nil {
		return nil, err
	}
	return &token.Token, nil
}

// GetUserInfo fetches user info from the provider. Every provider returns
// through here, so the id is validated once: an empty or "0" id would become
// the link key, and findOrCreateOAuthUser matches the link before any other
// gate, so such a link would sign its owner in to anyone the provider could not
// identify.
func GetUserInfo(ctx context.Context, provider Provider, token *Token) (*UserInfo, error) {
	var info *UserInfo
	var err error

	switch provider {
	case ProviderGoogle:
		info, err = googleUserInfo(ctx, token.AccessToken)
	case ProviderGitHub:
		info, err = githubUserInfo(ctx, token.AccessToken)
	case ProviderDiscord:
		info, err = discordUserInfo(ctx, token.AccessToken)
	default:
		return nil, errors.New("unsupported provider")
	}
	if err != nil {
		return nil, err
	}
	if info == nil || info.ID == "" || info.ID == "0" {
		return nil, fmt.Errorf("%s user info: provider returned no usable account id", provider)
	}
	return info, nil
}

func googleUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, GoogleUserURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("google user info", resp, body)
	}

	var googleUser struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := json.Unmarshal(body, &googleUser); err != nil {
		return nil, err
	}

	return &UserInfo{
		ID:            googleUser.Sub,
		Email:         googleUser.Email,
		Name:          googleUser.Name,
		AvatarURL:     googleUser.Picture,
		Provider:      "google",
		EmailVerified: googleUser.EmailVerified,
	}, nil
}

func githubUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, GitHubUserURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("github user info", resp, body)
	}

	var githubUser struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.Unmarshal(body, &githubUser); err != nil {
		return nil, err
	}

	info := &UserInfo{
		ID:        fmt.Sprintf("%d", githubUser.ID),
		Email:     githubUser.Email,
		Name:      githubUser.Name,
		AvatarURL: githubUser.AvatarURL,
		Provider:  "github",
	}

	// The public profile email is not proof of ownership, so always ask for the
	// verified addresses. Only a verified primary one may match a local account.
	if email, ok := getPrimaryGitHubEmail(ctx, accessToken); ok {
		info.Email = email
		info.EmailVerified = true
	}

	return info, nil
}

// getPrimaryGitHubEmail returns the primary verified address. ok is false when
// GitHub lists none (the caller must then treat the email as unverified).
func getPrimaryGitHubEmail(ctx context.Context, accessToken string) (string, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, GitHubEmailsURL, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false
	}
	// A refused token (401) means no verified address, not "keep parsing".
	if providerResponseFailed(resp) {
		return "", false
	}

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.Unmarshal(body, &emails); err != nil {
		return "", false
	}

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, true
		}
	}

	return "", false
}

// discordUserInfo reads Discord's /users/@me. global_name is the display name
// and is empty for accounts that never set one, so fall back to username.
func discordUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, DiscordUserURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if providerResponseFailed(resp) {
		return nil, providerError("discord user info", resp, body)
	}

	var discordUser struct {
		ID         string `json:"id"`
		Username   string `json:"username"`
		GlobalName string `json:"global_name"`
		Email      string `json:"email"`
		Verified   bool   `json:"verified"`
		Avatar     string `json:"avatar"`
	}
	if err := json.Unmarshal(body, &discordUser); err != nil {
		return nil, err
	}

	name := discordUser.GlobalName
	if name == "" {
		name = discordUser.Username
	}

	avatarURL := ""
	if discordUser.Avatar != "" {
		avatarURL = fmt.Sprintf("%s/%s/%s.png", DiscordAvatarBase, discordUser.ID, discordUser.Avatar)
	}

	return &UserInfo{
		ID:            discordUser.ID,
		Email:         discordUser.Email,
		Name:          name,
		AvatarURL:     avatarURL,
		Provider:      "discord",
		EmailVerified: discordUser.Verified,
	}, nil
}

func getProviderConfig(provider Provider) *OAuthConfig {
	var cfg config.OAuthProviderConfig
	switch provider {
	case ProviderGoogle:
		cfg = config.C.OAuth.Google
	case ProviderGitHub:
		cfg = config.C.OAuth.GitHub
	case ProviderDiscord:
		cfg = config.C.OAuth.Discord
	default:
		return nil
	}
	if !cfg.Enabled || cfg.ClientID == "" {
		return nil
	}

	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = config.DefaultOAuthScopes[string(provider)]
	}
	redirectURL := cfg.RedirectURL
	if redirectURL == "" {
		redirectURL = config.DefaultOAuthRedirectURL(string(provider))
	}

	return &OAuthConfig{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       scopes,
	}
}

// GenerateStateToken creates a signed state token for CSRF protection.
//
// The nonce keeps two tokens issued in the same second distinct (iat/exp alone
// would make them byte-identical). linkUserID is carried as link_uid in link
// mode, so the callback can prove the provider round-trip belongs to the
// signed-in account; 0 marks an ordinary login flow.
func GenerateStateToken(secret string, linkUserID uint) (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"exp":   now.Add(10 * time.Minute).Unix(),
		"iat":   now.Unix(),
		"nonce": hex.EncodeToString(nonce),
	}
	if linkUserID != 0 {
		claims["link_uid"] = linkUserID
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// VerifyStateToken checks a state token's signature and expiry and returns the
// link-mode user it names (0 for an ordinary login flow).
func VerifyStateToken(tokenString, secret string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid state token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid state claims")
	}
	raw, ok := claims["link_uid"]
	if !ok {
		return 0, nil
	}
	value, ok := raw.(float64)
	if !ok || value < 0 {
		return 0, errors.New("invalid link_uid claim")
	}
	return uint(value), nil
}

// EnabledProviders lists the providers that are configured, so the login page
// only offers buttons that work.
func EnabledProviders() []string {
	out := []string{}
	for _, p := range []Provider{ProviderGoogle, ProviderGitHub, ProviderDiscord} {
		if getProviderConfig(p) != nil {
			out = append(out, string(p))
		}
	}
	return out
}
