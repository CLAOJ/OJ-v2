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

// Only rejected requests here: a valid create starts the background streak
// refresh, which would outlive the test database.
func TestAdminStreakFreezeCreate_Rejects(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.StreakFreezeGrant{}))
	r := gin.New()
	r.POST("/f", AdminStreakFreezeCreate)
	r.GET("/f", AdminStreakFreezeList)

	for _, body := range []string{
		`{"day":"14/12/2026","quantity":1,"reason":"outage"}`,
		`{"day":"2026-12-14","quantity":0,"reason":"outage"}`,
		`{"day":"2026-12-14","quantity":11,"reason":"outage"}`,
		`{"day":"2026-12-14","quantity":1,"reason":"   "}`,
		`{"day":"2026-12-14","quantity":1,"reason":"x","username":"ghost"}`,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/f", strings.NewReader(body)))
		require.Equal(t, http.StatusBadRequest, w.Code, body)
	}

	day, _ := time.Parse("2006-01-02", "2026-12-14")
	require.NoError(t, db.DB.Create(&models.StreakFreezeGrant{Day: day, Quantity: 2, Reason: "outage", CreatedAt: time.Now()}).Error)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/f", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"day":"2026-12-14"`)
	require.Contains(t, w.Body.String(), `"quantity":2`)
}

func TestAdminStreakFreezeList_ShowsUser(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.StreakFreezeGrant{}))
	_, profile := seedAccount(t, "solver", false, false)

	day, _ := time.Parse("2006-01-02", "2026-12-14")
	require.NoError(t, db.DB.Create(&models.StreakFreezeGrant{
		Day: day, Quantity: 1, Reason: "per-user", UserID: &profile.ID, CreatedAt: time.Now(),
	}).Error)
	require.NoError(t, db.DB.Create(&models.StreakFreezeGrant{
		Day: day, Quantity: 2, Reason: "global", CreatedAt: time.Now(),
	}).Error)

	r := gin.New()
	r.GET("/f", AdminStreakFreezeList)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/f", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	body := w.Body.String()
	require.Contains(t, body, `"username":"solver"`)
	require.Contains(t, body, `"user":null`)
	require.Contains(t, body, `"reason":"global"`)
}

