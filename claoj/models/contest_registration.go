package models

import (
	"time"

	"gorm.io/gorm"
)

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

// RefreshContestUserCount mirrors v1 Contest.update_user_count, run after every
// join: live entries in user_count, live and virtual runs (not spectators) in
// virtual_count.
func RefreshContestUserCount(db *gorm.DB, contestID uint) error {
	return db.Exec("UPDATE judge_contest SET "+
		"user_count = (SELECT COUNT(*) FROM judge_contestparticipation WHERE contest_id = ? AND virtual = 0), "+
		"virtual_count = (SELECT COUNT(*) FROM judge_contestparticipation WHERE contest_id = ? AND virtual > -1) "+
		"WHERE id = ?", contestID, contestID, contestID).Error
}
