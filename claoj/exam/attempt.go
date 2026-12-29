package exam

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// DefaultMaxScore is a problem's maximum score when the exam gives none.
const DefaultMaxScore = 100

// Running is the student's attempt that has begun and not ended, nil without one.
func Running(db *gorm.DB, profileID uint, now time.Time) (*models.ExamAttempt, error) {
	var found []models.ExamAttempt
	if err := db.Where("user_id = ? AND ends_at > ?", profileID, now).Limit(1).Find(&found).Error; err != nil || len(found) == 0 {
		return nil, err
	}
	err := LoadAttemptProblems(db, found)
	return &found[0], err
}

// LoadAttemptProblems fills Problems of every attempt.
func LoadAttemptProblems(db *gorm.DB, attempts []models.ExamAttempt) error {
	if len(attempts) == 0 {
		return nil
	}
	at := map[uint]int{}
	ids := make([]uint, len(attempts))
	for i, a := range attempts {
		at[a.ID], ids[i] = i, a.ID
	}
	var rows []models.ExamAttemptProblem
	if err := db.Where("attempt_id IN ?", ids).Order("attempt_id, position").Find(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		a := &attempts[at[r.AttemptID]]
		a.Problems = append(a.Problems, r)
	}
	return nil
}

// ProblemResult is how a problem of an attempt went.
type ProblemResult struct {
	models.ExamAttemptProblem
	Score        float64
	Pending      bool // a submission that decides the score has no result yet
	Submissions  int
	SubmissionID uint      // the one that counts; the last one while pending
	At           time.Time // when that one was made
	// Everything submitted in the attempt, oldest first, compile errors too.
	SubmissionIDs []uint
}

// Result is how an attempt went. Score means nothing while Pending.
type Result struct {
	Problems        []ProblemResult
	Score, MaxScore float64
	Pending         bool
}

type attemptSubmission struct {
	ID, ProblemID         uint
	AttemptID             uint // only set by Shares
	Date                  time.Time
	Status                string
	Result                *string
	CasePoints, CaseTotal float64
	Partial               bool
}

// submissionColumns fill an attemptSubmission from judge_submission s and judge_problem p.
const submissionColumns = "s.id, s.problem_id, s.date, s.status, s.result, s.case_points, s.case_total, p.partial"

func (s attemptSubmission) pending() bool {
	return slices.Contains([]string{"QU", "P", "G", models.StatusSubmitted}, s.Status)
}

// counts leaves out what could not be judged: compile and internal errors, aborts.
func (s attemptSubmission) counts() bool {
	return s.pending() || (s.Result != nil && !slices.Contains([]string{"CE", "IE", "AB"}, *s.Result))
}

func (s attemptSubmission) score(maxScore float64) float64 {
	if s.CaseTotal <= 0 || (!s.Partial && s.CasePoints < s.CaseTotal) {
		return 0
	}
	return round2(maxScore * s.CasePoints / s.CaseTotal)
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// Results works out the results of one student's attempts, whose Problems are
// loaded: the last submission of each problem counts in exam mode, the best
// (the earliest of equals) in practice mode.
func Results(db *gorm.DB, profileID uint, attempts []models.ExamAttempt) ([]Result, error) {
	out := make([]Result, len(attempts))
	if len(attempts) == 0 {
		return out, nil
	}
	from, to := attempts[0].StartedAt, attempts[0].EndsAt
	ids := []uint{}
	for _, a := range attempts {
		if a.StartedAt.Before(from) {
			from = a.StartedAt
		}
		if a.EndsAt.After(to) {
			to = a.EndsAt
		}
		for _, p := range a.Problems {
			ids = append(ids, p.ProblemID)
		}
	}
	slices.Sort(ids)
	var subs []attemptSubmission
	if err := db.Table("judge_submission s").
		Select(submissionColumns).
		Joins("JOIN judge_problem p ON p.id = s.problem_id").
		Where("s.user_id = ? AND s.problem_id IN ? AND s.date >= ? AND s.date < ?", profileID, slices.Compact(ids), from, to).
		Order("s.date, s.id").Scan(&subs).Error; err != nil {
		return nil, err
	}
	byProblem := map[uint][]attemptSubmission{}
	for _, s := range subs {
		byProblem[s.ProblemID] = append(byProblem[s.ProblemID], s)
	}
	for i, a := range attempts {
		out[i] = result(a, byProblem)
	}
	return out, nil
}

// result adds up an attempt from its student's submissions by problem, in order of time.
func result(a models.ExamAttempt, byProblem map[uint][]attemptSubmission) Result {
	var out Result
	for _, p := range a.Problems {
		r := problemResult(a, p, byProblem[p.ProblemID])
		out.Problems = append(out.Problems, r)
		out.Score += r.Score
		out.MaxScore += r.MaxScore
		out.Pending = out.Pending || r.Pending
	}
	out.Score, out.MaxScore = round2(out.Score), round2(out.MaxScore)
	return out
}

func problemResult(a models.ExamAttempt, p models.ExamAttemptProblem, subs []attemptSubmission) ProblemResult {
	r := ProblemResult{ExamAttemptProblem: p}
	for _, s := range subs {
		if s.Date.Before(a.StartedAt) || !s.Date.Before(a.EndsAt) {
			continue
		}
		r.SubmissionIDs = append(r.SubmissionIDs, s.ID)
		if !s.counts() {
			continue
		}
		r.Submissions++
		score := 0.0
		if !s.pending() {
			score = s.score(p.MaxScore)
		}
		if a.Mode == models.ExamModeExam {
			r.Pending = s.pending()
		} else {
			r.Pending = r.Pending || s.pending()
			if r.SubmissionID != 0 && score <= r.Score {
				continue
			}
		}
		r.Score, r.SubmissionID, r.At = score, s.ID, s.Date
	}
	return r
}

// Best is the index of the best attempt of a day, -1 when none has a result:
// the highest score, then the shortest time.
func Best(attempts []models.ExamAttempt, results []Result, day int) int {
	best := -1
	for i, a := range attempts {
		if a.Day != day || results[i].Pending {
			continue
		}
		if best < 0 || cmp.Or(cmp.Compare(results[i].Score, results[best].Score),
			cmp.Compare(Length(attempts[best]), Length(a))) > 0 {
			best = i
		}
	}
	return best
}

// Length is how long an ended attempt took.
func Length(a models.ExamAttempt) time.Duration { return a.EndsAt.Sub(a.StartedAt) }

// Comparison sets attempts at an exam against its cutoffs.
type Comparison struct {
	Cutoffs []models.ExamCutoff `json:"cutoffs"`
	// Comparable is false when the scores cannot be set against the real ones:
	// problems or maximum scores are missing, or the exam has changed since.
	Comparable  bool     `json:"comparable"`
	Score       *float64 `json:"score"` // the best of each day added up, nil until every day has one
	MissingDays []int    `json:"missing_days"`
	Reached     *string  `json:"reached"`
}

// Compare is nil for an exam without cutoffs. problems are those the exam has
// now, in order.
func Compare(e models.Exam, problems []models.ExamProblem, attempts []models.ExamAttempt, results []Result) *Comparison {
	if len(e.Cutoffs) == 0 {
		return nil
	}
	out := &Comparison{Cutoffs: e.Cutoffs, MissingDays: []int{}}
	if e.OriginalCount == nil || *e.OriginalCount != len(problems) {
		return out
	}
	days := map[int]map[uint]float64{}
	for _, p := range problems {
		if p.MaxScore == nil {
			return out
		}
		if days[p.Day] == nil {
			days[p.Day] = map[uint]float64{}
		}
		days[p.Day][p.ProblemID] = *p.MaxScore
	}
	unchanged := func(a models.ExamAttempt) bool {
		now := days[a.Day]
		return len(now) == len(a.Problems) && !slices.ContainsFunc(a.Problems, func(p models.ExamAttemptProblem) bool {
			score, ok := now[p.ProblemID]
			return !ok || score != p.MaxScore
		})
	}
	var kept []models.ExamAttempt
	var keptResults []Result
	for i, a := range attempts {
		if unchanged(a) {
			kept, keptResults = append(kept, a), append(keptResults, results[i])
		}
	}
	out.Comparable = len(kept) > 0 || len(attempts) == 0
	total, judging := 0.0, false
	for day := range days {
		if best := Best(kept, keptResults, day); best >= 0 {
			total += keptResults[best].Score
		} else if slices.ContainsFunc(kept, func(a models.ExamAttempt) bool { return a.Day == day }) {
			judging = true
		} else {
			out.MissingDays = append(out.MissingDays, day)
		}
	}
	slices.Sort(out.MissingDays)
	if judging || len(out.MissingDays) > 0 {
		return out
	}
	total = round2(total)
	out.Score = &total
	for _, c := range e.Cutoffs {
		if total >= c.Score {
			out.Reached = &c.Name
			break
		}
	}
	return out
}
