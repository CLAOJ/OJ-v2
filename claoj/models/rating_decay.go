package models

import "time"

// RatingDecay is a v2-owned inactivity penalty row: points removed from the
// displayed rating for skipping contest ContestID. UserID is a judge_profile id.
type RatingDecay struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	UserID    uint      `gorm:"column:user_id;not null;uniqueIndex:idx_rating_decay_user_contest"`
	ContestID uint      `gorm:"column:contest_id;not null;uniqueIndex:idx_rating_decay_user_contest;index"`
	Amount    int       `gorm:"column:amount;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

func (RatingDecay) TableName() string { return "rating_decay" }
