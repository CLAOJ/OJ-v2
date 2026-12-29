package bridge

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"gorm.io/gorm"
)

// ============================================================
// MOCK EXAMS: HELD RESULTS
//
// A submission of an attempt in exam mode has an ExamHeldSubmission row. From
// grading begin on, judge_submission then says SB ("submitted") without a
// result, and nothing changes in it until the attempt has ended: every page and
// count reads that row, so there is nothing to hide there. The test cases are
// stored as usual, and finishGrading makes the result from them; whoever shows
// test cases leaves out those of a submission with such a row (NotHeldSQL).
// The row stays until the attempt has ended whatever happens, so a rejudge
// after an internal error is hidden as well. Contests with delayed results use
// the same rows (contest_release.go).
// ============================================================

const (
	releaseWorkers = 8
	// releaseTimeout is when an attempt another replica was releasing is taken over.
	releaseTimeout = 2 * time.Minute
)

func isHeld(subID uint) (bool, error) {
	var n int64
	err := db.DB.Model(&models.ExamHeldSubmission{}).Where("submission_id = ?", subID).Count(&n).Error
	return n > 0, err
}

func dropHold(subIDs ...uint) error {
	return db.DB.Where("submission_id IN ?", subIDs).Delete(&models.ExamHeldSubmission{}).Error
}

// dropSettledHolds is for submissions of ended attempts that ended without a
// result to release, or are gone, or were released but kept their row (D).
func dropSettledHolds(now time.Time) error {
	var ids []uint
	if err := db.DB.Table("exam_held_submission h").
		Joins("LEFT JOIN exam_attempt a ON a.id = h.attempt_id").
		Joins("LEFT JOIN judge_submission s ON s.id = h.submission_id").
		Where("s.id IS NULL OR (h.participation_id = 0 AND s.status IN ? AND (a.id IS NULL OR a.ends_at <= ?))", settledStatuses, now).
		Limit(1000).Pluck("h.submission_id", &ids).Error; err != nil || len(ids) == 0 {
		return err
	}
	return dropHold(ids...)
}

// releaseReady is what may be released at a time. A submission sent for a
// rejudge is QU until its judge starts, and has no test cases then.
func releaseReady(now time.Time) *gorm.DB {
	return db.DB.Table("exam_held_submission h").
		Joins("JOIN exam_attempt a ON a.id = h.attempt_id").
		Joins("JOIN judge_submission s ON s.id = h.submission_id").
		Where("h.participation_id = 0 AND h.judged = ? AND a.ends_at <= ? AND s.status = ?", true, now, models.StatusSubmitted)
}

// ReleaseHeldResults finishes the held submissions of every ended attempt and of
// every contest participation whose results are due.
// Any number of replicas may run it at the same time.
func ReleaseHeldResults(now time.Time) error {
	if err := dropSettledHolds(now); err != nil {
		log.Printf("bridge: settled holds: %v", err)
	}
	var attempts []uint
	if err := releaseReady(now).Where("a.releasing_at IS NULL OR a.releasing_at < ?", now.Add(-releaseTimeout)).
		Distinct().Order("a.id").Pluck("a.id", &attempts).Error; err != nil {
		return err
	}
	participations, err := dueParticipations(now)
	if err != nil {
		return err
	}
	type group struct {
		name    string
		id      uint
		release func(id uint, now time.Time) ([]releasedSubmission, error)
	}
	var groups []group
	for _, id := range attempts {
		groups = append(groups, group{"attempt", id, releaseAttempt})
	}
	for _, id := range participations {
		groups = append(groups, group{"participation", id, releaseParticipation})
	}
	if len(groups) == 0 {
		return nil
	}
	work := make(chan group)
	var wg sync.WaitGroup
	var mu sync.Mutex
	users, problems := map[uint]bool{}, map[uint]bool{}
	for range min(releaseWorkers, len(groups)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for g := range work {
				jobs.Safely("bridge: release "+g.name, func() {
					released, err := g.release(g.id, now)
					if err != nil {
						log.Printf("bridge: release %s %d: %v", g.name, g.id, err)
					}
					mu.Lock()
					defer mu.Unlock()
					for _, s := range released {
						users[s.UserID], problems[s.ProblemID] = true, true
					}
				})
			}
		}()
	}
	for _, g := range groups {
		work <- g
	}
	close(work)
	wg.Wait()

	// Students who finish together share problems and organizations: a total
	// worked out while another result was being saved may lack it.
	for id := range problems {
		if err := scoring.UpdateProblemStats(db.DB, id); err != nil {
			log.Printf("bridge: release: problem %d stats: %v", id, err)
		}
	}
	profileIDs := make([]uint, 0, len(users))
	for id := range users {
		profileIDs = append(profileIDs, id)
	}
	recalcOrganizations(profileIDs...)
	return nil
}

type releasedSubmission struct{ ID, UserID, ProblemID uint }

// releaseAttempt claims an attempt and finishes its submissions one by one, as
// each of them recalculates the student's points.
func releaseAttempt(id uint, now time.Time) (done []releasedSubmission, err error) {
	claimed := time.Now() // a long round began well before
	claim := db.DB.Model(&models.ExamAttempt{}).
		Where("id = ? AND (releasing_at IS NULL OR releasing_at < ?)", id, claimed.Add(-releaseTimeout)).
		UpdateColumn("releasing_at", claimed)
	if claim.Error != nil || claim.RowsAffected == 0 {
		return nil, claim.Error
	}
	defer func() {
		err = errors.Join(err, db.DB.Model(&models.ExamAttempt{}).Where("id = ?", id).UpdateColumn("releasing_at", nil).Error)
	}()
	var subs []releasedSubmission
	if err := releaseReady(now).Where("a.id = ?", id).Select("s.id, s.user_id, s.problem_id").Order("s.id").Scan(&subs).Error; err != nil {
		return nil, err
	}
	done, err = finishHeld(subs)
	if len(done) > 0 {
		who := done[0].UserID
		if err := achievement.Check(db.DB, who, achievement.EventExam{ProfileID: who}, true); err != nil {
			log.Printf("bridge: release: achievements of profile %d: %v", who, err)
		}
	}
	return done, err
}

// RunExamReleaseLoop calls ReleaseHeldResults every interval until ctx is done.
func RunExamReleaseLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		jobs.Safely("bridge: held results", func() {
			if err := ReleaseHeldResults(time.Now()); err != nil {
				log.Printf("bridge: held results: %v", err)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
