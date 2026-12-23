package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// A contest submission names its contest, but never one the viewer cannot open.
func TestSubmissionDetail_ContestKey(t *testing.T) {
	setupAdminSubmissionDB(t)
	owner := newSubmissionUser(t, "owner", false)
	var profile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", owner.ID).First(&profile).Error)
	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	contest := models.Contest{Key: "ct", Name: "Contest", StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)

	contestKey := func(contestID *uint) any {
		sub := models.Submission{UserID: profile.ID, ProblemID: problem.ID, LanguageID: lang.ID, Date: time.Now(), Status: "D", ContestObjectID: contestID}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)
		w := httptest.NewRecorder()
		authedRouter(owner.ID, http.MethodGet, "/submission/:id", SubmissionDetail).
			ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/submission/"+itoa(sub.ID), nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body["contest_key"]
	}
	require.NoError(t, db.DB.Model(&contest).Update("is_visible", true).Error)
	require.Equal(t, "ct", contestKey(&contest.ID))
	require.Nil(t, contestKey(nil))
	require.NoError(t, db.DB.Model(&contest).Update("is_visible", false).Error)
	require.Nil(t, contestKey(&contest.ID))
}
