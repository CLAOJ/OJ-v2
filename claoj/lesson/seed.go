// Package lesson holds the guided-lessons logic.
package lesson

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// SeedPermissions creates judge.edit_lesson and judge.publish_lesson if they
// are missing. Idempotent. Superusers hold both without a grant.
func SeedPermissions(db *gorm.DB) error {
	var ct models.DjangoContentType
	if err := db.Where("app_label = ? AND model = ?", "judge", "lesson").
		Limit(1).Find(&ct).Error; err != nil {
		return err
	}
	if ct.ID == 0 {
		ct = models.DjangoContentType{AppLabel: "judge", Model: "lesson"}
		if err := db.Create(&ct).Error; err != nil {
			return err
		}
	}

	for _, p := range []models.AuthPermission{
		{Codename: "edit_lesson", Name: "Can write lessons"},
		{Codename: "publish_lesson", Name: "Can publish lessons"},
	} {
		var n int64
		if err := db.Model(&models.AuthPermission{}).
			Where("content_type_id = ? AND codename = ?", ct.ID, p.Codename).
			Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		p.ContentTypeID = ct.ID
		if err := db.Create(&p).Error; err != nil {
			return err
		}
	}
	return nil
}
