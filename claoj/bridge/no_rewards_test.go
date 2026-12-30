package bridge

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/stretchr/testify/require"
)

func setupNoRewards(t *testing.T) {
	t.Helper()
	setupNoRewardsDB(t)
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: 1, Kind: restriction.KindNoRewards, Reason: "AI pastes",
	}, time.Now().Add(-time.Hour))
	require.NoError(t, err)
}

// setupNoRewardsDB is the shared fixture without any restriction row.
func setupNoRewardsDB(t *testing.T) {
	t.Helper()
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.AuthUser{}, &models.UserRestriction{}, &models.UserRestrictionBaseline{},
		&models.Notification{}, &models.Achievement{}, &models.UserAchievement{},
		&models.FeaturedAchievement{}, &models.Contest{}, &models.ContestProblem{},
		&models.ContestParticipation{}, &models.ContestSubmission{},
	))
	require.NoError(t, db.DB.Create(&models.AuthUser{
		ID: 1, Username: "solver", Password: "x", IsActive: true, DateJoined: time.Now(),
	}).Error)
}

func acceptedSubmission(t *testing.T) models.Submission {
	t.Helper()
	var sub models.Submission
	require.NoError(t, db.DB.Preload("Problem").First(&sub, 7).Error)
	sub.Result = strPtr("AC")
	return sub
}

func strPtr(s string) *string { return &s }

func TestAfterAccepted_NoRewardsArchivesNewAC(t *testing.T) {
	setupNoRewards(t)
	sub := acceptedSubmission(t)
	afterAccepted(&sub, time.Now())

	require.True(t, loadSub(t).IsArchived, "a practice AC made during no_rewards earns nothing")
}

func TestAfterAccepted_NoRewardsKeepsOldACOnRejudge(t *testing.T) {
	t.Run("before the restriction started", func(t *testing.T) {
		setupNoRewards(t)
		sub := acceptedSubmission(t)
		sub.Date = time.Now().Add(-2 * time.Hour) // older than the row's StartsAt
		afterAccepted(&sub, time.Now())

		require.False(t, loadSub(t).IsArchived, "an AC from before no_rewards keeps its rewards")
	})

	t.Run("rejudged while it is active", func(t *testing.T) {
		setupNoRewards(t)
		sub := acceptedSubmission(t)
		rejudged := time.Now()
		sub.RejudgedDate = &rejudged
		afterAccepted(&sub, time.Now())

		require.False(t, loadSub(t).IsArchived, "a rejudge is not a new solve")
	})
}

func TestAfterAccepted_NoRewardsOlderActiveRowStillCounts(t *testing.T) {
	setupNoRewardsDB(t)
	// A permanent no_rewards, then a newer timed one: the newest active row
	// must not hide the older one from an AC made under it.
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: 1, Kind: restriction.KindNoRewards, Reason: "permanent",
	}, time.Now().Add(-10*24*time.Hour))
	require.NoError(t, err)
	ends := time.Now().Add(24 * time.Hour)
	_, err = restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: 1, Kind: restriction.KindNoRewards, Reason: "newer", EndsAt: &ends,
	}, time.Now().Add(-24*time.Hour))
	require.NoError(t, err)

	sub := acceptedSubmission(t)
	sub.Date = time.Now().Add(-5 * 24 * time.Hour) // covered by the permanent row only
	afterAccepted(&sub, time.Now())

	require.True(t, loadSub(t).IsArchived)
}

func TestAfterAccepted_NoRewardsLeavesLiveContestAC(t *testing.T) {
	setupNoRewards(t)
	now := time.Now()
	ct := models.Contest{
		Key: "live", Name: "Live", StartTime: now.Add(-time.Hour),
		EndTime: now.Add(time.Hour), IsVisible: true, FormatName: "default",
	}
	require.NoError(t, db.DB.Create(&ct).Error)
	cp := models.ContestProblem{ContestID: ct.ID, ProblemID: 1, Points: 100}
	require.NoError(t, db.DB.Create(&cp).Error)
	part := models.ContestParticipation{
		ContestID: ct.ID, UserID: 1, RealStart: now.Add(-30 * time.Minute),
	}
	require.NoError(t, db.DB.Create(&part).Error)
	require.NoError(t, db.DB.Create(&models.ContestSubmission{
		SubmissionID: 7, ParticipationID: part.ID, ProblemID: cp.ID,
	}).Error)

	sub := acceptedSubmission(t)
	afterAccepted(&sub, time.Now())

	require.False(t, loadSub(t).IsArchived, "a live contest AC keeps its rewards")
}