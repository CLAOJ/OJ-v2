package achievement

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func joinedAt(t *testing.T, database *gorm.DB, p models.Profile, at time.Time) {
	t.Helper()
	require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", p.UserID).
		Update("date_joined", at).Error)
}

// Rarity is holders among users with an AC, the same set as the denominator,
// so Legacy (held by accounts that never solved anything too) stays <= 100%.
func TestSweep_RarityCountsOnlySolvers(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	solver, idle := mkUser(t, database, false, false), mkUser(t, database, false, false)
	for _, p := range []models.Profile{solver, idle} {
		joinedAt(t, database, p, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	problem := mkProblem(t, database, true, false, 50, 100)
	addResult(t, database, solver.ID, problem.ID, "AC", now.Add(-time.Hour))
	// Both hold Legacy (as granted in production); only the solver counts.
	legacy := achievementByKey(t, database, LegacyKey)
	for _, p := range []models.Profile{solver, idle} {
		require.NoError(t, database.Create(&models.UserAchievement{
			UserID: p.ID, AchievementID: legacy.ID, Level: 1, UnlockedAt: now, LevelAt: now,
		}).Error)
	}
	require.NoError(t, database.Create(&models.MiscConfig{Key: backfillDoneKey, Value: "1"}).Error)

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))

	var holders []int
	require.NoError(t, json.Unmarshal([]byte(achievementByKey(t, database, LegacyKey).Holders), &holders))
	require.Equal(t, []int{1}, holders)
	denom, err := Denominator(database)
	require.NoError(t, err)
	require.Equal(t, 1, denom)
}
