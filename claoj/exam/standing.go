package exam

import (
	"slices"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// standingLimit bounds the work for a popular exam: only its newest attempts count.
const standingLimit = 500

// AttemptShare is the part of the maximum score that an attempt earned, 0 to 1.
// The maximum is each attempt's own, as the exam may have changed in between.
type AttemptShare struct {
	ID    uint    `json:"id"`
	Share float64 `json:"share"`
}

func share(r Result) float64 {
	if r.MaxScore <= 0 {
		return 0
	}
	return r.Score / r.MaxScore
}

// Standing says how an attempt did next to the others.
type Standing struct {
	HigherThan int `json:"higher_than"` // percent of the others with a lower score, rounded down
	Attempts   int `json:"attempts"`    // how many others
}

// Shares are the results of everyone's ended attempts at a day of an exam,
// without those that submitted nothing that counts or still wait for a result.
func Shares(db *gorm.DB, examID uint, day int, now time.Time) ([]AttemptShare, error) {
	var attempts []models.ExamAttempt
	err := db.Where("exam_id = ? AND day = ? AND ends_at <= ?", examID, day, now).Order("id DESC").Limit(standingLimit).Find(&attempts).Error
	if err == nil {
		err = LoadAttemptProblems(db, attempts)
	}
	if err != nil || len(attempts) == 0 {
		return []AttemptShare{}, err
	}
	ids := make([]uint, len(attempts))
	problems := []uint{}
	for i, a := range attempts {
		ids[i] = a.ID
		for _, p := range a.Problems {
			problems = append(problems, p.ProblemID)
		}
	}
	slices.Sort(problems)
	var subs []attemptSubmission
	if err := db.Table("exam_attempt a").Select("a.id AS attempt_id, "+submissionColumns).
		Joins("JOIN judge_submission s ON s.user_id = a.user_id AND s.date >= a.started_at AND s.date < a.ends_at").
		Joins("JOIN judge_problem p ON p.id = s.problem_id").
		Where("a.id IN ? AND s.problem_id IN ?", ids, slices.Compact(problems)).
		Order("s.date, s.id").Scan(&subs).Error; err != nil {
		return nil, err
	}
	byAttempt := map[uint]map[uint][]attemptSubmission{}
	for _, s := range subs {
		if byAttempt[s.AttemptID] == nil {
			byAttempt[s.AttemptID] = map[uint][]attemptSubmission{}
		}
		byAttempt[s.AttemptID][s.ProblemID] = append(byAttempt[s.AttemptID][s.ProblemID], s)
	}
	out := []AttemptShare{}
	for _, a := range attempts {
		if r := result(a, byAttempt[a.ID]); r.submitted() && !r.Pending {
			out = append(out, AttemptShare{a.ID, share(r)})
		}
	}
	return out, nil
}

func (r Result) submitted() bool {
	return slices.ContainsFunc(r.Problems, func(p ProblemResult) bool { return p.Submissions > 0 })
}

// Stand compares an attempt with the others in shares; nil without a result of
// its own, or without others.
func Stand(attemptID uint, r Result, shares []AttemptShare) *Standing {
	if r.Pending || !r.submitted() {
		return nil
	}
	mine, lower, others := share(r), 0, 0
	for _, s := range shares {
		if s.ID == attemptID {
			continue
		}
		others++
		if s.Share < mine {
			lower++
		}
	}
	if others == 0 {
		return nil
	}
	return &Standing{HigherThan: 100 * lower / others, Attempts: others}
}
