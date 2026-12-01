package models

import "time"

// ContestRegistration is a v2-owned sign-up for an upcoming contest. It never
// gates joining; registering approves being entered when the contest starts
// (jobs.NotifyContestStarts). ProfileID is a judge_profile id.
type ContestRegistration struct {
	ID         uint       `gorm:"primaryKey;column:id"`
	ContestID  uint       `gorm:"column:contest_id;not null;uniqueIndex:idx_contest_registration;index"`
	ProfileID  uint       `gorm:"column:profile_id;not null;uniqueIndex:idx_contest_registration"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null"`
	NotifiedAt *time.Time `gorm:"column:notified_at"`
	// ParticipationID is the live entry the start loop created; nil when the
	// user joined by hand or could not be entered automatically.
	ParticipationID *uint `gorm:"column:participation_id;index"`
}

func (ContestRegistration) TableName() string { return "contest_registration" }
