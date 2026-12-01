package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestContestRegister(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ContestRegistration{}))
	call := func(userID uint, method string) int {
		r := authedRouter(userID, method, "/contest/:key/register", map[string]func(*gin.Context){
			http.MethodPost: ContestRegister, http.MethodDelete: ContestUnregister,
		}[method])
		return doRequest(r, method, "/contest/c1/register", "").Code
	}
	count := func() int64 { return registrationCount(f.contest.ID) }

	// Running contest: registration is closed.
	require.Equal(t, http.StatusBadRequest, call(f.alice.ID, http.MethodPost))

	start := time.Now().Add(24 * time.Hour)
	require.NoError(t, db.DB.Model(&f.contest).Updates(map[string]any{"start_time": start, "end_time": start.Add(time.Hour)}).Error)

	// Twice is idempotent; an access code is not asked at registration.
	require.NoError(t, db.DB.Model(&f.contest).Update("access_code", "s3cret").Error)
	require.Equal(t, http.StatusOK, call(f.alice.ID, http.MethodPost))
	require.Equal(t, http.StatusOK, call(f.alice.ID, http.MethodPost))
	require.EqualValues(t, 1, count())

	// Banned users cannot register.
	require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_banned_users (contest_id, profile_id) VALUES (?, ?)", f.contest.ID, f.bobP.ID).Error)
	require.Equal(t, http.StatusForbidden, call(f.bob.ID, http.MethodPost))
	require.EqualValues(t, 1, count())

	require.Equal(t, http.StatusOK, call(f.alice.ID, http.MethodDelete))
	require.Zero(t, count())
}
