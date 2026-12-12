package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/csrf"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Unlinking a provider is a destructive settings write, so it must sit behind
// the CSRF double-submit check like every other protected write. The default
// CSRF config used to exclude the whole "/api/auth/oauth/" prefix, which turned
// the check off for this route (and for anything else added under it).
//
// Runs through the real router, so the registered path, the protected group's
// middleware chain and the CSRF exclusion are all exercised together.
func TestOAuthUnlinkRequiresCSRF(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg := db.DB, config.C
	t.Cleanup(func() { db.DB, config.C = oldDB, oldCfg })

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.UserRestriction{},
		&authHandlers.OAuthUserLink{},
	))
	db.DB = database
	config.C.App.JwtSecretKey = "router-test-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"

	user := models.AuthUser{
		Username: "linker", Email: "linker@example.com", Password: "stored-hash",
		IsActive: true,
	}
	require.NoError(t, database.Create(&user).Error)
	require.NoError(t, database.Create(&models.Profile{UserID: user.ID}).Error)
	require.NoError(t, database.Create(&authHandlers.OAuthUserLink{
		UserID: user.ID, Provider: "discord", ProviderID: "d1", Email: "d@example.com",
	}).Error)

	token, _, _, err := auth.GenerateTokens(user.ID, user.Username, false, "", false)
	require.NoError(t, err)

	var router *gin.Engine
	require.NotPanics(t, func() { router = NewRouter() })

	// SameSite=None session cookies make protected writes forgeable
	// cross-site: without the pair the request must be refused before the
	// handler runs.
	req := httptest.NewRequest(http.MethodDelete, "/api/auth/oauth/links/discord", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "csrf_token_missing")

	var links int64
	require.NoError(t, database.Model(&authHandlers.OAuthUserLink{}).Count(&links).Error)
	require.EqualValues(t, 1, links, "a request stopped by CSRF must not unlink")

	// With the matching pair the handler runs: the link is gone.
	req = httptest.NewRequest(http.MethodDelete, "/api/auth/oauth/links/discord", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	req.AddCookie(&http.Cookie{Name: csrf.CSRFTokenCookie, Value: "tok"})
	req.Header.Set(csrf.CSRFTokenHeader, "tok")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	require.NoError(t, database.Model(&authHandlers.OAuthUserLink{}).Count(&links).Error)
	require.Zero(t, links)
}
