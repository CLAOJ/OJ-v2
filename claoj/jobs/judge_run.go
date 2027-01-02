package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

// QueueRun holds the runs of sample and check codes. Judges read it last, so that a
// setter never keeps a contestant waiting.
const QueueRun = "judge-run"

// runIDs is added to the id of a run to get what the judge knows it by. Submissions
// have smaller ids, and a float64, which JSON numbers become, still holds the sum.
const runIDs = 1 << 40

// RunOf tells which run a submission id of a judge stands for.
func RunOf(submissionID uint) (run uint, ok bool) {
	return submissionID - runIDs, submissionID > runIDs
}

func runTaskID(run uint) string { return fmt.Sprintf("run-%d", run) }

// EnqueueRun queues a run of solution.Start for any judge. One that was replaced
// meanwhile is left alone.
func EnqueueRun(run uint) error {
	j, err := solution.ForJudge(run)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	raw, err := json.Marshal(map[string]any{
		"name":          "submission-request",
		"submission-id": runIDs + run,
		"problem-id":    j.Problem,
		"language":      j.Language,
		"source":        j.Source,
		"time-limit":    j.Limits.Time,
		"memory-limit":  j.Limits.Memory,
		"short-circuit": false, // the setter wants to see every test
		"meta": map[string]any{
			"pretests-only": false, "in-contest": 0, "attempt-no": 1, "user": j.By,
			"file-only": false, "file-size-limit": 0,
		},
	})
	if err != nil {
		return err
	}
	payload, err := signJudgeTask(raw)
	if err != nil {
		return err
	}
	_, err = enqueueFunc(asynq.NewTask(TypeJudgeSubmission, payload), asynq.Queue(QueueRun),
		asynq.TaskID(runTaskID(run)), asynq.MaxRetry(judgeMaxRetry), asynq.Timeout(30*time.Minute))
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	return err
}

// DropRun takes a run that was replaced or deleted from the judges.
func DropRun(run uint) {
	id := runTaskID(run)
	info, err := getTaskInfo(QueueRun, id)
	if errors.Is(err, asynq.ErrTaskNotFound) || errors.Is(err, asynq.ErrQueueNotFound) {
		return
	}
	if err == nil && info.State != asynq.TaskStateActive {
		if deleteTask(QueueRun, id) == nil {
			return
		}
	}
	if err := cancelProcessing(id); err != nil {
		log.Printf("jobs: cancel run %d: %v", run, err)
	}
}

// requeueLostRuns does for runs what RequeueLostSubmissions does for submissions.
func requeueLostRuns() error {
	var ids []uint
	if err := db.DB.Model(&models.ProblemSolutionRun{}).
		Where("status IN ? AND created_at < ?", []string{"QU", "P", "G"}, time.Now().Add(-lostAfter)).
		Order("id").Pluck("id", &ids).Error; err != nil {
		return err
	}
	for _, run := range ids {
		info, err := getTaskInfo(QueueRun, runTaskID(run))
		lost := errors.Is(err, asynq.ErrTaskNotFound) || errors.Is(err, asynq.ErrQueueNotFound)
		if err == nil && info.State == asynq.TaskStateArchived {
			// Its judge died again and again: trying once more would not end.
			err = solution.Finish(db.DB, run, "IE", "the judge stopped while running this code")
		} else if lost {
			err = EnqueueRun(run)
		}
		if err != nil {
			log.Printf("jobs: lost run %d: %v", run, err)
		}
	}
	return nil
}
