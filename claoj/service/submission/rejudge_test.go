package submission

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// A rejudged submission is no longer a first grading: afterAccepted must be
// able to tell the two apart, so the rejudge path marks the column.
func TestRejudge_MarksSubmissionAsRejudged(t *testing.T) {
	setupAbortDB(t, "D")
	require.NoError(t, db.DB.AutoMigrate(&models.SubmissionTestCase{}))

	require.NoError(t, NewSubmissionService(&fakeBridge{}).Rejudge(RejudgeRequest{SubmissionID: 7}))

	s := loadAbortSub(t)
	require.NotNil(t, s.RejudgedDate)
	require.Equal(t, "QU", s.Status)
}