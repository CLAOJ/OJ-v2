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
	ID                       uint `gorm:"primaryKey;column:id"`
	UserID                   uint `gorm:"column:user_id;not null;uniqueIndex"`
	WebOnSubmissionResult    bool `gorm:"column:web_on_submission_result;not null;default:1"`
	WebOnContestStart        bool `gorm:"column:web_on_contest_start;not null;default:1"`
	WebOnTicketReply         bool `gorm:"column:web_on_ticket_reply;not null;default:1"`
	WebOnStreakReminder      bool `gorm:"column:web_on_streak_reminder;not null;default:1"`
	WebOnRating              bool `gorm:"column:web_on_rating;not null;default:1"`
	WebOnRatedContest        bool `gorm:"column:web_on_rated_contest;not null;default:1"`
	WebOnOfficialPost        bool `gorm:"column:web_on_official_post;not null;default:1"`
	WebOnCommentReply        bool `gorm:"column:web_on_comment_reply;not null;default:1"`
	WebOnContestReminder     bool `gorm:"column:web_on_contest_reminder;not null;default:1"`
	WebOnOrganizationContest bool `gorm:"column:web_on_organization_contest;not null;default:1"`
	WebOnOrganizationPost    bool `gorm:"column:web_on_organization_post;not null;default:0"`
	WebOnPostComment         bool `gorm:"column:web_on_post_comment;not null;default:1"`
	WebOnContestScore        bool `gorm:"column:web_on_contest_score;not null;default:1"`
	WebOnInvitationReminder  bool `gorm:"column:web_on_invitation_reminder;not null;default:1"`
	WebOnSiteUpdate          bool `gorm:"column:web_on_site_update;not null;default:1"`
}

func (NotificationPreference) TableName() string { return "notification_preference" }

// Switches are the preferences by the name of their column, which is their name in
// the API too.
func (p *NotificationPreference) Switches() map[string]*bool {
	return map[string]*bool{
		"web_on_submission_result": &p.WebOnSubmissionResult, "web_on_contest_start": &p.WebOnContestStart,
		"web_on_ticket_reply": &p.WebOnTicketReply, "web_on_streak_reminder": &p.WebOnStreakReminder,
		"web_on_rating":               &p.WebOnRating,
		"web_on_rated_contest":        &p.WebOnRatedContest,
		"web_on_official_post":        &p.WebOnOfficialPost,
		"web_on_comment_reply":        &p.WebOnCommentReply,
		"web_on_contest_reminder":     &p.WebOnContestReminder,
		"web_on_organization_contest": &p.WebOnOrganizationContest,
		"web_on_organization_post":    &p.WebOnOrganizationPost,
		"web_on_post_comment":         &p.WebOnPostComment,
		"web_on_contest_score":        &p.WebOnContestScore,
		"web_on_invitation_reminder":  &p.WebOnInvitationReminder,
		"web_on_site_update":          &p.WebOnSiteUpdate,
	}
}

// DefaultNotificationPreference is that of a person without a row.
func DefaultNotificationPreference(userID uint) NotificationPreference {
	p := NotificationPreference{UserID: userID}
	for name, on := range p.Switches() {
		*on = name != "web_on_organization_post"
	}
	return p
}

// WantsNotification reads one switch of a person (auth_user id).
func WantsNotification(tx *gorm.DB, userID uint, column string) (bool, error) {
	pref := DefaultNotificationPreference(userID)
	err := tx.Where("user_id = ?", userID).Limit(1).Find(&pref).Error
	return *pref.Switches()[column], err
}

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
