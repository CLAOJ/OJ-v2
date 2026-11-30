package models

import "gorm.io/gorm"

// V2OwnedModels lists the tables v2 creates itself. Django-era tables are never
// in this list: their schema changes only through reviewed SQL in scripts/.
var V2OwnedModels = []any{&RatingDecay{}, &UserStreak{}, &NotificationPreference{}}

// MigrateV2Owned creates or updates the v2-owned tables.
func MigrateV2Owned(db *gorm.DB) error {
	return db.AutoMigrate(V2OwnedModels...)
}