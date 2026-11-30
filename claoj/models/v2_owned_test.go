package models

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMigrateV2Owned_CreatesRatingDecay(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, _ := database.DB()
	sqlDB.SetMaxOpenConns(1)

	require.NoError(t, MigrateV2Owned(database))

	require.True(t, database.Migrator().HasTable("rating_decay"))
	require.True(t, database.Migrator().HasIndex(&RatingDecay{}, "idx_rating_decay_user_contest"))

	first := RatingDecay{UserID: 1, ContestID: 2, Amount: 30}
	require.NoError(t, database.Create(&first).Error)
	dupe := RatingDecay{UserID: 1, ContestID: 2, Amount: 60}
	require.Error(t, database.Create(&dupe).Error)
}
