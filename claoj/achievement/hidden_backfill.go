package achievement

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// hiddenSetKey marks the one-off backfill of the nine hidden badges added on
// 2026-12-02 (the general backfill had already run, so new rows got none).
// Remove it once it has run in prod.
const hiddenSetKey = "ach_hidden_set_1_done"

func hiddenSetBackfillOnce(db *gorm.DB) error {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", hiddenSetKey).Limit(1).Find(&cfg).Error; err != nil {
		return err
	}
	if cfg.Value == "1" {
		return nil
	}
	var ids []uint
	if err := db.Model(&models.Achievement{}).Where("`key` IN ?", []string{
		"reverse_sweep", "finishing_blow", "night_owl", "one_shot", "first_to_solve",
		"clean_sweep", "dark_horse", "unyielding", "anniversary",
	}).Pluck("id", &ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := BackfillAchievement(db, id); err != nil {
			return err
		}
	}
	return db.Where(models.MiscConfig{Key: hiddenSetKey}).
		Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error
}
