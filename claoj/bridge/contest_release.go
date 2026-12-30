package bridge

import (
	"errors"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// ============================================================
// CONTESTS WITH DELAYED RESULTS
//
// They hold results the way mock exams do (exam_release.go); the held row names
// the participation instead of the attempt. Nothing is computed for a
// participation before its release, so a scoreboard has nothing to hide. The
// rows of one participation are claimed and finished together.
// ============================================================

// settledStatuses have no result that a release would have to make.
var settledStatuses = []string{"CE", "IE", "AB", "D"}

// heldByContest are the rows of held submissions that no running exam holds as well.
func heldByContest(now time.Time) *gorm.DB {
	return db.DB.Table("exam_held_submission h").
		Joins("JOIN judge_submission s ON s.id = h.submission_id").
		Where("h.participation_id <> 0 AND NOT EXISTS (SELECT 1 FROM exam_attempt a WHERE a.id = h.attempt_id AND a.ends_at > ?)", now)
}

// dueParticipations are those whose results may come out and that have some.
// The time is worked out here every time, so moving a contest's end moves it.
func dueParticipations(now time.Time) ([]uint, error) {
	var ids []uint
	if err := heldByContest(now).
		Where("((h.judged = ? AND s.status = ?) OR s.status IN ?)", true, models.StatusSubmitted, settledStatuses).
		Distinct().Pluck("h.participation_id", &ids).Error; err != nil || len(ids) == 0 {
		return nil, err
	}
	var parts []models.ContestParticipation
	if err := db.DB.Preload("Contest").Where("id IN ?", ids).Find(&parts).Error; err != nil {
		return nil, err
	}
	var states []models.ContestParticipationState
	if err := db.DB.Where("participation_id IN ?", ids).Find(&states).Error; err != nil {
		return nil, err
	}
	stateOf := make(map[uint]models.ContestParticipationState, len(states))
	for _, s := range states {
		stateOf[s.ParticipationID] = s
	}
	waiting := map[uint]bool{}
	for i := range parts {
		waiting[parts[i].ID] = now.Before(auth.ResultsDue(&parts[i].Contest, &parts[i], stateOf[parts[i].ID]))
	}
	due := ids[:0]
	for _, id := range ids {
		if !waiting[id] { // a participation that is gone waits for nothing
			due = append(due, id)
		}
	}
	return due, nil
}

// releaseParticipation claims the held submissions of a participation and
// finishes them one by one.
func releaseParticipation(id uint, now time.Time) (done []releasedSubmission, err error) {
	claimed := time.Now()
	rows := func() *gorm.DB {
		return db.DB.Model(&models.ExamHeldSubmission{}).Where("participation_id = ?", id)
	}
	claim := rows().Where("releasing_at IS NULL OR releasing_at < ?", claimed.Add(-releaseTimeout)).UpdateColumn("releasing_at", claimed)
	if claim.Error != nil || claim.RowsAffected == 0 {
		return nil, claim.Error
	}
	defer func() { err = errors.Join(err, rows().UpdateColumn("releasing_at", nil).Error) }()

	var settled []uint
	if err := heldByContest(now).Where("h.participation_id = ? AND s.status IN ?", id, settledStatuses).
		Pluck("s.id", &settled).Error; err != nil {
		return nil, err
	}
	if len(settled) > 0 {
		if err := dropHold(settled...); err != nil {
			return nil, err
		}
	}
	var subs []releasedSubmission
	if err := heldByContest(now).Where("h.participation_id = ? AND h.judged = ? AND s.status = ?", id, true, models.StatusSubmitted).
		Select("s.id, s.user_id, s.problem_id").Order("s.id").Scan(&subs).Error; err != nil {
		return nil, err
	}
	return finishHeld(subs)
}

// finishHeld finishes submissions and lets go of them. One that fails stays held
// for the next round; the others go on.
func finishHeld(subs []releasedSubmission) (done []releasedSubmission, err error) {
	for _, s := range subs {
		one := finishGrading(s.ID, true)
		if one == nil {
			one = dropHold(s.ID)
		}
		if one != nil {
			err = errors.Join(err, one)
			continue
		}
		done = append(done, s)
	}
	return done, err
}
