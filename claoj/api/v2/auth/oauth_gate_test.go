package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oauth"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// fakeGoogle answers the token and userinfo calls in-process (no network).
type fakeGoogle struct{ sub, email string }

func (f fakeGoogle) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `{"access_token":"tok","token_type":"Bearer"}`
	if strings.Contains(r.URL.Path, "userinfo") {
		body = `{"sub":"` + f.sub + `","email":"` + f.email + `","name":"x","email_verified":true}`
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

func setupOAuthGate(t *testing.T, active, totp bool) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	config.C.App.JwtSecretKey = "test-secret-key-for-jwt-tokens-generation-minimum-32-characters"
	config.C.App.SecretKey = "test-secret-key-for-encryption-32-characters"
	config.C.OAuth.Google.Enabled = true
	config.C.OAuth.Google.ClientID = "cid"
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.TotpDevice{}, &OAuthUserLink{})
	db.DB = database
	RefreshStore = tokenstore.NewMemoryStore()
	OneTimeTokens = tokenstore.NewMemoryOneTime()

	u := models.AuthUser{Username: "victim", Email: "v@example.com", Password: "x", IsActive: true, DateJoined: time.Now()}
	database.Create(&u)
	if !active {
		database.Model(&u).Update("is_active", false)
	}
	database.Create(&models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1, LastAccess: time.Now(), DisplayRank: "user"})
	if totp {
		database.Create(&models.TotpDevice{UserID: u.ID, Secret: "enc", Confirmed: true, CreatedAt: time.Now()})
	}
	database.Create(&OAuthUserLink{UserID: u.ID, Provider: "google", ProviderID: "g1", Email: u.Email, CreatedAt: time.Now()})

	orig := http.DefaultTransport
	http.DefaultTransport = fakeGoogle{sub: "g1", email: u.Email}
	t.Cleanup(func() { http.DefaultTransport = orig })
}

func oauthCallback(t *testing.T) (int, map[string]any) {
	t.Helper()
	// The callback verifies the state's signature, so it must be a real token.
	state, err := oauth.GenerateStateToken(config.C.App.SecretKey, 0)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.POST("/cb/:provider", OAuthCallback)
	b, _ := json.Marshal(map[string]string{"code": "c", "state": state})
	req := httptest.NewRequest(http.MethodPost, "/cb/google", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "oauth_state", Value: state})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestOAuthCallback_TOTPUserGetsChallengeNotTokens(t *testing.T) {
	setupOAuthGate(t, true, true)
	code, out := oauthCallback(t)
	if out["access_token"] != nil || out["requires_totp"] != true {
		t.Fatalf("TOTP user must get a challenge, got %d %v", code, out)
	}
}

func TestOAuthCallback_InactiveUserRejected(t *testing.T) {
	setupOAuthGate(t, false, false)
	code, out := oauthCallback(t)
	if code != http.StatusForbidden || out["access_token"] != nil {
		t.Fatalf("inactive user must get 403 and no tokens, got %d %v", code, out)
	}
}
