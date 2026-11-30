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

// v1 Django admin: is_staff opens the admin site, but each model still needs
// its own permission. A staff account with no permissions must not read every
// submission's source, edit site config, or toggle judges.
func TestAdminRoutes_StaffWithoutPermsDenied(t *testing.T) {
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
		&models.AuthGroupPermission{}, &models.AuthUserPermission{}))
	db.DB = database
	config.C.App.JwtSecretKey = "router-perms-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"
	auditlog.Default = auditlog.NewMemoryStore()

	staff := models.AuthUser{Username: "staff", IsActive: true, IsStaff: true}
	require.NoError(t, db.DB.Create(&staff).Error)
	token, _, _, err := auth.GenerateTokens(staff.ID, staff.Username, false, "", false)
	require.NoError(t, err)
	router := NewRouter()

	for _, r := range []struct{ method, path string }{
		{http.MethodGet, "/api/admin/submission/1"},
		{http.MethodGet, "/api/admin/submissions"},
		{http.MethodGet, "/api/admin/solutions"},
		{http.MethodPatch, "/api/admin/misc-config/1"},
		{http.MethodPost, "/api/admin/judge/1/disable"},
		{http.MethodPost, "/api/admin/contest-tags"},
		{http.MethodGet, "/api/audit-logs"},
	} {
		req := httptest.NewRequest(r.method, r.path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		if r.method != http.MethodGet {
			adminCSRF(req)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusForbidden, w.Code, "%s %s: %s", r.method, r.path, w.Body.String())
	}
}

// v1 /problems/create (ProblemCreate) needs only judge.add_problem, not
// is_staff: a non-staff problem setter whose group grants add_problem must
// reach the create handler, yet stay out of the real admin surface.
func TestProblemEditorRoutes_NonStaffWithPerm(t *testing.T) {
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
		&models.AuthGroupPermission{}, &models.AuthUserPermission{}))
	db.DB = database
	config.C.App.JwtSecretKey = "router-perms-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"
	auditlog.Default = auditlog.NewMemoryStore()

	setter := models.AuthUser{Username: "setter", IsActive: true}
	plain := models.AuthUser{Username: "plain", IsActive: true}
	require.NoError(t, db.DB.Create(&setter).Error)
	require.NoError(t, db.DB.Create(&plain).Error)
	ct := models.DjangoContentType{AppLabel: "judge", Model: "problem"}
	require.NoError(t, db.DB.Create(&ct).Error)
	perm := models.AuthPermission{Name: "add", ContentTypeID: ct.ID, Codename: "add_problem"}
	require.NoError(t, db.DB.Create(&perm).Error)
	group := models.AuthGroup{Name: "setters"}
	require.NoError(t, db.DB.Omit("Permissions").Create(&group).Error)
	require.NoError(t, db.DB.Create(&models.AuthGroupPermission{GroupID: group.ID, PermissionID: perm.ID}).Error)
	require.NoError(t, db.DB.Create(&models.AuthUserGroup{UserID: setter.ID, GroupID: group.ID}).Error)

	router := NewRouter()
	call := func(user models.AuthUser, method, path string) *httptest.ResponseRecorder {
		token, _, _, err := auth.GenerateTokens(user.ID, user.Username, false, "", false)
		require.NoError(t, err)
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		if method != http.MethodGet {
			adminCSRF(req)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// Past the gates: the empty body fails validation in the handler.
	w := call(setter, http.MethodPost, "/api/admin/problems")
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	// Without add_problem the permission gate refuses.
	require.Equal(t, http.StatusForbidden, call(plain, http.MethodPost, "/api/admin/problems").Code)
	// The staff-only admin surface stays closed to the setter.
	require.Equal(t, http.StatusForbidden, call(setter, http.MethodGet, "/api/admin/users").Code)
	require.Equal(t, http.StatusForbidden, call(setter, http.MethodPost, "/api/admin/contest-tags").Code)
}
