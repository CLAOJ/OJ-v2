package miscconfig

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Set stores value under key. Call it inside a transaction: the key is not
// unique, so an upsert would add a row each time. The lock also covers a missing
// row: of two first saves, one is retried.
func Set(tx *gorm.DB, key, value string) error {
	var ids []uint
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&models.MiscConfig{}).
		Where("`key` = ?", key).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return tx.Create(&models.MiscConfig{Key: key, Value: value}).Error
	}
	return tx.Model(&models.MiscConfig{}).Where("id IN ?", ids).UpdateColumn("value", value).Error
}
