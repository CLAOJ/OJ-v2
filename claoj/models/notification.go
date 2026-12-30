package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Notification stores user notifications
type Notification struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	UserID    uint      `gorm:"column:user_id;not null;index"`
	Type      string    `gorm:"column:type;size:20;not null"` // submission, contest, ticket, etc
	Title     string    `gorm:"column:title;size:200;not null"`
	Message   string    `gorm:"column:message;type:longtext;not null"`
	Link      string    `gorm:"column:link;size:500"`
	Read      bool      `gorm:"column:read;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at;not null;index"`
}

func (Notification) TableName() string { return "notification" }

// NotificationPreference stores user notification preferences
type NotificationPreference struct {
	ID                    uint `gorm:"primaryKey;column:id"`
	UserID                uint `gorm:"column:user_id;not null;uniqueIndex"`
	WebOnSubmissionResult bool `gorm:"column:web_on_submission_result;not null;default:1"`
	WebOnContestStart     bool `gorm:"column:web_on_contest_start;not null;default:1"`
	WebOnTicketReply      bool `gorm:"column:web_on_ticket_reply;not null;default:1"`
	WebOnStreakReminder   bool `gorm:"column:web_on_streak_reminder;not null;default:1"`
}

func (NotificationPreference) TableName() string { return "notification_preference" }

// TemplatedNotification stores a notification the web renders in the reader's
// language: Title holds "@<key>" (a Notification.templates entry in the web's
// i18n files) and Message the JSON values for its placeholders.
func TemplatedNotification(userID uint, typ, key string, params map[string]any, link string, at time.Time) Notification {
	values, _ := json.Marshal(params) // map[string]any of plain values never fails
	return Notification{UserID: userID, Type: typ, Title: "@" + key, Message: string(values), Link: link, CreatedAt: at}
}

// NotifyParticipants stores a copy of n for everyone who takes or took part in
// the contest.
func NotifyParticipants(tx *gorm.DB, contestID uint, n Notification) error {
	return tx.Exec("INSERT INTO notification (user_id, type, title, message, link, `read`, created_at) "+
		"SELECT DISTINCT p.user_id, ?, ?, ?, ?, 0, ? FROM judge_contestparticipation cp "+
		"JOIN judge_profile p ON p.id = cp.user_id WHERE cp.contest_id = ?",
		n.Type, n.Title, n.Message, n.Link, n.CreatedAt, contestID).Error
}
