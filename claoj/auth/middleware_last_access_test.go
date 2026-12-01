package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const lastAccessToken = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// seedStaleProfile creates an active account whose last_access is two days old.
func seedStaleProfile(t *testing.T) models.Profile {
	t.Helper()
	setupPermsDB(t)
	lastAccessSeen.Lock()
	lastAccessSeen.at = map[uint]time.Time{}
	lastAccessSeen.Unlock()

	u := models.AuthUser{Username: "active", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	tok := lastAccessToken
	p := models.Profile{
		UserID: u.ID, Timezone: "UTC", LanguageID: 1,
		ApiToken: &tok, LastAccess: time.Now().Add(-48 * time.Hour),
	}
	require.NoError(t, db.DB.Create(&p).Error)
	return p
}

func lastAccessOf(t *testing.T, id uint) time.Time {
	t.Helper()
	var p models.Profile
	require.NoError(t, db.DB.First(&p, id).Error)
	return p.LastAccess
}

// An authenticated request is activity: the profile page's "Seen ..." must not
// keep showing the registration date.
func TestRequiredMiddleware_UpdatesLastAccess(t *testing.T) {
	p := seedStaleProfile(t)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", lastAccessToken)
	RequiredMiddleware()(c)

	require.Equal(t, http.StatusOK, w.Code)
	require.WithinDuration(t, time.Now(), lastAccessOf(t, p.ID), time.Minute)
}

func TestOptionalMiddleware_UpdatesLastAccess(t *testing.T) {
	p := seedStaleProfile(t)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("Authorization", lastAccessToken)
	OptionalMiddleware()(c)

	require.WithinDuration(t, time.Now(), lastAccessOf(t, p.ID), time.Minute)
}

// One row write per user per interval, not one per request.
func TestTouchLastAccess_Throttled(t *testing.T) {
	p := seedStaleProfile(t)
	stale := lastAccessOf(t, p.ID)

	touchLastAccess(p.UserID)
	touchLastAccess(p.UserID)

	// The second call is inside the interval, so the row still holds the first
	// write. Overwrite it by hand and confirm the throttled call leaves it.
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", p.ID).
		UpdateColumn("last_access", stale).Error)
	touchLastAccess(p.UserID)
	require.WithinDuration(t, stale, lastAccessOf(t, p.ID), time.Second)
}