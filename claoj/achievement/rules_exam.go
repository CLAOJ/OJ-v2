package achievement

import (
	"log"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// The mock exam badges: exams finished in either mode, and in exam mode alone.
const (
	ExamTakerKey  = "exam_taker"
	ExamStrictKey = "exam_strict"
)

// minExamTime is how long an attempt must have lasted to count. The website
// warns about it before an early finish (MIN_COUNTED_MINUTES).
const minExamTime = 30 * time.Minute

// examsFinishedSQL counts exams, not attempts, so sitting one again adds
// nothing. An attempt needs a submission that scored; one still held back has
// no points here.
const examsFinishedSQL = `
SELECT COUNT(DISTINCT a.exam_id) FROM exam_attempt a
WHERE a.id IN ?
  AND EXISTS (
    SELECT 1 FROM exam_attempt_problem ep
    JOIN judge_submission s ON s.problem_id = ep.problem_id
    JOIN judge_problem p ON p.id = ep.problem_id
    WHERE ep.attempt_id = a.id AND s.user_id = a.user_id
      AND s.date >= a.started_at AND s.date < a.ends_at
      AND s.is_archived = 0 AND s.result IS NOT NULL
      AND s.case_points > 0 AND (p.partial = 1 OR s.case_points >= s.case_total))`

func examsFinished(modes ...string) func(*gorm.DB, uint, models.Achievement, bool) (int, error) {
	return func(db *gorm.DB, profileID uint, _ models.Achievement, _ bool) (int, error) {
		var attempts []models.ExamAttempt
		if err := db.Select("id, started_at, ends_at").Where("user_id = ? AND ends_at <= ? AND mode IN ?", profileID, time.Now(), modes).
			Find(&attempts).Error; err != nil {
			return 0, err
		}
		var ids []uint
		for _, a := range attempts {
			if a.EndsAt.Sub(a.StartedAt) >= minExamTime {
				ids = append(ids, a.ID)
			}
		}
		if len(ids) == 0 {
			return 0, nil
		}
		return scanInt(db, db.Raw(examsFinishedSQL, ids))
	}
}

// lateResults is how long after its end an attempt is still looked at, for
// submissions that a busy judge finished late.
const lateResults = time.Hour

// checkEndedExams is for attempts that nobody finished: their time ran out.
func checkEndedExams(db *gorm.DB, now, lastRun time.Time) error {
	var ids []uint
	if err := db.Model(&models.ExamAttempt{}).Where("ends_at > ? AND ends_at <= ?", lastRun.Add(-lateResults), now).
		Distinct().Pluck("user_id", &ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := Check(db, id, EventExam{ProfileID: id}, true); err != nil {
			log.Printf("achievement: exams of profile %d: %v", id, err)
		}
	}
	return nil
}
