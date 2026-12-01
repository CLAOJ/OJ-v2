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
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: 1, Kind: restriction.KindNoRewards, Reason: "AI pastes",
	}, time.Now())
	require.NoError(t, err)
}

func acceptedSubmission(t *testing.T) models.Submission {
	t.Helper()
	var sub models.Submission
	require.NoError(t, db.DB.Preload("Problem").First(&sub, 7).Error)
	sub.Result = strPtr("AC")
	return sub
}

func strPtr(s string) *string { return &s }

func TestAfterAccepted_NoRewardsArchivesPracticeAC(t *testing.T) {
	setupNoRewards(t)
	sub := acceptedSubmission(t)
	afterAccepted(&sub)

	require.True(t, loadSub(t).IsArchived, "a practice AC under no_rewards earns nothing")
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
	afterAccepted(&sub)

	require.False(t, loadSub(t).IsArchived, "a live contest AC keeps its rewards")
}