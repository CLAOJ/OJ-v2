package achievement

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// setupAchDB is the fixture every achievement test shares: the v1 tables the
// rules read plus the three achievement tables, seeded with the catalogue.
func setupAchDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.ProblemGroup{}, &models.ProblemType{},
		&models.Problem{}, &models.Submission{}, &models.Contest{}, &models.ContestParticipation{},
		&models.Rating{}, &models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Notification{},
		&models.Organization{}, &models.DjangoContentType{}, &models.AuthPermission{},
		&models.Achievement{}, &models.UserAchievement{}, &models.FeaturedAchievement{}, &models.MiscConfig{}, &models.Language{},
		&models.ContestProblem{}, &models.ContestSubmission{}, &models.Ticket{},
		&models.ExamAttempt{}, &models.ExamAttemptProblem{},
	))
	require.NoError(t, Seed(database))
	return database
}

var achSeq int

func mkUser(t *testing.T, database *gorm.DB, staff, superuser bool) models.Profile {
	t.Helper()
	achSeq++
	u := models.AuthUser{
		Username: fmt.Sprintf("u%d", achSeq), Email: fmt.Sprintf("u%d@example.com", achSeq),
		IsActive: true, IsStaff: staff, IsSuperuser: superuser,
		DateJoined: LegacyCutoff.Add(24 * time.Hour), // not a Legacy holder unless a test says so
	}
	require.NoError(t, database.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

func mkProblem(t *testing.T, database *gorm.DB, public, orgPrivate bool, acRate float64, userCount int) models.Problem {
	t.Helper()
	achSeq++
	code := fmt.Sprintf("p%d", achSeq)
	p := models.Problem{
		Code: code, Name: code, GroupID: 1, TimeLimit: 1, MemoryLimit: 256,
		Points: 100, IsPublic: public, IsOrganizationPrivate: orgPrivate,
		AcRate: acRate, UserCount: userCount,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

// daytime is the most recent noon in Vietnam time (UTC+7, no DST). Tests
// that count achievements or notifications date their submissions from it
// rather than time.Now(): an AC from 02:00 to 03:59 Vietnam time also
// unlocks Night Owl, so those counts came out one too high on any run from
// 19:00 to 20:59 UTC.
func daytime() time.Time {
	vn := time.FixedZone("ICT", 7*60*60)
	now := time.Now().In(vn)
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, vn)
	if noon.After(now) {
		noon = noon.AddDate(0, 0, -1)
	}
	return noon
}

func addResult(t *testing.T, database *gorm.DB, profileID, problemID uint, result string, at time.Time) models.Submission {
	t.Helper()
	s := models.Submission{
		UserID: profileID, ProblemID: problemID, LanguageID: 1, Date: at, Status: "D", Result: &result,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&s).Error)
	return s
}

func valueOf(t *testing.T, database *gorm.DB, profileID uint, key string) int {
	t.Helper()
	var a models.Achievement
	require.NoError(t, database.Where("`key` = ?", key).First(&a).Error)
	v, err := Value(database, profileID, a)
	require.NoError(t, err)
	return v
}

func unlocked(t *testing.T, database *gorm.DB, profileID uint, key string) bool {
	t.Helper()
	var n int64
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("user_achievement.user_id = ? AND achievement.`key` = ?", profileID, key).
		Count(&n).Error)
	return n > 0
}

func TestLevelFor(t *testing.T) {
	require.Equal(t, 0, levelFor([]int{10, 50, 200}, 9))
	require.Equal(t, 1, levelFor([]int{10, 50, 200}, 10))
	require.Equal(t, 2, levelFor([]int{10, 50, 200}, 199))
	require.Equal(t, 3, levelFor([]int{10, 50, 200}, 5000))
	require.Equal(t, 1, levelFor(nil, 1))
	require.Equal(t, 0, levelFor(nil, 0))
}

func TestCheck_NotifiesOnRaiseOnly(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	problem := mkProblem(t, database, true, false, 50, 100)
	early := mkUser(t, database, false, false)
	at := daytime()
	addResult(t, database, early.ID, problem.ID, "AC", at.Add(-time.Hour))
	ac := addResult(t, database, profile.ID, problem.ID, "AC", at)

	require.NoError(t, Check(database, profile.ID, EventAC{ProfileID: profile.ID, ProblemID: ac.ProblemID}, true))
	var n int64
	require.NoError(t, database.Model(&models.Notification{}).
		Where("type = ?", "achievement").Count(&n).Error)
	require.Equal(t, int64(1), n)

	require.NoError(t, Check(database, profile.ID, EventAC{ProfileID: profile.ID, ProblemID: ac.ProblemID}, true))
	require.NoError(t, database.Model(&models.Notification{}).
		Where("type = ?", "achievement").Count(&n).Error)
	require.Equal(t, int64(1), n, "a second check at the same level notifies nothing")

	quiet := mkUser(t, database, false, false)
	addResult(t, database, quiet.ID, problem.ID, "AC", at)
	require.NoError(t, Check(database, quiet.ID, EventAC{ProfileID: quiet.ID, ProblemID: problem.ID}, false))
	var quietN int64
	require.NoError(t, database.Model(&models.Notification{}).
		Where("user_id = ?", quiet.UserID).Count(&quietN).Error)
	require.Equal(t, int64(0), quietN)
}

func TestCheck_NeverLowers(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	var subs []models.Submission
	for i := 0; i < 10; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		subs = append(subs, addResult(t, database, profile.ID, p.ID, "AC", time.Now()))
	}
	require.NoError(t, Check(database, profile.ID, EventBackfill{}, false))
	require.True(t, unlocked(t, database, profile.ID, "solver"))

	require.NoError(t, database.Delete(&models.Submission{}, subs[0].ID).Error)
	require.NoError(t, Check(database, profile.ID, EventBackfill{}, false))

	var ua models.UserAchievement
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("user_achievement.user_id = ? AND achievement.`key` = ?", profile.ID, "solver").
		First(&ua).Error)
	require.Equal(t, 1, ua.Level, "a rejudge never lowers a stored level")
}
