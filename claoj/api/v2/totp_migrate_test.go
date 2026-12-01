package v2

import (
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestMigrateV1TOTP(t *testing.T) {
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.Profile{}, &models.TotpDevice{}))
	db.DB = database
	config.C.App.SecretKey, config.C.App.V1SecretKey = "v2-secret", "test-v1-secret"

	// Fernet vector from auth/totp_test.go: decrypts to JBSWY3DPEHPK3PXP.
	tok := "gAAAAABrB0tp9oHfDL5XQGFb0aNw2pPTDX4dSmvbfWs43PSB-a-v3JBjVVKnhynDX9nyhTpB3j-bEVetuvy3TXGCdv-MkdOBqZ0g0oom-FWCoFyPG54xmxk="
	require.NoError(t, database.Create(&models.Profile{ID: 1, UserID: 10, IsTotpEnabled: true, TotpKey: &tok}).Error)
	require.NoError(t, database.Create(&models.Profile{ID: 2, UserID: 11, IsTotpEnabled: true, TotpKey: &tok}).Error)
	require.NoError(t, database.Create(&models.TotpDevice{UserID: 11, Secret: "keep", Confirmed: true}).Error)

	n, err := MigrateV1TOTP()
	require.NoError(t, err)
	require.Equal(t, 1, n)
	var d models.TotpDevice
	require.NoError(t, database.Where("user_id = ?", 10).First(&d).Error)
	got, err := decryptSecret(d.Secret)
	require.NoError(t, err)
	require.Equal(t, "JBSWY3DPEHPK3PXP", got)
	require.True(t, d.Confirmed)

	n, err = MigrateV1TOTP() // idempotent
	require.NoError(t, err)
	require.Equal(t, 0, n)
}
