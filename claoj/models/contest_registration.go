package models

import "time"

// ContestRegistration is a v2-owned sign-up for an upcoming contest. It never
// gates joining; it lists who wants the start reminder. ProfileID is a
// judge_profile id.
type ContestRegistration struct {
	ID         uint       `gorm:"primaryKey;column:id"`
	ContestID  uint       `gorm:"column:contest_id;not null;uniqueIndex:idx_contest_registration;index"`
	ProfileID  uint       `gorm:"column:profile_id;not null;uniqueIndex:idx_contest_registration"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null"`
	NotifiedAt *time.Time `gorm:"column:notified_at"`
}

func (ContestRegistration) TableName() string { return "contest_registration" }
