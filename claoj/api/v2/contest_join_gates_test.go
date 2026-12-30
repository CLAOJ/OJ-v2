package v2

import (
	"encoding/json"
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

// v1 ContestJoin.join_contest: editors and testers spectate (virtual = -1),
// may enter before the start, and an ended contest always starts a new
// virtual participation numbered after the caller's last one.
func TestContestJoin_V1ParticipationKinds(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	join := func(userID uint) int {
		r := authedRouter(userID, http.MethodPost, "/contest/:key/join", ContestJoin)
		return doRequest(r, http.MethodPost, "/contest/c1/join", "").Code
	}
	virtuals := func(profileID uint) []int {
		var v []int
		db.DB.Model(&models.ContestParticipation{}).Where("contest_id = ? AND user_id = ?", f.contest.ID, profileID).
			Order("virtual").Pluck("virtual", &v)
		return v
	}

	// A tester joining before the start spectates; a plain user is refused.
	require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_testers (contest_id, profile_id) VALUES (?, ?)", f.contest.ID, f.bobP.ID).Error)
	now := time.Now()
	require.NoError(t, db.DB.Model(&f.contest).Updates(map[string]any{"start_time": now.Add(time.Hour), "end_time": now.Add(2 * time.Hour)}).Error)
	require.Equal(t, http.StatusForbidden, join(f.alice.ID))
	require.Equal(t, http.StatusOK, join(f.bob.ID))
	require.Equal(t, []int{models.ParticipationSpectate}, virtuals(f.bobP.ID))

	// Running: a plain user goes live.
	require.NoError(t, db.DB.Model(&f.contest).Updates(map[string]any{"start_time": now.Add(-time.Hour), "end_time": now.Add(time.Hour)}).Error)
	require.Equal(t, http.StatusOK, join(f.alice.ID))
	require.Equal(t, []int{models.ParticipationLive}, virtuals(f.aliceP.ID))

	// Ended: joining after the last run is a fresh virtual one, even without
	// {"virtual":true}; joining during a run leads back into it.
	require.NoError(t, db.DB.Model(&f.contest).Updates(map[string]any{"start_time": now.Add(-3 * time.Hour), "end_time": now.Add(-time.Hour)}).Error)
	require.Equal(t, http.StatusOK, join(f.alice.ID))
	require.Equal(t, http.StatusOK, join(f.alice.ID))
	require.Equal(t, []int{0, 1}, virtuals(f.aliceP.ID))
	leave := authedRouter(f.alice.ID, http.MethodPost, "/contest/:key/leave", ContestLeave)
	require.Equal(t, http.StatusOK, doRequest(leave, http.MethodPost, "/contest/c1/leave", "").Code)
	require.Equal(t, http.StatusOK, join(f.alice.ID))
	require.Equal(t, []int{0, 1, 2}, virtuals(f.aliceP.ID))
}

// v1 ContestRanking: a hidden scoreboard lists only the viewer's own live row
// (rank "???", 0 here); a visible one lists disqualified rows last instead of
// dropping them.
func TestContestRanking_V1HiddenAndDisqualified(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	part := func(p models.Profile, score float64, dq bool) {
		require.NoError(t, db.DB.Create(&models.ContestParticipation{ContestID: f.contest.ID, UserID: p.ID,
			RealStart: time.Now().Add(-time.Hour), Score: score, IsDisqualified: dq}).Error)
	}
	part(f.aliceP, 100, true)
	part(f.bobP, 50, false)
	ranking := func(userID uint) map[string]any {
		r := authedRouter(userID, http.MethodGet, "/contest/:key/ranking", ContestRanking)
		w := doRequest(r, http.MethodGet, "/contest/c1/ranking", "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	names := func(body map[string]any) (out []string) {
		for _, r := range body["rankings"].([]any) {
			out = append(out, r.(map[string]any)["username"].(string))
		}
		return out
	}

	require.Equal(t, []string{"bob", "alice"}, names(ranking(f.carol.ID)), "disqualified alice sorts last")

	require.NoError(t, db.DB.Model(&f.contest).Update("scoreboard_visibility", "C").Error)
	body := ranking(f.bob.ID)
	require.Equal(t, true, body["scoreboard_hidden"])
	require.Equal(t, []string{"bob"}, names(body))
	require.EqualValues(t, 0, body["rankings"].([]any)[0].(map[string]any)["rank"])
	require.Empty(t, names(ranking(f.carol.ID)), "a non-participant sees no rows")
}

// v1 join_contest ends with contest.update_user_count(): live entries in
// user_count, live + virtual runs (not spectators) in virtual_count.
func TestContestJoin_UpdatesUserCount(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	for _, u := range []uint{f.alice.ID, f.bob.ID} {
		r := authedRouter(u, http.MethodPost, "/contest/:key/join", ContestJoin)
		require.Equal(t, http.StatusOK, doRequest(r, http.MethodPost, "/contest/c1/join", "").Code)
	}
	var live int64
	require.NoError(t, db.DB.Model(&models.ContestParticipation{}).
		Where("contest_id = ? AND virtual = 0", f.contest.ID).Count(&live).Error)
	var ct models.Contest
	require.NoError(t, db.DB.First(&ct, f.contest.ID).Error)
	require.GreaterOrEqual(t, live, int64(2))
	require.EqualValues(t, live, ct.UserCount)
}
