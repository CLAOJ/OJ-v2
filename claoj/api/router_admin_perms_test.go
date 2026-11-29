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
