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
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.LanguageLimit{},
	))
	db.DB = database
}

// The admin table reads flat snake_case fields, so the list must not hand back
// the raw model (Go field names) nor the whole Problem incl. its description.
func TestAdminLanguageLimitList_ReturnsSlimSnakeCaseRows(t *testing.T) {
	setupLanguageLimitDB(t)

	problem := models.Problem{
		Code: "sum", Name: "A Plus B", Description: "a very long statement",
		TimeLimit: 1, MemoryLimit: 262144, Points: 100,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17"}
	require.NoError(t, db.DB.Create(&lang).Error)
	require.NoError(t, db.DB.Create(&models.LanguageLimit{
		ProblemID: problem.ID, LanguageID: lang.ID, TimeLimit: 1.5, MemoryLimit: 262144,
	}).Error)

	router := superRouter(1, http.MethodGet, "/admin/language-limits", AdminLanguageLimitList)
	w := doRequest(router, http.MethodGet, "/admin/language-limits?page=1&page_size=20", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Data  []map[string]any `json:"data"`
		Total int64            `json:"total"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, int64(1), body.Total)
	require.Len(t, body.Data, 1)

	row := body.Data[0]
	require.EqualValues(t, problem.ID, row["problem_id"])
	require.Equal(t, "sum", row["problem_code"])
	require.Equal(t, "A Plus B", row["problem_name"])
	require.EqualValues(t, lang.ID, row["language_id"])
	require.Equal(t, "CPP17", row["language_key"])
	require.Equal(t, "C++17", row["language_name"])
	require.EqualValues(t, 1.5, row["time_limit"])
	require.EqualValues(t, 262144, row["memory_limit"])

	_, hasProblem := row["problem"]
	_, hasDescription := row["description"]
	require.False(t, hasProblem, "the full Problem object must not be embedded")
	require.False(t, hasDescription, "problem description must not leak into the list")
}

// Limits that no program can meet are refused; old ones stay until they are changed.
func TestAdminLanguageLimit_Range(t *testing.T) {
	setupAdminProblemDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Language{}, &models.LanguageLimit{}))
	problem := models.Problem{Code: "sum", Name: "P", TimeLimit: 1, MemoryLimit: 262144}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "PY3", Name: "Python 3"}
	require.NoError(t, db.DB.Create(&lang).Error)

	create := func(seconds, kb string) int {
		return doRequest(superRouter(1, http.MethodPost, "/l", AdminLanguageLimitCreate), http.MethodPost, "/l",
			`{"problem_id":`+itoa(problem.ID)+`,"language_id":`+itoa(lang.ID)+`,"time_limit":`+seconds+`,"memory_limit":`+kb+`}`).Code
	}
	require.Equal(t, http.StatusBadRequest, create("61", "262144"))
	require.Equal(t, http.StatusBadRequest, create("1", "1000"))
	old := models.LanguageLimit{ProblemID: problem.ID, LanguageID: lang.ID, TimeLimit: 90, MemoryLimit: 262144}
	require.NoError(t, db.DB.Create(&old).Error)
	update := func(body string) int {
		return doRequest(superRouter(1, http.MethodPatch, "/l/:id", AdminLanguageLimitUpdate), http.MethodPatch, "/l/"+itoa(old.ID), body).Code
	}
	require.Equal(t, http.StatusOK, update(`{"time_limit":90,"memory_limit":64000}`))
	require.Equal(t, http.StatusBadRequest, update(`{"time_limit":80}`))
	require.Equal(t, http.StatusBadRequest, update(`{"time_limit":-1}`))
	require.NoError(t, db.DB.First(&old, old.ID).Error)
	require.Equal(t, 90.0, old.TimeLimit)
	require.EqualValues(t, 64000, old.MemoryLimit)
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
