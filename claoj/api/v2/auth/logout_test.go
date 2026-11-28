package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/gin-gonic/gin"
)

// /auth/logout is a public route (no auth middleware sets user_id), so it must
// revoke by the refresh token alone (audit finding logout.revocation-never-runs).
func TestLogout_RevokesRefreshTokenWithoutAccessToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	RefreshStore = tokenstore.NewMemoryStore()
	RefreshStore.Save("rt-1", tokenstore.Entry{UserID: 7, FamilyID: "f", ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now()})

	r := gin.New()
	r.POST("/logout", Logout)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "rt-1"})
	r.ServeHTTP(httptest.NewRecorder(), req)

	e, found, _ := RefreshStore.Get("rt-1")
	if found && !e.Revoked {
		t.Fatal("refresh token still live after logout")
	}
}
