package csrf

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPlantSetsOneCookieOnGET(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Plant(DefaultConfig()), Middleware(DefaultConfig()))
	r.GET("/x", func(c *gin.Context) { c.Status(204) })
	r.PUT("/x", func(c *gin.Context) { c.Status(204) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/x", nil))
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != CSRFTokenCookie || cookies[0].Value == "" {
		t.Fatalf("want one csrf cookie, got %v", cookies)
	}

	req := httptest.NewRequest("PUT", "/x", nil)
	req.AddCookie(cookies[0])
	req.Header.Set(CSRFTokenHeader, cookies[0].Value)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 204 {
		t.Fatalf("PUT with planted token: %d", w.Code)
	}

	// An existing cookie is re-sent with the same value.
	req = httptest.NewRequest("GET", "/x", nil)
	req.AddCookie(cookies[0])
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if again := w.Result().Cookies(); len(again) != 1 || again[0].Value != cookies[0].Value {
		t.Fatalf("want the same cookie re-sent, got %v", again)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("PUT", "/x", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("PUT without token: %d", w.Code)
	}
}

// The default config used to exclude the whole /api/auth/oauth/ prefix, which
// silently disabled CSRF on every protected oauth route (notably
// DELETE /api/auth/oauth/links/:provider). Only the provider callback is
// pre-session and exempt; the exempt shapes must not widen to the links paths.
func TestMiddleware_DefaultOAuthExclusions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Middleware(DefaultConfig()))
	ok := func(c *gin.Context) { c.Status(204) }
	for _, m := range []string{"GET", "POST", "DELETE"} {
		path := "/api/auth/oauth/links/:provider"
		if m == "POST" {
			path = "/api/auth/oauth/:provider/callback"
		}
		r.Handle(m, path, ok)
	}

	// The callback belongs to a cross-site redirect: no pair required.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/api/auth/oauth/discord/callback", nil))
	if w.Code != http.StatusNoContent {
		t.Fatalf("callback must stay exempt, got %d %s", w.Code, w.Body.String())
	}

	// Unlinking is an ordinary signed-in write: the pair is required.
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("DELETE", "/api/auth/oauth/links/discord", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("unlink without CSRF pair must be 403, got %d %s", w.Code, w.Body.String())
	}

	req := httptest.NewRequest("DELETE", "/api/auth/oauth/links/discord", nil)
	req.AddCookie(&http.Cookie{Name: CSRFTokenCookie, Value: "tok"})
	req.Header.Set(CSRFTokenHeader, "tok")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("unlink with the pair must reach the handler, got %d %s", w.Code, w.Body.String())
	}
}

// A bare prefix match on "/api/auth/oauth/" also covered paths that merely
// mention the prefix; make sure nothing but <provider>/callback matches.
func TestOAuthCallbackRequestShapes(t *testing.T) {
	cases := []struct {
		method, path string
		want         bool
	}{
		{"POST", "/api/auth/oauth/discord/callback", true},
		{"POST", "/api/auth/oauth/google/callback", true},
		{"POST", "/api/auth/oauth/discord/callback/extra", false},
		{"POST", "/api/auth/oauth/links/discord", false},
		{"POST", "/api/auth/oauth/links/discord/callback", false}, // two segments
		{"POST", "/api/auth/oauth/callback", false},               // no provider
		{"POST", "/api/auth/oauth/", false},
		{"DELETE", "/api/auth/oauth/discord/callback", false}, // safe methods only GET/POST
		{"GET", "/api/auth/oauth/discord/callback", false},
		{"POST", "/api/auth/oauthX/discord/callback", false},
	}
	for _, tc := range cases {
		if got := oauthCallbackRequest(tc.method, tc.path); got != tc.want {
			t.Errorf("oauthCallbackRequest(%s, %s) = %v, want %v", tc.method, tc.path, got, tc.want)
		}
	}
}
