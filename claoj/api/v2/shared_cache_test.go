package v2

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestContestRanking_SharedUntilUpdate(t *testing.T) {
	fx := setupRankingDB(t)
	startAdminTestRedis(t)
	require.EqualValues(t, 100, getRankings(t, "/contest/c1/ranking")[0]["score"])
	require.NoError(t, db.DB.Model(&models.ContestParticipation{}).
		Where("contest_id = ? AND virtual = 0", fx.contest.ID).Update("score", 55).Error)
	require.EqualValues(t, 100, getRankings(t, "/contest/c1/ranking")[0]["score"])
	require.Len(t, getRankings(t, "/contest/c1/ranking?include_virtual=true"), 2, "include_virtual has its own copy")
	notifyContestUpdate("c1") // what a disqualification calls
	require.EqualValues(t, 55, getRankings(t, "/contest/c1/ranking")[0]["score"])
}

// A warm copy must not get past the per-viewer checks.
func TestContestRanking_CacheKeepsViewerChecks(t *testing.T) {
	fx := setupRankingDB(t)
	startAdminTestRedis(t)
	require.Len(t, getRankings(t, "/contest/c1/ranking"), 1)

	setScoreboardVisibility(t, fx.contest.ID, "C")
	require.Empty(t, getRankings(t, "/contest/c1/ranking"), "guest got the cached standings of a hidden scoreboard")
	uid := fx.liveUser.ID
	require.Len(t, getRankingPayload(t, "/contest/c1/ranking", &uid).Rankings, 1)
	require.Empty(t, getRankings(t, "/contest/c1/ranking"), "one viewer's hidden row was shared")
}
