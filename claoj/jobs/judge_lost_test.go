package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequeueLostSubmissions(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	for name, tc := range map[string]struct {
		status  string
		date    time.Time
		state   asynq.TaskState
		infoErr error
		want    int
	}{
		"queued, no task":      {status: "QU", date: old, infoErr: asynq.ErrTaskNotFound, want: 1},
		"grading, no task":     {status: "G", date: old, infoErr: asynq.ErrQueueNotFound, want: 1},
		"grading, archived":    {status: "G", date: old, state: asynq.TaskStateArchived, want: 1},
		"grading, active":      {status: "G", date: old, state: asynq.TaskStateActive},
		"queued, waiting":      {status: "QU", date: old, state: asynq.TaskStatePending},
		"just submitted":       {status: "QU", date: time.Now(), infoErr: asynq.ErrTaskNotFound},
		"done":                 {status: "D", date: old, infoErr: asynq.ErrTaskNotFound},
		"aborted":              {status: "AB", date: old, infoErr: asynq.ErrTaskNotFound},
		"redis down: no guess": {status: "QU", date: old, infoErr: assert.AnError},
	} {
		t.Run(name, func(t *testing.T) {
			setupJudgeDB(t)
			require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").
				Updates(map[string]interface{}{"status": tc.status, "date": tc.date}).Error)
			s := useStubQueue(t)
			s.state, s.infoErr = tc.state, tc.infoErr
			require.NoError(t, RequeueLostSubmissions())
			assert.Len(t, s.enqueues, tc.want)
		})
	}
}

// A submission held back for a mock exam says SB while it is judged.
func TestRequeueLostSubmissions_Held(t *testing.T) {
	for judged, want := range map[bool]int{false: 1, true: 0} {
		setupJudgeDB(t)
		require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").
			Updates(map[string]interface{}{"status": "SB", "date": time.Now().Add(-time.Hour)}).Error)
		s := useStubQueue(t)
		s.infoErr = asynq.ErrTaskNotFound
		require.NoError(t, RequeueLostSubmissions())
		assert.Empty(t, s.enqueues, "a contest's SB is final")
		require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: 7, AttemptID: 1, Judged: judged}).Error)
		require.NoError(t, RequeueLostSubmissions())
		assert.Len(t, s.enqueues, want)
	}
}

// A task left in the queue of a contest that is over moves to the shared one.
func TestRequeueLostSubmissions_ContestQueueWithoutReaders(t *testing.T) {
	setupJudgeDB(t)
	old := time.Now().Add(-time.Hour)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("date", old).Error)
	require.NoError(t, db.DB.Create(&models.Contest{ID: 3, Key: "c", Name: "c", StartTime: old.Add(-time.Hour), EndTime: old}).Error)
	require.NoError(t, db.DB.Create(&models.ContestParticipation{ID: 1, ContestID: 3, UserID: 1}).Error)
	require.NoError(t, db.DB.Create(&models.ContestSubmission{SubmissionID: 7, ParticipationID: 1, ProblemID: 1}).Error)
	s := useStubQueue(t)
	getTaskInfo = func(queue, id string) (*asynq.TaskInfo, error) {
		if queue == "contest-3" {
			return &asynq.TaskInfo{ID: id, Queue: queue, State: asynq.TaskStatePending}, nil
		}
		return nil, asynq.ErrTaskNotFound
	}
	require.NoError(t, RequeueLostSubmissions())
	assert.Equal(t, []string{"contest-3/sub-7"}, s.deleted)
	require.Len(t, s.enqueues, 1)
	assert.Equal(t, "judge", optValue(s.enqueues[0], asynq.QueueOpt))
}
