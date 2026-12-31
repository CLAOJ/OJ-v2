package models

import (
	"time"

	"gorm.io/gorm"
)

// What a notification can be about.
const (
	SubjectContest      = "contest"
	SubjectPost         = "post"
	SubjectUpdate       = "update"
	SubjectComment      = "comment"       // the replies to it
	SubjectPostComments = "post_comments" // the comments on a post
	SubjectInvitation   = "invitation"
	SubjectCancelled    = "cancelled" // a contest that does not take place
)

// NotificationSubject says what a notification is about, so that it is not shown
// to who may no longer open it. UserID is an auth_user id.
type NotificationSubject struct {
	NotificationID uint   `gorm:"primaryKey;autoIncrement:false;column:notification_id"`
	UserID         uint   `gorm:"column:user_id;not null;index:idx_notification_subject_user,priority:1"`
	Kind           string `gorm:"column:kind;size:20;not null;index:idx_notification_subject_user,priority:2;index:idx_notification_subject,priority:1"`
	SubjectID      uint   `gorm:"column:subject_id;not null;index:idx_notification_subject_user,priority:3;index:idx_notification_subject,priority:2"`
	// The first and last comment that it is about, for the two kinds of comments.
	FirstID uint `gorm:"column:first_id;not null;default:0"`
	LastID  uint `gorm:"column:last_id;not null;default:0"`
}

func (NotificationSubject) TableName() string { return "notification_subject" }

// NotificationEvent is something that many people are told once. Reached is the
// last judge_profile id that was told.
type NotificationEvent struct {
	Kind      string     `gorm:"primaryKey;column:kind;size:24"`
	SubjectID uint       `gorm:"primaryKey;autoIncrement:false;column:subject_id"`
	Version   string     `gorm:"primaryKey;column:version;size:20"`
	Reached   uint       `gorm:"column:reached;not null;default:0"`
	CreatedAt time.Time  `gorm:"column:created_at;not null"`
	DoneAt    *time.Time `gorm:"column:done_at;index"`
	// ClearedAt is when the notifications of an old announcement were deleted.
	ClearedAt *time.Time `gorm:"column:cleared_at"`
}

func (NotificationEvent) TableName() string { return "notification_event" }

// ContestNotice is what the people registered for a contest were told last.
type ContestNotice struct {
	ContestID uint      `gorm:"primaryKey;autoIncrement:false;column:contest_id"`
	Name      string    `gorm:"column:name;size:100;not null"`
	StartTime time.Time `gorm:"column:start_time;not null;precision:6"`
	EndTime   time.Time `gorm:"column:end_time;not null;precision:6;index"`
	// TimeLimit is how long each person has, in microseconds; 0 is until the end.
	TimeLimit int64 `gorm:"column:time_limit;not null;default:0"`
	Cancelled bool  `gorm:"column:cancelled;not null;default:0"`
}

func (ContestNotice) TableName() string { return "contest_notice" }

// PersonalLimit is the time limit of a contest as it is stored in a ContestNotice.
func PersonalLimit(c Contest) int64 {
	if c.TimeLimit == nil {
		return 0
	}
	return *c.TimeLimit
}

// ContestScoreChange keeps the score that a participation in a finished contest had
// before submissions were judged again, until its owner was told.
type ContestScoreChange struct {
	ParticipationID uint      `gorm:"primaryKey;autoIncrement:false;column:participation_id"`
	OldScore        float64   `gorm:"column:old_score;not null"`
	ChangedAt       time.Time `gorm:"column:changed_at;not null"`
}

func (ContestScoreChange) TableName() string { return "contest_score_change" }

// SiteUpdate is a "What's new" entry. AuthorID is a judge_profile id.
type SiteUpdate struct {
	ID          uint       `gorm:"primaryKey;column:id" json:"id"`
	TitleVi     string     `gorm:"column:title_vi;size:150;not null" json:"title_vi"`
	TitleEn     string     `gorm:"column:title_en;size:150;not null" json:"title_en"`
	TextVi      string     `gorm:"column:text_vi;type:longtext;not null" json:"text_vi"`
	TextEn      string     `gorm:"column:text_en;type:longtext;not null" json:"text_en"`
	AuthorID    uint       `gorm:"column:author_id;not null" json:"-"`
	PublishedAt *time.Time `gorm:"column:published_at;index" json:"published_at"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (SiteUpdate) TableName() string { return "site_update" }

// NotificationTables are those of this file.
var NotificationTables = []any{&NotificationSubject{}, &NotificationEvent{}, &ContestNotice{}, &ContestScoreChange{}, &SiteUpdate{}}

// AnnouncementTitles are the notifications that go to everyone. They are not shown
// after AnnouncementLife.
var AnnouncementTitles = []string{"@ratedContest", "@officialPost", "@siteUpdate"}

const AnnouncementLife = 30 * 24 * time.Hour

// NotificationAbout is one notification with its subject.
type NotificationAbout struct {
	Notification
	Kind      string
	SubjectID uint
	CommentID uint // for the two kinds of comments
}

// SaveNotifications stores notifications together with their subjects. Call it in a
// transaction.
func SaveNotifications(tx *gorm.DB, rows []NotificationAbout) error {
	if len(rows) == 0 {
		return nil
	}
	notifications := make([]Notification, len(rows))
	for i, r := range rows {
		notifications[i] = r.Notification
	}
	if err := tx.CreateInBatches(&notifications, 500).Error; err != nil {
		return err
	}
	subjects := make([]NotificationSubject, len(rows))
	for i, r := range rows {
		subjects[i] = NotificationSubject{NotificationID: notifications[i].ID, UserID: r.UserID, Kind: r.Kind, SubjectID: r.SubjectID, FirstID: r.CommentID, LastID: r.CommentID}
	}
	return tx.CreateInBatches(&subjects, 500).Error
}

// DeleteNotificationsAbout removes the notifications about a subject. userID 0 means
// those of everybody.
func DeleteNotificationsAbout(tx *gorm.DB, kind string, subjectID, userID uint) error {
	about := tx.Model(&NotificationSubject{}).Where("kind = ? AND subject_id = ?", kind, subjectID)
	if userID != 0 {
		about = about.Where("user_id = ?", userID)
	}
	var ids []uint
	if err := about.Pluck("notification_id", &ids).Error; err != nil {
		return err
	}
	return DeleteNotifications(tx, ids)
}

// DeleteNotifications removes notifications and their subjects.
func DeleteNotifications(tx *gorm.DB, ids []uint) error {
	for len(ids) > 0 {
		some := ids[:min(len(ids), 1000)]
		ids = ids[len(some):]
		if err := tx.Where("id IN ?", some).Delete(&Notification{}).Error; err != nil {
			return err
		}
		if err := tx.Where("notification_id IN ?", some).Delete(&NotificationSubject{}).Error; err != nil {
			return err
		}
	}
	return nil
}
