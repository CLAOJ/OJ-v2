package auth

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// An OAuth signup derives its username from the email local part. "deleted_<n>"
// is the namespace self-service account deletion writes, so the generator must
// move out of it instead of occupying a name a later deletion needs.
func TestGenerateUsernameFromEmail_AvoidsReservedNamespace(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}))
	db.DB = database

	cases := map[string]string{
		"deleted_5@example.com":   "u_deleted_5",
		"DELETED_42@example.com":  "u_DELETED_42",
		"Deleted_7@example.com":   "u_Deleted_7",
		"deleted_12x@example.com": "deleted_12x", // digits must end the name
		"deleted_x@example.com":   "deleted_x",
		"alice@example.com":       "alice",
	}
	for email, want := range cases {
		assert.Equal(t, want, generateUsernameFromEmail(email), "email=%s", email)
	}

	// A reserved-looking name is prefixed before the uniqueness suffix is
	// applied, so the suffixed result stays out of the namespace too.
	require.NoError(t, database.Create(&models.AuthUser{Username: "u_deleted_5"}).Error)
	assert.Equal(t, "u_deleted_51", generateUsernameFromEmail("deleted_5@example.com"))
}
