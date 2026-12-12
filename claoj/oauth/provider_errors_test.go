package oauth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// endpoint is one package-level provider URL to point at a test server, with
// the path it should carry there (the servers route on it).
type endpoint struct {
	target *string
	path   string
}

// serve starts an httptest server, points the given provider endpoints at it
// and restores them when the test ends.
func serve(t *testing.T, handler http.HandlerFunc, endpoints ...endpoint) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	saved := make(map[*string]string, len(endpoints))
	for _, e := range endpoints {
		saved[e.target] = *e.target
		*e.target = srv.URL + e.path
	}
	t.Cleanup(func() {
		for ptr, value := range saved {
			*ptr = value
		}
	})
	return srv
}

func jsonHandler(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

// A provider that answers with an error status must never be read as a token:
// the callback would otherwise carry an empty access token around and end up
// identifying the visitor as an account the provider never named.
func TestGoogleExchangeRejectsNon2xx(t *testing.T) {
	serve(t, jsonHandler(http.StatusBadRequest, `{"error":"invalid_grant","error_description":"Bad Request"}`),
		endpoint{&GoogleTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGoogle, "garbage")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "garbage")
}

// A 200 with an error field is how some endpoints report a rejected code.
func TestGoogleExchangeRejectsErrorField(t *testing.T) {
	serve(t, jsonHandler(http.StatusOK, `{"error":"invalid_grant","error_description":"Bad code"}`),
		endpoint{&GoogleTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGoogle, "garbage")
	require.Error(t, err)
}

func TestGoogleExchangeRejectsEmptyAccessToken(t *testing.T) {
	serve(t, jsonHandler(http.StatusOK, `{"token_type":"Bearer","expires_in":3600}`),
		endpoint{&GoogleTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGoogle, "garbage")
	require.Error(t, err)
}

func TestGoogleExchangeAcceptsValidToken(t *testing.T) {
	serve(t, jsonHandler(http.StatusOK, `{"access_token":"google-token","token_type":"Bearer"}`),
		endpoint{&GoogleTokenURL, "/token"})

	token, err := ExchangeCode(context.Background(), ProviderGoogle, "good-code")
	require.NoError(t, err)
	assert.Equal(t, "google-token", token.AccessToken)
}

// GitHub reports a bad code as HTTP 200 with error=bad_verification_code and no
// access_token at all.
func TestGitHubExchangeRejectsErrorResponse(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "error=bad_verification_code&error_description=The+code+passed+is+incorrect+or+expired.&error_uri=https%3A%2F%2Fdocs.github.com")
	}, endpoint{&GitHubTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGitHub, "garbage")
	require.Error(t, err)
}

func TestGitHubExchangeRejectsEmptyAccessToken(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "access_token=&token_type=bearer&scope=")
	}, endpoint{&GitHubTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGitHub, "garbage")
	require.Error(t, err)
}

func TestGitHubExchangeRejectsNon2xx(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, "boom")
	}, endpoint{&GitHubTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderGitHub, "garbage")
	require.Error(t, err)
}

func TestGitHubExchangeAcceptsValidToken(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "access_token=gh-token&token_type=bearer&scope=user%3Aemail")
	}, endpoint{&GitHubTokenURL, "/token"})

	token, err := ExchangeCode(context.Background(), ProviderGitHub, "good-code")
	require.NoError(t, err)
	assert.Equal(t, "gh-token", token.AccessToken)
}

func TestDiscordExchangeRejectsErrorField(t *testing.T) {
	serve(t, jsonHandler(http.StatusOK, `{"error":"invalid_grant","error_description":"Invalid code in request."}`),
		endpoint{&DiscordTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderDiscord, "garbage")
	require.Error(t, err)
}

// The provider body is attacker-influenced (the callback is unauthenticated),
// so an error may quote only a short prefix of it, never the whole thing.
func TestDiscordExchangeTruncatesErrorBody(t *testing.T) {
	body := strings.Repeat("x", 4096)
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, body)
	}, endpoint{&DiscordTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderDiscord, "garbage")
	require.Error(t, err)
	assert.Less(t, len(err.Error()), 400, "the error must not echo the whole provider body")
}

func TestDiscordExchangeRejectsEmptyAccessToken(t *testing.T) {
	serve(t, jsonHandler(http.StatusOK, `{"token_type":"Bearer"}`),
		endpoint{&DiscordTokenURL, "/token"})

	_, err := ExchangeCode(context.Background(), ProviderDiscord, "garbage")
	require.Error(t, err)
}

// 401 from userinfo means the token was not accepted; the body carries no user.
func TestGoogleUserInfoRejectsNon2xx(t *testing.T) {
	serve(t, jsonHandler(http.StatusUnauthorized, `{"error":{"code":401,"message":"Invalid Credentials"}}`),
		endpoint{&GoogleUserURL, "/userinfo"})

	_, err := GetUserInfo(context.Background(), ProviderGoogle, &Token{AccessToken: "bad"})
	require.Error(t, err)
}

func TestGitHubUserInfoRejectsNon2xx(t *testing.T) {
	serve(t, jsonHandler(http.StatusUnauthorized, `{"message":"Bad credentials"}`),
		endpoint{&GitHubUserURL, "/user"}, endpoint{&GitHubEmailsURL, "/user/emails"})

	_, err := GetUserInfo(context.Background(), ProviderGitHub, &Token{AccessToken: "bad"})
	require.Error(t, err)
}

func TestDiscordUserInfoRejectsNon2xx(t *testing.T) {
	serve(t, jsonHandler(http.StatusUnauthorized, `{"message":"401: Unauthorized","code":0}`),
		endpoint{&DiscordUserURL, "/users/@me"})

	_, err := GetUserInfo(context.Background(), ProviderDiscord, &Token{AccessToken: "bad"})
	require.Error(t, err)
}

// An empty provider id would become the link key, and every visitor the
// provider cannot identify would match it.
func TestUserInfoRejectsEmptyID(t *testing.T) {
	cases := []struct {
		name      string
		provider  Provider
		endpoints []endpoint
		handler   http.HandlerFunc
	}{
		{
			name:      "google",
			provider:  ProviderGoogle,
			endpoints: []endpoint{{&GoogleUserURL, "/userinfo"}},
			handler:   jsonHandler(http.StatusOK, `{"email":"a@example.com","email_verified":true}`),
		},
		{
			name:      "github",
			provider:  ProviderGitHub,
			endpoints: []endpoint{{&GitHubUserURL, "/user"}, {&GitHubEmailsURL, "/user/emails"}},
			handler:   jsonHandler(http.StatusOK, `{"login":"octocat","email":"a@example.com"}`),
		},
		{
			name:      "discord",
			provider:  ProviderDiscord,
			endpoints: []endpoint{{&DiscordUserURL, "/users/@me"}},
			handler:   jsonHandler(http.StatusOK, `{"username":"someone","email":"a@example.com","verified":true}`),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			serve(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/user/emails" {
					io.WriteString(w, `[{"email":"a@example.com","primary":true,"verified":true}]`)
					return
				}
				tc.handler(w, r)
			}, tc.endpoints...)

			_, err := GetUserInfo(context.Background(), tc.provider, &Token{AccessToken: "token"})
			require.Error(t, err)
		})
	}
}

// GitHub's id is a number: a body without one must not turn into the string
// "0", which is what a garbage userinfo response would otherwise produce.
func TestGitHubUserInfoRejectsZeroID(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/user/emails" {
			io.WriteString(w, `[]`)
			return
		}
		io.WriteString(w, `{"login":"octocat"}`)
	}, endpoint{&GitHubUserURL, "/user"}, endpoint{&GitHubEmailsURL, "/user/emails"})

	_, err := GetUserInfo(context.Background(), ProviderGitHub, &Token{AccessToken: "token"})
	require.Error(t, err)
}

// A failing /user/emails call only costs the verified-email proof; it must not
// make the whole sign-in fail (the profile email is still there, unverified).
func TestGitHubUserInfoSurvivesFailingEmailsCall(t *testing.T) {
	serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/user/emails" {
			w.WriteHeader(http.StatusUnauthorized)
			io.WriteString(w, `{"message":"Bad credentials"}`)
			return
		}
		io.WriteString(w, `{"id":12345,"login":"octocat","email":"public@example.com"}`)
	}, endpoint{&GitHubUserURL, "/user"}, endpoint{&GitHubEmailsURL, "/user/emails"})

	info, err := GetUserInfo(context.Background(), ProviderGitHub, &Token{AccessToken: "token"})
	require.NoError(t, err)
	assert.Equal(t, "12345", info.ID)
	assert.Equal(t, "public@example.com", info.Email)
	assert.False(t, info.EmailVerified)
}
