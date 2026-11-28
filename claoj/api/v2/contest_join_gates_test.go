package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func countParticipations(t *testing.T, contestID, profileID uint) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.DB.Model(&models.ContestParticipation{}).
		Where("contest_id = ? AND user_id = ?", contestID, profileID).Count(&n).Error)
	return n
}

// v1 ContestJoin refuses banned users, enforces limit_join_organizations and
// requires the access code; v2 created the participation regardless
// (audit finding ContestJoin-skips-join-gates).
func TestContestJoin_EnforcesJoinGates(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	join := func(userID uint, body string) int {
		r := authedRouter(userID, http.MethodPost, "/contest/:key/join", ContestJoin)
		return doRequest(r, http.MethodPost, "/contest/c1/join", body).Code
	}

	t.Run("access code", func(t *testing.T) {
		require.NoError(t, db.DB.Model(&f.contest).Update("access_code", "s3cret").Error)
		t.Cleanup(func() { db.DB.Model(&f.contest).Update("access_code", "") })
		require.Equal(t, http.StatusForbidden, join(f.alice.ID, ""))
		require.Equal(t, http.StatusForbidden, join(f.alice.ID, `{"access_code":"wrong"}`))
		require.Zero(t, countParticipations(t, f.contest.ID, f.aliceP.ID))
		require.Equal(t, http.StatusOK, join(f.alice.ID, `{"access_code":"s3cret"}`))
		require.EqualValues(t, 1, countParticipations(t, f.contest.ID, f.aliceP.ID))
	})

	t.Run("banned user", func(t *testing.T) {
		require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_banned_users (contest_id, profile_id) VALUES (?, ?)", f.contest.ID, f.bobP.ID).Error)
		require.Equal(t, http.StatusForbidden, join(f.bob.ID, ""))
		require.Zero(t, countParticipations(t, f.contest.ID, f.bobP.ID))
	})

	t.Run("join organizations", func(t *testing.T) {
		org := models.Organization{Name: "Org", Slug: "org", ShortName: "o", About: "a", CreationDate: time.Now()}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&org).Error)
		require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_join_organizations (contest_id, organization_id) VALUES (?, ?)", f.contest.ID, org.ID).Error)
		require.NoError(t, db.DB.Model(&f.contest).Update("limit_join_organizations", true).Error)
		require.Equal(t, http.StatusForbidden, join(f.carol.ID, ""))
		require.Zero(t, countParticipations(t, f.contest.ID, f.carolP.ID))
		require.NoError(t, db.DB.Exec("INSERT INTO judge_profile_organizations (profile_id, organization_id) VALUES (?, ?)", f.carolP.ID, org.ID).Error)
		require.Equal(t, http.StatusOK, join(f.carol.ID, ""))
	})
}
