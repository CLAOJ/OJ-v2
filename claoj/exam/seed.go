package exam

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Seed creates judge.edit_exam and judge.publish_exam if they are missing and,
// only then, the starting categories: later ones belong to the publishers.
func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		created, err := models.SeedPermissions(tx, "exam",
			models.AuthPermission{Codename: "edit_exam", Name: "Can prepare exams"},
			models.AuthPermission{Codename: "publish_exam", Name: "Can publish exams"})
		if err != nil || !created {
			return err
		}
		rows := []models.ExamCategory{
			{Slug: categoryTS10, Name: "Tuyển sinh 10"},
			{Slug: categoryTHCS, Name: "HSG THCS"},
			{Slug: categoryTHPT, Name: "HSG THPT cấp tỉnh"},
			{Slug: categoryNational, Name: "HSG quốc gia"},
			{Slug: categoryOlympic, Name: "Olympic 30/4"},
			{Slug: categoryTHT, Name: "Tin học trẻ"},
			{Slug: categorySummer, Name: "Trại hè"},
			{Slug: categoryWinter, Name: "Trại đông"},
		}
		for i := range rows {
			rows[i].Position = i + 1
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
	})
}
