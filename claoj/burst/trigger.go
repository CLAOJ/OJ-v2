package burst

import (
	"log"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Enqueue is set from main to jobs.EnqueueBurstScore: this package cannot
// import jobs (jobs imports burst for the scoring task).
var Enqueue func(profileID uint, at time.Time) error

// FirstAC is one problem's earliest practice AC in a window.
type FirstAC struct {
	SubmissionID uint
	ProblemID    uint
	Date         time.Time
}

// FirstACsInWindow lists the problems whose earliest non-archived practice AC
// by the user falls in (end-window, end].
func FirstACsInWindow(db *gorm.DB, profileID uint, end time.Time, window time.Duration) ([]FirstAC, error) {
	var rows []FirstAC
	err := db.Raw(`
SELECT s.id AS submission_id, s.problem_id, s.date
FROM judge_submission s
WHERE s.user_id = ? AND s.result = 'AC' AND s.is_archived = 0
  AND s.date > ? AND s.date <= ?
  AND NOT EXISTS (
    SELECT 1 FROM judge_contestsubmission lcs
    JOIN judge_contestparticipation lcp ON lcp.id = lcs.participation_id
    WHERE lcs.submission_id = s.id AND lcp.virtual = 0)
  AND NOT EXISTS (
    SELECT 1 FROM judge_submission e
    WHERE e.user_id = s.user_id AND e.problem_id = s.problem_id
      AND e.result = 'AC' AND e.is_archived = 0
      AND (e.date < s.date OR (e.date = s.date AND e.id < s.id))
      AND NOT EXISTS (
        SELECT 1 FROM judge_contestsubmission ecs
        JOIN judge_contestparticipation ecp ON ecp.id = ecs.participation_id
        WHERE ecs.submission_id = e.id AND ecp.virtual = 0))
ORDER BY s.date ASC, s.id ASC`, profileID, end.Add(-window), end).Scan(&rows).Error
	return rows, err
}

// MaybeEnqueue opens a burst score task when a practice AC completes a burst.
// It runs on every AC, so every failure is logged and swallowed.
func MaybeEnqueue(db *gorm.DB, sub *models.Submission, now time.Time) {
	if sub.Result == nil || *sub.Result != "AC" || sub.IsArchived || sub.RejudgedDate != nil {
		return
	}
	practice, err := isPractice(db, sub.ID)
	if err != nil {
		log.Printf("burst: practice check for submission %d: %v", sub.ID, err)
		return
	}
	if !practice {
		return
	}
	firsts, err := FirstACsInWindow(db, sub.UserID, now, Window())
	if err != nil {
		log.Printf("burst: window count for profile %d: %v", sub.UserID, err)
		return
	}
	if len(firsts) < MinProblems() || Enqueue == nil {
		return
	}
	if err := Enqueue(sub.UserID, now); err != nil {
		log.Printf("burst: enqueue score for profile %d: %v", sub.UserID, err)
	}
}

func isPractice(db *gorm.DB, submissionID uint) (bool, error) {
	var live int64
	err := db.Table("judge_contestsubmission cs").
		Joins("JOIN judge_contestparticipation cp ON cp.id = cs.participation_id").
		Where("cs.submission_id = ? AND cp.virtual = 0", submissionID).Count(&live).Error
	return live == 0, err
}
