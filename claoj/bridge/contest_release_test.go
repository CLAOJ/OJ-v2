package bridge

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// holdInContest puts a submission in a participation of contest 1.
func holdInContest(t *testing.T, subID, partID uint, attemptID uint) {
	t.Helper()
	require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: subID, ParticipationID: partID, AttemptID: attemptID}).Error)
}

func setupContestRelease(t *testing.T, end time.Time) {
	t.Helper()
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Contest{}, &models.ContestParticipation{}))
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Contest{ID: 1, Key: "c", Name: "C", StartTime: end.Add(-time.Hour), EndTime: end}).Error)
}

func addParticipation(t *testing.T, id uint, virtual int, start time.Time) {
	t.Helper()
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestParticipation{ID: id, ContestID: 1, UserID: 1, Virtual: virtual, RealStart: start}).Error)
}

func status(t *testing.T, id uint) string {
	t.Helper()
	var s models.Submission
	require.NoError(t, db.DB.First(&s, id).Error)
	return s.Status
}

func holds(t *testing.T) (ids []uint) {
	t.Helper()
	require.NoError(t, db.DB.Model(&models.ExamHeldSubmission{}).Order("submission_id").Pluck("submission_id", &ids).Error)
	return ids
}

func TestContestReleaseWaitsForTheEnd(t *testing.T) {
	now := time.Now()
	setupContestRelease(t, now.Add(time.Hour))
	addParticipation(t, 50, models.ParticipationLive, now)
	holdInContest(t, 7, 50, 0)
	grade(t, 7, 0, 0)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, models.StatusSubmitted, status(t, 7))
	require.Equal(t, []uint{7}, holds(t))

	// Moving the end moves the release.
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = 1").Update("end_time", now.Add(3*time.Hour)).Error)
	require.NoError(t, ReleaseHeldResults(now.Add(2*time.Hour)))
	require.Equal(t, models.StatusSubmitted, status(t, 7))
	require.NoError(t, ReleaseHeldResults(now.Add(3*time.Hour)))
	require.Equal(t, "AC", *loadSub(t).Result)
	require.Empty(t, holds(t))
}

// A compile error is told at once, but its row keeps a rejudge hidden until the end.
func TestContestReleaseKeepsSettledRows(t *testing.T) {
	now := time.Now()
	setupContestRelease(t, now.Add(time.Hour))
	addParticipation(t, 50, models.ParticipationLive, now)
	holdInContest(t, 7, 50, 0)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("status", "CE").Error)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, []uint{7}, holds(t))
	require.NoError(t, ReleaseHeldResults(now.Add(time.Hour)))
	require.Empty(t, holds(t))
	require.Equal(t, "CE", status(t, 7))
}

func TestContestReleaseOfVirtualRuns(t *testing.T) {
	now := time.Now()
	setupContestRelease(t, now.Add(-24*time.Hour)) // one hour long
	addParticipation(t, 51, 1, now.Add(-30*time.Minute))
	addParticipation(t, 52, 2, now.Add(-30*time.Minute))
	addSubmission(t, 8)
	holdInContest(t, 7, 51, 0)
	holdInContest(t, 8, 52, 0)
	grade(t, 7, 0)
	grade(t, 8, 0)
	left := now.Add(-time.Minute)
	require.NoError(t, db.DB.Create(&models.ContestParticipationState{ParticipationID: 52, LeftAt: &left}).Error)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, models.StatusSubmitted, status(t, 7), "still running")
	require.Equal(t, "D", status(t, 8), "left early")
	require.NoError(t, ReleaseHeldResults(now.Add(31*time.Minute)))
	require.Equal(t, "D", status(t, 7))
}

// Held by a contest that is over and by a mock exam that is not.
func TestContestReleaseWaitsForTheExam(t *testing.T) {
	now := time.Now()
	setupContestRelease(t, now.Add(-time.Minute))
	addParticipation(t, 50, models.ParticipationLive, now)
	require.NoError(t, db.DB.Create(&models.ExamAttempt{ID: 3, UserID: 1, ExamID: 1, ExamName: "E", Mode: "exam", Minutes: 60, StartedAt: now, EndsAt: now.Add(time.Hour)}).Error)
	holdInContest(t, 7, 50, 3)
	grade(t, 7, 0)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, models.StatusSubmitted, status(t, 7))
	require.NoError(t, ReleaseHeldResults(now.Add(time.Hour)))
	require.Equal(t, "D", status(t, 7))
	require.Empty(t, holds(t))
}

func TestContestReleaseClaims(t *testing.T) {
	now := time.Now()
	setupContestRelease(t, now.Add(-time.Minute))
	addParticipation(t, 50, models.ParticipationLive, now)
	holdInContest(t, 7, 50, 0)
	grade(t, 7, 0)
	require.NoError(t, db.DB.Model(&models.ExamHeldSubmission{}).Where("submission_id = 7").Update("releasing_at", now).Error)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, models.StatusSubmitted, status(t, 7), "another replica has it")
	require.NoError(t, db.DB.Model(&models.ExamHeldSubmission{}).Where("submission_id = 7").Update("releasing_at", now.Add(-time.Hour)).Error)
	require.NoError(t, ReleaseHeldResults(now))
	require.Equal(t, "D", status(t, 7), "that replica died")
}
