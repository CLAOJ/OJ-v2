package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The public list stays whole for someone inside a running contest (ticket
// 148) and gains that contest's private problems; nobody else sees those.
func TestProblemList_InContest(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	require.NoError(t, db.DB.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemType{}, &models.Organization{}, &models.Submission{}))
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "p1").Update("is_public", false).Error)
	var p1 models.Problem
	require.NoError(t, db.DB.Where("code = ?", "p1").First(&p1).Error)
	outside := models.Problem{Code: "outside", Name: "Outside", GroupID: p1.GroupID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&outside).Error)

	list := func() []string {
		code, body := getProblemListJSON(t, ProblemList, "/problems", f.alice.ID)
		require.Equal(t, http.StatusOK, code)
		return codes(t, body)
	}
	require.NotContains(t, list(), "p1", "not in the contest")

	part := participate(t, f.contest.ID, f.aliceP.ID)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", f.aliceP.ID).
		Update("current_contest_id", part.ID).Error)

	require.Contains(t, list(), "outside")
	require.Contains(t, list(), "p1")

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", f.contest.ID).
		Update("end_time", time.Now().Add(-time.Minute)).Error)
	require.NotContains(t, list(), "p1", "the contest is over")
}
