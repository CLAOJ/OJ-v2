package achievement

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func achievementNotifications(t *testing.T, database *gorm.DB) int64 {
	t.Helper()
	var n int64
	require.NoError(t, database.Model(&models.Notification{}).
		Where("type = ?", "achievement").Count(&n).Error)
	return n
}

func TestBackfill_NoNotifications(t *testing.T) {
	database := setupAchDB(t)
	for i := 0; i < 3; i++ {
		p := mkUser(t, database, false, false)
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, p.ID, problem.ID, "AC", time.Now())
	}

	require.NoError(t, Backfill(database))

	var rows int64
	require.NoError(t, database.Model(&models.UserAchievement{}).Count(&rows).Error)
	require.Greater(t, rows, int64(0))
	require.Zero(t, achievementNotifications(t, database), "backfill is silent")
}

func TestBackfill_Idempotent(t *testing.T) {
	database := setupAchDB(t)
	profile := mkUser(t, database, false, false)
	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, profile.ID, problem.ID, "AC", time.Now())
	}

	require.NoError(t, Backfill(database))
	var first int64
	require.NoError(t, database.Model(&models.UserAchievement{}).Count(&first).Error)

	require.NoError(t, Backfill(database))
	var second int64
	require.NoError(t, database.Model(&models.UserAchievement{}).Count(&second).Error)
	require.Equal(t, first, second)
	require.Zero(t, achievementNotifications(t, database))
}

func TestSweep_ContestEndedTriggersTopN(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	contest := models.Contest{
		Key: "c1", Name: "C1", StartTime: now.Add(-2 * time.Hour), EndTime: now.Add(-30 * time.Minute),
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&contest).Error)

	var users []models.Profile
	for i := 0; i < 4; i++ {
		users = append(users, mkUser(t, database, false, false))
	}
	for i, u := range users {
		require.NoError(t, database.Create(&models.ContestParticipation{
			ContestID: contest.ID, UserID: u.ID, RealStart: now.Add(-2 * time.Hour),
			Score: float64(400 - i*100), Cumtime: uint(i),
		}).Error)
	}
	a := mkCustom(t, database, "top3", "contest_top_n",
		`{"contest_id":`+itoaID(contest.ID)+`,"n":3}`)

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))

	var holders int64
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Where("achievement_id = ?", a.ID).Count(&holders).Error)
	require.Equal(t, int64(3), holders)
	require.Equal(t, int64(3), achievementNotifications(t, database))
}

func TestSweep_Rarity(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	solverOne := mkUser(t, database, false, false)
	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, solverOne.ID, problem.ID, "AC", now)
	}
	for i := 0; i < 3; i++ {
		p := mkUser(t, database, false, false)
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, p.ID, problem.ID, "AC", now)
	}

	hidden := mkUser(t, database, false, false)
	require.NoError(t, database.Model(&hidden).Update("is_unlisted", true).Error)
	for i := 0; i < 10; i++ {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, hidden.ID, problem.ID, "AC", now)
	}

	require.NoError(t, Sweep(database, now, now))

	solver := achievementByKey(t, database, "solver")
	var holders []int
	require.NoError(t, json.Unmarshal([]byte(solver.Holders), &holders))
	require.Equal(t, []int{1, 0, 0, 0, 0, 0, 0, 0}, holders)

	denom, err := Denominator(database)
	require.NoError(t, err)
	require.Equal(t, 4, denom)
}

// A live event (an AC, a streak) can write rows before the first sweep, and a
// deploy can cut a backfill short: the backfill must still run to the end.
func TestSweep_BackfillsUntilDone(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	early, late := mkUser(t, database, false, false), mkUser(t, database, false, false)
	for _, p := range []models.Profile{early, late} {
		problem := mkProblem(t, database, true, false, 50, 100)
		addResult(t, database, p.ID, problem.ID, "AC", now.Add(-time.Hour))
	}
	require.NoError(t, Check(database, early.ID, EventStreak{ProfileID: early.ID}, false))
	holds := func(id uint) int64 {
		var n int64
		require.NoError(t, database.Model(&models.UserAchievement{}).Where("user_id = ?", id).Count(&n).Error)
		return n
	}
	require.Zero(t, holds(late.ID))

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	require.Positive(t, holds(late.ID), "backfilled although rows already existed")
	require.True(t, backfillDone(database))

	evaluated := 0
	onValue = func(string) { evaluated++ }
	defer func() { onValue = nil }()
	require.NoError(t, Sweep(database, now.Add(time.Hour), now))
	require.Zero(t, evaluated, "a finished backfill does not run again")
}

// judge_miscconfig.key is varchar(30) in prod; SQLite would not catch a longer one.
func TestSweepKeysFitMiscConfig(t *testing.T) {
	for _, k := range []string{backfillDoneKey} {
		if len(k) > 30 {
			t.Errorf("%q is %d chars, judge_miscconfig.key holds 30", k, len(k))
		}
	}
}

// A rated user with no AC submission on record (v1-era) is still backfilled.
func TestBackfill_IncludesRatedWithoutAC(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	require.NoError(t, database.Omit(clause.Associations).Create(&models.Rating{
		UserID: p.ID, ContestID: 1, ParticipationID: 1, RatingVal: 1500, LastRated: time.Now(),
	}).Error)

	require.NoError(t, Backfill(database))

	contestant := achievementByKey(t, database, "contestant")
	var n int64
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Where("user_id = ? AND achievement_id = ?", p.ID, contestant.ID).Count(&n).Error)
	require.Equal(t, int64(1), n)
}
