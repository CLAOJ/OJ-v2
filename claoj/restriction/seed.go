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

// SeedPermission creates judge.restrict_user if it is missing. Idempotent.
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

	var n int64
	if err := db.Model(&models.AuthPermission{}).
		Where("content_type_id = ? AND codename = ?", ct.ID, permissionCodename).
		Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return db.Create(&models.AuthPermission{
		Name:          "Can restrict users",
		ContentTypeID: ct.ID,
		Codename:      permissionCodename,
	}).Error
}