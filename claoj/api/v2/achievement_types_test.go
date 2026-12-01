package v2

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// Per-type badges show only for categories the user has started, and unstarted
// Bậc thầy badges don't count as hidden slots.
func TestUserAchievements_HidesUnstartedTypes(t *testing.T) {
	setupAchievementAPI(t)
	started := models.ProblemType{Name: "dp", FullName: "DP"}
	other := models.ProblemType{Name: "geo", FullName: "Geometry"}
	require.NoError(t, db.DB.Create(&started).Error)
	require.NoError(t, db.DB.Create(&other).Error)
	require.NoError(t, achievement.Seed(db.DB))
	_, profile := seedAccount(t, "typed", false, false)
	p := newAchProblem(t, true)
	require.NoError(t, db.DB.Exec(
		"INSERT INTO judge_problem_types (problem_id, problemtype_id) VALUES (?, ?)", p.ID, started.ID).Error)
	addAchAC(t, profile.ID, p.ID, time.Now())

	w, body := profileGet(t, 0, "/user/typed/achievements", "/user/:user/achievements", UserAchievements)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	keys := map[string]bool{}
	for _, raw := range body["items"].([]any) {
		keys[raw.(map[string]any)["key"].(string)] = true
	}
	require.True(t, keys["specialist:"+strconv.Itoa(int(started.ID))])
	require.False(t, keys["specialist:"+strconv.Itoa(int(other.ID))])
	require.NotContains(t, w.Body.String(), "Geometry")

	var hidden int64
	require.NoError(t, db.DB.Model(&models.Achievement{}).
		Where("active = ? AND hidden = ? AND `key` NOT IN ?", true, true,
			[]string{achievement.LegacyKey, "tag_master:" + strconv.Itoa(int(other.ID))}).
		Where("id NOT IN (?)", db.DB.Model(&models.UserAchievement{}).
			Select("achievement_id").Where("user_id = ?", profile.ID)).
		Count(&hidden).Error)
	require.Equal(t, float64(hidden), body["hidden_remaining"])
}
