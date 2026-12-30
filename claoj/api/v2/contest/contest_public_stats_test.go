package contest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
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

// v1 ContestStats: a running contest's stats are withheld from everyone but
// its editors (scoreboard_hidden), and open to all once it has ended.
func TestContestPublicStats_RunningContestWithheldUntilEnd(t *testing.T) {
	setupParticipationDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemGroup{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestSubmission{}))
	require.NoError(t, db.DB.Migrator().DropTable(&models.ContestProblem{}))
	require.NoError(t, db.DB.Migrator().CreateTable(&models.ContestProblem{}))
	ct := createParticipationContest(t, "live", "V", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	pr := models.Problem{Code: "secret", Name: "Secret", GroupID: 1, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&pr).Error)
	require.NoError(t, db.DB.Create(&models.ContestProblem{ContestID: ct.ID, ProblemID: pr.ID, Points: 100}).Error)

	stats := func() map[string]any {
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.GET("/contest/:key/stats/public", ContestPublicStats)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/live/stats/public", nil))
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
		return body
	}

	body := stats()
	require.Equal(t, true, body["scoreboard_hidden"])
	require.NotContains(t, body, "problems")

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", ct.ID).
		Update("end_time", time.Now().Add(-time.Minute)).Error)
	body = stats()
	problems := body["problems"].([]any)
	require.Equal(t, "secret", problems[0].(map[string]any)["problem_code"], "ended contests show everything")
}

// An ended contest with no submissions must still return arrays, not null:
// the stats page calls .map on every list.
func TestContestPublicStats_EmptyListsAreArrays(t *testing.T) {
	setupParticipationDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemGroup{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestSubmission{}))
	require.NoError(t, db.DB.Migrator().DropTable(&models.ContestProblem{}))
	require.NoError(t, db.DB.Migrator().CreateTable(&models.ContestProblem{}))
	createParticipationContest(t, "empty", "E", time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour))

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/contest/:key/stats/public", ContestPublicStats)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/empty/stats/public", nil))

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	for _, k := range []string{"problems", "languages", "score_distribution"} {
		require.IsType(t, []any{}, body[k], "%s: %s", k, w.Body.String())
	}
}
