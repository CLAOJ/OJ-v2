package models

import "time"

// UserRestriction is one restriction on a profile. Rows are never deleted:
// lifted_at/ends_at keep the history admins escalate with.
type UserRestriction struct {
	ID             uint       `gorm:"primaryKey;column:id"`
	UserID         uint       `gorm:"column:user_id;not null;index:idx_user_restriction_user_kind,priority:1"`
	Kind           string     `gorm:"column:kind;size:16;not null;index:idx_user_restriction_user_kind,priority:2"`
	Reason         string     `gorm:"column:reason;type:text;not null"`
	StartsAt       time.Time  `gorm:"column:starts_at;not null"`
	EndsAt         *time.Time `gorm:"column:ends_at;index:idx_user_restriction_user_kind,priority:3"` // nil = permanent
	IssuedBy       *uint      `gorm:"column:issued_by"`
	LiftedAt       *time.Time `gorm:"column:lifted_at"`
	LiftedBy       *uint      `gorm:"column:lifted_by"`
	Source         string     `gorm:"column:source;size:32;not null;default:'manual'"`
	AppealTicketID *uint      `gorm:"column:appeal_ticket_id"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null"`
}

func (UserRestriction) TableName() string { return "user_restriction" }

// UserRestrictionBaseline holds the judge_profile/auth_user values a profile
// had before restrictions overwrote them, so ending the last restriction
// restores them instead of guessing defaults.
type UserRestrictionBaseline struct {
	UserID uint   `gorm:"primaryKey;column:user_id;autoIncrement:false"`
	Fields string `gorm:"column:fields;type:text;not null"` // JSON object: field -> previous value
}

func (UserRestrictionBaseline) TableName() string { return "user_restriction_baseline" }