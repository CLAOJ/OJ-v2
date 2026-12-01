// Package restriction owns per-capability and timed restrictions: the rows,
// the legacy profile flags they derive (mute, is_unlisted, is_active,
// ban_reason, display_rank) and the middleware checks other packages call.
package restriction

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// The restriction kinds. KindFull is today's ban; the others block one
// capability and leave the account usable.
const (
	KindWarning   = "warning"
	KindSubmit    = "submit"
	KindContest   = "contest"
	KindComment   = "comment"
	KindPost      = "post"
	KindNoRewards = "no_rewards"
	KindFull      = "full"
)

// permissionCodename gates the admin restriction endpoints.
const permissionCodename = "restrict_user"

// ValidKind reports whether k is one of the seven kinds.
func ValidKind(k string) bool {
	switch k {
	case KindWarning, KindSubmit, KindContest, KindComment, KindPost, KindNoRewards, KindFull:
		return true
	}
	return false
}

// SeedPermission creates judge.restrict_user if it is missing, then grants it to
// everyone who can already ban (AdminUserBan accepts judge.deactivate_users or
// auth.change_user): every group holding either codename, and every user
// holding one directly. Idempotent.
func SeedPermission(db *gorm.DB) error {
	var ct models.DjangoContentType
	if err := db.Where("app_label = ? AND model = ?", "judge", "profile").
		Limit(1).Find(&ct).Error; err != nil {
		return err
	}
	if ct.ID == 0 {
		ct = models.DjangoContentType{AppLabel: "judge", Model: "profile"}
		if err := db.Create(&ct).Error; err != nil {
			return err
		}
	}

	var perm models.AuthPermission
	if err := db.Where("content_type_id = ? AND codename = ?", ct.ID, permissionCodename).
		Limit(1).Find(&perm).Error; err != nil {
		return err
	}
	if perm.ID == 0 {
		perm = models.AuthPermission{
			Name:          "Can restrict users",
			ContentTypeID: ct.ID,
			Codename:      permissionCodename,
		}
		if err := db.Create(&perm).Error; err != nil {
			return err
		}
	}

	banCodens := []string{"deactivate_users", "change_user"}
	return db.Transaction(func(tx *gorm.DB) error {
		var groupIDs []uint
		if err := tx.Table("auth_group_permissions AS gp").
			Joins("JOIN auth_permission AS p ON p.id = gp.permission_id").
			Where("p.codename IN ?", banCodens).
			Distinct().Pluck("gp.group_id", &groupIDs).Error; err != nil {
			return err
		}
		for _, groupID := range groupIDs {
			var n int64
			if err := tx.Model(&models.AuthGroupPermission{}).
				Where("group_id = ? AND permission_id = ?", groupID, perm.ID).
				Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				if err := tx.Create(&models.AuthGroupPermission{
					GroupID: groupID, PermissionID: perm.ID,
				}).Error; err != nil {
					return err
				}
			}
		}

		var userIDs []uint
		if err := tx.Table("auth_user_user_permissions AS up").
			Joins("JOIN auth_permission AS p ON p.id = up.permission_id").
			Where("p.codename IN ?", banCodens).
			Distinct().Pluck("up.user_id", &userIDs).Error; err != nil {
			return err
		}
		for _, userID := range userIDs {
			var n int64
			if err := tx.Model(&models.AuthUserPermission{}).
				Where("user_id = ? AND permission_id = ?", userID, perm.ID).
				Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				if err := tx.Create(&models.AuthUserPermission{
					UserID: userID, PermissionID: perm.ID,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}