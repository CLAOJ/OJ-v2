package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The problem page names the organizations of a private problem, except
// unlisted ones; a public problem names none.
func TestProblemDetail_Organizations(t *testing.T) {
	setupProblemListDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Submission{}, &models.Language{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}, &models.License{}))

	viewer := models.AuthUser{Username: "viewer", IsActive: true, IsSuperuser: true}
	require.NoError(t, db.DB.Create(&viewer).Error)
	listed := models.Organization{Name: "Listed", Slug: "listed"}
	hidden := models.Organization{Name: "Hidden", Slug: "hidden"}
	for _, o := range []*models.Organization{&listed, &hidden} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(o).Error)
	}
	require.NoError(t, db.DB.Model(&listed).Update("is_unlisted", false).Error)
	require.NoError(t, db.DB.Model(&hidden).Update("is_unlisted", true).Error)
	for _, code := range []string{"geo", "plain"} {
		var p models.Problem
		require.NoError(t, db.DB.Where("code = ?", code).First(&p).Error)
		for _, o := range []models.Organization{listed, hidden} {
			require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_organizations (problem_id, organization_id) VALUES (?, ?)", p.ID, o.ID).Error)
		}
	}
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "geo").Update("is_organization_private", true).Error)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", viewer.ID) })
	r.GET("/problem/:code", ProblemDetail)
	orgs := func(code string) []problemOrganizationItem {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/problem/"+code, nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct {
			Organizations []problemOrganizationItem `json:"organizations"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Organizations
	}
	require.Equal(t, []problemOrganizationItem{{ID: listed.ID, Slug: "listed", Name: "Listed"}}, orgs("geo"))
	require.Equal(t, []problemOrganizationItem{}, orgs("plain"))

	// The list rows carry the same names.
	_, body := getProblemListJSON(t, ProblemList, "/problems", viewer.ID)
	for _, row := range body["data"].([]any) {
		row := row.(map[string]any)
		want := []any{}
		if row["code"] == "geo" {
			want = []any{map[string]any{"id": float64(listed.ID), "slug": "listed", "name": "Listed"}}
		}
		require.Equal(t, want, row["organizations"], row["code"])
	}
}
