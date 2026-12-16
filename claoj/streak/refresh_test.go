package streak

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

func setupStreakDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Problem{},
		&models.Submission{}, &models.UserStreak{}, &models.StreakFreezeGrant{}, &models.NotificationPreference{},
		&models.Notification{},
	))
	return database
}

var problemSeq int

func mkProblem(t *testing.T, database *gorm.DB, public, orgPrivate bool, date time.Time) models.Problem {
	t.Helper()
	problemSeq++
	p := models.Problem{
		Code: fmt.Sprintf("p%d", problemSeq), Name: "P", GroupID: 1,
		TimeLimit: 1, MemoryLimit: 256, Points: 100, Date: &date,
		IsPublic: public, IsOrganizationPrivate: orgPrivate,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

var profileSeq uint

func mkProfile(t *testing.T, database *gorm.DB, timezone string) models.Profile {
	t.Helper()
	profileSeq++
	p := models.Profile{UserID: profileSeq, Timezone: timezone}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

func ac(t *testing.T, database *gorm.DB, profileID, problemID uint, at time.Time) models.Submission {
	t.Helper()
	result := "AC"
	s := models.Submission{
		UserID: profileID, ProblemID: problemID, LanguageID: 1, Date: at,
		Status: "D", Result: &result,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&s).Error)
	return s
}

func loadStreak(t *testing.T, database *gorm.DB, profileID uint) models.UserStreak {
	t.Helper()
	var row models.UserStreak
	require.NoError(t, database.Where("user_id = ?", profileID).First(&row).Error)
	return row
}

func TestRefresh_CountsOnlyPublic(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "UTC")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	orgPrivate := mkProblem(t, database, true, true, now.AddDate(0, 0, -30))
	hidden := mkProblem(t, database, false, false, now.AddDate(0, 0, -30))
	ac(t, database, profile.ID, orgPrivate.ID, now)
	ac(t, database, profile.ID, hidden.ID, now)

	res, err := Refresh(database, profile.ID, now)
	require.NoError(t, err)
	require.Equal(t, 0, res.Current, "org-private and hidden problems never count")
	require.Equal(t, 0, loadStreak(t, database, profile.ID).Current)

	public := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))
	ac(t, database, profile.ID, public.ID, now)

	res, err = Refresh(database, profile.ID, now)
	require.NoError(t, err)
	require.Equal(t, 1, res.Current)
	require.True(t, res.SolvedToday)
	row := loadStreak(t, database, profile.ID)
	require.Equal(t, 1, row.Current)
	require.Equal(t, "paused", row.State, "the only public problem is solved, so the streak pauses")
}

func TestRefresh_FirstACOnly(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "UTC")
	day1 := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)
	problem := mkProblem(t, database, true, false, day1.AddDate(0, 0, -30))

	ac(t, database, profile.ID, problem.ID, day1)
	ac(t, database, profile.ID, problem.ID, day2)

	res, err := Refresh(database, profile.ID, day2)
	require.NoError(t, err)
	require.Equal(t, 1, res.Current, "a second AC on the same problem is not a new solve")
	require.False(t, res.SolvedToday)
}

func TestRefresh_IgnoresArchivedAC(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "UTC")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	problem := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))
	s := ac(t, database, profile.ID, problem.ID, now)
	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).
		Update("is_archived", true).Error)

	res, err := Refresh(database, profile.ID, now)
	require.NoError(t, err)
	require.Equal(t, 0, res.Current, "an archived AC earns no streak")
	require.False(t, res.SolvedToday)
	require.Equal(t, 0, loadStreak(t, database, profile.ID).Current)
}

func TestRefresh_UsesProfileTimezone(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "Asia/Ho_Chi_Minh")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) // 17:00 Dec 1 local
	p1 := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))
	p2 := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))

	ac(t, database, profile.ID, p1.ID, time.Date(2026, 11, 30, 16, 30, 0, 0, time.UTC)) // 23:30 Nov 30 local
	ac(t, database, profile.ID, p2.ID, time.Date(2026, 11, 30, 17, 30, 0, 0, time.UTC)) // 00:30 Dec 1 local

	res, err := Refresh(database, profile.ID, now)
	require.NoError(t, err)
	require.Equal(t, 2, res.Current, "23:30 and 00:30 local are two different days")
	require.True(t, res.SolvedToday)
}

func TestRefresh_BadTimezone(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "Mars/Base")
	now := time.Date(2026, 12, 1, 23, 30, 0, 0, time.UTC)
	problem := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))
	ac(t, database, profile.ID, problem.ID, now)

	res, err := Refresh(database, profile.ID, now)
	require.NoError(t, err, "an invalid timezone falls back to UTC")
	require.Equal(t, 1, res.Current)
	require.True(t, res.SolvedToday)
}

func TestRefresh_RejudgeDropsDay(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "UTC")
	day1 := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)
	p1 := mkProblem(t, database, true, false, day1.AddDate(0, 0, -30))
	p2 := mkProblem(t, database, true, false, day1.AddDate(0, 0, -30))
	ac(t, database, profile.ID, p1.ID, day1)
	second := ac(t, database, profile.ID, p2.ID, day2)

	res, err := Refresh(database, profile.ID, day2)
	require.NoError(t, err)
	require.Equal(t, 2, res.Current)

	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", second.ID).Update("result", "WA").Error)
	res, err = Refresh(database, profile.ID, day2)
	require.NoError(t, err)
	require.Equal(t, 1, res.Current, "the rejudged day must not stay counted")
	require.False(t, res.SolvedToday)
	require.Equal(t, 1, loadStreak(t, database, profile.ID).Current)
}

func TestRefresh_PreservesRemindedOn(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "UTC")
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	problem := mkProblem(t, database, true, false, now.AddDate(0, 0, -30))
	ac(t, database, profile.ID, problem.ID, now)

	reminded := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	require.NoError(t, database.Create(&models.UserStreak{UserID: profile.ID, RemindedOn: &reminded}).Error)
	_, err := Refresh(database, profile.ID, now)
	require.NoError(t, err)

	row := loadStreak(t, database, profile.ID)
	require.NotNil(t, row.RemindedOn)
	require.Equal(t, "2026-11-30", row.RemindedOn.Format("2006-01-02"))
	require.Equal(t, 1, row.Current)
}
func TestRefresh_FreezeGrantFromDB(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "Asia/Ho_Chi_Minh")
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	at := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, loc) }
	mkProblem(t, database, true, false, at(1)) // never solved, so no pause
	for _, d := range []int{10, 11, 12, 15} {
		p := mkProblem(t, database, true, false, at(1))
		ac(t, database, profile.ID, p.ID, at(d))
	}
	require.NoError(t, database.Create(&models.StreakFreezeGrant{
		Day: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), Quantity: 2, Reason: "claoj.edu.vn DNS outage",
	}).Error)

	res, err := Refresh(database, profile.ID, at(15))
	require.NoError(t, err)
	require.Equal(t, 4, res.Current, "the granted freezes cover 13 and 14")
	require.Equal(t, `["2026-12-13","2026-12-14"]`, loadStreak(t, database, profile.ID).FrozenDays)
}

func TestRefresh_UserFreezeGrantOnlyForThatUser(t *testing.T) {
	database := setupStreakDB(t)
	a := mkProfile(t, database, "Asia/Ho_Chi_Minh")
	b := mkProfile(t, database, "Asia/Ho_Chi_Minh")
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	at := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, loc) }
	mkProblem(t, database, true, false, at(1)) // never solved, so no pause
	for _, profile := range []models.Profile{a, b} {
		for _, d := range []int{10, 11, 12, 15} {
			p := mkProblem(t, database, true, false, at(1))
			ac(t, database, profile.ID, p.ID, at(d))
		}
	}
	require.NoError(t, database.Create(&models.StreakFreezeGrant{
		Day: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), Quantity: 2, Reason: "judge bug", UserID: &a.ID,
	}).Error)

	resA, err := Refresh(database, a.ID, at(15))
	require.NoError(t, err)
	require.Equal(t, 4, resA.Current)
	resB, err := Refresh(database, b.ID, at(15))
	require.NoError(t, err)
	require.Equal(t, 1, resB.Current, "another user's grant does not cover b")
}
