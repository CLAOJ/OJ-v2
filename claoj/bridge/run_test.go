package bridge

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const runSub = 1<<40 + 7 // run 7; submission 7 exists too and must stay as it is

func setupRun(t *testing.T) func(name string, more Packet) {
	t.Helper()
	judge := setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}))
	require.NoError(t, db.DB.Create(&models.ProblemSolutionRun{ID: 7, SolutionID: 1, Status: "QU"}).Error)
	return func(name string, more Packet) {
		t.Helper()
		pkt := Packet{"name": name, "submission-id": float64(runSub)}
		for k, v := range more {
			pkt[k] = v
		}
		require.NoError(t, HandleEvent(judge, pkt, ""))
	}
}

func oneCase(position, status float64, seconds float64) Packet {
	return Packet{"cases": []interface{}{map[string]interface{}{"position": position, "status": status, "time": seconds, "memory": 1024.0, "feedback": "ok"}}}
}

func theRun(t *testing.T) models.ProblemSolutionRun {
	t.Helper()
	var run models.ProblemSolutionRun
	require.NoError(t, db.DB.First(&run, 7).Error)
	return run
}

func TestRunEvents(t *testing.T) {
	send := setupRun(t)
	send("submission-acknowledged", nil)
	assert.Equal(t, "P", theRun(t).Status)
	send("grading-begin", nil)
	send("test-case-status", oneCase(1, 0, 0.1))
	send("batch-begin", nil)
	send("batch-begin", nil) // again
	send("test-case-status", oneCase(2, 1, 0.3))
	send("test-case-status", oneCase(2, 1, 0.3)) // again
	send("batch-end", nil)
	assert.Equal(t, "G", theRun(t).Status)
	assert.Nil(t, theRun(t).FinishedAt)
	send("grading-end", nil)

	run := theRun(t)
	assert.Equal(t, "D", run.Status)
	assert.NotNil(t, run.FinishedAt)
	var cases []models.ProblemSolutionRunCase
	require.NoError(t, db.DB.Order("`case`").Find(&cases).Error)
	require.Len(t, cases, 2)
	assert.Equal(t, "AC", cases[0].Status)
	assert.Nil(t, cases[0].Batch)
	assert.Equal(t, "WA", cases[1].Status)
	assert.Equal(t, 1, *cases[1].Batch)

	// Nothing of it is a submission.
	var sub models.Submission
	require.NoError(t, db.DB.First(&sub, 7).Error)
	assert.Equal(t, "QU", sub.Status)
	assert.False(t, sub.Batch)
	var n int64
	require.NoError(t, db.DB.Model(&models.SubmissionTestCase{}).Count(&n).Error)
	assert.Zero(t, n)
}

func TestRunEventsThatEndIt(t *testing.T) {
	for name, tc := range map[string]struct {
		more          Packet
		status, error string
	}{
		"compile-error":         {Packet{"log": "\x1b[01m\x1b[Kmissing ;\x1b[m\x1b[K"}, "CE", "missing ;"},
		"internal-error":        {Packet{"message": "no checker"}, "IE", "no checker"},
		"submission-terminated": {nil, "AB", ""},
	} {
		send := setupRun(t)
		send("submission-acknowledged", nil)
		send(name, tc.more)
		assert.Equal(t, tc.status, theRun(t).Status)
		assert.Equal(t, tc.error, theRun(t).Error)
		assert.NotNil(t, theRun(t).FinishedAt)
	}
}

// Started again, an interrupted run drops the tests of its first attempt.
func TestRunGradedTwice(t *testing.T) {
	send := setupRun(t)
	send("grading-begin", nil)
	send("test-case-status", oneCase(1, 1, 0.1))
	send("test-case-status", oneCase(2, 1, 0.1))
	send("grading-begin", nil)
	send("test-case-status", oneCase(1, 0, 0.1))
	send("grading-end", nil)
	var n int64
	require.NoError(t, db.DB.Model(&models.ProblemSolutionRunCase{}).Count(&n).Error)
	assert.EqualValues(t, 1, n)
}

func TestRunThatWasReplaced(t *testing.T) {
	send := setupRun(t)
	require.NoError(t, db.DB.Delete(&models.ProblemSolutionRun{}, 7).Error)
	for _, name := range []string{"submission-acknowledged", "grading-begin", "grading-end"} {
		send(name, nil)
	}
	send("test-case-status", oneCase(1, 0, 0.1))
	var n int64
	require.NoError(t, db.DB.Model(&models.ProblemSolutionRunCase{}).Count(&n).Error)
	assert.Zero(t, n)
}
