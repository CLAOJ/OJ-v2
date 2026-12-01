package restriction

import (
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB opens the in-memory database the package's tests share.
func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.UserRestriction{}, &models.UserRestrictionBaseline{},
		&models.Profile{}, &models.AuthUser{},
		&models.DjangoContentType{}, &models.AuthPermission{},
		&models.MiscConfig{}, &models.Notification{},
	))
	return database
}

func TestSeedPermission_Idempotent(t *testing.T) {
	database := setupTestDB(t)
	require.NoError(t, SeedPermission(database))
	require.NoError(t, SeedPermission(database))

	var ct models.DjangoContentType
	require.NoError(t, database.Where("app_label = ? AND model = ?", "judge", "profile").First(&ct).Error)

	var n int64
	require.NoError(t, database.Model(&models.AuthPermission{}).
		Where("content_type_id = ? AND codename = ?", ct.ID, "restrict_user").Count(&n).Error)
	require.Equal(t, int64(1), n, "seeding twice creates the permission once")
}

func TestValidKind(t *testing.T) {
	for _, k := range []string{"warning", "submit", "contest", "comment", "post", "no_rewards", "full"} {
		require.True(t, ValidKind(k), k)
	}
	for _, k := range []string{"", "ban", "Full", " "} {
		require.False(t, ValidKind(k), k)
	}
}