package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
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
	return setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		io.WriteString(w, userJSON)
	})
}

// setupOAuthFlowServer is setupOAuthFlow with the provider responses chosen by
// the caller, for tests about failed exchanges.
func setupOAuthFlowServer(t *testing.T, handler http.HandlerFunc) *gorm.DB {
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

	srv := httptest.NewServer(handler)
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

// oauthCallbackDiscord posts a callback whose state cookie and body match.
// The state must be a real signed token now: the callback verifies its
// signature, not only that it equals the cookie.
func oauthCallbackDiscord(t *testing.T) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	r := gin.New()
	r.POST("/cb/:provider", OAuthCallback)
	state, stateCookie := oauthState(t, 0)
	return postOAuthCallback(t, r, "/cb/discord", state, stateCookie)
}

// oauthState issues a state token and the cookie that carries it.
func oauthState(t *testing.T, linkUserID uint) (string, *http.Cookie) {
	t.Helper()
	state, err := oauth.GenerateStateToken(config.C.App.SecretKey, linkUserID)
	require.NoError(t, err)
	return state, &http.Cookie{Name: "oauth_state", Value: state}
}

func postOAuthCallback(t *testing.T, r *gin.Engine, path, state string, cookies ...*http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"code": "test-code", "state": state})
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "oauth_state", Value: state})
	for _, c := range cookies {
		req.AddCookie(c)
	}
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

// oauthLinkRouter mirrors api/router.go for the account-linking endpoints: the
// start and callback routes read an optional session, the link list and unlink
// routes require one.
func oauthLinkRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	optional := auth.OptionalMiddleware()
	r.GET("/auth/oauth/:provider", optional, OAuthStart)
	r.POST("/auth/oauth/:provider/callback", optional, OAuthCallback)
	required := auth.RequiredMiddleware()
	r.GET("/auth/oauth/links", required, OAuthLinksList)
	r.DELETE("/auth/oauth/links/:provider", required, OAuthUnlink)
	return r
}

// sessionCookie signs a real access token for userID: the link endpoints read
// the signed-in user from the session, exactly like the protected routes.
func sessionCookie(t *testing.T, userID uint) *http.Cookie {
	t.Helper()
	token, _, _, err := auth.GenerateTokens(userID, "session@example.com", false, "", false)
	require.NoError(t, err)
	return &http.Cookie{Name: "access_token", Value: token}
}

func createFlowUser(t *testing.T, database *gorm.DB, username, email, password string) models.AuthUser {
	t.Helper()
	user := models.AuthUser{
		Username: username, Email: email, Password: password,
		IsActive: true, DateJoined: time.Now(),
	}
	require.NoError(t, database.Create(&user).Error)
	require.NoError(t, database.Create(&models.Profile{
		UserID: user.ID, Timezone: "UTC", LanguageID: 1, LastAccess: time.Now(), DisplayRank: "user",
	}).Error)
	return user
}

// In link mode the signed-in user is already proven, so the provider email is
// used as metadata only: it need not be verified and need not match the
// account's email.
func TestLinkModeCreatesLinkForSessionUser(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser) // verified:false, new@example.com
	user := createFlowUser(t, database, "linker", "linker@example.com", "stored-hash")

	state, stateCookie := oauthState(t, user.ID)
	w, out := postOAuthCallback(t, oauthLinkRouter(), "/auth/oauth/discord/callback",
		state, stateCookie, sessionCookie(t, user.ID))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, true, out["linked"])
	assert.Equal(t, "discord", out["provider"])
	// No session is minted for a link: the user is already signed in.
	assert.Nil(t, out["access_token"])
	assert.Nil(t, out["refresh_token"])
	assertNoSessionCookies(t, w)

	var link OAuthUserLink
	require.NoError(t, database.Where("user_id = ?", user.ID).First(&link).Error)
	assert.Equal(t, "discord", link.Provider)
	assert.Equal(t, "d1", link.ProviderID)
	assert.Equal(t, "new@example.com", link.Email)
}

func TestLinkModeProviderAccountInUse409(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	owner := createFlowUser(t, database, "owner", "owner@example.com", "")
	other := createFlowUser(t, database, "other", "other@example.com", "stored-hash")
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: owner.ID, Provider: "discord", ProviderID: "d1", Email: "new@example.com", CreatedAt: time.Now(),
	}).Error)

	state, stateCookie := oauthState(t, other.ID)
	w, out := postOAuthCallback(t, oauthLinkRouter(), "/auth/oauth/discord/callback",
		state, stateCookie, sessionCookie(t, other.ID))

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Equal(t, "provider_account_in_use", out["error"])
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}))
	var count int64
	require.NoError(t, database.Model(&OAuthUserLink{}).Where("user_id = ?", other.ID).Count(&count).Error)
	assert.Zero(t, count, "the second user must not get a link")
}

func TestLinkModeSessionMismatch403(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	stateOwner := createFlowUser(t, database, "stateowner", "stateowner@example.com", "stored-hash")
	attacker := createFlowUser(t, database, "attacker", "attacker@example.com", "stored-hash")

	// State minted for stateOwner, replayed from attacker's session.
	state, stateCookie := oauthState(t, stateOwner.ID)
	w, out := postOAuthCallback(t, oauthLinkRouter(), "/auth/oauth/discord/callback",
		state, stateCookie, sessionCookie(t, attacker.ID))

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, "link_session_mismatch", out["error"])
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}))
}

func TestListLinks(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	user := createFlowUser(t, database, "lister", "lister@example.com", "stored-hash")
	other := createFlowUser(t, database, "nolinks", "nolinks@example.com", "stored-hash")
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: "discord@example.com", CreatedAt: time.Now(),
	}).Error)
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "github", ProviderID: "gh1", Email: "github@example.com", CreatedAt: time.Now(),
	}).Error)

	r := oauthLinkRouter()

	req := httptest.NewRequest(http.MethodGet, "/auth/oauth/links", nil)
	req.AddCookie(sessionCookie(t, user.ID))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Links []struct {
			Provider  string `json:"provider"`
			Email     string `json:"email"`
			CreatedAt string `json:"created_at"`
		} `json:"links"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Links, 2)
	got := map[string]string{}
	for _, l := range body.Links {
		got[l.Provider] = l.Email
		assert.NotEmpty(t, l.CreatedAt, "created_at must be serialized")
	}
	assert.Equal(t, map[string]string{"discord": "discord@example.com", "github": "github@example.com"}, got)

	// A user with no links gets an empty (not null) list.
	req = httptest.NewRequest(http.MethodGet, "/auth/oauth/links", nil)
	req.AddCookie(sessionCookie(t, other.ID))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"links":[]}`, w.Body.String())
}

func TestUnlink204(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	// A password login remains available, so unlinking is always allowed.
	user := createFlowUser(t, database, "unlinker", "unlinker@example.com", "stored-hash")
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: "discord@example.com", CreatedAt: time.Now(),
	}).Error)
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "github", ProviderID: "gh1", Email: "github@example.com", CreatedAt: time.Now(),
	}).Error)

	r := oauthLinkRouter()
	do := func(provider string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodDelete, "/auth/oauth/links/"+provider, nil)
		req.AddCookie(sessionCookie(t, user.ID))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := do("discord")
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}))

	// Already gone: the second delete finds nothing.
	assert.Equal(t, http.StatusNotFound, do("discord").Code)
}

// An account with no password has nothing else to sign in with, so its last
// link is not removable (that would lock the user out).
func TestUnlinkLastLoginMethod409(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	user := createFlowUser(t, database, "oauthonly2", "oauthonly2@example.com", "") // no password
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: "oauthonly2@example.com", CreatedAt: time.Now(),
	}).Error)

	req := httptest.NewRequest(http.MethodDelete, "/auth/oauth/links/discord", nil)
	req.AddCookie(sessionCookie(t, user.ID))
	w := httptest.NewRecorder()
	oauthLinkRouter().ServeHTTP(w, req)

	require.Equal(t, http.StatusConflict, w.Code)
	assert.JSONEq(t, `{"error":"last_login_method"}`, w.Body.String())
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}), "the link must survive")
}

func TestLinkModeWithoutSessionRedirectsToLogin(t *testing.T) {
	setupOAuthFlow(t, discordUnverifiedUser)

	r := gin.New()
	r.GET("/auth/oauth/:provider", auth.OptionalMiddleware(), OAuthStart)
	req := httptest.NewRequest(http.MethodGet, "/auth/oauth/discord?mode=link", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusFound, w.Code)
	assert.Equal(t, "https://claoj.test/login", w.Header().Get("Location"))
	assert.Empty(t, w.Result().Cookies(), "no state cookie is set for a link nobody owns")
}

// The state token is signed and short-lived; the callback must verify it, not
// only compare it to the cookie, or a forged/expired state is accepted.
func TestCallbackRejectsExpiredOrForgedState(t *testing.T) {
	signed := func(secret string, exp time.Time) string {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"exp": exp.Unix(),
			"iat": time.Now().Unix(),
		})
		s, err := token.SignedString([]byte(secret))
		require.NoError(t, err)
		return s
	}

	cases := map[string]string{
		"expired": signed(config.C.App.SecretKey, time.Now().Add(-time.Minute)),
		"forged":  signed("some-other-secret-key-entirely", time.Now().Add(time.Minute)),
	}
	for name, state := range cases {
		t.Run(name, func(t *testing.T) {
			database := setupOAuthFlow(t, discordUnverifiedUser)

			w, out := postOAuthCallback(t, oauthLinkRouter(), "/auth/oauth/discord/callback",
				state, &http.Cookie{Name: "oauth_state", Value: state})

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Equal(t, "invalid_state", out["error"])
			assertNoSessionCookies(t, w)
			assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}))
			assert.Zero(t, countOAuthRows(t, database, &models.AuthUser{}))
		})
	}
}

// The (provider, provider_id) uniqueness must be enforced by the database, not
// only by the read-then-write check in link mode: two interleaved callbacks
// must not both insert. The GORM tag carries idx_oauth_provider_account, which
// scripts/v2_runtime_tables.sql creates on real installs.
func TestOAuthProviderAccountUniqueIndex(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	alice := createFlowUser(t, database, "alice", "alice@example.com", "stored-hash")
	bob := createFlowUser(t, database, "bob", "bob@example.com", "stored-hash")

	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: alice.ID, Provider: "discord", ProviderID: "d1", Email: "d@example.com", CreatedAt: time.Now(),
	}).Error)

	err := database.Create(&OAuthUserLink{
		UserID: bob.ID, Provider: "discord", ProviderID: "d1", Email: "d@example.com", CreatedAt: time.Now(),
	}).Error
	require.Error(t, err, "the DB must reject a second link for the same provider account")
	assert.True(t, isDuplicateKeyError(err), "and the error must be recognizable as a duplicate key: %v", err)

	var count int64
	require.NoError(t, database.Model(&OAuthUserLink{}).Where("provider_id = ?", "d1").Count(&count).Error)
	assert.EqualValues(t, 1, count)

	// A different provider account for the same user is still allowed (one link
	// per provider, enforced by idx_oauth_link).
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: alice.ID, Provider: "github", ProviderID: "g1", Email: "a@example.com", CreatedAt: time.Now(),
	}).Error)
}

// isDuplicateKeyError is what turns a lost race into 409 provider_account_in_use
// instead of a 500; match the driver texts, not a specific driver.
func TestIsDuplicateKeyError(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{errors.New("Error 1062 (23000): Duplicate entry 'discord-d1' for key 'idx_oauth_provider_account'"), true},
		{errors.New("UNIQUE constraint failed: oauth_user_link.provider, oauth_user_link.provider_id"), true},
		{errors.New(`duplicate key value violates unique constraint "idx_oauth_provider_account"`), true},
		{errors.New("no such table: oauth_user_link"), false},
		{errors.New("database is locked"), false},
		{gorm.ErrRecordNotFound, false},
		{nil, false},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, isDuplicateKeyError(tc.err), "%v", tc.err)
	}
}
