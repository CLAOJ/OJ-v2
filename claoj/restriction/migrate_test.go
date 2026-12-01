package restriction

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func migrateOne(t *testing.T, database *gorm.DB) int {
	t.Helper()
	n, err := MigrateLegacy(database, base)
	require.NoError(t, err)
	return n
}

func TestMigrateLegacy_Banned(t *testing.T) {
	database := setupTestDB(t)
	profileID, userID := newProfile(t, database, "legacy-ban")
	reason := "cheating"
	require.NoError(t, database.Model(&models.AuthUser{}).Where("id = ?", userID).
		Update("is_active", false).Error)
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).
		Updates(map[string]any{"is_unlisted": true, "mute": true, "ban_reason": reason,
			"display_rank": "user", "api_token": nil}).Error)

	require.Equal(t, 1, migrateOne(t, database))

	var row models.UserRestriction
	require.NoError(t, database.Where("user_id = ?", profileID).First(&row).Error)
	require.Equal(t, KindFull, row.Kind)
	require.Equal(t, reason, row.Reason)
	require.Nil(t, row.EndsAt)
	require.Equal(t, "migrated", row.Source)
	require.Nil(t, row.IssuedBy)

	p, u := loadProfile(t, database, profileID)
	require.False(t, u.IsActive)
	require.True(t, p.Mute)
	require.True(t, p.IsUnlisted)
	require.NotNil(t, p.BanReason)
	require.Equal(t, "banned", p.DisplayRank)
	require.Zero(t, countNotifications(t, database, userID, "restrictionIssued"), "migration is silent")

	// Lifting the migrated ban is today's unban: account back, mute and
	// ban_reason cleared.
	require.NoError(t, Lift(database, row.ID, nil, base.Add(time.Hour)))
	p, u = loadProfile(t, database, profileID)
	require.True(t, u.IsActive)
	require.False(t, p.Mute)
	require.False(t, p.IsUnlisted)
	require.Nil(t, p.BanReason)
	require.Equal(t, "user", p.DisplayRank)
}

func TestMigrateLegacy_MutedOnly(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "legacy-mute")
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).
		Updates(map[string]any{"mute": true, "display_rank": "teacher"}).Error)

	require.Equal(t, 1, migrateOne(t, database))

	var row models.UserRestriction
	require.NoError(t, database.Where("user_id = ?", profileID).First(&row).Error)
	require.Equal(t, KindComment, row.Kind)
	require.Equal(t, "Migrated mute", row.Reason)
	require.Nil(t, row.EndsAt)
	require.Equal(t, "migrated", row.Source)

	p, u := loadProfile(t, database, profileID)
	require.True(t, u.IsActive)
	require.True(t, p.Mute)
	require.Equal(t, "restricted", p.DisplayRank)

	require.NoError(t, Lift(database, row.ID, nil, base.Add(time.Hour)))
	p, _ = loadProfile(t, database, profileID)
	require.False(t, p.Mute)
	require.Equal(t, "teacher", p.DisplayRank)
}

func TestMigrateLegacy_Idempotent(t *testing.T) {
	database := setupTestDB(t)
	profileID, _ := newProfile(t, database, "legacy-twice")
	require.NoError(t, database.Model(&models.Profile{}).Where("id = ?", profileID).
		Update("mute", true).Error)

	require.Equal(t, 1, migrateOne(t, database))
	require.Equal(t, 0, migrateOne(t, database))

	var n int64
	require.NoError(t, database.Model(&models.UserRestriction{}).Count(&n).Error)
	require.Equal(t, int64(1), n)
}