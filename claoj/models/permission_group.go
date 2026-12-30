package models

// PermissionGroupSetting holds what Django's auth_group has no column for. No
// row means: after all groups that have one, by name, without a style.
type PermissionGroupSetting struct {
	GroupID  uint   `gorm:"primaryKey;autoIncrement:false;column:group_id"` // auth_group.id
	Position int    `gorm:"column:position;not null;default:0"`             // 1 is the highest
	Style    string `gorm:"column:style;size:10;not null;default:'';index"` // name style, '' for none
}

func (PermissionGroupSetting) TableName() string { return "permission_group_setting" }
