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
		&models.AuthGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{},
		&models.AuthUserGroup{}, &models.PermissionGroupSetting{},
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

// Whoever can ban a user must also be able to restrict one: the seed mirrors
// the ban route's permissions, for groups and for direct user grants.
func TestSeedPermission_GrantsToBanHolders(t *testing.T) {
	database := setupTestDB(t)
	ct := models.DjangoContentType{AppLabel: "judge", Model: "profile"}
	require.NoError(t, database.Create(&ct).Error)
	ban := models.AuthPermission{Name: "Can deactivate users", ContentTypeID: ct.ID, Codename: "deactivate_users"}
	require.NoError(t, database.Create(&ban).Error)
	changeUser := models.AuthPermission{Name: "Can change user", ContentTypeID: ct.ID, Codename: "change_user"}
	require.NoError(t, database.Create(&changeUser).Error)

	mods := models.AuthGroup{Name: "mods"}
	readers := models.AuthGroup{Name: "readers"}
	require.NoError(t, database.Omit("Permissions").Create(&mods).Error)
	require.NoError(t, database.Omit("Permissions").Create(&readers).Error)
	require.NoError(t, database.Create(&models.AuthGroupPermission{GroupID: mods.ID, PermissionID: ban.ID}).Error)

	mod := models.AuthUser{Username: "mod", IsActive: true}
	direct := models.AuthUser{Username: "direct", IsActive: true}
	plain := models.AuthUser{Username: "plain", IsActive: true}
	for _, u := range []*models.AuthUser{&mod, &direct, &plain} {
		require.NoError(t, database.Create(u).Error)
	}
	require.NoError(t, database.Create(&models.AuthUserPermission{UserID: direct.ID, PermissionID: changeUser.ID}).Error)

	require.NoError(t, SeedPermission(database))
	require.NoError(t, SeedPermission(database)) // idempotent

	var restrict models.AuthPermission
	require.NoError(t, database.Where("content_type_id = ? AND codename = ?", ct.ID, permissionCodename).
		First(&restrict).Error)

	count := func(query string, args ...any) int64 {
		var n int64
		require.NoError(t, database.Model(&models.AuthGroupPermission{}).Where(query, args...).Count(&n).Error)
		return n
	}
	require.Equal(t, int64(1), count("group_id = ? AND permission_id = ?", mods.ID, restrict.ID),
		"the banning group gains restrict_user once")
	require.Zero(t, count("group_id = ?", readers.ID), "an unrelated group is untouched")

	var directN int64
	require.NoError(t, database.Model(&models.AuthUserPermission{}).
		Where("user_id = ? AND permission_id = ?", direct.ID, restrict.ID).Count(&directN).Error)
	require.Equal(t, int64(1), directN, "a direct ban grant gains restrict_user")
	var plainN int64
	require.NoError(t, database.Model(&models.AuthUserPermission{}).
		Where("user_id = ?", plain.ID).Count(&plainN).Error)
	require.Zero(t, plainN)
}

func TestValidKind(t *testing.T) {
	for _, k := range []string{"warning", "submit", "contest", "comment", "post", "no_rewards", "full"} {
		require.True(t, ValidKind(k), k)
	}
	for _, k := range []string{"", "ban", "Full", " "} {
		require.False(t, ValidKind(k), k)
	}
}