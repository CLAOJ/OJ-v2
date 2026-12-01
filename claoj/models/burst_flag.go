package models

import "time"

// BurstFlag is a practice solve burst waiting for admin review. Signals and
// reasons never leave the admin API.
type BurstFlag struct {
	ID              uint       `gorm:"primaryKey;column:id"`
	UserID          uint       `gorm:"column:user_id;not null;index:idx_burst_flag_user_status,priority:1"`
	Status          string     `gorm:"column:status;size:16;not null;index:idx_burst_flag_status_score,priority:1;index:idx_burst_flag_user_status,priority:2"`
	WindowStart     time.Time  `gorm:"column:window_start;not null"`
	WindowEnd       time.Time  `gorm:"column:window_end;not null"`
	SubmissionIDs   string     `gorm:"column:submission_ids;type:text;not null"` // JSON []uint
	Signals         string     `gorm:"column:signals;type:text;not null"`        // JSON
	Score           float64    `gorm:"column:score;not null;default:0;index:idx_burst_flag_status_score,priority:2"`
	DecidedBy       *uint      `gorm:"column:decided_by"`
	DecidedAt       *time.Time `gorm:"column:decided_at"`
	DecisionNote    string     `gorm:"column:decision_note;type:text;not null"`
	ReferenceStatus string     `gorm:"column:reference_status;size:16;not null;default:'none'"`
	ReferenceReport string     `gorm:"column:reference_report;type:longtext"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;not null"`
}

func (BurstFlag) TableName() string { return "burst_flag" }
