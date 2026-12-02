package achievement

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestSweep_HiddenSetBackfillOnce(t *testing.T) {
	database := setupAchDB(t)
	require.NoError(t, database.Create(&models.MiscConfig{Key: backfillDoneKey, Value: "1"}).Error)
	user := mkUser(t, database, false, false)
	start := utc("2026-11-01 00:00:00")
	problem := mkProblem(t, database, true, false, 50, 100)
	for i := 0; i < 50; i++ {
		addResult(t, database, user.ID, problem.ID, "WA", start.Add(time.Duration(i)*time.Minute))
	}
	addResult(t, database, user.ID, problem.ID, "AC", utc("2026-11-01 19:30:00")) // 02:30 VN
	now := utc("2026-12-02 12:00:00")

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	require.True(t, unlocked(t, database, user.ID, "unyielding"))
	require.True(t, unlocked(t, database, user.ID, "night_owl"))
	require.Zero(t, achievementNotifications(t, database))
	var cfg models.MiscConfig
	require.NoError(t, database.Where("`key` = ?", hiddenSetKey).First(&cfg).Error)
	require.Equal(t, "1", cfg.Value)

	// Once only: a removed row is not re-created by a later sweep.
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", user.ID,
		achievementByKey(t, database, "night_owl").ID).Delete(&models.UserAchievement{}).Error)
	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	require.False(t, unlocked(t, database, user.ID, "night_owl"))
}
