package scoring

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupStatsDB: sqlite with a problem (100 pts) and three profiles, mirroring
// the sqlite fixture in bridge/handler_test.go.
func setupStatsDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	// Each pooled :memory: connection is a separate empty DB. Keep one.
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.Problem{}, &models.Profile{}, &models.Submission{},
	))
	require.NoError(t, database.Create(&models.Problem{
		ID: 1, Code: "aplusb", Name: "A+B", GroupID: 1, TimeLimit: 1,
		MemoryLimit: 65536, Points: 100, Partial: true,
	}).Error)
	// 1 = listed, 2 = listed, 3 = unlisted, 4 = listed (unused).
	for _, p := range []models.Profile{
		{ID: 1, UserID: 1, Timezone: "UTC", LanguageID: 1},
		{ID: 2, UserID: 2, Timezone: "UTC", LanguageID: 1},
		{ID: 3, UserID: 3, Timezone: "UTC", LanguageID: 1, IsUnlisted: true},
		{ID: 4, UserID: 4, Timezone: "UTC", LanguageID: 1},
	} {
		prof := p
		require.NoError(t, database.Create(&prof).Error)
	}
	return database
}

func addSubmission(t *testing.T, database *gorm.DB, id, userID uint, result string, points float64, archived bool) {
	t.Helper()
	require.NoError(t, database.Create(&models.Submission{
		ID: id, UserID: userID, ProblemID: 1, LanguageID: 1,
		Date: time.Now(), Status: "D", Result: &result, Points: &points,
		CasePoints: points, CaseTotal: 100, IsArchived: archived,
	}).Error)
}

func reloadProblem(t *testing.T, database *gorm.DB) models.Problem {
	t.Helper()
	var problem models.Problem
	require.NoError(t, database.First(&problem, 1).Error)
	return problem
}

// Two ACs and one WA: 2 solvers, 2/3 of the submissions accepted.
func TestUpdateProblemStatsCountsACs(t *testing.T) {
	database := setupStatsDB(t)
	addSubmission(t, database, 11, 1, "AC", 100, false)
	addSubmission(t, database, 12, 2, "AC", 100, false)
	addSubmission(t, database, 13, 4, "WA", 0, false)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 2, p.UserCount)
	require.InDelta(t, 66.67, p.AcRate, 0.01)
}

// An unlisted user's AC is not counted, and their submissions do not enter the
// denominator either (DMOJ filters them out of the whole queryset).
func TestUpdateProblemStatsSkipsUnlisted(t *testing.T) {
	database := setupStatsDB(t)
	addSubmission(t, database, 11, 3, "AC", 100, false)
	addSubmission(t, database, 12, 1, "AC", 100, false)
	addSubmission(t, database, 13, 2, "WA", 0, false)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 1, p.UserCount)
	require.InDelta(t, 50.0, p.AcRate, 0.01)
}

// A partial AC below the problem's full points does not count as a solve.
func TestUpdateProblemStatsSkipsPartial(t *testing.T) {
	database := setupStatsDB(t)
	addSubmission(t, database, 11, 1, "AC", 50, false)
	addSubmission(t, database, 12, 2, "AC", 100, false)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 1, p.UserCount)
	require.InDelta(t, 50.0, p.AcRate, 0.01)
}

// Archived submissions are ignored, in both counts.
func TestUpdateProblemStatsSkipsArchived(t *testing.T) {
	database := setupStatsDB(t)
	addSubmission(t, database, 11, 1, "AC", 100, true)
	addSubmission(t, database, 12, 2, "WA", 0, false)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 0, p.UserCount)
	require.InDelta(t, 0.0, p.AcRate, 0.01)
}

// No submissions at all: 0 solvers, 0 rate (never a divide by zero).
func TestUpdateProblemStatsNoSubmissions(t *testing.T) {
	database := setupStatsDB(t)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 0, p.UserCount)
	require.InDelta(t, 0.0, p.AcRate, 0.01)
}

// A missing problem is an error, not a silent no-op.
func TestUpdateProblemStatsMissingProblem(t *testing.T) {
	database := setupStatsDB(t)
	require.ErrorIs(t, UpdateProblemStats(database, 99), gorm.ErrRecordNotFound)
}

// One AC by a user who submits twice counts that user once.
func TestUpdateProblemStatsCountsUserOnce(t *testing.T) {
	database := setupStatsDB(t)
	addSubmission(t, database, 11, 1, "AC", 100, false)
	addSubmission(t, database, 12, 1, "AC", 100, false)
	addSubmission(t, database, 13, 2, "WA", 0, false)

	require.NoError(t, UpdateProblemStats(database, 1))

	p := reloadProblem(t, database)
	require.Equal(t, 1, p.UserCount)
	require.InDelta(t, 66.67, p.AcRate, 0.01)
}