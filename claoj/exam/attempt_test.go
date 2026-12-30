package exam

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var t0 = time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)

func attemptDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Problem{}, &models.Submission{}, &models.ExamAttempt{}, &models.ExamAttemptProblem{}))
	for id, partial := range map[uint]bool{1: true, 2: false} {
		p := models.Problem{ID: id, Code: string(rune('a' + id)), Partial: partial}
		require.NoError(t, db.Omit(clause.Associations).Create(&p).Error)
		require.NoError(t, db.Model(&p).UpdateColumn("partial", partial).Error)
	}
	return db
}

func submit(t *testing.T, db *gorm.DB, problem uint, minute float64, status, result string, points float64) {
	s := models.Submission{UserID: 9, ProblemID: problem, Date: t0.Add(time.Duration(minute * float64(time.Minute))), Status: status, CasePoints: points, CaseTotal: 10}
	if result != "" {
		s.Result = &result
	}
	require.NoError(t, db.Omit(clause.Associations).Create(&s).Error)
}

func attempt(mode string, max1, max2 float64) models.ExamAttempt {
	return models.ExamAttempt{UserID: 9, Mode: mode, StartedAt: t0, EndsAt: t0.Add(time.Hour),
		Problems: []models.ExamAttemptProblem{{ProblemID: 1, MaxScore: max1}, {ProblemID: 2, MaxScore: max2}}}
}

func results(t *testing.T, db *gorm.DB, a models.ExamAttempt) Result {
	out, err := Results(db, 9, []models.ExamAttempt{a})
	require.NoError(t, err)
	return out[0]
}

func TestResultsLastOrBest(t *testing.T) {
	db := attemptDB(t)
	submit(t, db, 1, -0.01, "D", "AC", 10) // before the start
	submit(t, db, 1, 0, "D", "WA", 3)
	submit(t, db, 1, 20, "D", "WA", 7)
	submit(t, db, 1, 25, "D", "WA", 7)
	submit(t, db, 1, 30, "D", "WA", 5)
	submit(t, db, 1, 40, "CE", "CE", 0)
	submit(t, db, 1, 41, "AB", "AB", 0)
	submit(t, db, 1, 42, "IE", "IE", 0)
	submit(t, db, 1, 60, "D", "AC", 10) // at the end: too late
	submit(t, db, 2, 10, "D", "WA", 9)  // no partial points

	last := results(t, db, attempt("exam", 7, 6))
	require.Equal(t, 3.5, last.Problems[0].Score, "the last one that was judged")
	require.Equal(t, 4, last.Problems[0].Submissions)
	require.Equal(t, 30*time.Minute, last.Problems[0].At.Sub(t0))
	require.Equal(t, 0.0, last.Problems[1].Score)
	require.Equal(t, 1, last.Problems[1].Submissions)
	require.Equal(t, 3.5, last.Score)
	require.Equal(t, 13.0, last.MaxScore)
	require.False(t, last.Pending)

	best := results(t, db, attempt("practice", 7, 6))
	require.Equal(t, 4.9, best.Problems[0].Score)
	require.Equal(t, 20*time.Minute, best.Problems[0].At.Sub(t0), "the earliest of equals")
}

func TestResultsPending(t *testing.T) {
	for _, status := range []string{"QU", "P", "G", "SB"} {
		db := attemptDB(t)
		submit(t, db, 1, 5, status, "", 0)
		require.True(t, results(t, db, attempt("exam", 7, 6)).Pending, status)
		submit(t, db, 1, 6, "D", "AC", 10)
		require.False(t, results(t, db, attempt("exam", 7, 6)).Pending, "a later one decides")
		require.True(t, results(t, db, attempt("practice", 7, 6)).Pending)
	}
	r := results(t, attemptDB(t), attempt("exam", 7, 6))
	require.False(t, r.Pending)
	require.Equal(t, 0.0, r.Score, "nothing submitted")
}

func TestRunning(t *testing.T) {
	db := attemptDB(t)
	a := attempt("exam", 7, 6)
	require.NoError(t, db.Create(&a).Error)
	for i := range a.Problems {
		a.Problems[i].AttemptID, a.Problems[i].Position = a.ID, 2-i
	}
	require.NoError(t, db.Create(&a.Problems).Error)
	got, err := Running(db, 9, t0.Add(59*time.Minute))
	require.NoError(t, err)
	require.Equal(t, uint(2), got.Problems[0].ProblemID, "in order")
	for _, c := range []struct {
		user uint
		at   time.Duration
	}{{9, time.Hour}, {8, time.Minute}} {
		got, err = Running(db, c.user, t0.Add(c.at))
		require.NoError(t, err)
		require.Nil(t, got)
	}
}

func TestBest(t *testing.T) {
	attempts := []models.ExamAttempt{}
	for _, minutes := range []int{60, 50, 40, 30} {
		attempts = append(attempts, models.ExamAttempt{StartedAt: t0, EndsAt: t0.Add(time.Duration(minutes) * time.Minute)})
	}
	scores := []Result{{Score: 5}, {Score: 8}, {Score: 8}, {Score: 9, Pending: true}}
	require.Equal(t, 2, Best(attempts, scores, 0), "the shorter of equals, pending ones left out")
	require.Equal(t, -1, Best(attempts, scores, 1))
}

func TestCompare(t *testing.T) {
	two, three := 2, 3
	score := func(x float64) *float64 { return &x }
	cutoffs := []models.ExamCutoff{{Name: "Nhất", Score: 12}, {Name: "Nhì", Score: 9.5}}
	e := models.Exam{OriginalCount: &two, Cutoffs: cutoffs}
	problems := []models.ExamProblem{{ProblemID: 1, MaxScore: score(7)}, {ProblemID: 2, MaxScore: score(6)}}
	one := []models.ExamAttempt{attempt("exam", 7, 6)}
	reached := func(c *Comparison) string {
		if c.Reached == nil {
			return ""
		}
		return *c.Reached
	}
	for total, want := range map[float64]string{13: "Nhất", 12: "Nhất", 11.99: "Nhì", 9.5: "Nhì", 9.49: ""} {
		c := Compare(e, problems, one, []Result{{Score: total}})
		require.True(t, c.Comparable)
		require.Equal(t, total, *c.Score)
		require.Equal(t, want, reached(c), total)
	}
	require.Nil(t, Compare(models.Exam{OriginalCount: &two}, problems, one, []Result{{}}), "no cutoffs")

	for name, c := range map[string]*Comparison{
		"incomplete":     Compare(models.Exam{OriginalCount: &three, Cutoffs: cutoffs}, problems, one, []Result{{Score: 13}}),
		"unknown number": Compare(models.Exam{Cutoffs: cutoffs}, problems, one, []Result{{Score: 13}}),
		"no scores":      Compare(e, []models.ExamProblem{{ProblemID: 1}, {ProblemID: 2}}, one, []Result{{Score: 13}}),
		"score changed":  Compare(e, []models.ExamProblem{{ProblemID: 1, MaxScore: score(8)}, problems[1]}, one, []Result{{Score: 13}}),
	} {
		require.False(t, c.Comparable, name)
		require.Nil(t, c.Reached, name)
		require.Nil(t, c.Score, name)
	}

	problems[0].Day, problems[1].Day = 1, 2
	day := func(d int, problem uint, maxScore float64) models.ExamAttempt {
		return models.ExamAttempt{Day: d, StartedAt: t0, EndsAt: t0, Problems: []models.ExamAttemptProblem{{ProblemID: problem, MaxScore: maxScore}}}
	}
	first := []models.ExamAttempt{day(1, 1, 7), day(1, 1, 7)}
	c := Compare(e, problems, first, []Result{{Score: 4}, {Score: 6}})
	require.True(t, c.Comparable)
	require.Equal(t, []int{2}, c.MissingDays)
	require.Nil(t, c.Score)
	c = Compare(e, problems, first[:1], []Result{{Pending: true}})
	require.Equal(t, []int{2}, c.MissingDays, "day 1 is done, only not judged")
	require.Nil(t, c.Score)
	c = Compare(e, problems, append(first, day(2, 2, 6)), []Result{{Score: 4}, {Score: 6}, {Score: 3.5}})
	require.Equal(t, 9.5, *c.Score, "the best of each day")
	require.Equal(t, "Nhì", reached(c))
}
