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

// SeedCourses creates the first course when there is none, and moves the people
// who joined before there were several into it. lesson_enrollment stays as it
// is, so that the previous release can still run.
func SeedCourses(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&models.LessonCourse{}).Count(&n).Error; err != nil || n > 0 {
			return err
		}
		if err := tx.Create(&models.LessonCourse{ID: models.FirstCourseID, Slug: "lap-trinh-thi-dau", Title: "Lập trình thi đấu",
			Summary: "Từ chương trình đầu tiên đến các kỳ thi học sinh giỏi.", Position: 1, IsPublic: true}).Error; err != nil {
			return err
		}
		if !tx.Migrator().HasTable("lesson_enrollment") {
			return nil
		}
		return tx.Exec("INSERT INTO lesson_course_enrollment (profile_id, course_id, created_at, track_id) "+
			"SELECT profile_id, ?, created_at, track_id FROM lesson_enrollment", models.FirstCourseID).Error
	})
}
