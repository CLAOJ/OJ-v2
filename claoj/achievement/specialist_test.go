package achievement

import (
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// Non-topic types get no badges; ones seeded before are switched off, not deleted.
func TestSeed_SkipsNonTopicTypes(t *testing.T) {
	database := setupSeedDB(t)
	adhoc := models.ProblemType{Name: "adhoc", FullName: "Ad hoc"}
	require.NoError(t, database.Create(&adhoc).Error)
	key := "specialist:" + strconv.Itoa(int(adhoc.ID))
	require.NoError(t, database.Create(&models.Achievement{
		Key: key, Builtin: true, Kind: "builtin", Active: true, CreatedAt: time.Now(),
	}).Error)

	require.NoError(t, Seed(database))

	require.False(t, achievementByKey(t, database, key).Active)
	var n int64
	require.NoError(t, database.Model(&models.Achievement{}).
		Where("`key` = ?", "tag_master:"+strconv.Itoa(int(adhoc.ID))).Count(&n).Error)
	require.Zero(t, n)
	require.True(t, achievementByKey(t, database, "solver").Active)
}

// A level stored on the old 25-step scale is raised to the new 5, 10, 25 scale.
func TestSweep_SpecialistRelevelOnce(t *testing.T) {
	database := setupAchDB(t)
	pt := mkType(t, database, "graph")
	require.NoError(t, Seed(database))
	a := achievementByKey(t, database, "specialist:"+strconv.Itoa(int(pt.ID)))
	user := mkUser(t, database, false, false)
	now := time.Now()
	for i := 0; i < 25; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addProblemType(t, database, p, pt)
		addResult(t, database, user.ID, p.ID, "AC", now)
	}
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: user.ID, AchievementID: a.ID, Level: 1, UnlockedAt: now, LevelAt: now,
	}).Error)
	require.NoError(t, database.Create(&models.MiscConfig{Key: backfillDoneKey, Value: "1"}).Error)

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))

	var row models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", user.ID, a.ID).First(&row).Error)
	require.Equal(t, 3, row.Level)
	var cfg models.MiscConfig
	require.NoError(t, database.Where("`key` = ?", specialistRelevelKey).First(&cfg).Error)
	require.Equal(t, "1", cfg.Value)
}
