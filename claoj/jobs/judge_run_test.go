package jobs

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupRun is run 3 of a code for problem "aplusb", queued at created.
func setupRun(t *testing.T, created time.Time) *stubQueue {
	t.Helper()
	setupJudgeDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}))
	require.NoError(t, db.DB.Create(&models.ProblemSolution{ID: 2, ProblemID: 1, IsMain: true, LanguageID: 1, Source: "int main(){}", Expected: "AC", SavedByID: 31}).Error)
	require.NoError(t, db.DB.Create(&models.ProblemSolutionRun{ID: 3, SolutionID: 2, Status: "QU", CreatedAt: created}).Error)
	return useStubQueue(t)
}

func TestEnqueueRun(t *testing.T) {
	s := setupRun(t, time.Now())
	require.NoError(t, EnqueueRun(3))
	require.Len(t, s.enqueues, 1)
	assert.Equal(t, QueueRun, optValue(s.enqueues[0], asynq.QueueOpt))
	assert.Equal(t, "run-3", optValue(s.enqueues[0], asynq.TaskIDOpt))
	assert.Contains(t, string(s.payloads[0]), "1099511627779", "no submission has this id")

	// Through JSON and a float64, as a judge sends it back.
	raw, err := json.Marshal(runIDs + uint(3))
	require.NoError(t, err)
	var back float64
	require.NoError(t, json.Unmarshal(raw, &back))
	run, ok := RunOf(uint(back))
	assert.True(t, ok)
	assert.EqualValues(t, 3, run)
	_, ok = RunOf(7)
	assert.False(t, ok)

	require.NoError(t, EnqueueRun(4), "a run that was replaced is no error")
	assert.Len(t, s.enqueues, 1)
}

func TestDropRun(t *testing.T) {
	for state, want := range map[asynq.TaskState][2]int{asynq.TaskStatePending: {1, 0}, asynq.TaskStateActive: {0, 1}} {
		s := setupRun(t, time.Now())
		s.state = state
		DropRun(3)
		assert.Len(t, s.deleted, want[0])
		assert.Len(t, s.cancelled, want[1])
	}
}

func TestRequeueLostRuns(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	for name, tc := range map[string]struct {
		created time.Time
		state   asynq.TaskState
		infoErr error
		queued  int
		status  string
	}{
		"no task":       {old, 0, asynq.ErrTaskNotFound, 1, "QU"},
		"just queued":   {time.Now(), 0, asynq.ErrTaskNotFound, 0, "QU"},
		"still waiting": {old, asynq.TaskStatePending, nil, 0, "QU"},
		"given up":      {old, asynq.TaskStateArchived, nil, 0, "IE"},
		"redis down":    {old, 0, assert.AnError, 0, "QU"},
	} {
		t.Run(name, func(t *testing.T) {
			s := setupRun(t, tc.created)
			s.state, s.infoErr = tc.state, tc.infoErr
			require.NoError(t, requeueLostRuns())
			assert.Len(t, s.enqueues, tc.queued)
			var run models.ProblemSolutionRun
			require.NoError(t, db.DB.First(&run, 3).Error)
			assert.Equal(t, tc.status, run.Status)
		})
	}
}
