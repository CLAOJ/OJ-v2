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

// sort=solved: the viewer's fully solved problems first (asc) or last (desc),
// each block easiest first. A guest has solved nothing, so it is points order.
func TestProblemList_SortSolved(t *testing.T) {
	setupProblemListDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Submission{}))

	points := map[string]float64{"plain": 1, "undated": 2, "typed": 3, "geo": 4}
	ids := map[string]uint{}
	for code, pts := range points {
		var p models.Problem
		require.NoError(t, db.DB.Where("code = ?", code).First(&p).Error)
		require.NoError(t, db.DB.Model(&p).Update("points", pts).Error)
		ids[code] = p.ID
	}

	viewer := models.AuthUser{Username: "viewer", IsActive: true}
	require.NoError(t, db.DB.Create(&viewer).Error)
	profile := models.Profile{UserID: viewer.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&profile).Error)
	submit := func(code string, casePoints float64) {
		result := "AC"
		pts := 1.0
		s := models.Submission{
			UserID: profile.ID, ProblemID: ids[code], LanguageID: 1, Date: time.Now(),
			Status: "D", Result: &result, Points: &pts, CasePoints: casePoints, CaseTotal: 10,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	}
	submit("geo", 10)
	submit("undated", 10)
	submit("typed", 4) // partial: not solved

	code, body := getProblemListJSON(t, ProblemList, "/problems?sort=solved", viewer.ID)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, []string{"undated", "geo", "plain", "typed"}, codes(t, body))
	require.EqualValues(t, 4, body["total"])

	_, body = getProblemListJSON(t, ProblemList, "/problems?sort=solved&order=desc", viewer.ID)
	require.Equal(t, []string{"plain", "typed", "undated", "geo"}, codes(t, body), "unsolved first, still easiest first")

	// The list tags organization problems, so the page query must load the flag.
	require.NoError(t, db.DB.Model(&viewer).Update("is_superuser", true).Error)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "geo").Update("is_organization_private", true).Error)
	_, body = getProblemListJSON(t, ProblemList, "/problems?sort=points", viewer.ID)
	for _, row := range body["data"].([]any) {
		row := row.(map[string]any)
		require.Equal(t, row["code"] == "geo", row["is_organization_private"], row["code"])
	}
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "geo").Update("is_organization_private", false).Error)

	_, body = getProblemListJSON(t, ProblemList, "/problems?sort=solved")
	require.Equal(t, []string{"plain", "undated", "typed", "geo"}, codes(t, body), "guest")
}
