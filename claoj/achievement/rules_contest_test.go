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
		contestSub(t, database, part, small, smallPoints, "WA", at)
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
