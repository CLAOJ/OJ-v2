package v2

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func dateOf(t *testing.T, s string) *time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", s)
	require.NoError(t, err)
	return &d
}

func TestUserStreak_Returns(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}))
	_, profile := seedAccount(t, "solver", false, false)
	require.NoError(t, db.DB.Create(&models.UserStreak{
		UserID: profile.ID, Current: 5, Longest: 9, Freezes: 1, State: "normal",
		GraceUntil: dateOf(t, "2026-11-30"), LastSolveDay: dateOf(t, time.Now().UTC().Format("2006-01-02")),
		FrozenDays: `["2026-11-28"]`,
	}).Error)

	w, body := profileGet(t, 0, "/user/solver/streak", "/user/:user/streak", UserStreak)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, float64(5), body["current"])
	require.Equal(t, float64(9), body["longest"])
	require.Equal(t, float64(1), body["freezes"])
	require.Equal(t, "normal", body["state"])
	require.Equal(t, true, body["solved_today"])
	require.Equal(t, "2026-11-30", body["grace_until"])
	require.Equal(t, []any{"2026-11-28"}, body["frozen_days"])
}

func TestUserStreak_NoRow(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}))
	seedAccount(t, "newbie", false, false)

	w, body := profileGet(t, 0, "/user/newbie/streak", "/user/:user/streak", UserStreak)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, float64(0), body["current"])
	require.Equal(t, float64(0), body["longest"])
	require.Equal(t, "normal", body["state"])
	require.Equal(t, false, body["solved_today"])
	require.Nil(t, body["grace_until"])
	require.Equal(t, []any{}, body["frozen_days"], "an empty list, not null")
}

func TestUserStreak_UnknownUser(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}))
	w, _ := profileGet(t, 0, "/user/ghost/streak", "/user/:user/streak", UserStreak)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestStreakLeaderboard_OrderAndFilter(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}))
	streak := func(username string, current, longest int, unlisted bool) {
		_, p := seedAccount(t, username, false, false)
		require.NoError(t, db.DB.Create(&models.UserStreak{
			UserID: p.ID, Current: current, Longest: longest, State: "normal", FrozenDays: "[]",
		}).Error)
		if unlisted {
			require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", p.ID).Update("is_unlisted", true).Error)
		}
	}
	streak("a", 5, 7, false)
	streak("aaa", 5, 7, false)
	streak("b", 5, 9, false)
	streak("c", 0, 20, false)
	streak("d", 8, 8, false)
	streak("e", 6, 6, true)

	router := authedRouter(1, http.MethodGet, "/streaks/leaderboard", StreakLeaderboard)
	w := doRequest(router, http.MethodGet, "/streaks/leaderboard", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Total int64 `json:"total"`
		Data  []struct {
			Rank     int    `json:"rank"`
			Username string `json:"username"`
			Current  int    `json:"current"`
			Longest  int    `json:"longest"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, int64(4), body.Total, "zero-current and unlisted profiles are excluded")

	var got []string
	for _, e := range body.Data {
		got = append(got, e.Username)
	}
	require.Equal(t, []string{"d", "b", "a", "aaa"}, got)
	require.Equal(t, []int{1, 2, 3, 4}, []int{body.Data[0].Rank, body.Data[1].Rank, body.Data[2].Rank, body.Data[3].Rank})
}

func TestUserProfile_ActiveDaysKey(t *testing.T) {
	fx := setupProfileDB(t)
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, time.Now().Add(-time.Hour))

	w, body := profileGet(t, 0, "/user/solver/analytics", "/user/:user/analytics", UserAnalytics)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	_, renamed := body["active_days"]
	require.True(t, renamed, "the activity count is exposed as active_days")
	_, old := body["streak_days"]
	require.False(t, old, "the old key is gone")
}

func TestNotificationPrefs_StreakToggle(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.NotificationPreference{}))
	u, _ := seedAccount(t, "solver", false, false)

	router := authedRouter(u.ID, http.MethodPatch, "/notifications/preferences", NotificationPreferencesUpdate)
	w := doRequest(router, http.MethodPatch, "/notifications/preferences", `{"web_on_streak_reminder":false}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w, body := profileGet(t, u.ID, "/notifications/preferences", "/notifications/preferences", NotificationPreferencesGet)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, false, body["web_on_streak_reminder"])
	require.Equal(t, true, body["web_on_submission_result"], "a first-save false must not reset the other toggles")
}
func TestUserStreak_CalendarFields(t *testing.T) {
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}))
	seedAccount(t, "fresh", false, false)

	w, body := profileGet(t, 0, "/user/fresh/streak", "/user/:user/streak", UserStreak)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, map[string]any{}, body["solved_counts"], "an empty object, not null")
	require.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, body["today"])
	ends, err := time.Parse(time.RFC3339, body["day_ends_at"].(string))
	require.NoError(t, err)
	require.True(t, ends.After(time.Now()))
	require.True(t, ends.Before(time.Now().Add(24*time.Hour+time.Second)))
}
