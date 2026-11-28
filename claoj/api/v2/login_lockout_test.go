package v2

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Failed logins are charged to the source, not just to the typed username: a
// third party must not lock a victim out of their own correct password, and a
// source spraying many usernames must hit the per-IP limit
// (audit finding lockout:user-only-accounting:ip-key-unread).
func TestLogin_LockoutChargesTheSource(t *testing.T) {
	gin.SetMode(gin.TestMode)
	startAdminTestRedis(t)
	db.DB = setupLoginTestDB(t)
	createTestUser(t, db.DB, "victim", "RightPass1", true)

	r := gin.New()
	r.POST("/login", authHandlers.Login)
	login := func(ip, user, pw string) int {
		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"username":"`+user+`","password":"`+pw+`"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = ip + ":1000"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}

	for i := 0; i < 30; i++ {
		login("203.0.113.66", "victim", "wrong")
	}
	require.Equal(t, http.StatusTooManyRequests, login("203.0.113.66", "victim", "RightPass1"), "attacker source is throttled")
	require.Equal(t, http.StatusOK, login("198.51.100.1", "victim", "RightPass1"), "victim from another source still logs in")

	// Spraying distinct usernames from one source is bounded too.
	got := 0
	for i := 0; i < 200 && got != http.StatusTooManyRequests; i++ {
		got = login("203.0.113.77", "nobody"+itoa(uint(i)), "x")
	}
	require.Equal(t, http.StatusTooManyRequests, got, "per-IP counter never enforced")
}
