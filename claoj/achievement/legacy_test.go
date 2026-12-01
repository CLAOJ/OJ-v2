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

// Every account made before v2 took over (2026-12-02 00:00 Vietnam time) holds
// Legacy, solved anything or not, with one notification; later accounts never do.
func TestSweep_GrantsLegacy(t *testing.T) {
	database := setupAchDB(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	veteran, lastMinute, newcomer := mkUser(t, database, false, false), mkUser(t, database, false, false), mkUser(t, database, false, false)
	joinedAt(t, database, veteran, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	joinedAt(t, database, lastMinute, time.Date(2026, 12, 1, 16, 59, 0, 0, time.UTC)) // 23:59 in Vietnam
	joinedAt(t, database, newcomer, time.Date(2026, 12, 1, 17, 0, 0, 0, time.UTC))   // 00:00 on the 2nd

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	require.NoError(t, Sweep(database, now.Add(time.Hour), now), "a second sweep grants nothing twice")

	legacy := achievementByKey(t, database, LegacyKey)
	var holders []uint
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Where("achievement_id = ?", legacy.ID).Order("user_id").Pluck("user_id", &holders).Error)
	require.Equal(t, []uint{veteran.ID, lastMinute.ID}, holders)
	require.Equal(t, int64(2), achievementNotifications(t, database), "one unlock notification each, not repeated")

	var row models.UserAchievement
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", veteran.ID, legacy.ID).First(&row).Error)
	require.Nil(t, row.SeenAt, "shows as new")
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

	require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))

	var holders []int
	require.NoError(t, json.Unmarshal([]byte(achievementByKey(t, database, LegacyKey).Holders), &holders))
	require.Equal(t, []int{1}, holders)
	denom, err := Denominator(database)
	require.NoError(t, err)
	require.Equal(t, 1, denom)
}
