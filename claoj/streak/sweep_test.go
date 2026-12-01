package streak

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var accountSeq int

// mkAccount inserts an auth_user plus its profile, so a reminder can be checked
// against the auth id rather than the profile id.
func mkAccount(t *testing.T, database *gorm.DB, timezone string) (models.AuthUser, models.Profile) {
	t.Helper()
	accountSeq++
	u := models.AuthUser{
		Username: fmt.Sprintf("u%d", accountSeq), Email: fmt.Sprintf("u%d@example.com", accountSeq),
		Password: "x", IsActive: true,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: timezone}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return u, p
}

// solvedLastDays gives the profile one fresh public problem per day for the n
// days ending on end (UTC noon), so the replay sees a streak of n.
func solvedLastDays(t *testing.T, database *gorm.DB, profileID uint, n int, end time.Time) {
	t.Helper()
	for i := n - 1; i >= 0; i-- {
		at := time.Date(end.Year(), end.Month(), end.Day(), 12, 0, 0, 0, time.UTC).AddDate(0, 0, -i)
		problem := mkProblem(t, database, true, false, at.AddDate(0, 0, -30))
		ac(t, database, profileID, problem.ID, at)
	}
}

// leaveOneUnsolved adds a public problem the profile never solved, so it does
// not enter the "solved everything" pause.
func leaveOneUnsolved(t *testing.T, database *gorm.DB, before time.Time) {
	t.Helper()
	mkProblem(t, database, true, false, before.AddDate(0, 0, -90))
}

func countNotifications(t *testing.T, database *gorm.DB) int64 {
	t.Helper()
	var n int64
	require.NoError(t, database.Model(&models.Notification{}).Count(&n).Error)
	return n
}

func TestSweep_BackfillsWhenEmpty(t *testing.T) {
	database := setupStreakDB(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	_, p1 := mkAccount(t, database, "UTC")
	_, p2 := mkAccount(t, database, "UTC")
	solvedLastDays(t, database, p1.ID, 1, now.AddDate(0, 0, -1))
	solvedLastDays(t, database, p2.ID, 3, now.AddDate(0, 0, -1))

	require.NoError(t, Sweep(database, now))

	var n int64
	require.NoError(t, database.Model(&models.UserStreak{}).Count(&n).Error)
	require.Equal(t, int64(2), n, "both users with an AC get a backfilled row")
}

func TestSweep_RefreshesBrokenStreak(t *testing.T) {
	database := setupStreakDB(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	_, p := mkAccount(t, database, "UTC")
	solvedLastDays(t, database, p.ID, 1, now.AddDate(0, 0, -3))
	leaveOneUnsolved(t, database, now)
	require.NoError(t, database.Create(&models.UserStreak{UserID: p.ID, Current: 5, Longest: 5, State: "normal", FrozenDays: "[]"}).Error)

	require.NoError(t, Sweep(database, now))

	require.Equal(t, 0, loadStreak(t, database, p.ID).Current, "two missed days with no freeze reset the stale 5")
}

func TestSweep_RemindsOncePerDay(t *testing.T) {
	database := setupStreakDB(t)
	u, p := mkAccount(t, database, "UTC")
	now := time.Date(2026, 12, 1, 20, 10, 0, 0, time.UTC)
	solvedLastDays(t, database, p.ID, 4, now.AddDate(0, 0, -1))
	leaveOneUnsolved(t, database, now)

	require.NoError(t, Sweep(database, now))
	require.NoError(t, Sweep(database, now), "a second replica's sweep must not double-send")

	require.Equal(t, int64(1), countNotifications(t, database))
	var n models.Notification
	require.NoError(t, database.First(&n).Error)
	require.Equal(t, "streak", n.Type)
	require.Equal(t, u.ID, n.UserID, "notification.user_id is the auth user id")
	require.Equal(t, "/problems", n.Link)

	row := loadStreak(t, database, p.ID)
	require.NotNil(t, row.RemindedOn)
	require.Equal(t, "2026-12-01", row.RemindedOn.Format("2006-01-02"))
}

func TestSweep_NoReminderWhenSolvedToday(t *testing.T) {
	database := setupStreakDB(t)
	_, p := mkAccount(t, database, "UTC")
	now := time.Date(2026, 12, 1, 20, 10, 0, 0, time.UTC)
	solvedLastDays(t, database, p.ID, 5, now)
	leaveOneUnsolved(t, database, now)

	require.NoError(t, Sweep(database, now))
	require.Equal(t, int64(0), countNotifications(t, database))
}

func TestSweep_NoReminderAt19(t *testing.T) {
	database := setupStreakDB(t)
	_, p := mkAccount(t, database, "UTC")
	now := time.Date(2026, 12, 1, 19, 59, 0, 0, time.UTC)
	solvedLastDays(t, database, p.ID, 4, now.AddDate(0, 0, -1))
	leaveOneUnsolved(t, database, now)

	require.NoError(t, Sweep(database, now))
	require.Equal(t, int64(0), countNotifications(t, database))
}

func TestSweep_NoReminderWhenOptedOut(t *testing.T) {
	database := setupStreakDB(t)
	u, p := mkAccount(t, database, "UTC")
	now := time.Date(2026, 12, 1, 20, 10, 0, 0, time.UTC)
	solvedLastDays(t, database, p.ID, 4, now.AddDate(0, 0, -1))
	leaveOneUnsolved(t, database, now)
	require.NoError(t, database.Create(&models.NotificationPreference{UserID: u.ID}).Error)
	require.NoError(t, database.Model(&models.NotificationPreference{}).Where("user_id = ?", u.ID).
		Update("web_on_streak_reminder", false).Error)

	require.NoError(t, Sweep(database, now))
	require.Equal(t, int64(0), countNotifications(t, database))
}

// The reminder follows the profile's local clock, not UTC: 20:10 in UTC+7 is
// 13:10 UTC.
func TestSweep_ReminderUsesProfileTimezone(t *testing.T) {
	database := setupStreakDB(t)
	_, p := mkAccount(t, database, "Asia/Ho_Chi_Minh")
	now := time.Date(2026, 12, 1, 13, 10, 0, 0, time.UTC)
	solvedLastDays(t, database, p.ID, 4, now.AddDate(0, 0, -1))
	leaveOneUnsolved(t, database, now)

	require.NoError(t, Sweep(database, now))
	require.Equal(t, int64(1), countNotifications(t, database))
}
// An AC graded where no hook ran (v1's judges) still reaches the streak on the
// next sweep, even for a user with no row or a broken (zero) streak.
func TestSweep_RefreshesRecentSolvers(t *testing.T) {
	database := setupStreakDB(t)
	now := time.Date(2026, 12, 1, 22, 0, 0, 0, time.UTC)
	_, other := mkAccount(t, database, "UTC")
	solvedLastDays(t, database, other.ID, 1, now.AddDate(0, 0, -10))
	require.NoError(t, Sweep(database, now.AddDate(0, 0, -10)), "first sweep fills the table")

	_, missed := mkAccount(t, database, "UTC")
	leaveOneUnsolved(t, database, now)
	solvedLastDays(t, database, missed.ID, 1, now)
	require.NoError(t, Sweep(database, now))

	var row models.UserStreak
	require.NoError(t, database.Where("user_id = ?", missed.ID).First(&row).Error)
	require.Equal(t, 1, row.Current)
}
