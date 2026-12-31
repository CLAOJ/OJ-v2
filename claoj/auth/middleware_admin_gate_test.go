package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func runAdminGate(t *testing.T, userID uint, setUser bool) int {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	if setUser {
		c.Set("user_id", userID)
	}
	AdminRequiredMiddleware()(c)
	return w.Code
}

func TestAdminGate_AllowsSuperuserNotStaff(t *testing.T) {
	setupPermsDB(t)
	u := models.AuthUser{Username: "superonly", IsActive: true, IsStaff: false, IsSuperuser: true}
	require.NoError(t, db.DB.Create(&u).Error)
	require.Equal(t, http.StatusOK, runAdminGate(t, u.ID, true)) // not aborted -> recorder stays 200
}

// is_staff alone opens nothing; what opens the pages is in TestAdminPagesMatchTheRoutes.
func TestAdminGate_DeniesStaffWithoutPermission(t *testing.T) {
	setupPermsDB(t)
	u := models.AuthUser{Username: "staff", IsActive: true, IsStaff: true, IsSuperuser: false}
	require.NoError(t, db.DB.Create(&u).Error)
	require.Equal(t, http.StatusForbidden, runAdminGate(t, u.ID, true))
}

func TestAdminGate_DeniesPlainUser(t *testing.T) {
	setupPermsDB(t)
	u := models.AuthUser{Username: "plain", IsActive: true, IsStaff: false, IsSuperuser: false}
	require.NoError(t, db.DB.Create(&u).Error)
	require.Equal(t, http.StatusForbidden, runAdminGate(t, u.ID, true))
}

func TestAdminGate_DeniesAnonymous(t *testing.T) {
	setupPermsDB(t)
	require.Equal(t, http.StatusUnauthorized, runAdminGate(t, 0, false))
}

// An expired session opening a report link in the browser is sent to the
// frontend's renew page instead of a bare JSON 401; XHR still gets the 401.
func TestAdminGate_RenewRedirectForNavigation(t *testing.T) {
	run := func(navigate, refreshCookie bool) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/admin/contest/c1/plagiarism/report/p/cpp/match_1.html", nil)
		if navigate {
			c.Request.Header.Set("Sec-Fetch-Mode", "navigate")
		}
		if refreshCookie {
			c.Request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "x"})
		}
		AdminRequiredMiddleware()(c)
		return w
	}
	w := run(true, true)
	require.Equal(t, http.StatusFound, w.Code)
	require.Equal(t, "/auth/renew?next=%2Fapi%2Fadmin%2Fcontest%2Fc1%2Fplagiarism%2Freport%2Fp%2Fcpp%2Fmatch_1.html", w.Header().Get("Location"))
	require.Equal(t, http.StatusUnauthorized, run(false, true).Code)
	require.Equal(t, http.StatusUnauthorized, run(true, false).Code)
}
