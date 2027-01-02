package v2

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	problemsvc "github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupLanguageLimitDB(t *testing.T) {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{},
	))
	db.DB = database
}

// Own limits are saved with the problem, all or none. Limits that no program can meet
// are refused; old ones stay until they are changed.
func TestProblemUpdate_LanguageLimits(t *testing.T) {
	setupAdminProblemDB(t)
	problem := models.Problem{Code: "sum", Name: "P", TimeLimit: 1, MemoryLimit: 262144}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	py, java := models.Language{Key: "PY3", Name: "Python 3"}, models.Language{Key: "JAVA", Name: "Java"}
	require.NoError(t, db.DB.Create(&py).Error)
	require.NoError(t, db.DB.Create(&java).Error)
	old := models.LanguageLimit{ProblemID: problem.ID, LanguageID: py.ID, TimeLimit: 90, MemoryLimit: 262144}
	require.NoError(t, db.DB.Create(&old).Error)

	row := func(lang uint, seconds, kb string) string {
		return `{"language_id":` + itoa(lang) + `,"time_limit":` + seconds + `,"memory_limit":` + kb + `}`
	}
	save := func(rows ...string) *httptest.ResponseRecorder {
		return doRequest(superRouter(1, http.MethodPatch, "/p/:code", AdminProblemUpdate), http.MethodPatch, "/p/sum",
			`{"name":"New","language_limits":[`+strings.Join(rows, ",")+`]}`)
	}
	stored := func() []string {
		limits, err := problemsvc.LanguageLimits(problem.ID)
		require.NoError(t, err)
		got := []string{}
		for _, l := range limits {
			got = append(got, fmt.Sprint(l.LanguageID, " ", *l.TimeLimit, " ", *l.MemoryLimit))
		}
		return got
	}
	before := stored()
	for _, bad := range []string{row(java.ID, "61", "262144"), row(java.ID, "1", "1000"), row(java.ID, "null", "262144"), row(99, "1", "262144")} {
		w := save(row(py.ID, "3", "262144"), bad)
		require.Equal(t, http.StatusBadRequest, w.Code, bad)
		require.Contains(t, w.Body.String(), `"language_limit"`)
		require.Equal(t, before, stored(), "nothing of a refused save is stored")
	}
	require.NoError(t, db.DB.First(&problem, problem.ID).Error)
	require.Equal(t, "P", problem.Name)

	w := save(row(py.ID, "90", "64000"), row(java.ID, "2.5", "262144"))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, []string{fmt.Sprint(py.ID, " 90 64000"), fmt.Sprint(java.ID, " 2.5 262144")}, stored())
	require.Equal(t, http.StatusOK, save(row(py.ID, "null", "null")).Code)
	require.Equal(t, []string{fmt.Sprint(java.ID, " 2.5 262144")}, stored(), "languages that are not named keep theirs")

	w = doRequest(superRouter(1, http.MethodGet, "/p/:code", AdminProblemDetail), http.MethodGet, "/p/sum", "")
	require.Contains(t, w.Body.String(), `"language_limits":[`+row(java.ID, "2.5", "262144")+`]`)
}

// The page of a problem shows these limits, so they go to whoever may see the
// problem, and nobody else learns that it has any.
func TestProblemLanguageLimits_OnlyOfVisibleProblems(t *testing.T) {
	setupLanguageLimitDB(t)
	lang := models.Language{Key: "PY3", Name: "Python 3"}
	require.NoError(t, db.DB.Create(&lang).Error)
	for _, p := range []models.Problem{{Code: "open", IsPublic: true}, {Code: "hidden"}} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: p.ID, LanguageID: lang.ID, TimeLimit: 2.5, MemoryLimit: 64000}).Error)
	}
	get := func(r *gin.Engine, code string) *httptest.ResponseRecorder {
		return doRequest(r, http.MethodGet, "/problem/"+code+"/language-limits", "")
	}
	visitor := gin.New()
	visitor.GET("/problem/:code/language-limits", ProblemLanguageLimits)
	w := get(visitor, "open")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"TimeLimit":2.5`)
	require.Contains(t, w.Body.String(), `"Key":"PY3"`)
	w = get(visitor, "hidden")
	require.Equal(t, http.StatusNotFound, w.Code)
	require.NotContains(t, w.Body.String(), "2.5")
	require.Equal(t, http.StatusOK, get(superRouter(1, http.MethodGet, "/problem/:code/language-limits", ProblemLanguageLimits), "hidden").Code)
}

// The page of a problem says why nobody can submit, and the editor's page what is missing.
func TestProblemDetail_LockedAndMissing(t *testing.T) {
	setupAdminProblemDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Submission{}))
	old := config.C.App.ProblemDataRoot
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	root := t.TempDir()
	config.C.App.ProblemDataRoot = root
	require.NoError(t, os.MkdirAll(filepath.Join(root, "full"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "full", "init.yml"), []byte("archive: a.zip\n"), 0o644))
	py := models.Language{Key: "PY3", Name: "Python 3"}
	require.NoError(t, db.DB.Create(&py).Error)
	gone := models.Language{Key: "PY2", Name: "Python 2"}
	require.NoError(t, db.DB.Create(&gone).Error)
	for _, code := range []string{"bare", "full"} {
		p := models.Problem{Code: code, Description: "x", IsPublic: true}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		if code == "full" {
			require.NoError(t, db.DB.Model(&p).Association("AllowedLangs").Append(&py))
			for _, l := range []models.Language{py, gone} {
				require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: p.ID, LanguageID: l.ID, TimeLimit: 2.5, MemoryLimit: 64000}).Error)
			}
		}
	}
	visitor := gin.New()
	visitor.GET("/p/:code", ProblemDetail)
	require.Contains(t, doRequest(visitor, http.MethodGet, "/p/bare", "").Body.String(), `"locked":"tests"`)
	full := doRequest(visitor, http.MethodGet, "/p/full", "").Body.String()
	require.Contains(t, full, `"locked":""`)
	require.Contains(t, full, `"language_limits":[{"language":"PY3","time_limit":2.5,"memory_limit":64000}]`, "only of languages that are allowed")
	require.NotContains(t, full, "missing", "what an editor still has to do is nobody else's business")

	editor := superRouter(1, http.MethodGet, "/p/:code", AdminProblemDetail)
	bare := doRequest(editor, http.MethodGet, "/p/bare", "").Body.String()
	require.Contains(t, bare, `"missing":["languages","tests"]`)
	require.Contains(t, bare, `"can_publish":true`)
	require.Contains(t, doRequest(editor, http.MethodGet, "/p/full", "").Body.String(), `"missing":[]`)
}

// A copy has the own limits and the codes of the setters, but only for who may edit the
// original: a code is its solution.
func TestProblemClone_LimitsAndSolutions(t *testing.T) {
	setupAdminProblemDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Comment{}, &models.CommentLock{}))
	py := models.Language{Key: "PY3", Name: "Python 3"}
	require.NoError(t, db.DB.Create(&py).Error)
	source := models.Problem{Code: "sum", Name: "P", IsPublic: true, TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&source).Error)
	require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: source.ID, LanguageID: py.ID, TimeLimit: 3, MemoryLimit: 65536}).Error)
	require.NoError(t, db.DB.Create(&models.ProblemSolution{ProblemID: source.ID, IsMain: true, LanguageID: py.ID, Source: "secret", Expected: "AC", Version: 4, SavedByID: 1}).Error)

	clone := func(r *gin.Engine, code string) (limits, codes int64) {
		t.Helper()
		w := doRequest(r, http.MethodPost, "/p/sum/clone", `{"new_code":"`+code+`","new_name":"Copy","copy_settings":true}`)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var made models.Problem
		require.NoError(t, db.DB.Where("code = ?", code).First(&made).Error)
		require.NoError(t, db.DB.Model(&models.LanguageLimit{}).Where("problem_id = ?", made.ID).Count(&limits).Error)
		require.NoError(t, db.DB.Model(&models.ProblemSolution{}).Where("problem_id = ?", made.ID).Count(&codes).Error)
		return limits, codes
	}
	limits, codes := clone(superRouter(1, http.MethodPost, "/p/:code/clone", AdminProblemClone), "mine")
	require.EqualValues(t, 1, limits)
	require.EqualValues(t, 1, codes)
	reader := authedRouter(2, http.MethodPost, "/p/:code/clone", func(c *gin.Context) {
		c.Set("django_access", &auth.UserAccess{UserID: 2, IsActive: true, Perms: auth.PermSet{"judge.clone_problem": {}}})
		AdminProblemClone(c)
	})
	limits, codes = clone(reader, "theirs")
	require.EqualValues(t, 1, limits)
	require.Zero(t, codes, "the solution went to somebody who may only read the problem")
}

// Only some of those who may edit a public problem may hide it, and the page says who.
func TestProblem_WhoMayHide(t *testing.T) {
	setupAdminProblemDB(t)
	p := models.Problem{Code: "open", Description: "x", IsPublic: true, TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	for _, c := range []struct {
		perm string
		may  bool
	}{{"judge.edit_own_problem", false}, {"judge.create_private_problem", true}} {
		as := func(handler gin.HandlerFunc) gin.HandlerFunc {
			return func(ctx *gin.Context) {
				ctx.Set("django_access", &auth.UserAccess{UserID: 2, IsActive: true, Perms: auth.PermSet{c.perm: {}}})
				handler(ctx)
			}
		}
		detail := doRequest(authedRouter(2, http.MethodGet, "/p/:code", as(AdminProblemDetail)), http.MethodGet, "/p/open", "").Body.String()
		require.Contains(t, detail, fmt.Sprintf(`"can_hide":%v`, c.may))
		require.Contains(t, detail, `"can_publish":false`)
		w := doRequest(authedRouter(2, http.MethodPatch, "/p/:code", as(AdminProblemUpdate)), http.MethodPatch, "/p/open", `{"is_public":false}`)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, db.DB.First(&p, p.ID).Error)
		require.Equal(t, !c.may, p.IsPublic)
	}
}
