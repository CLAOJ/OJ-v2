package achievement

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func mkContest(t *testing.T, database *gorm.DB, end time.Time, timeLimit *int64) models.Contest {
	t.Helper()
	achSeq++
	c := models.Contest{
		Key: fmt.Sprintf("c%d", achSeq), Name: "C", StartTime: end.Add(-3 * time.Hour), EndTime: end,
		TimeLimit: timeLimit, IsRated: true, FormatName: "default",
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&c).Error)
	return c
}

func mkContestProblem(t *testing.T, database *gorm.DB, c models.Contest, points int) models.ContestProblem {
	t.Helper()
	p := mkProblem(t, database, true, false, 50, 100)
	cp := models.ContestProblem{ProblemID: p.ID, ContestID: c.ID, Points: points, Order: uint(achSeq)}
	require.NoError(t, database.Omit(clause.Associations).Create(&cp).Error)
	return cp
}

func join(t *testing.T, database *gorm.DB, c models.Contest, profile models.Profile, start time.Time, virtual int) models.ContestParticipation {
	t.Helper()
	part := models.ContestParticipation{ContestID: c.ID, UserID: profile.ID, RealStart: start, Virtual: virtual}
	require.NoError(t, database.Omit(clause.Associations).Create(&part).Error)
	return part
}

func contestSub(t *testing.T, database *gorm.DB, part models.ContestParticipation, cp models.ContestProblem,
	points float64, result string, at time.Time) models.ContestSubmission {
	t.Helper()
	s := addResult(t, database, part.UserID, cp.ProblemID, result, at)
	cs := models.ContestSubmission{SubmissionID: s.ID, ProblemID: cp.ID, ParticipationID: part.ID, Points: points}
	require.NoError(t, database.Omit(clause.Associations).Create(&cs).Error)
	return cs
}

func rate(t *testing.T, database *gorm.DB, part models.ContestParticipation, rank, rating int, at time.Time) {
	t.Helper()
	require.NoError(t, database.Omit(clause.Associations).Create(&models.Rating{
		UserID: part.UserID, ContestID: part.ContestID, ParticipationID: part.ID,
		Rank: rank, RatingVal: rating, LastRated: at,
	}).Error)
}

// One rated live participant who submits once on a 100-point problem.
func finishing(t *testing.T, database *gorm.DB, c models.Contest, start time.Time, virtual int, result string, at time.Time) int {
	t.Helper()
	cp := mkContestProblem(t, database, c, 100)
	user := mkUser(t, database, false, false)
	part := join(t, database, c, user, start, virtual)
	contestSub(t, database, part, cp, 100, result, at)
	rate(t, database, part, 1, 1500, c.EndTime)
	return valueOf(t, database, user.ID, "finishing_blow")
}

func TestRule_FinishingBlow(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	c := mkContest(t, database, end, nil)
	start := end.Add(-3 * time.Hour)

	require.Equal(t, 1, finishing(t, database, c, start, 0, "AC", end.Add(-60*time.Second)))
	require.Equal(t, 0, finishing(t, database, c, start, 0, "AC", end.Add(-61*time.Second)))
	require.Equal(t, 0, finishing(t, database, c, start, 0, "AC", end), "the contest is over at its end")
	require.Equal(t, 0, finishing(t, database, c, start, 0, "WA", end.Add(-30*time.Second)))
	require.Equal(t, 0, finishing(t, database, c, start, 1, "AC", end.Add(-30*time.Second)), "virtual")

	hour := int64(time.Hour / time.Microsecond)
	windowed := mkContest(t, database, end, &hour)
	s := end.Add(-2 * time.Hour)
	require.Equal(t, 1, finishing(t, database, windowed, s, 0, "AC", s.Add(time.Hour-30*time.Second)))
	require.Equal(t, 0, finishing(t, database, windowed, s, 0, "AC", end.Add(-30*time.Second)), "after the window")
}

func TestRule_CleanSweep(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	c := mkContest(t, database, end, nil)
	big, small := mkContestProblem(t, database, c, 100), mkContestProblem(t, database, c, 50)
	at := end.Add(-time.Hour)
	play := func(smallPoints float64) int {
		user := mkUser(t, database, false, false)
		part := join(t, database, c, user, end.Add(-3*time.Hour), 0)
		contestSub(t, database, part, big, 100, "AC", at)
		result := "WA"
		if smallPoints == 50 {
			result = "AC"
		}
		contestSub(t, database, part, small, smallPoints, result, at)
		rate(t, database, part, 1, 1500, end)
		return valueOf(t, database, user.ID, "clean_sweep")
	}
	require.Equal(t, 1, play(50))
	require.Equal(t, 0, play(49))
}

func TestRule_FirstToSolve(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	start := end.Add(-3 * time.Hour)
	c := mkContest(t, database, end, nil)
	cp := mkContestProblem(t, database, c, 100)
	a, b, spec := mkUser(t, database, false, false), mkUser(t, database, false, false), mkUser(t, database, false, false)
	pa, pb, ps := join(t, database, c, a, start, 0), join(t, database, c, b, start, 0), join(t, database, c, spec, start, -1)
	contestSub(t, database, ps, cp, 100, "AC", start.Add(time.Minute))
	contestSub(t, database, pa, cp, 60, "WA", start.Add(2*time.Minute)) // partial, earlier
	contestSub(t, database, pb, cp, 100, "AC", start.Add(5*time.Minute))
	contestSub(t, database, pa, cp, 100, "AC", start.Add(10*time.Minute))
	rate(t, database, pa, 1, 1500, end)
	rate(t, database, pb, 2, 1500, end)

	require.Equal(t, 1, valueOf(t, database, b.ID, "first_to_solve"))
	require.Equal(t, 0, valueOf(t, database, a.ID, "first_to_solve"))
}

func TestRule_DarkHorse(t *testing.T) {
	database := setupAchDB(t)
	t1, t2 := utc("2026-10-01 12:00:00"), utc("2026-11-01 12:00:00")
	// ratings are (rating, last_rated) pairs, inserted in this order.
	history := func(ratings ...struct {
		r  int
		at time.Time
	}) int {
		user := mkUser(t, database, false, false)
		for _, x := range ratings {
			c := mkContest(t, database, x.at, nil)
			rate(t, database, join(t, database, c, user, x.at.Add(-time.Hour), 0), 1, x.r, x.at)
		}
		return valueOf(t, database, user.ID, "dark_horse")
	}
	type rt = struct {
		r  int
		at time.Time
	}
	require.Equal(t, 1, history(rt{1200, t1}, rt{1500, t2}))
	require.Equal(t, 0, history(rt{1200, t1}, rt{1499, t2}))
	require.Equal(t, 0, history(rt{1800, t1}), "a first contest does not count")
	require.Equal(t, 1, history(rt{1500, t2}, rt{1200, t1}), "ordered by last_rated, not id")
	require.Equal(t, 0, history(rt{1200, t2}, rt{1500, t1}), "that is a drop")
}

// sweepScene: A and B are live in a contest ending at E with problems p1 and
// p2 (100 points each); subs lists who scores what when. A finishes rank 1.
type sweepSub struct {
	who    string // "A", "B" or "S" (spectator)
	prob   int    // 1 or 2
	points float64
	before time.Duration // before the end
}

func sweepScene(t *testing.T, database *gorm.DB, format string, subs ...sweepSub) (int, int) {
	t.Helper()
	end := utc("2026-11-01 12:00:00")
	start := end.Add(-3 * time.Hour)
	c := mkContest(t, database, end, nil)
	if format != "default" {
		require.NoError(t, database.Model(&c).Update("format_name", format).Error)
	}
	cps := map[int]models.ContestProblem{1: mkContestProblem(t, database, c, 100), 2: mkContestProblem(t, database, c, 100)}
	a, b, s := mkUser(t, database, false, false), mkUser(t, database, false, false), mkUser(t, database, false, false)
	parts := map[string]models.ContestParticipation{
		"A": join(t, database, c, a, start, 0), "B": join(t, database, c, b, start, 0), "S": join(t, database, c, s, start, -1),
	}
	for _, x := range subs {
		result := "WA"
		if x.points == 100 {
			result = "AC"
		}
		contestSub(t, database, parts[x.who], cps[x.prob], x.points, result, end.Add(-x.before))
	}
	rate(t, database, parts["A"], 1, 1500, end)
	rate(t, database, parts["B"], 2, 1500, end)
	return valueOf(t, database, a.ID, "reverse_sweep"), valueOf(t, database, b.ID, "reverse_sweep")
}

func TestRule_ReverseSweep(t *testing.T) {
	database := setupAchDB(t)
	m := time.Minute
	s := time.Second

	a, b := sweepScene(t, database, "default",
		sweepSub{"A", 1, 50, 10 * m}, sweepSub{"B", 1, 100, 10 * m}, sweepSub{"A", 2, 100, 20 * s})
	require.Equal(t, 1, a, "overtook in the final minute")
	require.Equal(t, 0, b)

	a, _ = sweepScene(t, database, "default",
		sweepSub{"A", 1, 100, 10 * m}, sweepSub{"B", 1, 50, 9 * m}, sweepSub{"A", 2, 50, 20 * s})
	require.Equal(t, 0, a, "led all along")

	a, _ = sweepScene(t, database, "default",
		sweepSub{"A", 1, 50, 10 * m}, sweepSub{"B", 1, 100, 10 * m}, sweepSub{"A", 2, 100, 61 * s})
	require.Equal(t, 0, a, "61 s before the end is not the final minute")

	a, _ = sweepScene(t, database, "default",
		sweepSub{"B", 1, 100, 2 * time.Hour}, sweepSub{"A", 1, 100, time.Hour}, sweepSub{"A", 2, 100, 20 * s})
	require.Equal(t, 1, a, "B was above on time")

	a, _ = sweepScene(t, database, "default",
		sweepSub{"A", 1, 100, 10 * m}, sweepSub{"S", 1, 100, 10 * m}, sweepSub{"S", 2, 100, 5 * m},
		sweepSub{"A", 2, 50, 20 * s})
	require.Equal(t, 0, a, "a spectator is never above")

	a, _ = sweepScene(t, database, "icpc",
		sweepSub{"A", 1, 50, 10 * m}, sweepSub{"B", 1, 100, 10 * m}, sweepSub{"A", 2, 100, 20 * s})
	require.Equal(t, 0, a, "only the default format is replayed")
}

// Review fix: times count from the contest start (as ParticipationStart does
// without a time limit), not from when someone joined.
func TestRule_ReverseSweep_LateJoinerCountsFromContestStart(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	start := end.Add(-3 * time.Hour)
	c := mkContest(t, database, end, nil)
	p1, p2 := mkContestProblem(t, database, c, 100), mkContestProblem(t, database, c, 100)
	a, b := mkUser(t, database, false, false), mkUser(t, database, false, false)
	pa := join(t, database, c, a, start, 0)
	pb := join(t, database, c, b, start.Add(40*time.Minute), 0) // joined late
	contestSub(t, database, pa, p1, 100, "AC", start.Add(50*time.Minute))
	contestSub(t, database, pb, p1, 100, "AC", start.Add(60*time.Minute)) // tied, but later
	contestSub(t, database, pa, p2, 50, "WA", end.Add(-20*time.Second))
	rate(t, database, pa, 1, 1500, end)
	rate(t, database, pb, 2, 1500, end)
	require.Equal(t, 0, valueOf(t, database, a.ID, "reverse_sweep"), "A was ahead on time all along")
}

// Review fix: a participant left out of the rating is not someone to overtake.
func TestRule_ReverseSweep_IgnoresUnratedParticipants(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	start := end.Add(-3 * time.Hour)
	c := mkContest(t, database, end, nil)
	p1, p2 := mkContestProblem(t, database, c, 100), mkContestProblem(t, database, c, 100)
	a, b, strong := mkUser(t, database, false, false), mkUser(t, database, false, false), mkUser(t, database, false, false)
	pa, pb, ps := join(t, database, c, a, start, 0), join(t, database, c, b, start, 0), join(t, database, c, strong, start, 0)
	contestSub(t, database, ps, p1, 100, "AC", start.Add(10*time.Minute))
	contestSub(t, database, ps, p2, 100, "AC", start.Add(20*time.Minute))
	contestSub(t, database, pa, p1, 100, "AC", start.Add(30*time.Minute))
	contestSub(t, database, pb, p1, 50, "WA", start.Add(40*time.Minute))
	contestSub(t, database, pa, p2, 50, "WA", end.Add(-20*time.Second))
	rate(t, database, pa, 1, 1500, end) // the strong one is unrated
	rate(t, database, pb, 2, 1500, end)
	require.Equal(t, 0, valueOf(t, database, a.ID, "reverse_sweep"))
}

// Review fix: v2 can store contest-submission points on the problem's own
// scale; an AC is full marks whatever the scale.
func TestRule_FullMarksByAC_NotPointsScale(t *testing.T) {
	database := setupAchDB(t)
	end := utc("2026-11-01 12:00:00")
	start := end.Add(-3 * time.Hour)
	c := mkContest(t, database, end, nil)
	cp := mkContestProblem(t, database, c, 100)
	user := mkUser(t, database, false, false)
	part := join(t, database, c, user, start, 0)
	contestSub(t, database, part, cp, 50, "AC", start.Add(time.Minute)) // problem worth 50, contest 100
	rate(t, database, part, 1, 1500, end)
	require.Equal(t, 1, valueOf(t, database, user.ID, "clean_sweep"))
	require.Equal(t, 1, valueOf(t, database, user.ID, "first_to_solve"))
}
