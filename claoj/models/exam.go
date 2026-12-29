package models

import "time"

// ExamCategory is a kind of exam, such as TS10 or Olympic 30/4.
type ExamCategory struct {
	ID       uint   `gorm:"primaryKey;column:id"`
	Slug     string `gorm:"column:slug;size:100;not null;uniqueIndex"`
	Name     string `gorm:"column:name;size:100;not null"`
	Position int    `gorm:"column:position;not null;default:0"`
}

func (ExamCategory) TableName() string { return "exam_category" }

// Exam is one paper sat by one group of contestants, made of existing problems.
type Exam struct {
	ID            uint       `gorm:"primaryKey;column:id"`
	Slug          string     `gorm:"column:slug;size:100;not null;uniqueIndex"`
	Name          string     `gorm:"column:name;size:150;not null"`
	CategoryID    uint       `gorm:"column:category_id;not null;index"`
	Year          int        `gorm:"column:year;not null"`
	Date          *time.Time `gorm:"column:date;type:date"`
	Scope         string     `gorm:"column:scope;size:15;not null;default:''"` // "", province, national or international
	Place         string     `gorm:"column:place;size:40;not null;default:''"` // exam.Place code, only for scope province
	Duration      *int       `gorm:"column:duration"`                          // minutes
	Source        string     `gorm:"column:source;size:200;not null;default:''"`
	Note          string     `gorm:"column:note;type:text;not null"`
	OriginalCount *int       `gorm:"column:original_count"` // problems the real exam had, if known
	// Cutoffs are the lowest scores that earned each prize, highest first.
	Cutoffs     []ExamCutoff `gorm:"column:cutoffs;type:text;serializer:json"`
	IsPublic    bool         `gorm:"column:is_public;not null;default:0"`
	PublishedAt *time.Time   `gorm:"column:published_at"`               // first publish; never cleared
	Version     int          `gorm:"column:version;not null;default:1"` // +1 per save
	CreatedAt   time.Time    `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time    `gorm:"column:updated_at;not null"`
}

func (Exam) TableName() string { return "exam" }

// ExamCutoff is a prize of the real exam and the lowest score that earned it.
type ExamCutoff struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

// ExamProblem puts a problem in an exam. Day is 0 when the exam has no days.
type ExamProblem struct {
	ID        uint `gorm:"primaryKey;column:id"`
	ExamID    uint `gorm:"column:exam_id;not null;uniqueIndex:idx_exam_problem"`
	ProblemID uint `gorm:"column:problem_id;not null;uniqueIndex:idx_exam_problem;index"`
	Position  int  `gorm:"column:position;not null;default:0"`
	Day       int  `gorm:"column:day;not null;default:0"`
	// MaxScore is set for every problem of an exam or for none.
	MaxScore *float64 `gorm:"column:max_score"`
}

func (ExamProblem) TableName() string { return "exam_problem" }

// ExamSlug is an address an exam had while it was published.
type ExamSlug struct {
	Slug   string `gorm:"primaryKey;column:slug;size:100"`
	ExamID uint   `gorm:"column:exam_id;not null;index"`
}

func (ExamSlug) TableName() string { return "exam_slug" }

// ExamSuggestionDismissal hides a suggestion (exam.Suggestion) until a problem
// that is not in ProblemIDs joins it.
type ExamSuggestionDismissal struct {
	SuggestionKey string    `gorm:"primaryKey;column:suggestion_key;size:64"`
	ProblemIDs    string    `gorm:"column:problem_ids;type:text;not null"` // comma-separated
	CreatedAt     time.Time `gorm:"column:created_at;not null"`
}

func (ExamSuggestionDismissal) TableName() string { return "exam_suggestion_dismissal" }
