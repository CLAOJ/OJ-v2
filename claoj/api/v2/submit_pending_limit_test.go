package v2

import (
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// v1 parity (DMOJ_SUBMISSION_LIMIT): a user may have only a few submissions
// waiting for the judge, so one account can't flood the shared judge queue
// (audit finding ratelimit.Middleware:unmounted-judge-queue-flood).
func TestSubmit_PendingLimit(t *testing.T) {
	fx := setupSubmitDB(t)
	body := `{"language":"C","source":"int main(){}"}`
	for i := 0; i < maxPendingSubmissions; i++ {
		submissionID(t, submitJSON(t, fx.userID, "FILE1", body))
	}
	require.Equal(t, http.StatusTooManyRequests, submitJSON(t, fx.userID, "FILE1", body).Code)

	// Once graded they stop counting.
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("1 = 1").Update("status", "D").Error)
	submissionID(t, submitJSON(t, fx.userID, "FILE1", body))
}
