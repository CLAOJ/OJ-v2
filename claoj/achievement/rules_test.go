package achievement

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRule_Solver(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)

	for i := 0; i < 10; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, profile.ID, p.ID, "AC", time.Now())
		addResult(t, database, profile.ID, p.ID, "AC", time.Now()) // duplicate AC
	}
	orgPrivate := mkProblem(t, database, true, true, 50, 100)
	addResult(t, database, profile.ID, orgPrivate.ID, "AC", time.Now())

	require.Equal(t, 10, valueOf(t, database, profile.ID, "solver"))

	require.NoError(t, Check(database, profile.ID, EventBackfill{}, false))
	var ua models.UserAchievement
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("user_achievement.user_id = ? AND achievement.`key` = ?", profile.ID, "solver").
		First(&ua).Error)
	require.Equal(t, 1, ua.Level)
}

func TestRule_Comeback(t *testing.T) {
	database := setupAchDB(t)
	problem := mkProblem(t, database, true, false, 50, 100)

	ten := mkUser(t, database, false, false)
	for i := 0; i < 10; i++ {
		addResult(t, database, ten.ID, problem.ID, "WA", time.Now().Add(time.Duration(i)*time.Minute))
	}
	addResult(t, database, ten.ID, problem.ID, "AC", time.Now().Add(time.Hour))
	require.NoError(t, Check(database, ten.ID, EventAC{ProfileID: ten.ID, ProblemID: problem.ID}, false))
	require.True(t, unlocked(t, database, ten.ID, "comeback"))

	nine := mkUser(t, database, false, false)
	for i := 0; i < 9; i++ {
		addResult(t, database, nine.ID, problem.ID, "WA", time.Now().Add(time.Duration(i)*time.Minute))
	}
	addResult(t, database, nine.ID, problem.ID, "AC", time.Now().Add(time.Hour))
	require.NoError(t, Check(database, nine.ID, EventAC{ProfileID: nine.ID, ProblemID: problem.ID}, false))
	require.False(t, unlocked(t, database, nine.ID, "comeback"))
}

func TestRule_Tier(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	require.NoError(t, database.Create(&models.Rating{
		UserID: profile.ID, ContestID: 99, ParticipationID: 1, Rank: 10, RatingVal: 1950, Mean: 1900,
	}).Error)

	require.NoError(t, Check(database, profile.ID, EventRated{ContestID: 99}, false))
	require.True(t, unlocked(t, database, profile.ID, "tier:1400"))
	require.True(t, unlocked(t, database, profile.ID, "tier:1900"))
	require.False(t, unlocked(t, database, profile.ID, "tier:2200"))
}

func TestRule_Untouched(t *testing.T) {
	database := setupAchDB(t)

	yes := mkUser(t, database, false, false)
	hard := mkProblem(t, database, true, false, 4.0, 25)
	addResult(t, database, yes.ID, hard.ID, "AC", time.Now())
	require.NoError(t, Check(database, yes.ID, EventAC{ProfileID: yes.ID, ProblemID: hard.ID}, false))
	require.True(t, unlocked(t, database, yes.ID, "untouched"))

	no := mkUser(t, database, false, false)
	rare := mkProblem(t, database, true, false, 4.0, 10)
	addResult(t, database, no.ID, rare.ID, "AC", time.Now())
	require.NoError(t, Check(database, no.ID, EventAC{ProfileID: no.ID, ProblemID: rare.ID}, false))
	require.False(t, unlocked(t, database, no.ID, "untouched"))
}

func mkLanguage(t *testing.T, database *gorm.DB, key, common string) models.Language {
	t.Helper()
	l := models.Language{Key: key, Name: key, CommonName: common}
	require.NoError(t, database.Create(&l).Error)
	return l
}

func acIn(t *testing.T, database *gorm.DB, profileID uint, lang models.Language) {
	t.Helper()
	problem := mkProblem(t, database, true, false, 50, 100)
	s := addResult(t, database, profileID, problem.ID, "AC", time.Now())
	require.NoError(t, database.Model(&s).Update("language_id", lang.ID).Error)
}

// C++03, C++17 and C++ THEMIS are one language (judge_language.common_name).
func TestPolyglot_CountsLanguageFamilies(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	for _, l := range []models.Language{
		mkLanguage(t, database, "CPP03", "C++"), mkLanguage(t, database, "CPP17", "C++"),
		mkLanguage(t, database, "CPPTHEMIS", "C++"), mkLanguage(t, database, "PY3", "Python"),
	} {
		acIn(t, database, p.ID, l)
	}
	require.Equal(t, 2, valueOf(t, database, p.ID, "polyglot"))
}

// Holders who earned levels by counting versions are regraded once, down too.
func TestRegradePolyglot_LowersAndRemoves(t *testing.T) {
	database := setupAchDB(t)
	cpp03, cpp17, py := mkLanguage(t, database, "CPP03", "C++"), mkLanguage(t, database, "CPP17", "C++"), mkLanguage(t, database, "PY3", "Python")
	cppOnly, mixed := mkUser(t, database, false, false), mkUser(t, database, false, false)
	acIn(t, database, cppOnly.ID, cpp03)
	acIn(t, database, cppOnly.ID, cpp17)
	acIn(t, database, mixed.ID, cpp03)
	acIn(t, database, mixed.ID, cpp17)
	acIn(t, database, mixed.ID, py)

	a := achievementByKey(t, database, "polyglot")
	now := time.Now()
	for _, held := range []struct {
		id    uint
		level int
	}{{cppOnly.ID, 1}, {mixed.ID, 2}} {
		require.NoError(t, database.Create(&models.UserAchievement{
			UserID: held.id, AchievementID: a.ID, Level: held.level, UnlockedAt: now, LevelAt: now,
		}).Error)
	}
	require.NoError(t, database.Create(&models.FeaturedAchievement{UserID: cppOnly.ID, AchievementID: a.ID, Position: 1}).Error)

	require.NoError(t, Sweep(database, now, now))

	var rows []models.UserAchievement
	require.NoError(t, database.Where("achievement_id = ?", a.ID).Find(&rows).Error)
	require.Len(t, rows, 1, "one language family is below the first threshold")
	require.Equal(t, mixed.ID, rows[0].UserID)
	require.Equal(t, 1, rows[0].Level, "two families is level 1")
	var featured int64
	require.NoError(t, database.Model(&models.FeaturedAchievement{}).Where("user_id = ?", cppOnly.ID).Count(&featured).Error)
	require.Zero(t, featured)

	require.NoError(t, database.Model(&models.UserAchievement{}).Where("id = ?", rows[0].ID).Update("level", 5).Error)
	require.NoError(t, Sweep(database, now, now))
	require.NoError(t, database.First(&rows[0], rows[0].ID).Error)
	require.Equal(t, 5, rows[0].Level, "the regrade runs once")
}
