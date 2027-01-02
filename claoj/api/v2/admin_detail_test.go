package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/api/v2/contest"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// setupAdminDetailDB migrates everything the problem and contest admin
// detail/update handlers touch. judge_contestproblem is recreated because
// Contest's many2many leaves a bare join table without id/points.
func setupAdminDetailDB(t *testing.T) {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestTag{},
		&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.ContestParticipation{}, &models.Submission{}, &models.ContestSubmission{},
		// Django auth tables, so auth.GetAccess resolves real permission rows.
		&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserPermission{},
		&models.AuthGroup{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{},
		&models.Rating{},
	))
	require.NoError(t, database.Migrator().DropTable("judge_contestproblem"))
	require.NoError(t, database.Migrator().CreateTable(&models.ContestProblem{}))
	db.DB = database
	problemService = nil
	contestService = nil
}

func TestAdminProblemDetail_IsFlatSnakeCase(t *testing.T) {
	setupAdminDetailDB(t)
	u := models.AuthUser{Username: "alice", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	prof := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&prof).Error)
	p := models.Problem{Code: "aplusb", Name: "A+B", PdfURL: "/pdf/aplusb.pdf"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	require.NoError(t, db.DB.Model(&p).Association("Authors").Append(&prof))

	router := authedRouter(u.ID, http.MethodGet, "/admin/problem/:code", AdminProblemDetail)
	w := doRequest(router, http.MethodGet, "/admin/problem/aplusb", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "aplusb", body["code"])
	require.Equal(t, "/pdf/aplusb.pdf", body["pdf_url"])
	require.Equal(t, []any{float64(prof.ID)}, body["author_ids"])
	require.Equal(t, []any{map[string]any{"id": float64(prof.ID), "username": "alice"}}, body["authors"])
	require.Equal(t, []any{}, body["type_ids"])
	require.NotContains(t, body, "problem", "detail must not be nested")
}

func TestAdminProblemUpdate_UnknownAuthorIs400(t *testing.T) {
	setupAdminDetailDB(t)
	p := models.Problem{Code: "p2", Name: "P2"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)

	router := authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate)
	w := doRequest(router, http.MethodPatch, "/admin/problem/p2", `{"author_ids":[777]}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

var _ gin.HandlerFunc = AdminProblemDetail

func TestAdminContestDetail_IsFlatWithProblemsAndSeconds(t *testing.T) {
	setupAdminDetailDB(t)
	limit := int64(5400 * 1_000_000)
	start := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	c := models.Contest{Key: "tik25", Name: "TiK25", StartTime: start, EndTime: start.Add(5 * time.Hour), TimeLimit: &limit}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
	p := models.Problem{Code: "knap", Name: "Knapsack"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ContestID: c.ID, ProblemID: p.ID, Points: 100, Order: 1}).Error)

	router := authedRouter(1, http.MethodGet, "/admin/contest/:key", AdminContestDetail)
	w := doRequest(router, http.MethodGet, "/admin/contest/tik25", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "tik25", body["key"])
	require.Equal(t, float64(5400), body["time_limit"])
	problems := body["problems"].([]any)
	require.Len(t, problems, 1)
	require.Equal(t, "knap", problems[0].(map[string]any)["code"])
	require.NotContains(t, body, "contest")
}

// The public detail payload exposes the stored Django DurationField in
// microseconds, while the admin API keeps speaking seconds (the unit admin
// forms send). Guard both sides of that contract in one test.
func TestContestDetail_TimeLimitMicrosecondsVsAdminSeconds(t *testing.T) {
	setupAdminDetailDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ContestAnnouncement{}))

	limit := int64(5400 * 1_000_000)
	start := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	ct := models.Contest{
		Key: "units", Name: "Units", Description: "d",
		StartTime: start, EndTime: start.Add(5 * time.Hour), TimeLimit: &limit, IsVisible: true,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(http.MethodGet, "/contest/:key", contest.ContestDetail)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/units", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var publicBody map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &publicBody))
	require.Equal(t, float64(5400*1_000_000), publicBody["time_limit"])
	require.Equal(t, true, publicBody["is_visible"])

	// Its editor is told that the page is hidden.
	require.NoError(t, db.DB.Model(&ct).Update("is_visible", false).Error)
	hidden := doRequest(superRouter(1, http.MethodGet, "/contest/:key", contest.ContestDetail), http.MethodGet, "/contest/units", "")
	require.Equal(t, http.StatusOK, hidden.Code, hidden.Body.String())
	require.NoError(t, json.Unmarshal(hidden.Body.Bytes(), &publicBody))
	require.Equal(t, []any{false, true}, []any{publicBody["is_visible"], publicBody["can_edit"]})

	adminRouter := authedRouter(1, http.MethodGet, "/admin/contest/:key", AdminContestDetail)
	adminResp := doRequest(adminRouter, http.MethodGet, "/admin/contest/units", "")
	require.Equal(t, http.StatusOK, adminResp.Code, adminResp.Body.String())
	var adminBody map[string]any
	require.NoError(t, json.Unmarshal(adminResp.Body.Bytes(), &adminBody))
	require.Equal(t, float64(5400), adminBody["time_limit"])
}

func TestAdminContestUpdate_TimeLimitSecondsAndBadFormat(t *testing.T) {
	setupAdminDetailDB(t)
	start := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	c := models.Contest{Key: "c2", Name: "C2", StartTime: start, EndTime: start.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)

	router := authedRouter(1, http.MethodPatch, "/admin/contest/:key", AdminContestUpdate)
	w := doRequest(router, http.MethodPatch, "/admin/contest/c2", `{"time_limit": 1800}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var stored models.Contest
	require.NoError(t, db.DB.First(&stored, c.ID).Error)
	require.Equal(t, int64(1800*1_000_000), *stored.TimeLimit)

	w = doRequest(router, http.MethodPatch, "/admin/contest/c2", `{"format_name": "nope"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminContestUpdate_RemovingSolvedProblemIs409(t *testing.T) {
	setupAdminDetailDB(t)
	start := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	c := models.Contest{Key: "c409", Name: "C", StartTime: start, EndTime: start.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
	p := models.Problem{Code: "hard", Name: "Hard"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	cp := models.ContestProblem{ContestID: c.ID, ProblemID: p.ID, Points: 100, Order: 1}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&cp).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: 1, ProblemID: cp.ID, ParticipationID: 1}).Error)

	router := authedRouter(1, http.MethodPatch, "/admin/contest/:key", AdminContestUpdate)
	w := doRequest(router, http.MethodPatch, "/admin/contest/c409", `{"problems": []}`)
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "hard")
}
