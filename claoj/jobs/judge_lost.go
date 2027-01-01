package jobs

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

// lostAfter leaves a new submission alone while its submit request is still
// queueing it.
const lostAfter = 2 * time.Minute

// RequeueLostSubmissions queues every unfinished submission no judge task
// exists for any more: Redis was down at submit, lost its last second of
// writes in a crash, or the task was archived. Idempotent, so every backend
// replica may run it.
func RequeueLostSubmissions() error {
	var ids []uint
	if err := unfinished().Where("date < ?", time.Now().Add(-lostAfter)).
		Order("id").Pluck("id", &ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := requeueIfLost(id); err != nil {
			log.Printf("jobs: requeue submission %d: %v", id, err)
		}
	}
	return nil
}

func requeueIfLost(subID uint) error {
	id := judgeTaskID(subID)
	for _, queue := range candidateQueues(subID) {
		info, err := getTaskInfo(queue, id)
		if errors.Is(err, asynq.ErrTaskNotFound) || errors.Is(err, asynq.ErrQueueNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		switch info.State {
		case asynq.TaskStateArchived, asynq.TaskStateCompleted:
			continue
		case asynq.TaskStatePending:
			// Waiting in the queue of a contest that ended or lost its judges.
			if queue != QueueJudge && queue != judgeQueue(subID) {
				if err := deleteTask(queue, id); err != nil {
					return err // a judge just took it
				}
				continue
			}
		}
		return nil
	}
	// A task is only removed after its result is saved, so look again: it may
	// have finished since the list was read.
	var n int64
	if err := unfinished().Where("id = ?", subID).Count(&n).Error; err != nil || n == 0 {
		return err
	}
	log.Printf("jobs: submission %d has no judge task; queueing it again", subID)
	return EnqueueJudgeSubmission(subID)
}

func unfinished() *gorm.DB {
	// A held submission (ExamHeldSubmission) looks finished while it is judged.
	return db.DB.Model(&models.Submission{}).
		Where("(status IN ? OR (status = ? AND id IN (SELECT submission_id FROM exam_held_submission WHERE judged = ?)))",
			[]string{"QU", "P", "G"}, models.StatusSubmitted, false)
}

// RunLostSubmissionLoop calls RequeueLostSubmissions now and then every
// interval until ctx is done.
func RunLostSubmissionLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		Safely("jobs: lost submissions", func() {
			if err := errors.Join(RequeueLostSubmissions(), requeueLostRuns()); err != nil {
				log.Printf("jobs: lost submissions: %v", err)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
