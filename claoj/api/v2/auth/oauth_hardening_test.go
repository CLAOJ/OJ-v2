package auth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unusablePasswordValue is what Django (and the deletion path here) stores for
// an account that has no password at all.
var unusablePasswordValue = "!" + strings.Repeat("x", 40)

// A provider that rejects the code must not be treated as an empty success: the
// callback is unauthenticated, so anything the exchange accepts is a way in.
func TestCallbackRejectsFailedTokenExchange(t *testing.T) {
	database := setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			// Discord's shape for a bad code.
			io.WriteString(w, `{"error":"invalid_grant","error_description":"Invalid code in request."}`)
			return
		}
		io.WriteString(w, discordVerifiedUser)
	})

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Nil(t, out["access_token"])
	assertNoSessionCookies(t, w)
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}), "no link may be created")
	assert.Zero(t, countOAuthRows(t, database, &models.AuthUser{}), "no account may be created")
}

func TestCallbackRejectsEmptyAccessToken(t *testing.T) {
	database := setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"token_type":"Bearer"}`)
			return
		}
		io.WriteString(w, discordVerifiedUser)
	})

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Nil(t, out["access_token"])
	assertNoSessionCookies(t, w)
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}))
	assert.Zero(t, countOAuthRows(t, database, &models.AuthUser{}))
}

func TestCallbackRejectsUnauthorizedUserInfo(t *testing.T) {
	database := setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		// A body without an id: with the status ignored this became id 0.
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"message":"401: Unauthorized"}`)
	})

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Nil(t, out["access_token"])
	assertNoSessionCookies(t, w)
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}))
	assert.Zero(t, countOAuthRows(t, database, &models.AuthUser{}))
}

// The takeover this hardening closes: a link stored with the provider id "0"
// (from a garbage userinfo response) used to match every visitor whose userinfo
// parsed to an empty id, because the link is looked up before the email gates.
func TestCallbackEmptyProviderIDNeverMatchesALink(t *testing.T) {
	database := setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		io.WriteString(w, `{"username":"someone","email":"someone@example.com","verified":true}`)
	})

	victim := createFlowUser(t, database, "victim", "victim@example.com", "")
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: victim.ID, Provider: "discord", ProviderID: "0", Email: victim.Email, CreatedAt: time.Now(),
	}).Error)

	w, out := oauthCallbackDiscord(t)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Nil(t, out["access_token"])
	assert.Nil(t, out["refresh_token"])
	assertNoSessionCookies(t, w)
}

// Link mode uses the same exchange, so it needs the same refusal: a failed
// exchange must not attach anything to the signed-in account.
func TestLinkModeRejectsUnauthorizedUserInfo(t *testing.T) {
	database := setupOAuthFlowServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			io.WriteString(w, `{"access_token":"discord-token","token_type":"Bearer"}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"message":"401: Unauthorized"}`)
	})

	user := createFlowUser(t, database, "linker", "linker@example.com", "stored-hash")
	state, _ := oauthState(t, user.ID)
	w, _ := postOAuthCallback(t, oauthLinkRouter(), "/auth/oauth/discord/callback", state, sessionCookie(t, user.ID))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Zero(t, countOAuthRows(t, database, &OAuthUserLink{}), "no link may be created")
}

// The client shows the signed-in username, so it must be the local one, not the
// provider email (which the web would display as a username).
func TestCallbackResponseUsesLocalUsername(t *testing.T) {
	database := setupOAuthFlow(t, discordVerifiedUser)
	user := createFlowUser(t, database, "localname", "verified@example.com", "")

	w, out := oauthCallbackDiscord(t)
	require.Equal(t, http.StatusOK, w.Code)

	got, ok := out["user"].(map[string]any)
	require.True(t, ok, "the response carries the user object")
	assert.Equal(t, "localname", got["username"])
	assert.Equal(t, user.ID, uint(got["id"].(float64)))
	assert.Equal(t, "verified@example.com", got["email"])
}

// Django's unusable password is not a password: an account that has one has no
// password login, so a verified provider email may link to it automatically
// (refusing forever would strand every Django-era account).
func TestCallbackUnusablePasswordAccountLinks(t *testing.T) {
	database := setupOAuthFlow(t, discordVerifiedUser)
	user := createFlowUser(t, database, "djangoaccount", "verified@example.com", unusablePasswordValue)

	w, out := oauthCallbackDiscord(t)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.NotEmpty(t, out["access_token"])
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}))
	var link OAuthUserLink
	require.NoError(t, database.Where("user_id = ?", user.ID).First(&link).Error)
	assert.Equal(t, "discord", link.Provider)
}

// The mirror image: an unusable password cannot sign in either, so such an
// account still needs its last link (it is the only login method it has).
func TestUnlinkKeepsLastLinkForUnusablePassword(t *testing.T) {
	database := setupOAuthFlow(t, discordUnverifiedUser)
	user := createFlowUser(t, database, "unusable", "unusable@example.com", unusablePasswordValue)
	require.NoError(t, database.Create(&OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: "unusable@example.com", CreatedAt: time.Now(),
	}).Error)

	req := httptest.NewRequest(http.MethodDelete, "/auth/oauth/links/discord", nil)
	req.AddCookie(sessionCookie(t, user.ID))
	w := httptest.NewRecorder()
	oauthLinkRouter().ServeHTTP(w, req)

	require.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "last_login_method")
	assert.EqualValues(t, 1, countOAuthRows(t, database, &OAuthUserLink{}), "the link must survive")
}
