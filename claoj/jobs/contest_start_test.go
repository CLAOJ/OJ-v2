package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestNotifyContestStarts(t *testing.T) {
	database := setupRatingDB(t)
	require.NoError(t, database.AutoMigrate(&models.ContestRegistration{}, &models.Notification{}, &models.NotificationPreference{}))
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	alice, bob := mkUser(t, database, "alice"), mkUser(t, database, "bob")
	running := mkContest(t, database, "running", now.Add(55*time.Minute)) // started 5 min ago
	stale := mkContest(t, database, "stale", now.Add(20*time.Minute))     // started 40 min ago (API was down)
	upcoming := mkContest(t, database, "upcoming", now.Add(3*time.Hour))
	for _, r := range []models.ContestRegistration{
		{ContestID: running.ID, ProfileID: alice.ID}, {ContestID: running.ID, ProfileID: bob.ID},
		{ContestID: stale.ID, ProfileID: alice.ID},
		{ContestID: upcoming.ID, ProfileID: alice.ID},
	} {
		require.NoError(t, database.Create(&r).Error)
	}
	// Bob turned the contest-start notification off.
	require.NoError(t, database.Create(&models.NotificationPreference{UserID: bob.UserID, WebOnContestStart: false}).Error)
	require.NoError(t, database.Model(&models.NotificationPreference{}).Where("user_id = ?", bob.UserID).Update("web_on_contest_start", false).Error)

	require.NoError(t, NotifyContestStarts(database, now))
	require.NoError(t, NotifyContestStarts(database, now.Add(time.Minute))) // once only

	var notes []models.Notification
	require.NoError(t, database.Find(&notes).Error)
	require.Len(t, notes, 1)
	require.Equal(t, alice.UserID, notes[0].UserID)
	require.Equal(t, "/contest/running", notes[0].Link)
	require.Equal(t, "@contestStarted", notes[0].Title)
	require.JSONEq(t, `{"name":"running"}`, notes[0].Message)

	var pending int64
	database.Model(&models.ContestRegistration{}).Where("notified_at IS NULL").Count(&pending)
	require.EqualValues(t, 1, pending, "only the upcoming contest's registration is left; the stale one is marked without a notification")
}
