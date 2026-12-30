package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// A timed full blocks every write, including the editor and admin route
// groups; only the allowlist (tickets, appeal, account security) passes.
func TestBlockTimedFull_EditorGroup(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg := db.DB, config.C
	oldAudit := auditlog.Default
	t.Cleanup(func() { db.DB, config.C, auditlog.Default = oldDB, oldCfg, oldAudit })

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{},
		&models.AuthGroup{}, &models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserGroup{},
		&models.AuthGroupPermission{}, &models.AuthUserPermission{},
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Notification{}))
	db.DB = database
	config.C.App.JwtSecretKey = "router-restriction-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"
	auditlog.Default = auditlog.NewMemoryStore()

	// A problem setter and a staff tag manager, both timed-full: the perms would
	// let them through, so only the restriction block can stop them.
	setter := models.AuthUser{Username: "setter", IsActive: true}
	moderator := models.AuthUser{Username: "moderator", IsActive: true, IsStaff: true}
	require.NoError(t, db.DB.Create(&setter).Error)
	require.NoError(t, db.DB.Create(&moderator).Error)
	setterProfile := models.Profile{UserID: setter.ID, Timezone: "UTC", LanguageID: 1}
	moderatorProfile := models.Profile{UserID: moderator.ID, Timezone: "UTC", LanguageID: 1}
	require.NoError(t, db.DB.Create(&setterProfile).Error)
	require.NoError(t, db.DB.Create(&moderatorProfile).Error)

	ct := models.DjangoContentType{AppLabel: "judge", Model: "problem"}
	require.NoError(t, db.DB.Create(&ct).Error)
	for _, entry := range []struct {
		user models.AuthUser
		code string
	}{
		{setter, "add_problem"},
		{moderator, "add_contesttag"},
	} {
		perm := models.AuthPermission{Name: entry.code, ContentTypeID: ct.ID, Codename: entry.code}
		require.NoError(t, db.DB.Create(&perm).Error)
		require.NoError(t, db.DB.Create(&models.AuthUserPermission{
			UserID: entry.user.ID, PermissionID: perm.ID,
		}).Error)
	}

	ends := time.Now().Add(48 * time.Hour)
	_, err = restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: setterProfile.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)
	_, err = restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: moderatorProfile.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)

	router := NewRouter()
	call := func(user models.AuthUser, path string) *httptest.ResponseRecorder {
		token, _, _, err := auth.GenerateTokens(user.ID, user.Username, false, "", false)
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		adminCSRF(req)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	for _, c := range []struct {
		user models.AuthUser
		path string
	}{
		{setter, "/api/admin/problems"},
		{moderator, "/api/admin/contest-tags"},
		{setter, "/api/organization/1/problems"},
		{setter, "/api/organization/1/contests"},
	} {
		w := call(c.user, c.path)
		require.Equal(t, http.StatusForbidden, w.Code, "%s: %s", c.path, w.Body.String())
		var body struct {
			Error string `json:"error"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, "restricted", body.Error, c.path)
	}
}