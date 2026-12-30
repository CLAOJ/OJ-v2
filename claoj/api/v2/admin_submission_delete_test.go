package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupSubmissionDeleteDB(t *testing.T) {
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
		&models.ExamAttempt{}, &models.ExamAttemptProblem{}, &models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Judge{}, &models.Submission{},
		&models.AuthGroup{}, &models.DjangoContentType{}, &models.AuthPermission{},
		&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{},
	))
	db.DB = database
}

func TestAdminSubmissionDelete_MapsServiceErrors(t *testing.T) {
	setupSubmissionDeleteDB(t)
	queued := models.Submission{UserID: 1, ProblemID: 1, LanguageID: 1, Date: time.Now(), Status: "QU"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&queued).Error)

	root := models.AuthUser{Username: "root", IsActive: true, IsStaff: true, IsSuperuser: true}
	require.NoError(t, db.DB.Create(&root).Error)
	router := authedRouter(root.ID, http.MethodDelete, "/admin/submission/:id", AdminSubmissionDelete)

	require.Equal(t, http.StatusNotFound, doRequest(router, http.MethodDelete, "/admin/submission/999", "").Code)
	require.Equal(t, http.StatusBadRequest, doRequest(router, http.MethodDelete, "/admin/submission/abc", "").Code)

	w := doRequest(router, http.MethodDelete, "/admin/submission/1", "")
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "abort it first")

	var n int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Count(&n).Error)
	require.Equal(t, int64(1), n)
}

func TestAdminSubmissionDelete_PlainStaffIsForbidden(t *testing.T) {
	setupSubmissionDeleteDB(t)
	p := models.Problem{Code: "p1", Name: "P1"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	done := models.Submission{UserID: 1, ProblemID: p.ID, LanguageID: 1, Date: time.Now(), Status: "D"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&done).Error)
	staff := models.AuthUser{Username: "staff", IsActive: true, IsStaff: true}
	require.NoError(t, db.DB.Create(&staff).Error)

	router := authedRouter(staff.ID, http.MethodDelete, "/admin/submission/:id", AdminSubmissionDelete)
	w := doRequest(router, http.MethodDelete, "/admin/submission/1", "")
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "you do not have permission to delete this submission")

	var n int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = ?", done.ID).Count(&n).Error)
	require.Equal(t, int64(1), n, "a forbidden delete must leave the row")
}
