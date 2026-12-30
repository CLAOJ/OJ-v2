package models

import (
	"time"

	"gorm.io/gorm"
)

// Kinds of a Suggestion.
const (
	SuggestProblem      = "problem"
	SuggestExam         = "exam"
	SuggestOrganization = "organization"
	SuggestRight        = "org_problems" // of an organization, to create problems; ResultID names it from the start
)

// States of a Suggestion. "accepting" lasts while the draft is being made and is
// shown as waiting.
const (
	SuggestionWaiting   = "waiting"
	SuggestionAccepting = "accepting"
	SuggestionChanges   = "changes"
	SuggestionAccepted  = "accepted"
	SuggestionDeclined  = "declined"
	SuggestionWithdrawn = "withdrawn"
)

// Suggestion is a problem, an exam or an organization that a user proposed.
// AuthorID and DecidedBy are judge_profile ids.
type Suggestion struct {
	ID             uint       `gorm:"primaryKey;column:id"`
	Kind           string     `gorm:"column:kind;size:12;not null;index:idx_suggestion_queue,priority:1"`
	AuthorID       uint       `gorm:"column:author_id;not null;index"`
	State          string     `gorm:"column:state;size:12;not null;index:idx_suggestion_queue,priority:2"`
	Title          string     `gorm:"column:title;size:150;not null"`
	Content        string     `gorm:"column:content;type:longtext;not null"` // JSON, suggestion.Content
	Contacts       string     `gorm:"column:contacts;type:text;not null"`    // JSON, []suggestion.Contact
	Version        int        `gorm:"column:version;not null;default:1"`     // +1 per change of its author
	SentAt         time.Time  `gorm:"column:sent_at;not null;index:idx_suggestion_queue,priority:3"`
	DecidedBy      *uint      `gorm:"column:decided_by"`
	DecidedAt      *time.Time `gorm:"column:decided_at"`
	Comment        string     `gorm:"column:comment;type:text;not null"` // of the last decision
	SpamAt         *time.Time `gorm:"column:spam_at"`
	ClaimedAt      *time.Time `gorm:"column:claimed_at"` // while accepting
	ResultID       *uint      `gorm:"column:result_id"`  // the problem, exam or organization made
	ResultCode     string     `gorm:"column:result_code;size:128;not null;default:''"`
	Notes          string     `gorm:"column:notes;type:longtext;not null"` // JSON, []suggestion.Note of accepting
	FilesDeletedAt *time.Time `gorm:"column:files_deleted_at"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null"`
}

func (Suggestion) TableName() string { return "suggestion" }

// SuggestionFile is an uploaded file, stored under its ID. OwnerID is a
// judge_profile id.
type SuggestionFile struct {
	ID           string    `gorm:"primaryKey;column:id;size:32"`
	OwnerID      uint      `gorm:"column:owner_id;not null;index"`
	SuggestionID *uint     `gorm:"column:suggestion_id;index"` // nil until a suggestion names it
	Kind         string    `gorm:"column:kind;size:12;not null"`
	Name         string    `gorm:"column:name;size:150;not null"`
	Size         int64     `gorm:"column:size;not null"`
	SHA256       string    `gorm:"column:sha256;size:64;not null;index"`
	Report       string    `gorm:"column:report;type:longtext;not null"` // JSON, suggestion.Report
	CreatedAt    time.Time `gorm:"column:created_at;not null;index"`
}

func (SuggestionFile) TableName() string { return "suggestion_file" }

// SuggestionEvent records who did what to a suggestion. ActorID is a
// judge_profile id.
type SuggestionEvent struct {
	ID           uint      `gorm:"primaryKey;column:id"`
	SuggestionID uint      `gorm:"column:suggestion_id;not null;index"`
	ActorID      uint      `gorm:"column:actor_id;not null"`
	Action       string    `gorm:"column:action;size:16;not null"`
	Comment      string    `gorm:"column:comment;type:text;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
}

func (SuggestionEvent) TableName() string { return "suggestion_event" }

// SuggestionDraft is a problem or exam that came from a suggestion and was never
// published. AuthorID (a judge_profile id) may edit it.
type SuggestionDraft struct {
	Kind         string `gorm:"primaryKey;column:kind;size:12"` // problem or exam
	ObjectID     uint   `gorm:"primaryKey;autoIncrement:false;column:object_id"`
	SuggestionID uint   `gorm:"column:suggestion_id;not null;index"`
	AuthorID     uint   `gorm:"column:author_id;not null;index"`
}

func (SuggestionDraft) TableName() string { return "suggestion_draft" }

// AdminNotice is a mail and Discord message to the administrators that waits to
// be sent, or was sent.
type AdminNotice struct {
	ID        uint       `gorm:"primaryKey;column:id"`
	Kind      string     `gorm:"column:kind;size:12;not null;index:idx_admin_notice_kind,priority:1"`
	Title     string     `gorm:"column:title;size:200;not null"`
	Sender    string     `gorm:"column:sender;size:150;not null"`
	Link      string     `gorm:"column:link;size:200;not null"` // path on the site
	CreatedAt time.Time  `gorm:"column:created_at;not null"`
	Claim     string     `gorm:"column:claim;size:16;not null;default:''"`
	ClaimedAt *time.Time `gorm:"column:claimed_at"`
	MailedAt  *time.Time `gorm:"column:mailed_at"`
	PostedAt  *time.Time `gorm:"column:posted_at"` // on Discord
	DoneAt    *time.Time `gorm:"column:done_at;index:idx_admin_notice_kind,priority:2"`
	Attempts  int        `gorm:"column:attempts;not null;default:0"`
	Error     string     `gorm:"column:error;size:500;not null;default:''"`
}

func (AdminNotice) TableName() string { return "admin_notice" }

// EndDraft ends the suggester's right to edit a problem or exam.
func EndDraft(tx *gorm.DB, kind string, id uint) error {
	return tx.Where("kind = ? AND object_id = ?", kind, id).Delete(&SuggestionDraft{}).Error
}
