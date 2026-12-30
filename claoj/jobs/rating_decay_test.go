package jobs

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var ratingDay = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// seedTop gives username "top" a real rating directly in judge_rating: one
// contest ending at end. No decay rows exist for it.
func seedTop(t *testing.T, database *gorm.DB, rating int, end time.Time) models.Profile {
	t.Helper()
	p := mkUser(t, database, "top")
	seed := mkContest(t, database, "seed", end)
	joinContest(t, database, seed, p, 100)
	var part models.ContestParticipation
	require.NoError(t, database.Where("contest_id = ? AND user_id = ?", seed.ID, p.ID).First(&part).Error)
	require.NoError(t, database.Create(&models.Rating{
		UserID: p.ID, ContestID: seed.ID, ParticipationID: part.ID, Rank: 1,
		RatingVal: rating, Mean: float64(rating), Performance: float64(rating), LastRated: end,
	}).Error)
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", p.ID).Update("rating", rating).Error)
	return p
}

func decayRows(t *testing.T, database *gorm.DB, profileID uint) []models.RatingDecay {
	t.Helper()
	var rows []models.RatingDecay
	// Chronological: a re-rate recreates rows with new ids.
	require.NoError(t, database.Model(&models.RatingDecay{}).
		Joins("JOIN judge_contest jc ON jc.id = rating_decay.contest_id").
		Where("rating_decay.user_id = ?", profileID).
		Order("jc.end_time ASC").Find(&rows).Error)
	return rows
}

func profileRating(t *testing.T, database *gorm.DB, profileID uint) int {
	t.Helper()
	var p models.Profile
	require.NoError(t, database.First(&p, profileID).Error)
	require.NotNil(t, p.Rating)
	return *p.Rating
}

func TestDecayAmount(t *testing.T) {
	cases := []struct{ displayed, k, want int }{
		{2400, 1, 30}, {2370, 2, 60}, {2310, 3, 120}, {2190, 4, 240},
		{1950, 5, 50}, {1915, 1, 15}, {1900, 1, 0}, {1850, 1, 0},
	}
	for _, c := range cases {
		require.Equal(t, c.want, decayAmount(c.displayed, c.k), "displayed=%d k=%d", c.displayed, c.k)
	}
}

func TestDecay_DoublesPerConsecutiveSkip(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)

	var amounts []int
	for i := 1; i <= 5; i++ {
		c := mkContest(t, database, fmt.Sprintf("skip%d", i), ratingDay.Add(time.Duration(i)*24*time.Hour))
		require.NoError(t, RateFrom(database, c.ID))
		rows := decayRows(t, database, top.ID)
		require.Len(t, rows, i)
		amounts = append(amounts, rows[i-1].Amount)
	}
	require.Equal(t, []int{30, 60, 120, 240, 50}, amounts)
	require.Equal(t, 1900, profileRating(t, database, top.ID))
}

func TestDecay_ClearsAfterCompeting(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)

	for i := 1; i <= 2; i++ {
		c := mkContest(t, database, fmt.Sprintf("skip%d", i), ratingDay.Add(time.Duration(i)*24*time.Hour))
		require.NoError(t, RateFrom(database, c.ID))
	}
	require.Len(t, decayRows(t, database, top.ID), 2)

	c3 := mkContest(t, database, "compete", ratingDay.Add(72*time.Hour))
	joinContest(t, database, c3, top, 100)
	require.NoError(t, RateFrom(database, c3.ID))

	var row models.Rating
	require.NoError(t, database.Where("user_id = ? AND contest_id = ?", top.ID, c3.ID).First(&row).Error)
	require.Equal(t, row.RatingVal, profileRating(t, database, top.ID), "competing clears all decay")

	c4 := mkContest(t, database, "skip3", ratingDay.Add(96*time.Hour))
	require.NoError(t, RateFrom(database, c4.ID))
	require.Len(t, decayRows(t, database, top.ID), 3)
	last := decayRows(t, database, top.ID)[2]
	require.Equal(t, c4.ID, last.ContestID)
	require.Equal(t, 30, last.Amount, "doubling restarts at 30")
}

func TestDecay_ClampsAtFloor(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 1915, ratingDay)

	c1 := mkContest(t, database, "skip1", ratingDay.Add(24*time.Hour))
	require.NoError(t, RateFrom(database, c1.ID))
	rows := decayRows(t, database, top.ID)
	require.Len(t, rows, 1)
	require.Equal(t, 15, rows[0].Amount)
	require.Equal(t, 1900, profileRating(t, database, top.ID))

	c2 := mkContest(t, database, "skip2", ratingDay.Add(48*time.Hour))
	require.NoError(t, RateFrom(database, c2.ID))
	require.Len(t, decayRows(t, database, top.ID), 1, "already at the floor: no further row")
	require.Equal(t, 1900, profileRating(t, database, top.ID))
}

func TestDecay_Exemptions(t *testing.T) {
	cases := []struct {
		name  string
		real  int
		setup func(t *testing.T, database *gorm.DB, c *models.Contest, top models.Profile)
	}{
		{"private contest", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, _ models.Profile) {
			require.NoError(t, database.Model(c).Update("is_private", true).Error)
		}},
		{"organization-private contest", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, _ models.Profile) {
			require.NoError(t, database.Model(c).Update("is_organization_private", true).Error)
		}},
		{"tester", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, top models.Profile) {
			require.NoError(t, database.Exec("INSERT INTO judge_contest_testers (contest_id, profile_id) VALUES (?, ?)", c.ID, top.ID).Error)
		}},
		{"author", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, top models.Profile) {
			require.NoError(t, database.Exec("INSERT INTO judge_contest_authors (contest_id, profile_id) VALUES (?, ?)", c.ID, top.ID).Error)
		}},
		{"banned", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, top models.Profile) {
			require.NoError(t, database.Exec("INSERT INTO judge_contest_banned_users (contest_id, profile_id) VALUES (?, ?)", c.ID, top.ID).Error)
		}},
		{"rating ceiling below real rating", 2400, func(t *testing.T, database *gorm.DB, c *models.Contest, _ models.Profile) {
			require.NoError(t, database.Model(c).Update("rating_ceiling", 1899).Error)
		}},
		{"real rating below floor", 1899, func(t *testing.T, database *gorm.DB, c *models.Contest, _ models.Profile) {}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			database := setupRatingDB(t)
			top := seedTop(t, database, tc.real, ratingDay)
			c := mkContest(t, database, "next", ratingDay.Add(24*time.Hour))
			tc.setup(t, database, &c, top)
			require.NoError(t, RateFrom(database, c.ID))
			require.Empty(t, decayRows(t, database, top.ID))
		})
	}
}

// A public contest that its organization closed later was open to everyone.
func TestDecay_ContestOfOrganizationThatBecamePrivate(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)
	c := mkContest(t, database, "next", ratingDay.Add(24*time.Hour))
	require.NoError(t, database.Model(&c).Update("is_organization_private", true).Error)
	require.NoError(t, database.Create(&models.OrganizationClosed{Kind: models.ClosedContest, ItemID: c.ID, OrganizationID: 1, ClosedAt: time.Now()}).Error)
	require.NoError(t, RateFrom(database, c.ID))
	require.NotEmpty(t, decayRows(t, database, top.ID))
}

// Re-rating an older contest must reproduce the same decay amounts as the
// original run (Review Focus 1, with decay rows in play).
func TestDecay_RerateKeepsAmounts(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)

	var first models.Contest
	for i := 1; i <= 3; i++ {
		c := mkContest(t, database, fmt.Sprintf("skip%d", i), ratingDay.Add(time.Duration(i)*24*time.Hour))
		if i == 1 {
			first = c
		}
		require.NoError(t, RateFrom(database, c.ID))
	}

	amounts := func() []int {
		var out []int
		for _, row := range decayRows(t, database, top.ID) {
			out = append(out, row.Amount)
		}
		return out
	}
	require.Equal(t, []int{30, 60, 120}, amounts())
	require.Equal(t, 2190, profileRating(t, database, top.ID))

	require.NoError(t, RateFrom(database, first.ID))
	require.Equal(t, []int{30, 60, 120}, amounts(), "a re-rate equals a fresh run")
	require.Equal(t, 2190, profileRating(t, database, top.ID))
}

func TestDecay_EmptyContest(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)

	c := mkContest(t, database, "empty", ratingDay.Add(24*time.Hour))
	require.NoError(t, RateFrom(database, c.ID))

	rows := decayRows(t, database, top.ID)
	require.Len(t, rows, 1)
	require.Equal(t, 30, rows[0].Amount)
}

func TestDecay_SwitchOff(t *testing.T) {
	database := setupRatingDB(t)
	top := seedTop(t, database, 2400, ratingDay)

	// Rated while on: one 30-point row.
	c1 := mkContest(t, database, "skip1", ratingDay.Add(24*time.Hour))
	require.NoError(t, RateFrom(database, c1.ID))
	require.Equal(t, 2370, profileRating(t, database, top.ID))

	// Switching off restores the real rating at once and records nothing new.
	require.NoError(t, SetDecayEnabled(database, false))
	require.False(t, DecayEnabled(database))
	require.Equal(t, 2400, profileRating(t, database, top.ID))
	c2 := mkContest(t, database, "skip2", ratingDay.Add(48*time.Hour))
	require.NoError(t, RateFrom(database, c2.ID))
	require.Len(t, decayRows(t, database, top.ID), 1)
	require.Equal(t, 2400, profileRating(t, database, top.ID))

	// Switching back on brings back only the row recorded while on.
	require.NoError(t, SetDecayEnabled(database, true))
	require.True(t, DecayEnabled(database))
	require.Equal(t, 2370, profileRating(t, database, top.ID))
}

func TestDecayEnabled_DefaultsOff(t *testing.T) {
	database := setupRatingDB(t)
	require.NoError(t, database.Where("1 = 1").Delete(&models.MiscConfig{}).Error)
	require.False(t, DecayEnabled(database))
	require.NoError(t, database.Migrator().DropTable(&models.MiscConfig{}))
	require.False(t, DecayEnabled(database))
}
