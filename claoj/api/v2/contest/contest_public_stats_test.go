package contest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// While the scoreboard is hidden, public stats must not publish its aggregates
// (audit finding ContestPublicStats:scoreboard-visibility-not-enforced).
func TestContestPublicStats_HiddenScoreboardWithholdsAggregates(t *testing.T) {
	setupParticipationDB(t)
	ct := createParticipationContest(t, "hidden", "C", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	createParticipant(t, ct.ID, "alice", "Alice", 0, time.Now().Add(-30*time.Minute))

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/contest/:key/stats/public", ContestPublicStats)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/hidden/stats/public", nil))

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, true, body["scoreboard_hidden"], w.Body.String())
	require.NotContains(t, body, "total_participants")
	require.NotContains(t, body, "problems")
}
