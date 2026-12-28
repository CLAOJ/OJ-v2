package models

import "time"

// UserImage records who uploaded a markdown image, so they can find it again,
// reuse it and delete it. Images from before this table have no row.
type UserImage struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	ProfileID uint      `gorm:"column:profile_id;not null;index"`
	URL       string    `gorm:"column:url;size:255;not null"`
	Name      string    `gorm:"column:name;size:100;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

func (UserImage) TableName() string { return "user_image" }
