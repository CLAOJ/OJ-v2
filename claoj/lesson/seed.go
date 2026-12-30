// Package lesson holds the guided-lessons logic.
package lesson

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// SeedPermissions creates judge.edit_lesson and judge.publish_lesson if they
// are missing. Idempotent.
func SeedPermissions(db *gorm.DB) error {
	_, err := models.SeedPermissions(db, "lesson",
		models.AuthPermission{Codename: "edit_lesson", Name: "Can write lessons"},
		models.AuthPermission{Codename: "publish_lesson", Name: "Can publish lessons"})
	return err
}
