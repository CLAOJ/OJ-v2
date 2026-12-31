package jobs

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func ratingNews(t *testing.T, database *gorm.DB, p models.Profile) []models.Notification {
	t.Helper()
	var rows []models.Notification
	require.NoError(t, database.Where("user_id = ?", p.UserID).Order("id").Find(&rows).Error)
	return rows
}

func newsValues(t *testing.T, n models.Notification) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, json.Unmarshal([]byte(n.Message), &out))
	return out
}

func TestRateFrom_TellsTheRated(t *testing.T) {
	database := setupRatingDB(t)
	u1, u2, off, absent := mkUser(t, database, "u1"), mkUser(t, database, "u2"), mkUser(t, database, "off"), mkUser(t, database, "absent")
	pref := models.DefaultNotificationPreference(off.UserID)
	require.NoError(t, database.Create(&pref).Error)
	require.NoError(t, database.Model(&pref).UpdateColumn("web_on_rating", false).Error)
	end := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	first := mkContest(t, database, "first", end)
	joinContest(t, database, first, u1, 300)
	joinContest(t, database, first, u2, 200)
	joinContest(t, database, first, off, 100)

	require.NoError(t, RateFrom(database, first.ID))
	news := ratingNews(t, database, u1)
	require.Len(t, news, 1)
	require.Equal(t, "@ratingFirst", news[0].Title)
	require.Equal(t, "/contest/first/rank", news[0].Link)
	values := newsValues(t, news[0])
	require.Equal(t, "1", values["place"])
	require.NotEmpty(t, values["new"])
	require.NotContains(t, values, "change")
	require.Empty(t, ratingNews(t, database, off), "switched off")
	require.Empty(t, ratingNews(t, database, absent), "did not take part")

	require.NoError(t, RateFrom(database, first.ID))
	require.Len(t, ratingNews(t, database, u1), 1, "the same again")

	second := mkContest(t, database, "second", end.Add(24*time.Hour))
	joinContest(t, database, second, u1, 100)
	joinContest(t, database, second, u2, 200)
	require.NoError(t, RateFrom(database, second.ID))
	news = ratingNews(t, database, u1)
	require.Len(t, news, 2)
	require.Equal(t, "@ratingChanged", news[1].Title)
	values = newsValues(t, news[1])
	require.Equal(t, "2", values["place"])
	require.Regexp(t, `^-\d+$`, values["change"])
	require.Regexp(t, `^\+\d+$`, newsValues(t, ratingNews(t, database, u2)[1])["change"])

	// The first contest turns out the other way round; the second follows from it.
	require.NoError(t, database.Model(&models.ContestParticipation{}).Where("contest_id = ? AND user_id = ?", first.ID, u1.ID).UpdateColumn("score", 150).Error)
	require.NoError(t, RateFrom(database, first.ID))
	news = ratingNews(t, database, u1)
	require.Len(t, news, 3, "one, not one for each contest")
	require.Equal(t, "@ratingCorrected", news[2].Title)
	require.Equal(t, "2", newsValues(t, news[2])["place"])
}

func TestRateFrom_TellsNothingWhenItFails(t *testing.T) {
	database := setupRatingDB(t)
	u := mkUser(t, database, "u")
	c := mkContest(t, database, "plain", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	joinContest(t, database, c, u, 1)
	require.NoError(t, database.Model(&c).UpdateColumn("is_rated", false).Error)
	require.Error(t, RateFrom(database, c.ID))
	require.Empty(t, ratingNews(t, database, u))
}

func TestNotifyContestStarts_LeavesHiddenContests(t *testing.T) {
	database := setupRatingDB(t)
	u := mkUser(t, database, "u")
	c := mkContest(t, database, "hidden", time.Now().Add(30*time.Minute))
	require.NoError(t, database.Model(&c).UpdateColumn("is_visible", false).Error)
	require.NoError(t, database.Create(&models.ContestRegistration{ContestID: c.ID, ProfileID: u.ID, CreatedAt: time.Now().Add(-time.Hour)}).Error)
	NotifyContestStarts(database, time.Now())
	require.Empty(t, ratingNews(t, database, u))
}
