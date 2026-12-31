package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestLessonRoutes_Permissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg, oldAudit := db.DB, config.C, auditlog.Default
	t.Cleanup(func() { db.DB, config.C, auditlog.Default = oldDB, oldCfg, oldAudit })

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{},
		&models.AuthGroup{}, &models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserGroup{},
		&models.AuthGroupPermission{}, &models.AuthUserPermission{},
		&models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{}, &models.LessonProblem{}))
	db.DB = database
	config.C.App.JwtSecretKey = "router-perms-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"
	auditlog.Default = auditlog.NewMemoryStore()

	editor := models.AuthUser{Username: "editor", IsActive: true}
	plain := models.AuthUser{Username: "plain", IsActive: true}
	require.NoError(t, db.DB.Create(&editor).Error)
	require.NoError(t, db.DB.Create(&plain).Error)
	ct := models.DjangoContentType{AppLabel: "judge", Model: "lesson"}
	require.NoError(t, db.DB.Create(&ct).Error)
	perm := models.AuthPermission{Name: "edit", ContentTypeID: ct.ID, Codename: "edit_lesson"}
	require.NoError(t, db.DB.Create(&perm).Error)
	group := models.AuthGroup{Name: "authors"}
	require.NoError(t, db.DB.Omit("Permissions").Create(&group).Error)
	require.NoError(t, db.DB.Create(&models.AuthGroupPermission{GroupID: group.ID, PermissionID: perm.ID}).Error)
	require.NoError(t, db.DB.Create(&models.AuthUserGroup{UserID: editor.ID, GroupID: group.ID}).Error)

	router := NewRouter()
	call := func(user models.AuthUser, method, path string, csrf bool) int {
		token, _, _, err := auth.GenerateTokens(user.ID, user.Username, false, "", false)
		require.NoError(t, err)
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		if csrf && method != http.MethodGet {
			adminCSRF(req)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}

	editRoutes := []struct{ method, path string }{
		{http.MethodGet, "/api/admin/courses"},
		{http.MethodGet, "/api/admin/lessons"},
		{http.MethodGet, "/api/admin/lesson-stats"},
		{http.MethodGet, "/api/admin/lesson/1"},
		{http.MethodPost, "/api/admin/lessons"},
		{http.MethodPatch, "/api/admin/lesson/1"},
		{http.MethodGet, "/api/admin/lesson-tracks"},
		{http.MethodPost, "/api/admin/lesson-tracks"},
		{http.MethodPatch, "/api/admin/lesson-track/1"},
	}
	publishRoutes := []struct{ method, path string }{
		{http.MethodPost, "/api/admin/courses"},
		{http.MethodPatch, "/api/admin/course/1"},
		{http.MethodDelete, "/api/admin/course/1"},
		{http.MethodPost, "/api/admin/lesson/1/publish"},
		{http.MethodPost, "/api/admin/lesson/1/unpublish"},
		{http.MethodDelete, "/api/admin/lesson/1"},
		{http.MethodPost, "/api/admin/lesson-stages"},
		{http.MethodPatch, "/api/admin/lesson-stage/1"},
		{http.MethodDelete, "/api/admin/lesson-stage/1"},
		{http.MethodPut, "/api/admin/lesson-order"},
		{http.MethodDelete, "/api/admin/lesson-track/1"},
	}

	// Past the gates: list answers, the empty create body fails validation.
	require.Equal(t, http.StatusOK, call(editor, http.MethodGet, "/api/admin/lessons", true))
	require.Equal(t, http.StatusOK, call(editor, http.MethodGet, "/api/admin/courses", true))
	require.Equal(t, http.StatusBadRequest, call(editor, http.MethodPost, "/api/admin/lessons", true))
	require.Equal(t, http.StatusNotFound, call(editor, http.MethodGet, "/api/admin/lesson/1", true))
	require.Equal(t, http.StatusForbidden, call(editor, http.MethodPost, "/api/admin/lessons", false), "no CSRF token")
	for _, r := range publishRoutes {
		require.Equal(t, http.StatusForbidden, call(editor, r.method, r.path, true), "%s %s", r.method, r.path)
	}
	for _, r := range append(editRoutes, publishRoutes...) {
		require.Equal(t, http.StatusForbidden, call(plain, r.method, r.path, true), "%s %s", r.method, r.path)
	}
}
