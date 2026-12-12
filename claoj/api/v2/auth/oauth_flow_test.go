package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	discordUnverifiedUser = `{"id":"d1","username":"duser","global_name":"","email":"new@example.com","verified":false,"avatar":""}`
	discordVerifiedUser   = `{"id":"d1","username":"duser","global_name":"","email":"verified@example.com","verified":true,"avatar":""}`
)

// setupOAuthFlow gives the OAuth handlers an in-memory database and points the
// Discord provider at a local httptest server (never the real API).
func setupOAuthFlow(t *testing.T, userJSON string) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	config.C.App.JwtSecretKey = "test-secret-key-for-jwt-tokens-generation-minimum-32-characters"
	config.C.App.SecretKey = "test-secret-key-for-encryption-32-characters"
	config.C.App.SiteFullURL = "https://claoj.test"
	config.C.App.RequireTotpForAdmins = false

	savedDiscord, savedSite := config.C.OAuth.Discord, config.C.App.SiteFullURL
	config.C.OAuth.Discord = config.OAuthProviderConfig{
		Enabled:      true,
		ClientID:     "discord-client-id",
		ClientSecret: "discord-client-secret",
	}
	t.Cleanup(func() {
		config.C.OAuth.Discord = savedDiscord
		config.C.App.SiteFullURL = savedSite
	})

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.TotpDevice{}, &OAuthUserLink{},
	))
	db.DB = database
	RefreshStore = tokenstore.NewMemoryStore()
	OneTimeTokens = tokenstore.NewMemoryOneTime()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		io.WriteString(w, userJSON)
	}))
	savedToken, savedUser, savedAuth := oauth.DiscordTokenURL, oauth.DiscordUserURL, oauth.DiscordAuthBase
	oauth.DiscordTokenURL = srv.URL + "/token"
	oauth.DiscordUserURL = srv.URL + "/users/@me"
	t.Cleanup(func() {
		oauth.DiscordTokenURL, oauth.DiscordUserURL, oauth.DiscordAuthBase = savedToken, savedUser, savedAuth
		srv.Close()
	})

	return database
}

func countOAuthRows(t *testing.T, database *gorm.DB, model any) int64 {
	t.Helper()
	var n int64
	require.NoError(t, database.Model(model).Count(&n).Error)
	return n
}

func TestOAuthStartRedirects(t *testing.T) {
	setupOAuthFlow(t, discordUnverifiedUser)

	r := gin.New()
	r.GET("/auth/oauth/:provider", OAuthStart)
	req := httptest.NewRequest(http.MethodGet, "/auth/oauth/discord", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusFound, w.Code)
	loc := w.Header().Get("Location")
	require.NotEmpty(t, loc)
	// The web navigates to the provider itself; the start endpoint must not
	// answer with JSON any more.
	assert.Contains(t, loc, oauth.DiscordAuthBase)
	assert.Contains(t, loc, "scope=identify+email")

	var state *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "oauth_state" {
			state = c
		}
	}
	require.NotNil(t, state, "OAuthStart must set the state cookie")
	assert.NotEmpty(t, state.Value)
	assert.Equal(t, "/api", state.Path)
	assert.Equal(t, http.SameSiteLaxMode, state.SameSite)
	assert.True(t, state.HttpOnly)
}

func TestOAuthStartUnsupportedProvider(t *testing.T) {
	setupOAuthFlow(t, discordUnverifiedUser)

	r := gin.New()
	r.GET("/auth/oauth/:provider", OAuthStart)
	req := httptest.NewRequest(http.MethodGet, "/auth/oauth/twitter", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Empty(t, w.Header().Get("Location"))
}

func oauthCallbackDiscord(t *testing.T) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	r := gin.New()
	r.POST("/cb/:provider", OAuthCallback)
	body, _ := json.Marshal(map[string]string{"code": "test-code", "state": "test-state"})
	req := httptest.NewRequest(http.MethodPost, "/cb/discord", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "oauth_state", Value: "test-state"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	return w, out
}

// assertNoSessionCookies fails when the response hands out a session.
func assertNoSessionCookies(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		assert.NotContains(t, []string{"access_token", "refresh_token"}, c.Name)
	}
}

func TestCallbackUnverifiedEmailRefused(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "email_not_verified", out["error"])
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}), "no link may be created")
	assert.Zero(t, countOAuthRows(t, database, &models.AuthUser{}), "no account may be created")
}

// The takeover path: the provider hands back an email that already belongs to a
// password account, but without verifying it. The verified-email gate must run
// before the account lookup, so the user is refused and never linked.
func TestCallbackUnverifiedEmailExistingPasswordAccount(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser) // email new@example.com, verified:false
	existing := models.AuthUser{
		Username: "existing", Email: "new@example.com", Password: "stored-hash",
		IsActive: true, DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&existing).Error)

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "email_not_verified", out["error"])
	assert.Nil(t, out["access_token"])
	assert.Nil(t, out["refresh_token"])
	assertNoSessionCookies(t, w)
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}), "no link may be created")
}

func TestCallbackExistingPasswordAccount409(t *testing.T) {
	database := setupOAuthFlow(t, discordVerifiedUser)
	// The stored hash is irrelevant: the provider's code is single-use, so the
	// callback must not ask for (or check) a password at all.
	existing := models.AuthUser{
		Username: "passworduser", Email: "verified@example.com", Password: "stored-hash",
		IsActive: true, DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&existing).Error)

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Equal(t, "account_exists", out["error"])
	assert.Equal(t, "verified@example.com", out["email"])
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}), "no link may be created")
}

func TestCallbackLinkedLogsIn(t *testing.T) {
	// The link is looked up before the email is considered, so an existing link
	// signs in even when the provider reports an unverified email.
	database := setupOAuthFlow(t, discordUnverifiedUser)
	user := models.AuthUser{
		Username: "duser", Email: "new@example.com", Password: "",
		IsActive: true, DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&user).Error)
	require.NoError(t, database.Create(&models.Profile{
		UserID: user.ID, Timezone: "UTC", LanguageID: 1, LastAccess: time.Now(), DisplayRank: "user",
	}).Error)
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: user.Email, CreatedAt: time.Now(),
	}).Error)

	w, out := oauthCallbackDiscord(t)
	require.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, out["access_token"])
	assert.NotEmpty(t, out["refresh_token"])
}

func TestCallbackOAuthOnlyAccountLinksAutomatically(t *testing.T) {
	// An account created by OAuth (no password) with the verified email keeps
	// linking automatically instead of hitting account_exists.
	database := setupOAuthFlow(t, discordVerifiedUser)
	user := models.AuthUser{
		Username: "oauthonly", Email: "verified@example.com", Password: "",
		IsActive: true, DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&user).Error)
	require.NoError(t, database.Create(&models.Profile{
		UserID: user.ID, Timezone: "UTC", LanguageID: 1, LastAccess: time.Now(), DisplayRank: "user",
	}).Error)

	w, out := oauthCallbackDiscord(t)
	require.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, out["access_token"])
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}))
}
