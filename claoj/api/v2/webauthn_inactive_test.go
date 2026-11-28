package v2

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
)

// A deactivated account must not finish a passkey login (audit finding
// claoj.api.v2.webauthn.login.ignores-inactive-account).
func TestWebAuthnFinishLogin_InactiveUserRejected(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db.DB = setupLoginTestDB(t)
	user := createTestUser(t, db.DB, "passkeyuser", "pw", false)

	sess, _ := json.Marshal(webauthn.SessionData{Challenge: "c", UserID: []byte("1")})
	if user.ID != 1 {
		t.Fatalf("expected user id 1, got %d", user.ID)
	}

	r := gin.New()
	r.POST("/finish", WebAuthnFinishLogin)
	req := httptest.NewRequest(http.MethodPost, "/finish", strings.NewReader(`{"response":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "webauthn_login_session", Value: base64.StdEncoding.EncodeToString(sess)})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "access_token") {
		t.Fatalf("inactive user must get 403 and no tokens, got %d %s", w.Code, w.Body.String())
	}
}
