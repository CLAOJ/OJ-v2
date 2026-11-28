package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A password reset is the recovery path after a compromise, so it must end every
// existing session, as password change does (audit finding password-reset.sessions-survive).
func TestPasswordResetConfirm_RevokesExistingSessions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	database.AutoMigrate(&models.AuthUser{})
	db.DB = database
	u := models.AuthUser{Username: "resetme", Email: "r@example.com", Password: "old", IsActive: true, DateJoined: time.Now()}
	database.Create(&u)

	RefreshStore = tokenstore.NewMemoryStore()
	OneTimeTokens = tokenstore.NewMemoryOneTime()
	RefreshStore.Save("pre-reset", tokenstore.Entry{UserID: u.ID, FamilyID: "f", ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now()})
	OneTimeTokens.Issue(tokenstore.KindPasswordReset, "reset-tok", u.ID, time.Hour)

	r := gin.New()
	r.POST("/confirm", PasswordResetConfirm)
	req := httptest.NewRequest(http.MethodPost, "/confirm", strings.NewReader(`{"token":"reset-tok","password":"new-password"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("reset failed: %d %s", w.Code, w.Body.String())
	}

	e, found, _ := RefreshStore.Get("pre-reset")
	if found && !e.Revoked {
		t.Fatal("pre-reset session still live after password reset")
	}
}
