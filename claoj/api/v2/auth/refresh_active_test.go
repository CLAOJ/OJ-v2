package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// /auth/refresh is a public route with no auth middleware, so nothing else in
// the handler touches the account. It has to read is_active itself: a banned,
// deactivated or self-deleted account whose refresh token is still inside its
// lifetime would otherwise rotate forever, because the access-token middleware
// (claoj/auth/middleware.go) is the only other place that refuses it.

const refreshSecret = "test-secret-key-for-jwt-tokens-generation-minimum-32-characters"

// setupRefreshDB gives the handler an auth_user table. Only that much is needed:
// the refresh path reads the account's is_active flag and nothing else.
func setupRefreshDB(t *testing.T) {
	t.Helper()

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	require.NoError(t, database.AutoMigrate(&models.AuthUser{}))
	db.DB = database

	RefreshStore = tokenstore.NewMemoryStore()
	config.C.App.JwtSecretKey = refreshSecret
}

// liveSession stores a fresh, unexpired refresh token for the account.
func liveSession(t *testing.T, user models.AuthUser) string {
	t.Helper()

	_, refreshToken, familyID, err := auth.GenerateTokensAs(user.ID, user.Username, false, "family-1", false, 0)
	require.NoError(t, err)
	require.NoError(t, RefreshStore.Save(refreshToken, tokenstore.Entry{
		UserID:    user.ID,
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(time.Hour),
		CreatedAt: time.Now(),
	}))
	return refreshToken
}

func refreshRequest(t *testing.T, refreshToken string) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/refresh", Refresh)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: refreshToken})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRefresh_KeepsAnActiveAccountSessionWorking(t *testing.T) {
	setupRefreshDB(t)
	require.NoError(t, db.DB.Create(&models.AuthUser{
		ID: 4, Username: "alice", IsActive: true, DateJoined: time.Now(),
	}).Error)

	token := liveSession(t, models.AuthUser{ID: 4, Username: "alice"})
	w := refreshRequest(t, token)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.NotEmpty(t, w.Body.String())
}

// The account closes (self-deletion, an admin, a ban) while a refresh token is
// still valid. The endpoint must answer 401 and rotate nothing, so a client that
// refreshes on 401 stops retrying instead of getting a working session back.
func TestRefresh_RefusesAnInactiveAccount(t *testing.T) {
	setupRefreshDB(t)
	// is_active carries a column default of 1, so GORM would omit the false on
	// insert; write it explicitly.
	require.NoError(t, db.DB.Create(&models.AuthUser{ID: 5, Username: "closed", DateJoined: time.Now()}).Error)
	require.NoError(t, db.DB.Model(&models.AuthUser{ID: 5}).UpdateColumn("is_active", false).Error)
	var stored models.AuthUser
	require.NoError(t, db.DB.First(&stored, 5).Error)
	require.False(t, stored.IsActive, "the fixture account is still active")

	user := models.AuthUser{ID: 5, Username: "closed"}
	token := liveSession(t, user)
	w := refreshRequest(t, token)

	require.Equal(t, http.StatusUnauthorized, w.Code, w.Body.String())
	assert.NotContains(t, w.Body.String(), "access_token")

	// No rotation: the presented token is still the current one, so the session
	// can simply die with its own expiry instead of being superseded by a token
	// nobody can use.
	entry, found, err := RefreshStore.Get(token)
	require.NoError(t, err)
	assert.True(t, found, "the presented token lost its session entry")
	assert.False(t, entry.Revoked, "the refresh token was rotated for an inactive account")
}