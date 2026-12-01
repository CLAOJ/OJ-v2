package auth

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupLoginGateDB(t *testing.T) models.Profile {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{},
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Notification{},
	))
	db.DB = database

	u := models.AuthUser{Username: "banned", IsActive: true, DateJoined: time.Now()}
	require.NoError(t, database.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1, DisplayRank: "user"}
	require.NoError(t, database.Create(&p).Error)
	return p
}

// A permanent full means "banned with no end", even when a later timed full
// happens to be the newest row.
func TestLoginGate_PermanentBeatsTimed(t *testing.T) {
	p := setupLoginGateDB(t)
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: p.ID, Kind: restriction.KindFull, Reason: "permanent",
	}, time.Now())
	require.NoError(t, err)
	ends := time.Now().Add(48 * time.Hour)
	_, err = restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: p.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)

	require.Nil(t, banEndsAt(p.ID), "the permanent ban wins")
}