package v2

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// A problem without tests cannot be judged: the submission is refused, not stored
// to end as an internal error.
func TestSubmit_ProblemWithoutTests(t *testing.T) {
	setupVisibilityDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserRestriction{}, &models.ContestProblem{}, &models.ContestParticipation{}))
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(config.C.App.ProblemDataRoot, "other"), 0o755))
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	u := models.AuthUser{Username: "solver", IsActive: true, DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&u).Error)
	profile := models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1}
	require.NoError(t, db.DB.Create(&profile).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17"}
	require.NoError(t, db.DB.Create(&lang).Error)
	p := models.Problem{Code: "empty", Name: "P", IsPublic: true}
	require.NoError(t, db.DB.Create(&p).Error)
	require.NoError(t, db.DB.Model(&p).Association("AllowedLangs").Append(&lang))

	r := gin.New()
	r.POST("/problem/:code/submit", func(c *gin.Context) { c.Set("user_id", u.ID); Submit(c) })
	submit := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/problem/empty/submit", strings.NewReader(`{"language":"CPP17","source":"int main(){}"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	w := submit()

	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"code":"no_tests"`)
	var n int64
	db.DB.Model(&models.Submission{}).Count(&n)
	require.Zero(t, n)

	// Why they may not submit at all comes first.
	restricted := models.UserRestriction{UserID: profile.ID, Kind: "submit", Reason: "x", StartsAt: time.Now().Add(-time.Hour), CreatedAt: time.Now()}
	require.NoError(t, db.DB.Create(&restricted).Error)
	w = submit()
	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "restricted")
	require.NoError(t, db.DB.Delete(&restricted).Error)

	require.NoError(t, db.DB.Model(&p).Update("is_manually_managed", true).Error)
	require.NotEqual(t, http.StatusConflict, submit().Code, "its judge files are not the site's business")
}
