package models

import "gorm.io/gorm"

// SeedPermissions creates the permissions judge.<codename> that are missing,
// under the content type judge.<model>, and reports whether it created any.
// Superusers hold them without a grant.
func SeedPermissions(db *gorm.DB, model string, perms ...AuthPermission) (bool, error) {
	return SeedAppPermissions(db, "judge", model, perms...)
}

// SeedAppPermissions is SeedPermissions for any Django app.
func SeedAppPermissions(db *gorm.DB, app, model string, perms ...AuthPermission) (bool, error) {
	var ct DjangoContentType
	if err := db.Where("app_label = ? AND model = ?", app, model).
		Limit(1).Find(&ct).Error; err != nil {
		return false, err
	}
	if ct.ID == 0 {
		ct = DjangoContentType{AppLabel: app, Model: model}
		if err := db.Create(&ct).Error; err != nil {
			return false, err
		}
	}
	created := false
	for _, p := range perms {
		var n int64
		if err := db.Model(&AuthPermission{}).
			Where("content_type_id = ? AND codename = ?", ct.ID, p.Codename).
			Count(&n).Error; err != nil {
			return false, err
		}
		if n > 0 {
			continue
		}
		p.ContentTypeID = ct.ID
		if err := db.Create(&p).Error; err != nil {
			return false, err
		}
		created = true
	}
	return created, nil
}
