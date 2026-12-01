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

// New thresholds renumber the levels; stored levels must catch up at once,
// since the one-time backfill has already run.
func TestSeed_ThresholdChangeReevaluates(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	for i := 0; i < 20; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, profile.ID, problem.ID, "AC", time.Now())
	}
	solver := achievementByKey(t, database, "solver")
	require.NoError(t, database.Model(&solver).Update("levels", "[10,50]").Error)
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: profile.ID, AchievementID: solver.ID, Level: 1, UnlockedAt: time.Now(),
	}).Error)

	require.NoError(t, Seed(database))

	var ua models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", profile.ID, solver.ID).First(&ua).Error)
	require.Equal(t, 2, ua.Level, "20 solves is level 2 of 10, 20, 50, ...")
	require.Zero(t, achievementNotifications(t, database), "re-evaluation is silent")
}
