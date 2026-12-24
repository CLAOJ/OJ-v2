package lesson

import (
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSeedPermissions_Idempotent(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.DjangoContentType{}, &models.AuthPermission{}))

	require.NoError(t, SeedPermissions(database))
	require.NoError(t, SeedPermissions(database))

	var ct models.DjangoContentType
	require.NoError(t, database.Where("app_label = ? AND model = ?", "judge", "lesson").First(&ct).Error)
	for codename, name := range map[string]string{
		"edit_lesson":    "Can write lessons",
		"publish_lesson": "Can publish lessons",
	} {
		var perms []models.AuthPermission
		require.NoError(t, database.Where("codename = ?", codename).Find(&perms).Error)
		require.Len(t, perms, 1, codename)
		require.Equal(t, name, perms[0].Name)
		require.Equal(t, ct.ID, perms[0].ContentTypeID)
	}
}
