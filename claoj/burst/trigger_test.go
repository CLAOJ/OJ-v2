package burst

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupBurstDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.Submission{}, &models.SubmissionSource{}, &models.Problem{}, &models.Language{},
		&models.Contest{}, &models.ContestParticipation{}, &models.ContestSubmission{},
		&models.BurstFlag{}, &models.AuthUser{}, &models.Profile{}, &models.AdminNotice{},
	))
	return database
}

var burstProblemSeq int

func addBurstProblem(t *testing.T, db *gorm.DB) models.Problem {
	t.Helper()
	burstProblemSeq++
	p := models.Problem{Code: fmt.Sprintf("bp%d", burstProblemSeq), Name: "Burst"}
	require.NoError(t, db.Omit(clause.Associations).
		Create(&p).Error)
	return p
}

func addBurstSubmission(t *testing.T, db *gorm.DB, userID, problemID uint, at time.Time, opts ...func(*models.Submission)) models.Submission {
	t.Helper()
	ac := "AC"
	s := models.Submission{UserID: userID, ProblemID: problemID, Date: at, LanguageID: 1,
		Status: "D", Result: &ac, IsArchived: false}
	for _, o := range opts {
		o(&s)
	}
	require.NoError(t, db.Create(&s).Error)
	return s
}

func inContest(t *testing.T, db *gorm.DB, sub models.Submission, virtual int) {
	t.Helper()
	c := models.Contest{Key: fmt.Sprintf("c%d", sub.ID), Name: "C", StartTime: sub.Date, EndTime: sub.Date.Add(time.Hour)}
	require.NoError(t, db.Omit(clause.Associations).Create(&c).Error)
	cp := models.ContestParticipation{ContestID: c.ID, UserID: sub.UserID, RealStart: sub.Date, Virtual: virtual}
	require.NoError(t, db.Omit(clause.Associations).Create(&cp).Error)
	require.NoError(t, db.Omit(clause.Associations).Create(&models.ContestSubmission{
		SubmissionID: sub.ID, ProblemID: sub.ProblemID, ParticipationID: cp.ID,
	}).Error)
}

func TestFirstACsInWindow_CountsFirstACOnly(t *testing.T) {
	db := setupBurstDB(t)
	now := time.Now()
	old := addBurstProblem(t, db)
	fresh := addBurstProblem(t, db)

	addBurstSubmission(t, db, 7, old.ID, now.Add(-40*time.Minute))
	addBurstSubmission(t, db, 7, old.ID, now.Add(-10*time.Minute))
	addBurstSubmission(t, db, 7, fresh.ID, now.Add(-5*time.Minute))

	got, err := FirstACsInWindow(db, 7, now, 30*time.Minute)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, fresh.ID, got[0].ProblemID)
}

func TestTrigger_IgnoresArchived(t *testing.T) {
	db := setupBurstDB(t)
	now := time.Now()
	var last models.Submission
	for i := 0; i < MinProblems(); i++ {
		p := addBurstProblem(t, db)
		last = addBurstSubmission(t, db, 7, p.ID, now.Add(-time.Duration(i)*time.Minute),
			func(s *models.Submission) { s.IsArchived = true })
	}
	enqueued := 0
	Enqueue = func(uint, time.Time) error { enqueued++; return nil }
	t.Cleanup(func() { Enqueue = nil })

	last.IsArchived = false // the in-memory AC is not updated by the bridge's archive
	MaybeEnqueue(db, &last, now)
	require.Zero(t, enqueued)
}

func TestTrigger_IgnoresLiveContest(t *testing.T) {
	db := setupBurstDB(t)
	now := time.Now()
	var last models.Submission
	for i := 0; i < MinProblems()-1; i++ {
		p := addBurstProblem(t, db)
		last = addBurstSubmission(t, db, 7, p.ID, now.Add(-time.Duration(i)*time.Minute))
	}
	live := addBurstProblem(t, db)
	liveSub := addBurstSubmission(t, db, 7, live.ID, now.Add(time.Minute))
	inContest(t, db, liveSub, models.ParticipationLive)

	enqueued := 0
	Enqueue = func(uint, time.Time) error { enqueued++; return nil }
	t.Cleanup(func() { Enqueue = nil })

	MaybeEnqueue(db, &last, now.Add(2*time.Minute))
	require.Zero(t, enqueued)
}

func TestTrigger_CountsVirtual(t *testing.T) {
	db := setupBurstDB(t)
	now := time.Now()
	for i := 0; i < MinProblems()-1; i++ {
		p := addBurstProblem(t, db)
		addBurstSubmission(t, db, 7, p.ID, now.Add(-time.Duration(i)*time.Minute))
	}
	p := addBurstProblem(t, db)
	virtual := addBurstSubmission(t, db, 7, p.ID, now)
	inContest(t, db, virtual, 3)

	var gotProfile uint
	var gotAt time.Time
	Enqueue = func(profileID uint, at time.Time) error { gotProfile, gotAt = profileID, at; return nil }
	t.Cleanup(func() { Enqueue = nil })

	MaybeEnqueue(db, &virtual, now)
	require.Equal(t, uint(7), gotProfile)
	require.True(t, gotAt.Equal(now))
}

func TestTrigger_IgnoresRejudge(t *testing.T) {
	db := setupBurstDB(t)
	now := time.Now()
	var last models.Submission
	for i := 0; i < MinProblems(); i++ {
		p := addBurstProblem(t, db)
		last = addBurstSubmission(t, db, 7, p.ID, now.Add(-time.Duration(i)*time.Minute))
	}
	enqueued := 0
	Enqueue = func(uint, time.Time) error { enqueued++; return nil }
	t.Cleanup(func() { Enqueue = nil })

	last.RejudgedDate = &now
	MaybeEnqueue(db, &last, now)
	require.Zero(t, enqueued)
}

func TestConfig_EnvOverrideAndFallback(t *testing.T) {
	t.Setenv("BURST_WINDOW", "5m")
	t.Setenv("BURST_MIN_PROBLEMS", "3")
	t.Setenv("BURST_REF_MAX_PROBLEMS", "2")
	require.Equal(t, 5*time.Minute, Window())
	require.Equal(t, 3, MinProblems())
	require.Equal(t, 2, RefMaxProblems())

	t.Setenv("BURST_WINDOW", "not-a-duration")
	t.Setenv("BURST_MIN_PROBLEMS", "0")
	t.Setenv("BURST_REF_MAX_PROBLEMS", "-1")
	require.Equal(t, 30*time.Minute, Window())
	require.Equal(t, 12, MinProblems())
	require.Equal(t, 5, RefMaxProblems())
}
