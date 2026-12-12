package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/stretchr/testify/require"
)

const restrictionSubmitBody = `{"language":"C","source":"int main(){}"}`

func submitJSONAt(t *testing.T, userID uint, code, query, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	path := "/problem/" + code + "/submit"
	if query != "" {
		path += "?" + query
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	authedRouter(userID, http.MethodPost, "/problem/:code/submit", Submit).ServeHTTP(w, req)
	return w
}

func restrictionProfileOf(t *testing.T, userID uint) models.Profile {
	t.Helper()
	var p models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", userID).First(&p).Error)
	return p
}

func issueRestrictionFor(t *testing.T, profileID uint, kind string) {
	t.Helper()
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: profileID, Kind: kind, Reason: "test",
	}, time.Now())
	require.NoError(t, err)
}

// liveContestPart puts the profile in a running contest holding the fixture's
// problem, as profile.current_contest_id would after a join.
func liveContestPart(t *testing.T, fx submitFixture, p models.Profile) (models.Contest, models.ContestParticipation) {
	t.Helper()
	now := time.Now()
	ct := models.Contest{
		Key: "c1", Name: "C", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour),
		IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&ct).Error)
	require.NoError(t, db.DB.Create(&models.ContestProblem{
		ContestID: ct.ID, ProblemID: fx.problem.ID, Points: 100,
	}).Error)
	part := models.ContestParticipation{
		ContestID: ct.ID, UserID: p.ID, RealStart: now.Add(-30 * time.Minute),
	}
	require.NoError(t, db.DB.Create(&part).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", p.ID).
		Update("current_contest_id", part.ID).Error)
	return ct, part
}

// virtualContestPart is the same for an ended contest: a virtual participation
// that still counts as practice.
func virtualContestPart(t *testing.T, fx submitFixture, p models.Profile) models.Contest {
	t.Helper()
	now := time.Now()
	ct := models.Contest{
		Key: "c2", Name: "Ended", StartTime: now.Add(-3 * time.Hour), EndTime: now.Add(-time.Hour),
		IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&ct).Error)
	require.NoError(t, db.DB.Create(&models.ContestProblem{
		ContestID: ct.ID, ProblemID: fx.problem.ID, Points: 100,
	}).Error)
	part := models.ContestParticipation{
		ContestID: ct.ID, UserID: p.ID, RealStart: now.Add(-10 * time.Minute), Virtual: 1,
	}
	require.NoError(t, db.DB.Create(&part).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", p.ID).
		Update("current_contest_id", part.ID).Error)
	return ct
}

func requireRestricted(t *testing.T, w *httptest.ResponseRecorder, kind string) {
	t.Helper()
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	var body struct{ Error, Kind string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "restricted", body.Error)
	require.Equal(t, kind, body.Kind)
}

func TestSubmit_SubmitRestrictionBlocksPractice(t *testing.T) {
	fx := setupSubmitDB(t)
	issueRestrictionFor(t, restrictionProfileOf(t, fx.userID).ID, restriction.KindSubmit)

	requireRestricted(t, submitJSON(t, fx.userID, "FILE1", restrictionSubmitBody), restriction.KindSubmit)
	var n int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Count(&n).Error)
	require.Zero(t, n, "no submission is created")
}

func TestSubmit_SubmitRestrictionAllowsLiveContest(t *testing.T) {
	fx := setupSubmitDB(t)
	p := restrictionProfileOf(t, fx.userID)
	liveContestPart(t, fx, p)
	issueRestrictionFor(t, p.ID, restriction.KindSubmit)

	w := submitJSONAt(t, fx.userID, "FILE1", "contest=c1", restrictionSubmitBody)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestSubmit_ContestRestrictionBlocksLiveContest(t *testing.T) {
	fx := setupSubmitDB(t)
	p := restrictionProfileOf(t, fx.userID)
	liveContestPart(t, fx, p)
	issueRestrictionFor(t, p.ID, restriction.KindContest)

	requireRestricted(t, submitJSONAt(t, fx.userID, "FILE1", "contest=c1", restrictionSubmitBody), restriction.KindContest)
}

func TestSubmit_SubmitRestrictionBlocksVirtual(t *testing.T) {
	fx := setupSubmitDB(t)
	p := restrictionProfileOf(t, fx.userID)
	virtualContestPart(t, fx, p)
	issueRestrictionFor(t, p.ID, restriction.KindSubmit)

	requireRestricted(t, submitJSONAt(t, fx.userID, "FILE1", "contest=c2", restrictionSubmitBody), restriction.KindSubmit)
}
// Ticket 140: a contest lock in the past (v1 "contest lock" = no rejudges)
// must not refuse a live submit; the submission inherits the lock.
func TestSubmit_ContestLockDoesNotBlockLiveSubmit(t *testing.T) {
	fx := setupSubmitDB(t)
	ct, _ := liveContestPart(t, fx, restrictionProfileOf(t, fx.userID))
	locked := time.Now().Add(-2 * time.Hour)
	require.NoError(t, db.DB.Model(&ct).Update("locked_after", locked).Error)

	w := submitJSONAt(t, fx.userID, "FILE1", "contest=c1", restrictionSubmitBody)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var sub models.Submission
	require.NoError(t, db.DB.First(&sub).Error)
	require.NotNil(t, sub.LockedAfter)
	require.NotNil(t, sub.ContestObjectID)
}
