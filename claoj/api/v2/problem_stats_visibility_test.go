package v2

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupVisibilityDB(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.AuthUser{}, &models.AuthGroup{}, &models.DjangoContentType{}, &models.AuthPermission{},
		&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{},
		&models.Profile{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}, &models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.Organization{},
	))
	db.DB = database
}

func getAnon(r *gin.Engine, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

// Stats for a problem the caller cannot view must 404 like ProblemDetail
// (audit finding stats.go:ProblemStats:problem-visibility).
func TestProblemStats_HiddenProblemIs404(t *testing.T) {
	setupVisibilityDB(t)
	require.NoError(t, db.DB.Create(&models.Problem{Code: "hidden", Name: "H", IsPublic: false}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{Code: "pub", Name: "P", IsPublic: true}).Error)

	r := gin.New()
	r.GET("/problem/:code/stats", ProblemStats)
	require.Equal(t, http.StatusNotFound, getAnon(r, "/problem/hidden/stats").Code)
	require.Equal(t, http.StatusOK, getAnon(r, "/problem/pub/stats").Code)
}
