package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestVietnameseOccasions(t *testing.T) {
	setupSubmitDB(t)

	// auth_user 7 has judge_profile 40, and somebody else's profile is number 7.
	for _, ids := range [][2]uint{{7, 40}, {8, 7}} {
		user := models.AuthUser{ID: ids[0], Username: "u" + string(rune('0'+ids[0])), IsActive: true, DateJoined: time.Now()}
		require.NoError(t, db.DB.Create(&user).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{ID: ids[1], UserID: ids[0], Timezone: "UTC"}).Error)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", uint(7)) })
	router.GET("/user/me", CurrentUser)
	router.PATCH("/user/me", UpdateProfile)
	call := func(method, body, sent string) (int, string, string) {
		req := httptest.NewRequest(method, "/user/me", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if sent != "" {
			req.Header.Set("Cookie", sent)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code, w.Body.String(), w.Header().Get("Set-Cookie")
	}
	shown := func(sent string) (bool, string) {
		code, body, cookie := call(http.MethodGet, "", sent)
		require.Equal(t, http.StatusOK, code, body)
		var me struct {
			Profile map[string]any `json:"profile"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &me))
		on, ok := me.Profile["vietnamese_occasions"].(bool)
		require.True(t, ok, body)
		return on, cookie
	}
	patch := func(body string, want int) string {
		code, answer, cookie := call(http.MethodPatch, body, "")
		require.Equal(t, want, code, answer)
		return cookie
	}

	on, cookie := shown("")
	require.False(t, on, "off without a row")
	require.Empty(t, cookie, "nothing to tell the browser")

	cookie = patch(`{"vietnamese_occasions":true}`, http.StatusOK)
	require.Contains(t, cookie, "vn_occasions=1;")
	require.Contains(t, cookie, "HttpOnly")
	require.Contains(t, cookie, "SameSite=Lax")
	var rows []models.UserPreference
	require.NoError(t, db.DB.Find(&rows).Error)
	require.Equal(t, []models.UserPreference{{ProfileID: 40, VietnameseOccasions: true}}, rows, "by profile id")

	on, cookie = shown("")
	require.True(t, on)
	require.Contains(t, cookie, "vn_occasions=1;", "a new browser is told")
	_, cookie = shown("vn_occasions=1")
	require.Empty(t, cookie, "the browser knows")

	require.Empty(t, patch(`{"timezone":"Asia/Ho_Chi_Minh"}`, http.StatusOK))
	patch(`{"vietnamese_occasions":false,"timezone":"Mars/Olympus"}`, http.StatusBadRequest)
	// The rest is refused after validation: changing the about text needs a solve.
	patch(`{"vietnamese_occasions":false,"about":"hi"}`, http.StatusForbidden)
	on, _ = shown("")
	require.True(t, on, "neither another field nor a refused save touches it")

	patch(`{"vietnamese_occasions":false}`, http.StatusOK)
	on, cookie = shown("vn_occasions=1")
	require.False(t, on)
	require.Contains(t, cookie, "vn_occasions=;", "an outdated cookie is cleared")
	require.Contains(t, cookie, "Max-Age=0")

	require.NoError(t, db.DB.Migrator().DropTable("user_preference"))
	on, cookie = shown("vn_occasions=1")
	require.False(t, on, "still signed in when the choice cannot be read")
	require.Empty(t, cookie, "and the browser keeps what it knew")
}
