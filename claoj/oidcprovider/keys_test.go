package oidcprovider

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// testDB is a file database, not :memory:, so goroutines share it.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	old := config.C
	t.Cleanup(func() { config.C = old })
	config.C.App.SecretKey = "a-test-secret"

	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")+"?_busy_timeout=5000"), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}))
	require.NoError(t, database.AutoMigrate(
		&models.OAuthClient{}, &models.OAuthGrant{}, &models.OAuthToken{}, &models.OAuthKey{}))
	return database
}

func TestSigningKeyIsKeptAndEncrypted(t *testing.T) {
	database := testDB(t)
	first, err := loadSigningKey(database)
	require.NoError(t, err)
	second, err := loadSigningKey(database)
	require.NoError(t, err)
	require.Equal(t, first.id, second.id)
	require.True(t, first.private.Equal(second.private))

	var row models.OAuthKey
	require.NoError(t, database.First(&row).Error)
	require.NotContains(t, row.PrivateKey, "PRIVATE KEY")
	_, err = parsePrivateKey([]byte(row.PrivateKey))
	require.Error(t, err, "the stored text must not be a usable key")
}

func TestSigningKeyTwoStartsAtOnce(t *testing.T) {
	database := testDB(t)
	ids := make([]string, 8)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() {
			key, err := loadSigningKey(database)
			if err == nil {
				ids[i] = key.id
			}
		})
	}
	wg.Wait()
	for _, id := range ids {
		require.NotEmpty(t, id)
		require.Equal(t, ids[0], id)
	}
}

func TestSigningKeyIsReplacedWhenTheSecretChanged(t *testing.T) {
	database := testDB(t)
	first, err := loadSigningKey(database)
	require.NoError(t, err)
	config.C.App.SecretKey = "another-secret"
	second, err := loadSigningKey(database)
	require.NoError(t, err)
	require.NotEqual(t, first.id, second.id)
	third, err := loadSigningKey(database)
	require.NoError(t, err)
	require.Equal(t, second.id, third.id)
}

func TestDerivedKeysDiffer(t *testing.T) {
	config.C.App.SecretKey = "a-test-secret"
	require.NotEqual(t, deriveKey("one"), deriveKey("two"))
	require.Equal(t, deriveKey("one"), deriveKey("one"))
}

func TestSeedBuiltinKeepsTheSwitch(t *testing.T) {
	database := testDB(t)
	require.NoError(t, seedBuiltin(database))
	var app models.OAuthClient
	require.NoError(t, database.First(&app, "id = ?", BuiltinMCP).Error)
	require.True(t, app.Enabled)
	require.Empty(t, app.SecretHash)
	require.Equal(t, []string{"http://127.0.0.1/callback"}, app.RedirectURIs)

	require.NoError(t, database.Model(&app).Update("enabled", false).Error)
	require.NoError(t, seedBuiltin(database))
	require.NoError(t, database.First(&app, "id = ?", BuiltinMCP).Error)
	require.False(t, app.Enabled)
}
