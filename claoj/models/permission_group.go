package models

// PermissionGroupSetting holds what Django's auth_group has no column for. No
// row means: after all groups that have one, by name, without a style.
type PermissionGroupSetting struct {
	GroupID  uint   `gorm:"primaryKey;autoIncrement:false;column:group_id"` // auth_group.id
	Position int    `gorm:"column:position;not null;default:0"`             // 1 is the highest
	Style    string `gorm:"column:style;size:10;not null;default:'';index"` // name style, '' for none
}

func (PermissionGroupSetting) TableName() string { return "permission_group_setting" }

// KnownPermission is a codename ("app.codename") that was in the catalogue of
// permissions once. One that is not here is new (group.NotePermissions).
type KnownPermission struct {
	Codename string `gorm:"primaryKey;column:codename;size:150"`
}

func (KnownPermission) TableName() string { return "known_permission" }

// PermissionMark is a new permission that a superuser has yet to grant to a group
// or a person, or to dismiss. Exactly one of GroupID and UserID is not 0.
type PermissionMark struct {
	GroupID      uint `gorm:"primaryKey;autoIncrement:false;column:group_id"`      // auth_group.id
	UserID       uint `gorm:"primaryKey;autoIncrement:false;column:user_id"`       // auth_user.id
	PermissionID uint `gorm:"primaryKey;autoIncrement:false;column:permission_id"` // auth_permission.id
}

func (PermissionMark) TableName() string { return "permission_mark" }
