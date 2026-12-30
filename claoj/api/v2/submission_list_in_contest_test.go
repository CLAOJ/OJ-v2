package v2

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// Someone inside a running contest keeps the whole submission list (ticket
// 149), their rows on its private problems included, but no peer rows while
// the scoreboard is hidden.
func TestSubmissionList_InContest(t *testing.T) {
	setupContestSurfacesDB(t)
	f := seedContestSurfaces(t)
	inContest := func(profileID uint) models.Submission {
		part := participate(t, f.contest.ID, profileID)
		s := contestSubmission(t, profileID, f.problem.ID, f.lang.ID, part.ID, f.cp.ID, 100, 1, "AC", false)
		require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = ?", s.ID).
			Update("contest_object_id", f.contest.ID).Error)
		require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", profileID).
			Update("current_contest_id", part.ID).Error)
		return s
	}
	mine, peer := inContest(f.aliceP.ID), inContest(f.bobP.ID)

	outside := models.Problem{Code: "outside", Name: "Outside", GroupID: f.problem.GroupID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit("Authors", "Curators", "Testers", "Types", "Organizations", "Group", "License").Create(&outside).Error)
	practice := plainSubmission(t, f.aliceP.ID, outside.ID, f.lang.ID, "AC")
	// Outside the contest, on a problem that is private: never listed to alice.
	private := plainSubmission(t, f.carolP.ID, f.problem.ID, f.lang.ID, "AC")
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = ?", f.problem.ID).Update("is_public", false).Error)

	ids := func(query string) []uint {
		_, rows, _ := submissionListAs(t, f.alice.ID, query)
		out := []uint{}
		for _, r := range rows {
			out = append(out, uint(r["id"].(float64)))
		}
		return out
	}
	require.ElementsMatch(t, []uint{mine.ID, practice.ID}, ids("?user=alice"))
	require.ElementsMatch(t, []uint{mine.ID, peer.ID, practice.ID}, ids(""))
	require.NotContains(t, ids(""), private.ID)
	require.ElementsMatch(t, []uint{mine.ID, peer.ID}, ids("?contest=c1"), "the contest's own list")

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", f.contest.ID).Update("scoreboard_visibility", "C").Error)
	require.ElementsMatch(t, []uint{mine.ID, practice.ID}, ids(""), "hidden scoreboard")

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", f.contest.ID).
		Update("end_time", time.Now().Add(-time.Minute)).Error)
	require.ElementsMatch(t, []uint{mine.ID, practice.ID}, ids(""), "the contest is over: their own stay, on the private problem too")
	require.ElementsMatch(t, []uint{mine.ID}, ids("?contest=c1"))
}
