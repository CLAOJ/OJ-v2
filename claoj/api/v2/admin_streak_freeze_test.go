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
	// Burn an auth_user id with no profile so solver's auth_user id and
	// judge_profile id differ: the grant must store the profile id.
	require.NoError(t, db.DB.Create(&models.AuthUser{Username: "noprofile", IsActive: true}).Error)
	authUser, profile := seedAccount(t, "solver", false, false)
	require.NotEqual(t, authUser.ID, profile.ID)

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

	var resp struct {
		Data []struct {
			Reason string `json:"reason"`
			User   *struct {
				ID       uint   `json:"id"`
				Username string `json:"username"`
			} `json:"user"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	byReason := map[string]*struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	}{}
	for _, g := range resp.Data {
		byReason[g.Reason] = g.User
	}
	require.Len(t, resp.Data, 2)
	require.NotNil(t, byReason["per-user"])
	require.Equal(t, profile.ID, byReason["per-user"].ID)
	require.NotEqual(t, authUser.ID, byReason["per-user"].ID)
	require.Equal(t, "solver", byReason["per-user"].Username)
	require.Contains(t, byReason, "global")
	require.Nil(t, byReason["global"])
}

