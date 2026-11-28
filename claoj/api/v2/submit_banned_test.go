package v2

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// A user on judge_problem_banned_users must not submit to that problem
// (audit finding submit.go:Submit:judge_problem_banned_users-not-enforced).
func TestSubmit_BannedUserRefused(t *testing.T) {
	setupVisibilityDB(t)
	u := models.AuthUser{Username: "banned", IsActive: true, DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&u).Error)
	prof := models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1}
	require.NoError(t, db.DB.Create(&prof).Error)
	p := models.Problem{Code: "pb1", Name: "P", IsPublic: true}
	require.NoError(t, db.DB.Create(&p).Error)
	require.NoError(t, db.DB.Model(&p).Association("BannedUsers").Append(&prof))

	r := gin.New()
	r.POST("/problem/:code/submit", func(c *gin.Context) { c.Set("user_id", u.ID); Submit(c) })
	req := httptest.NewRequest(http.MethodPost, "/problem/pb1/submit", strings.NewReader(`{"language":"CPP","source":"int main(){}"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	var n int64
	db.DB.Model(&models.Submission{}).Count(&n)
	require.Zero(t, n)
}
