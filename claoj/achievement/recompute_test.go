package achievement

import (
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRules_IgnoreArchived(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	lang := mkLanguage(t, database, "PY3", "Python")
	problem := mkProblem(t, database, true, false, 50, 100)
	s := addResult(t, database, p.ID, problem.ID, "AC", time.Now())
	require.NoError(t, database.Model(&s).Update("language_id", lang.ID).Error)

	require.Equal(t, 1, valueOf(t, database, p.ID, "solver"))
	require.Equal(t, 1, valueOf(t, database, p.ID, "polyglot"))
	require.Equal(t, 1, valueOf(t, database, p.ID, "pioneer"))
	require.Equal(t, 1, valueOf(t, database, p.ID, "first_blood"))

	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).
		Update("is_archived", true).Error)

	require.Equal(t, 0, valueOf(t, database, p.ID, "solver"))
	require.Equal(t, 0, valueOf(t, database, p.ID, "polyglot"))
	require.Equal(t, 0, valueOf(t, database, p.ID, "pioneer"))
	require.Equal(t, 0, valueOf(t, database, p.ID, "first_blood"))
}

func solverLevel(t *testing.T, database *gorm.DB, profileID uint) (int, bool) {
	t.Helper()
	var ua models.UserAchievement
	err := database.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("user_achievement.user_id = ? AND achievement.`key` = ?", profileID, "solver").
		First(&ua).Error
	if err != nil {
		return 0, false
	}
	return ua.Level, true
}

func TestRecompute_LowersAndDeletes(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	var subs []models.Submission
	for i := 0; i < 20; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		subs = append(subs, addResult(t, database, p.ID, problem.ID, "AC", time.Now()))
	}
	require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
	level, ok := solverLevel(t, database, p.ID)
	require.True(t, ok)
	require.Equal(t, 2, level)

	// One archived solve drops 20 to 19: level 2 -> 1.
	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", subs[0].ID).
		Update("is_archived", true).Error)
	require.NoError(t, Recompute(database, p.ID))
	level, ok = solverLevel(t, database, p.ID)
	require.True(t, ok)
	require.Equal(t, 1, level)

	// Ten more archived: 9 left, below the first threshold, so the row goes.
	for _, s := range subs[1:11] {
		require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).
			Update("is_archived", true).Error)
	}
	require.NoError(t, Recompute(database, p.ID))
	_, ok = solverLevel(t, database, p.ID)
	require.False(t, ok, "a badge that falls to level 0 is deleted")
}

func TestRecompute_KeepsManualAwards(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	manual := models.Achievement{
		Key: "custom:1", Kind: "manual", NameVi: "x", NameEn: "x",
		DescVi: "x", DescEn: "x", Params: "{}", Levels: "", Active: true,
		CreatedAt: time.Now(),
	}
	require.NoError(t, database.Create(&manual).Error)
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: p.ID, AchievementID: manual.ID, Level: 1,
		UnlockedAt: time.Now(), LevelAt: time.Now(),
	}).Error)

	require.NoError(t, Recompute(database, p.ID))

	var ua models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", p.ID, manual.ID).
		First(&ua).Error, "a manual award is never recomputed away")
	require.Equal(t, 1, ua.Level)
}

func TestRecheckFirstSolvers_MovesPioneer(t *testing.T) {
	database := setupAchDB(t)
	problem := mkProblem(t, database, true, false, 50, 100)
	first := mkUser(t, database, false, false)
	second := mkUser(t, database, false, false)
	at := daytime()
	firstAC := addResult(t, database, first.ID, problem.ID, "AC", at.Add(-time.Hour))
	addResult(t, database, second.ID, problem.ID, "AC", at)

	require.NoError(t, Check(database, first.ID, EventAC{ProfileID: first.ID, ProblemID: problem.ID}, false))
	require.True(t, unlocked(t, database, first.ID, "pioneer"))

	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", firstAC.ID).
		Update("is_archived", true).Error)
	require.NoError(t, RecheckFirstSolvers(database, []uint{problem.ID}))

	require.True(t, unlocked(t, database, second.ID, "pioneer"))
	var n int64
	require.NoError(t, database.Model(&models.Notification{}).
		Where("user_id = ? AND title = ?", second.UserID, "@achievementUnlocked").Count(&n).Error)
	require.Equal(t, int64(2), n, "pioneer plus first blood for the new solver")
}

func TestRecompute_DeletesFeaturedRow(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, p.ID, problem.ID, "AC", time.Now())
	}
	require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
	var solver models.Achievement
	require.NoError(t, database.Where("`key` = ?", "solver").First(&solver).Error)
	var ua models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", p.ID, solver.ID).First(&ua).Error)
	require.NoError(t, database.Create(&models.FeaturedAchievement{
		UserID: p.ID, AchievementID: solver.ID, Position: 1,
	}).Error)

	require.NoError(t, database.Model(&models.Submission{}).
		Where("user_id = ?", p.ID).Update("is_archived", true).Error)
	require.NoError(t, Recompute(database, p.ID))

	var featured int64
	require.NoError(t, database.Model(&models.FeaturedAchievement{}).
		Where("user_id = ? AND achievement_id = ?", p.ID, solver.ID).Count(&featured).Error)
	require.Zero(t, featured, "a deleted badge leaves no featured slot")
}

func TestRecomputeArchivedOnly_DropsInflatedSolverLevel(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	var subs []models.Submission
	for i := 0; i < 20; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		subs = append(subs, addResult(t, database, p.ID, problem.ID, "AC", time.Now()))
	}
	require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
	level, ok := solverLevel(t, database, p.ID)
	require.True(t, ok)
	require.Equal(t, 2, level)

	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", subs[0].ID).
		Update("is_archived", true).Error)
	require.NoError(t, RecomputeArchivedOnly(database, p.ID))

	level, ok = solverLevel(t, database, p.ID)
	require.True(t, ok)
	require.Equal(t, 1, level)
}

func TestRecomputeArchivedOnly_KeepsBadgeLostForOtherReasons(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	problem := mkProblem(t, database, true, false, 50, 100)
	addResult(t, database, p.ID, problem.ID, "AC", time.Now())
	require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
	require.True(t, unlocked(t, database, p.ID, "pioneer"))

	// Becoming a tester drops the pioneer value just as an archived AC would,
	// but the badge was not inflated by an archived AC: leave it alone.
	require.NoError(t, database.Exec(
		"INSERT INTO judge_problem_testers (problem_id, profile_id) VALUES (?, ?)", problem.ID, p.ID).Error)
	require.NoError(t, RecomputeArchivedOnly(database, p.ID))

	require.True(t, unlocked(t, database, p.ID, "pioneer"))
}

func TestRecomputeAllOnce_OnlyUsersWithArchivedACs(t *testing.T) {
	database := setupAchDB(t)
	archived := mkUser(t, database, false, false)
	clean := mkUser(t, database, false, false)

	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, archived.ID, problem.ID, "AC", time.Now())
	}
	require.NoError(t, Check(database, archived.ID, EventBackfill{}, false))
	require.NoError(t, database.Model(&models.Submission{}).Where("user_id = ?", archived.ID).
		Update("is_archived", true).Error)

	// A stale badge with no archived AC behind it: the arrow-only backfill must
	// not touch this profile.
	var solver models.Achievement
	require.NoError(t, database.Where("`key` = ?", "solver").First(&solver).Error)
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: clean.ID, AchievementID: solver.ID, Level: 1,
		UnlockedAt: time.Now(), LevelAt: time.Now(),
	}).Error)

	require.NoError(t, RecomputeAllOnce(database))

	require.False(t, unlocked(t, database, archived.ID, "solver"))
	require.True(t, unlocked(t, database, clean.ID, "solver"),
		"no archived AC: the one-time backfill leaves the badge")
}

func TestRecomputeAllOnce_ContinuesPastErrors(t *testing.T) {
	database := setupAchDB(t)
	first := mkUser(t, database, false, false)
	broken := mkUser(t, database, false, false)
	for _, p := range []models.Profile{first, broken} {
		problem := mkProblem(t, database, true, false, 50, 100)
		s := addResult(t, database, p.ID, problem.ID, "AC", time.Now())
		require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
		require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).
			Update("is_archived", true).Error)
	}
	// Deleting any of this profile's badges fails, so its recompute errors.
	require.NoError(t, database.Exec(
		"CREATE TRIGGER fail_badge_delete BEFORE DELETE ON user_achievement WHEN OLD.user_id = "+
			strconv.FormatUint(uint64(broken.ID), 10)+
			" BEGIN SELECT RAISE(ABORT, 'boom'); END").Error)

	require.NoError(t, RecomputeAllOnce(database), "one bad profile must not stop the backfill")

	require.False(t, unlocked(t, database, first.ID, "pioneer"))
	require.False(t, unlocked(t, database, first.ID, "first_blood"))
	require.True(t, unlocked(t, database, broken.ID, "pioneer"), "the failing profile keeps its badges")
	var cfg models.MiscConfig
	require.NoError(t, database.Where("`key` = ?", recomputeOnceKey).First(&cfg).Error)
	require.Equal(t, "1", cfg.Value, "the misc key is written even when a profile failed")
}

func TestRecomputeAllOnce_RunsOnce(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	var subs []models.Submission
	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		subs = append(subs, addResult(t, database, p.ID, problem.ID, "AC", time.Now()))
	}
	require.NoError(t, Check(database, p.ID, EventBackfill{}, false))
	require.True(t, unlocked(t, database, p.ID, "solver"))

	for _, s := range subs {
		require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).
			Update("is_archived", true).Error)
	}
	require.NoError(t, RecomputeAllOnce(database))
	require.False(t, unlocked(t, database, p.ID, "solver"), "archived solves lose their badges")

	// A second start leaves everything alone, so a later manual grant survives.
	var solver models.Achievement
	require.NoError(t, database.Where("`key` = ?", "solver").First(&solver).Error)
	require.NoError(t, database.Create(&models.UserAchievement{
		UserID: p.ID, AchievementID: solver.ID, Level: 1,
		UnlockedAt: time.Now(), LevelAt: time.Now(),
	}).Error)
	require.NoError(t, RecomputeAllOnce(database))
	require.True(t, unlocked(t, database, p.ID, "solver"), "the backfill runs once")
}
