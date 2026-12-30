package bridge

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/burst"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// holdSubmission puts submission 7 in an exam mode attempt that ends at end.
func holdSubmission(t *testing.T, subID uint, end time.Time) {
	t.Helper()
	a := models.ExamAttempt{ID: 3, UserID: 1, ExamID: 1, ExamName: "E", Mode: "exam", Minutes: 60, StartedAt: end.Add(-time.Hour), EndsAt: end}
	require.NoError(t, db.DB.Where("id = 3").FirstOrCreate(&a).Error)
	require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: subID, AttemptID: 3}).Error)
}

func grade(t *testing.T, subID uint, statuses ...int) {
	t.Helper()
	r := newEventRouter()
	send := func(p Packet) {
		p["submission-id"] = subID
		require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", p))
		require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", p), "every packet may come twice")
	}
	send(Packet{"name": "submission-acknowledged"})
	send(Packet{"name": "grading-begin"})
	for i, status := range statuses {
		points := 10
		if status != 0 {
			points = 0
		}
		send(Packet{"name": "test-case-status", "cases": []interface{}{
			map[string]interface{}{"position": i + 1, "status": status, "time": 0.1, "memory": 1024, "points": points, "total-points": 10},
		}})
	}
	send(Packet{"name": "grading-end"})
}

// comparable is a submission without what differs between any two of them.
func comparable(t *testing.T, id uint) models.Submission {
	t.Helper()
	var s models.Submission
	require.NoError(t, db.DB.First(&s, id).Error)
	s.ID, s.Date, s.JudgedDate = 0, time.Time{}, nil
	return s
}

func addSubmission(t *testing.T, id uint) {
	t.Helper()
	queued := "QU"
	require.NoError(t, db.DB.Create(&models.Submission{ID: id, UserID: 1, ProblemID: 1, LanguageID: 1, Date: time.Now(), Status: "QU", Result: &queued}).Error)
}

func TestHeldResultsLookTheSame(t *testing.T) {
	setupEventDB(t)
	end := time.Now().Add(time.Hour)
	var before models.Profile
	require.NoError(t, db.DB.First(&before, 1).Error)
	var problem models.Problem
	require.NoError(t, db.DB.First(&problem, 1).Error)
	for id, statuses := range map[uint][]int{21: {0, 0}, 22: {1, 1}, 23: {4}} {
		addSubmission(t, id)
		holdSubmission(t, id, end)
		grade(t, id, statuses...)
	}
	require.NoError(t, ReleaseHeldResults(time.Now()))
	right := comparable(t, 21)
	require.Equal(t, right, comparable(t, 22))
	require.Equal(t, right, comparable(t, 23))
	require.Equal(t, models.StatusSubmitted, right.Status)
	require.Nil(t, right.Result)
	require.Nil(t, right.Points)
	require.Equal(t, 0.0, right.CasePoints)

	var after models.Profile
	require.NoError(t, db.DB.First(&after, 1).Error)
	require.Equal(t, before, after, "points and solved count")
	var problemAfter models.Problem
	require.NoError(t, db.DB.First(&problemAfter, 1).Error)
	require.Equal(t, problem.AcRate, problemAfter.AcRate)
	var streaks int64
	require.NoError(t, db.DB.Model(&models.UserStreak{}).Count(&streaks).Error)
	require.Zero(t, streaks)
}

func TestReleaseEqualsOrdinaryGrading(t *testing.T) {
	outcome := func(held bool) (models.Submission, models.Profile, models.Problem, models.UserStreak) {
		setupEventDB(t)
		if held {
			holdSubmission(t, 7, time.Now().Add(-time.Second))
		}
		grade(t, 7, 0, 0)
		if held {
			require.Equal(t, models.StatusSubmitted, loadSub(t).Status, "only the release finishes it")
			var wg sync.WaitGroup
			for range 2 { // two replicas
				wg.Add(1)
				go func() { defer wg.Done(); _ = ReleaseHeldResults(time.Now()) }()
			}
			wg.Wait()
			var left int64
			require.NoError(t, db.DB.Model(&models.ExamHeldSubmission{}).Count(&left).Error)
			require.Zero(t, left)
		}
		var p models.Profile
		require.NoError(t, db.DB.First(&p, 1).Error)
		var problem models.Problem
		require.NoError(t, db.DB.First(&problem, 1).Error)
		var streak models.UserStreak
		require.NoError(t, db.DB.Find(&streak).Error)
		streak.UpdatedAt = time.Time{}
		return comparable(t, 7), p, problem, streak
	}
	s1, p1, q1, k1 := outcome(false)
	s2, p2, q2, k2 := outcome(true)
	require.Equal(t, "AC", *s2.Result)
	// The live progress counter is not kept for a held one.
	s1.CurrentTestcase, s2.CurrentTestcase = 0, 0
	require.Equal(t, s1, s2)
	require.Equal(t, p1.PerformancePoints, p2.PerformancePoints)
	require.Equal(t, p1.ProblemCount, p2.ProblemCount)
	require.Equal(t, q1.UserCount, q2.UserCount)
	require.Equal(t, q1.AcRate, q2.AcRate)
	require.Equal(t, k1, k2)
}

func TestReleaseWaitsForTheJudge(t *testing.T) {
	setupEventDB(t)
	holdSubmission(t, 7, time.Now().Add(-time.Second))
	r := newEventRouter()
	send := func(p Packet) {
		p["submission-id"] = 7
		require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", p))
	}
	release := func() string {
		require.NoError(t, ReleaseHeldResults(time.Now()))
		return loadSub(t).Status
	}
	send(Packet{"name": "grading-begin"})
	send(acceptedCases())
	require.Equal(t, models.StatusSubmitted, release(), "still judging")
	send(Packet{"name": "grading-end"})
	// A rejudge: the old test cases are gone and the new ones not there yet.
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("status", "QU").Error)
	require.NoError(t, db.DB.Where("submission_id = 7").Delete(&models.SubmissionTestCase{}).Error)
	require.Equal(t, "QU", release())
	send(Packet{"name": "grading-begin"})
	require.Equal(t, models.StatusSubmitted, release(), "the first judging does not count any more")
	send(acceptedCases())
	send(Packet{"name": "grading-end"})
	require.Equal(t, "D", release())
	require.Equal(t, "AC", *loadSub(t).Result)

	// Released: from now on an ordinary submission.
	send(Packet{"name": "grading-begin"})
	require.Equal(t, "G", loadSub(t).Status)
}

func TestReleaseTakesOverFromADeadReplica(t *testing.T) {
	setupEventDB(t)
	holdSubmission(t, 7, time.Now().Add(-time.Minute))
	grade(t, 7, 0)
	claim := func(ago time.Duration) {
		require.NoError(t, db.DB.Model(&models.ExamAttempt{}).Where("id = 3").Update("releasing_at", time.Now().Add(-ago)).Error)
		require.NoError(t, ReleaseHeldResults(time.Now()))
	}
	claim(time.Minute)
	require.Equal(t, models.StatusSubmitted, loadSub(t).Status)
	claim(3 * time.Minute)
	require.Equal(t, "D", loadSub(t).Status)
}

func shownCases(t *testing.T) (n int64) {
	t.Helper()
	require.NoError(t, db.DB.Model(&models.SubmissionTestCase{}).Where("submission_id = 7").Where(models.NotHeldSQL).Count(&n).Error)
	return n
}

func TestTestCasesStayHiddenWhateverHappens(t *testing.T) {
	for name, want := range map[string]string{"submission-acknowledged": "P", "compile-error": "CE", "internal-error": "IE", "submission-terminated": "AB"} {
		setupEventDB(t)
		end := time.Now().Add(time.Hour)
		holdSubmission(t, 7, end)
		grade(t, 7, 0, 1)
		send := func(p Packet) {
			p["submission-id"] = 7
			require.Equal(t, http.StatusNoContent, post(t, newEventRouter(), judgeName, "secret", p))
		}
		send(Packet{"name": name, "log": "x", "message": "x"})
		require.Equal(t, want, loadSub(t).Status)
		require.NoError(t, ReleaseHeldResults(time.Now()))
		require.Zero(t, shownCases(t), name)

		// Judged again, it is still held back.
		grade(t, 7, 0, 1)
		require.Equal(t, models.StatusSubmitted, loadSub(t).Status)
		require.Zero(t, shownCases(t), name)

		send(Packet{"name": name, "log": "x", "message": "x"})
		if name == "submission-acknowledged" {
			grade(t, 7, 0, 1)
			want = "D"
		}
		require.NoError(t, ReleaseHeldResults(end.Add(time.Second)))
		require.Equal(t, want, loadSub(t).Status)
		require.EqualValues(t, 2, shownCases(t), "open after the end")
	}
}

func TestReleaseDropsHoldsOfDeletedSubmissions(t *testing.T) {
	setupEventDB(t)
	holdSubmission(t, 99, time.Now().Add(time.Hour))
	require.NoError(t, ReleaseHeldResults(time.Now()))
	held, err := isHeld(99)
	require.NoError(t, err)
	require.False(t, held)
}

// A restriction that has ended since still covers what was solved under it.
func TestReleaseUsesTheRestrictionsOfTheSubmission(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserRestriction{}))
	made := time.Now().Add(-30 * time.Minute)
	ended := made.Add(time.Minute)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("date", made).Error)
	require.NoError(t, db.DB.Create(&models.UserRestriction{UserID: 1, Kind: "no_rewards", StartsAt: made.Add(-time.Hour), EndsAt: &ended, LiftedAt: &ended}).Error)
	holdSubmission(t, 7, time.Now().Add(-time.Second))
	grade(t, 7, 0)
	require.NoError(t, ReleaseHeldResults(time.Now()))
	s := loadSub(t)
	require.Equal(t, "AC", *s.Result)
	require.True(t, s.IsArchived)
}

// A row that outlived its release must not hide the test cases for good.
func TestReleaseDropsALeftoverHold(t *testing.T) {
	setupEventDB(t)
	grade(t, 7, 0)
	require.Equal(t, "D", loadSub(t).Status)
	holdSubmission(t, 7, time.Now().Add(-time.Second))
	require.Zero(t, shownCases(t))
	require.NoError(t, ReleaseHeldResults(time.Now()))
	require.EqualValues(t, 1, shownCases(t))
}

func TestReleaseIsDatedByTheSubmission(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserRestriction{}, &models.Achievement{}, &models.UserAchievement{}, &models.ProblemType{}))
	for _, key := range []string{"solver", "streak"} {
		require.NoError(t, db.DB.Create(&models.Achievement{Key: key, Builtin: true, Kind: "builtin", Active: true, Levels: "[1]"}).Error)
	}
	t.Setenv("BURST_MIN_PROBLEMS", "1")
	var burstAt time.Time
	before := burst.Enqueue
	burst.Enqueue = func(_ uint, at time.Time) error { burstAt = at; return nil }
	t.Cleanup(func() { burst.Enqueue = before })

	made := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Second)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("date", made).Error)
	holdSubmission(t, 7, time.Now().Add(-time.Second))
	grade(t, 7, 0)
	require.NoError(t, ReleaseHeldResults(time.Now()))

	var got []models.UserAchievement
	require.NoError(t, db.DB.Find(&got).Error)
	require.Len(t, got, 2, "solver and streak")
	for _, a := range got {
		require.True(t, a.UnlockedAt.Equal(made), a.UnlockedAt)
		require.True(t, a.LevelAt.Equal(made), a.LevelAt)
	}
	require.True(t, burstAt.Equal(made), burstAt)
}

// Solved at 23:50 and released after midnight, it counts for its own day.
func TestReleaseAfterMidnightKeepsTheStreak(t *testing.T) {
	setupEventDB(t)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("date", today.Add(-10*time.Minute)).Error)
	holdSubmission(t, 7, today)
	grade(t, 7, 0)
	require.NoError(t, ReleaseHeldResults(time.Now()))
	var streak models.UserStreak
	require.NoError(t, db.DB.First(&streak).Error)
	require.Equal(t, today.Add(-24*time.Hour).Format(time.DateOnly), streak.LastSolveDay.Format(time.DateOnly))
	require.Equal(t, 1, streak.Current)
}

func TestReleaseUnlocksTheExamAchievements(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Achievement{}, &models.UserAchievement{}, &models.ProblemType{}, &models.ExamAttemptProblem{}, &models.Notification{}))
	for _, key := range []string{"exam_taker", "exam_strict"} {
		require.NoError(t, db.DB.Create(&models.Achievement{Key: key, Builtin: true, Kind: "builtin", Active: true, Levels: "[1]"}).Error)
	}
	require.NoError(t, db.DB.Create(&models.ExamAttemptProblem{AttemptID: 3, ProblemID: 1, MaxScore: 100}).Error)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("date", time.Now().Add(-time.Minute)).Error)
	holdSubmission(t, 7, time.Now().Add(time.Minute))
	grade(t, 7, 0)
	unlocked := func() (n int64) {
		require.NoError(t, db.DB.Model(&models.UserAchievement{}).Count(&n).Error)
		return n
	}
	require.NoError(t, ReleaseHeldResults(time.Now()))
	require.Zero(t, unlocked(), "the attempt is running")

	require.NoError(t, db.DB.Model(&models.ExamAttempt{}).Where("id = 3").Update("ends_at", time.Now()).Error)
	require.NoError(t, ReleaseHeldResults(time.Now()))
	require.EqualValues(t, 2, unlocked())
}
