package models

import "time"

// UserStreak is the cached result of replaying a user's daily solving streak.
// UserID is a judge_profile id (like rating_decay), never an auth_user id.
type UserStreak struct {
	UserID       uint       `gorm:"primaryKey;column:user_id"`
	Current      int        `gorm:"column:current;not null;default:0;index"`
	Longest      int        `gorm:"column:longest;not null;default:0"`
	Freezes      int        `gorm:"column:freezes;not null;default:0"`
	State        string     `gorm:"column:state;size:8;not null;default:'normal'"`
	GraceUntil   *time.Time `gorm:"column:grace_until;type:date"`
	LastSolveDay *time.Time `gorm:"column:last_solve_day;type:date"`
	RemindedOn   *time.Time `gorm:"column:reminded_on;type:date"`
	FrozenDays   string     `gorm:"column:frozen_days;type:text;not null"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;not null"`
}

func (UserStreak) TableName() string { return "user_streak" }