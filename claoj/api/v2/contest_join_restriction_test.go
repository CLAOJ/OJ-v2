package v2

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/stretchr/testify/require"
)

// join calls ContestJoin for a user with the given restriction already issued.
func join(t *testing.T, userID uint, key string, kind string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/contest/"+key+"/join", nil)
	authedRouter(userID, http.MethodPost, "/contest/:key/join", ContestJoin).ServeHTTP(w, req)
	return w
}

func TestContestJoin_VirtualNeedsSubmit(t *testing.T) {
	fx := setupSubmitDB(t)
	p := restrictionProfileOf(t, fx.userID)
	now := time.Now()
	ct := models.Contest{
		Key: "ended", Name: "Ended", StartTime: now.Add(-3 * time.Hour),
		EndTime: now.Add(-time.Hour), IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&ct).Error)

	issueRestrictionFor(t, p.ID, restriction.KindSubmit)
	requireRestricted(t, join(t, fx.userID, "ended", restriction.KindSubmit), restriction.KindSubmit)

	// A live contest is not what `submit` blocks.
	running := models.Contest{
		Key: "live", Name: "Live", StartTime: now.Add(-time.Hour),
		EndTime: now.Add(time.Hour), IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&running).Error)
	require.Equal(t, http.StatusOK, join(t, fx.userID, "live", restriction.KindSubmit).Code)
}

func TestContestJoin_LiveNeedsContest(t *testing.T) {
	fx := setupSubmitDB(t)
	p := restrictionProfileOf(t, fx.userID)
	now := time.Now()
	running := models.Contest{
		Key: "live2", Name: "Live", StartTime: now.Add(-time.Hour),
		EndTime: now.Add(time.Hour), IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&running).Error)

	issueRestrictionFor(t, p.ID, restriction.KindContest)
	requireRestricted(t, join(t, fx.userID, "live2", restriction.KindContest), restriction.KindContest)

	// `submit` alone does not block joining a live contest.
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).Where("1 = 1").
		Update("lifted_at", time.Now()).Error)
	issueRestrictionFor(t, p.ID, restriction.KindSubmit)
	require.Equal(t, http.StatusOK, join(t, fx.userID, "live2", restriction.KindSubmit).Code)
}