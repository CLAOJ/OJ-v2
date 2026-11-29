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

// A running contest's problem list is hidden from guests on the contest page,
// so its public stats must not reveal problem codes or names either.
func TestContestPublicStats_RunningContestHidesProblemIdentity(t *testing.T) {
	setupParticipationDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemGroup{}, &models.Problem{}, &models.ContestSubmission{}))
	require.NoError(t, db.DB.Migrator().DropTable(&models.ContestProblem{}))
	require.NoError(t, db.DB.Migrator().CreateTable(&models.ContestProblem{}))
	ct := createParticipationContest(t, "live", "V", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	pr := models.Problem{Code: "secret", Name: "Secret", GroupID: 1, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&pr).Error)
	require.NoError(t, db.DB.Create(&models.ContestProblem{ContestID: ct.ID, ProblemID: pr.ID, Points: 100}).Error)

	stats := func() []map[string]any {
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.GET("/contest/:key/stats/public", ContestPublicStats)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/live/stats/public", nil))
		var body struct {
			Problems []map[string]any `json:"problems"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
		require.Len(t, body.Problems, 1, w.Body.String())
		return body.Problems
	}

	p := stats()[0]
	require.Empty(t, p["problem_code"])
	require.Empty(t, p["problem_name"])
	require.NotEmpty(t, p["problem_label"])

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", ct.ID).
		Update("end_time", time.Now().Add(-time.Minute)).Error)
	require.Equal(t, "secret", stats()[0]["problem_code"], "ended contests show everything")
}
