package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const restrictedToken = "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

// setupRestrictionDB seeds an active account with an API token and the tables
// the restriction package needs.
func setupRestrictionDB(t *testing.T) models.Profile {
	t.Helper()
	setupPermsDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Notification{},
	))
	u := models.AuthUser{Username: "restricted", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	tok := restrictedToken
	p := models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1, ApiToken: &tok}
	require.NoError(t, db.DB.Create(&p).Error)
	return p
}

func issueFor(t *testing.T, p models.Profile, kind string, ends *time.Time) models.UserRestriction {
	t.Helper()
	row, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: p.ID, Kind: kind, Reason: "behaviour", EndsAt: ends,
	}, time.Now())
	require.NoError(t, err)
	return row
}

// routerWith registers one route behind RequiredMiddleware plus the extra
// middleware, so c.FullPath() is populated like in production.
func routerWith(method, path string, mw gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api") // same prefix as api/router.go, so FullPath matches prod
	g.Use(RequiredMiddleware(), mw)
	g.Handle(method, path, func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	return r
}

func do(r *gin.Engine, method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api"+path, nil)
	req.Header.Set("Authorization", "Bearer "+restrictedToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRequireUnrestricted_Blocks(t *testing.T) {
	p := setupRestrictionDB(t)
	issueFor(t, p, restriction.KindSubmit, nil)
	w := do(routerWith(http.MethodPost, "/submit", RequireUnrestricted(restriction.KindSubmit)), http.MethodPost, "/submit")

	require.Equal(t, http.StatusForbidden, w.Code)
	var body struct {
		Error  string  `json:"error"`
		Kind   string  `json:"kind"`
		Reason string  `json:"reason"`
		EndsAt *string `json:"ends_at"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "restricted", body.Error)
	require.Equal(t, restriction.KindSubmit, body.Kind)
	require.Equal(t, "behaviour", body.Reason)
	require.Nil(t, body.EndsAt)
}

func TestRequireUnrestricted_OtherKindPasses(t *testing.T) {
	p := setupRestrictionDB(t)
	issueFor(t, p, restriction.KindComment, nil)
	w := do(routerWith(http.MethodPost, "/submit", RequireUnrestricted(restriction.KindSubmit)), http.MethodPost, "/submit")
	require.Equal(t, http.StatusOK, w.Code)
}

// The API token path must not be a bypass: the same 403 as a browser session.
func TestRequireUnrestricted_APIToken(t *testing.T) {
	p := setupRestrictionDB(t)
	ends := time.Now().Add(24 * time.Hour)
	issueFor(t, p, restriction.KindPost, &ends)

	r := routerWith(http.MethodPost, "/blogs", RequireUnrestricted(restriction.KindPost))
	w := do(r, http.MethodPost, "/blogs")

	require.Equal(t, http.StatusForbidden, w.Code)
	var body struct {
		Error  string `json:"error"`
		EndsAt string `json:"ends_at"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "restricted", body.Error)
	require.NotEmpty(t, body.EndsAt)
}

func TestBlockTimedFull_AllowsTicketAndBlocksComment(t *testing.T) {
	p := setupRestrictionDB(t)
	ends := time.Now().Add(48 * time.Hour)
	issueFor(t, p, restriction.KindFull, &ends)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api") // same prefix as api/router.go
	g.Use(RequiredMiddleware(), BlockTimedFull())
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }
	g.POST("/tickets", ok)
	g.POST("/ticket/:id/message", ok)
	g.POST("/comments", ok)

	require.Equal(t, http.StatusOK, do(r, http.MethodPost, "/tickets").Code)
	require.Equal(t, http.StatusOK, do(r, http.MethodPost, "/ticket/3/message").Code)
	blocked := do(r, http.MethodPost, "/comments")
	require.Equal(t, http.StatusForbidden, blocked.Code)
	var body struct{ Error, Kind string }
	require.NoError(t, json.Unmarshal(blocked.Body.Bytes(), &body))
	require.Equal(t, "restricted", body.Error)
	require.Equal(t, restriction.KindFull, body.Kind)
}

func TestBlockTimedFull_GETPasses(t *testing.T) {
	p := setupRestrictionDB(t)
	ends := time.Now().Add(48 * time.Hour)
	issueFor(t, p, restriction.KindFull, &ends)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api")
	g.Use(RequiredMiddleware(), BlockTimedFull())
	g.GET("/comments", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	require.Equal(t, http.StatusOK, do(r, http.MethodGet, "/comments").Code)
}