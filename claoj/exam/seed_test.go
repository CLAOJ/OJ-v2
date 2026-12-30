package exam

import (
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSeedOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.DjangoContentType{}, &models.AuthPermission{}, &models.ExamCategory{}))
	require.NoError(t, Seed(db))
	var perms, categories int64
	require.NoError(t, db.Model(&models.AuthPermission{}).Where("codename IN ?", []string{"edit_exam", "publish_exam"}).Count(&perms).Error)
	require.EqualValues(t, 2, perms)
	require.NoError(t, db.Model(&models.ExamCategory{}).Count(&categories).Error)
	require.EqualValues(t, 8, categories)

	require.NoError(t, db.Where("slug = ?", categorySummer).Delete(&models.ExamCategory{}).Error)
	require.NoError(t, Seed(db))
	require.NoError(t, db.Model(&models.ExamCategory{}).Count(&categories).Error)
	require.EqualValues(t, 7, categories, "a deleted category does not come back")
	require.NoError(t, db.Model(&models.AuthPermission{}).Count(&perms).Error)
	require.EqualValues(t, 2, perms)
}
