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

// Holding Bậc thầy for a category hides that category's Chuyên gia card.
func TestUserAchievements_MasterReplacesSpecialist(t *testing.T) {
	setupAchievementAPI(t)
	pt := models.ProblemType{Name: "dp", FullName: "DP"}
	require.NoError(t, db.DB.Create(&pt).Error)
	require.NoError(t, achievement.Seed(db.DB))
	_, profile := seedAccount(t, "master", false, false)
	now := time.Now()
	for _, prefix := range []string{"specialist:", "tag_master:"} {
		var a models.Achievement
		require.NoError(t, db.DB.Where("`key` = ?", prefix+strconv.Itoa(int(pt.ID))).First(&a).Error)
		require.NoError(t, db.DB.Create(&models.UserAchievement{
			UserID: profile.ID, AchievementID: a.ID, Level: 1, UnlockedAt: now, LevelAt: now,
		}).Error)
	}

	w, body := profileGet(t, 0, "/user/master/achievements", "/user/:user/achievements", UserAchievements)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	keys := map[string]bool{}
	for _, raw := range body["items"].([]any) {
		keys[raw.(map[string]any)["key"].(string)] = true
	}
	require.True(t, keys["tag_master:"+strconv.Itoa(int(pt.ID))])
	require.False(t, keys["specialist:"+strconv.Itoa(int(pt.ID))])
}
