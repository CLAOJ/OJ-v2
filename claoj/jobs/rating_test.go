package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupRatingDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, _ := database.DB()
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.AuthUser{}, &models.Profile{}, &models.Contest{}, &models.ContestParticipation{},
		&models.Rating{}, &models.RatingDecay{}, &models.MiscConfig{}, &models.ContestRegistration{}, &models.OrganizationClosed{},
	))
	require.NoError(t, database.AutoMigrate(append(models.NotificationTables, &models.Notification{}, &models.NotificationPreference{})...))
	// Decay is off by default; the decay tests exercise it switched on.
	require.NoError(t, database.Create(&models.MiscConfig{Key: DecayEnabledKey, Value: "1"}).Error)
	require.NoError(t, database.Exec(
		"CREATE TABLE judge_contest_rate_exclude (contest_id INTEGER NOT NULL, profile_id INTEGER NOT NULL)",
	).Error)
	require.NoError(t, database.Exec(
		"CREATE TABLE judge_contestsubmission (id INTEGER PRIMARY KEY, participation_id INTEGER NOT NULL, submission_id INTEGER)",
	).Error)
	return database
}

func mkUser(t *testing.T, database *gorm.DB, username string) models.Profile {
	t.Helper()
	u := models.AuthUser{
		Username: username, Email: username + "@example.com", Password: "x",
		IsActive: true, DateJoined: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

// mkContest creates a rated, rate-all contest ending at end.
func mkContest(t *testing.T, database *gorm.DB, key string, end time.Time) models.Contest {
	t.Helper()
	c := models.Contest{
		Key: key, Name: key, StartTime: end.Add(-time.Hour), EndTime: end,
		IsRated: true, RateAll: true, IsVisible: true,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&c).Error)
	return c
}

func joinContest(t *testing.T, database *gorm.DB, c models.Contest, p models.Profile, score float64) {
	t.Helper()
	part := models.ContestParticipation{
		ContestID: c.ID, UserID: p.ID, RealStart: c.StartTime, Score: score,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&part).Error)
}

func ratingRows(t *testing.T, database *gorm.DB) []models.Rating {
	t.Helper()
	var rows []models.Rating
	require.NoError(t, database.Order("contest_id ASC, user_id ASC").Find(&rows).Error)
	return rows
}

func TestRateFrom_WritesRatingsAtEndTime(t *testing.T) {
	database := setupRatingDB(t)
	u1, u2, u3 := mkUser(t, database, "u1"), mkUser(t, database, "u2"), mkUser(t, database, "u3")
	end := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	c := mkContest(t, database, "spring", end)
	joinContest(t, database, c, u1, 300)
	joinContest(t, database, c, u2, 200)
	joinContest(t, database, c, u3, 100)

	require.NoError(t, RateFrom(database, c.ID))

	rows := ratingRows(t, database)
	require.Len(t, rows, 3)
	for i, want := range []struct {
		user models.Profile
		rank int
	}{{u1, 1}, {u2, 2}, {u3, 3}} {
		require.Equal(t, want.user.ID, rows[i].UserID)
		require.Equal(t, want.rank, rows[i].Rank, "ranks are 1-based in score order")
		require.True(t, rows[i].LastRated.Equal(c.EndTime), "last_rated is the contest end_time")

		var p models.Profile
		require.NoError(t, database.First(&p, want.user.ID).Error)
		require.NotNil(t, p.Rating)
		require.Equal(t, rows[i].RatingVal, *p.Rating, "profile.rating mirrors the rating row")
	}
}

func TestRateFrom_RerateIsIdempotent(t *testing.T) {
	database := setupRatingDB(t)
	u1, u2 := mkUser(t, database, "u1"), mkUser(t, database, "u2")
	a := mkContest(t, database, "a", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	b := mkContest(t, database, "b", time.Date(2026, 1, 3, 12, 0, 0, 0, time.UTC))
	joinContest(t, database, a, u1, 100)
	joinContest(t, database, a, u2, 50)
	joinContest(t, database, b, u1, 50)
	joinContest(t, database, b, u2, 100)

	require.NoError(t, RateFrom(database, a.ID))
	require.NoError(t, RateFrom(database, b.ID))

	type snap struct {
		UserID    uint
		ContestID uint
		RatingVal int
		Mean      float64
	}
	take := func() []snap {
		var out []snap
		for _, r := range ratingRows(t, database) {
			out = append(out, snap{r.UserID, r.ContestID, r.RatingVal, r.Mean})
		}
		return out
	}
	before := take()
	require.Len(t, before, 4)

	require.NoError(t, RateFrom(database, a.ID))
	require.Equal(t, before, take(), "re-rating A recomputes A and B to identical values")
}

func TestRateFrom_RespectsRateExclude(t *testing.T) {
	database := setupRatingDB(t)
	u1, u2 := mkUser(t, database, "u1"), mkUser(t, database, "u2")
	c := mkContest(t, database, "c", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	joinContest(t, database, c, u1, 100)
	joinContest(t, database, c, u2, 90)
	require.NoError(t, database.Exec(
		"INSERT INTO judge_contest_rate_exclude (contest_id, profile_id) VALUES (?, ?)", c.ID, u2.ID,
	).Error)

	require.NoError(t, RateFrom(database, c.ID))

	rows := ratingRows(t, database)
	require.Len(t, rows, 1)
	require.Equal(t, u1.ID, rows[0].UserID)
}

// A re-rate deletes the old rows first. Anyone whose row went away without a
// replacement must still get their displayed rating refreshed, or they keep a
// rating no row backs any more.
func TestRateFrom_RerateClearsDroppedRating(t *testing.T) {
	database := setupRatingDB(t)
	u1 := mkUser(t, database, "u1")
	c := mkContest(t, database, "e", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	joinContest(t, database, c, u1, 100)

	require.NoError(t, RateFrom(database, c.ID))
	require.Equal(t, 1, len(ratingRows(t, database)))

	require.NoError(t, database.Exec(
		"INSERT INTO judge_contest_rate_exclude (contest_id, profile_id) VALUES (?, ?)", c.ID, u1.ID,
	).Error)
	require.NoError(t, RateFrom(database, c.ID))
	require.Empty(t, ratingRows(t, database))

	var p models.Profile
	require.NoError(t, database.First(&p, u1.ID).Error)
	require.Nil(t, p.Rating, "an unrated profile must not keep a rating from a deleted row")
}

func TestRateFrom_RerateClearsDroppedDecay(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)
	c := mkContest(t, database, "skip", ratingDay.Add(24*time.Hour))
	require.NoError(t, RateFrom(database, c.ID))
	require.Equal(t, 2370, profileRating(t, database, top.ID))

	// Now the contest never decays anyone; the row is dropped on re-rate.
	require.NoError(t, database.Model(&c).Update("is_private", true).Error)
	require.NoError(t, RateFrom(database, c.ID))
	require.Empty(t, decayRows(t, database, top.ID))
	require.Equal(t, 2400, profileRating(t, database, top.ID), "the displayed rating follows the rows")
}

func TestRateFrom_RejectsUnrated(t *testing.T) {
	database := setupRatingDB(t)
	u1 := mkUser(t, database, "u1")
	c := mkContest(t, database, "d", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	c.IsRated = false
	require.NoError(t, database.Model(&c).Update("is_rated", false).Error)
	joinContest(t, database, c, u1, 100)

	require.Error(t, RateFrom(database, c.ID))
	require.Empty(t, ratingRows(t, database))
}

// In a rate-all contest an automatic entry with no submission is a no-show:
// not rated. A hand-made entry with no submission still is.
func TestRateFrom_SkipsAutoJoinedNoShows(t *testing.T) {
	database := setupRatingDB(t)
	u1, u2, noShow, worker := mkUser(t, database, "u1"), mkUser(t, database, "u2"), mkUser(t, database, "noshow"), mkUser(t, database, "worker")
	c := mkContest(t, database, "spring", time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC))
	joinContest(t, database, c, u1, 300)
	joinContest(t, database, c, u2, 0) // joined by hand, submitted nothing
	joinContest(t, database, c, noShow, 0)
	joinContest(t, database, c, worker, 100)
	for _, p := range []models.Profile{noShow, worker} {
		var part models.ContestParticipation
		require.NoError(t, database.Where("contest_id = ? AND user_id = ?", c.ID, p.ID).First(&part).Error)
		require.NoError(t, database.Create(&models.ContestRegistration{ContestID: c.ID, ProfileID: p.ID, ParticipationID: &part.ID}).Error)
		if p.ID == worker.ID {
			require.NoError(t, database.Exec("INSERT INTO judge_contestsubmission (participation_id) VALUES (?)", part.ID).Error)
		}
	}

	require.NoError(t, RateFrom(database, c.ID))

	rated := map[uint]bool{}
	for _, r := range ratingRows(t, database) {
		rated[r.UserID] = true
	}
	require.Equal(t, map[uint]bool{u1.ID: true, u2.ID: true, worker.ID: true}, rated)
}

// A rating counted before every result is out would use wrong scores.
func TestRateFrom_WaitsForHeldResults(t *testing.T) {
	database := setupRatingDB(t)
	c := mkContest(t, database, "c", time.Now().Add(-time.Hour))
	u := mkUser(t, database, "u")
	part := models.ContestParticipation{ContestID: c.ID, UserID: u.ID}
	require.NoError(t, database.Create(&part).Error)
	require.NoError(t, database.Exec("INSERT INTO judge_contestsubmission (participation_id, submission_id) VALUES (?, 5)", part.ID).Error)
	require.NoError(t, database.Create(&models.ExamHeldSubmission{SubmissionID: 5, ParticipationID: part.ID}).Error)
	require.ErrorContains(t, RateFrom(database, c.ID), "held")
	require.NoError(t, database.Where("1 = 1").Delete(&models.ExamHeldSubmission{}).Error)
	require.NoError(t, RateFrom(database, c.ID))
}
