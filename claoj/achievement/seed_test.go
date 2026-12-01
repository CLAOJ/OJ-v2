package achievement

import (
	"strconv"
	"time"
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupSeedDB migrates only what Seed touches: the catalogue tables plus the
// Django problem-type and permission tables.
func setupSeedDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.Achievement{}, &models.UserAchievement{}, &models.FeaturedAchievement{},
		&models.ProblemType{}, &models.DjangoContentType{}, &models.AuthPermission{},
	))
	return database
}

func achievementByKey(t *testing.T, database *gorm.DB, key string) models.Achievement {
	t.Helper()
	var a models.Achievement
	require.NoError(t, database.Where("`key` = ?", key).First(&a).Error)
	return a
}

func TestSeed_CreatesCatalogue(t *testing.T) {
	database := setupSeedDB(t)
	ptype := models.ProblemType{Name: "dp", FullName: "Dynamic Programming"}
	require.NoError(t, database.Create(&ptype).Error)

	require.NoError(t, Seed(database))

	solver := achievementByKey(t, database, "solver")
	require.Equal(t, []int{10, 20, 50, 100, 200, 500, 1000, 2000}, solver.Thresholds())
	require.Equal(t, []int{1, 5, 10, 20, 50, 100}, achievementByKey(t, database, "contestant").Thresholds())
	require.Equal(t, []int{7, 14, 30, 90, 180, 365}, achievementByKey(t, database, "streak").Thresholds())
	require.True(t, solver.Builtin)
	require.Equal(t, "builtin", solver.Kind)
	require.False(t, solver.Hidden)
	require.True(t, solver.Active)
	require.NotEmpty(t, solver.NameVi)
	require.NotEmpty(t, solver.NameEn)

	require.True(t, achievementByKey(t, database, "pioneer").Hidden, "pioneer is hidden")

	specialist := achievementByKey(t, database, "specialist:"+strconv.Itoa(int(ptype.ID)))
	require.Equal(t, []int{25, 50, 100, 150, 200}, specialist.Thresholds())
	require.True(t, achievementByKey(t, database, "tag_master:"+strconv.Itoa(int(ptype.ID))).Hidden)

	tier := achievementByKey(t, database, "tier:1900")
	require.Equal(t, "Candidate Master", tier.NameEn)
	require.Nil(t, tier.Thresholds(), "one-off achievements have no thresholds")

	achievementByKey(t, database, "first_blood")
	achievementByKey(t, database, "untouched")
}

func TestSeed_Idempotent(t *testing.T) {
	database := setupSeedDB(t)
	require.NoError(t, database.Create(&models.ProblemType{Name: "math", FullName: "Math"}).Error)

	require.NoError(t, Seed(database))
	var before int64
	require.NoError(t, database.Model(&models.Achievement{}).Count(&before).Error)

	require.NoError(t, database.Model(&models.Achievement{}).Where("`key` = ?", "solver").
		Update("active", false).Error)

	require.NoError(t, Seed(database))
	var after int64
	require.NoError(t, database.Model(&models.Achievement{}).Count(&after).Error)
	require.Equal(t, before, after)

	require.False(t, achievementByKey(t, database, "solver").Active,
		"an admin-set active flag survives a reseed")
}

func TestSeed_Permission(t *testing.T) {
	database := setupSeedDB(t)
	require.NoError(t, Seed(database))
	require.NoError(t, Seed(database))

	var ct models.DjangoContentType
	require.NoError(t, database.Where("app_label = ? AND model = ?", "judge", "achievement").First(&ct).Error)

	var n int64
	require.NoError(t, database.Model(&models.AuthPermission{}).
		Where("content_type_id = ? AND codename = ?", ct.ID, "manage_achievements").Count(&n).Error)
	require.Equal(t, int64(1), n, "seeding twice creates the permission once")
}

// The streak levels became 7, 14, 30, 90, 180, 365: a stored level from the old
// numbering is raised once, by the sweep (never at start-up), then left alone.
func TestSweep_StreakLevelsRecheckedOnce(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	profile := mkUser(t, database, false, false)
	problem := mkProblem(t, database, true, false, 50, 100)
	addResult(t, database, profile.ID, problem.ID, "AC", now.Add(-time.Hour))
	require.NoError(t, database.Create(&models.UserStreak{UserID: profile.ID, Longest: 100}).Error)
	streak := achievementByKey(t, database, "streak")
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: profile.ID, AchievementID: streak.ID, Level: 3, UnlockedAt: now, LevelAt: now,
	}).Error)
	require.NoError(t, Seed(database))
	level := func() int {
		var ua models.UserAchievement
		require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", profile.ID, streak.ID).First(&ua).Error)
		return ua.Level
	}
	require.Equal(t, 3, level(), "start-up (Seed) re-evaluates nothing")

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	require.Equal(t, 4, level(), "100 days is level 4 of 7, 14, 30, 90, ...")

	require.NoError(t, database.Model(&models.UserAchievement{}).Where("user_id = ? AND achievement_id = ?", profile.ID, streak.ID).Update("level", 1).Error)
	require.NoError(t, Sweep(database, now.Add(time.Hour), now))
	require.Equal(t, 1, level(), "the re-check ran once")
}
