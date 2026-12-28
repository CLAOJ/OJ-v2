package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Comment mirrors judge_comment (using django-mptt tree structure).
type Comment struct {
	ID       uint      `gorm:"primaryKey;column:id"`
	AuthorID uint      `gorm:"column:author_id;not null;index"`
	Time     time.Time `gorm:"column:time;not null"`
	Page     string    `gorm:"column:page;size:30;not null;index"`
	Score    int       `gorm:"column:score;not null;index;default:0"`
	Body     string    `gorm:"column:body;type:longtext;not null"`
	Hidden   bool      `gorm:"column:hidden;not null;default:0"`
	ParentID *uint     `gorm:"column:parent_id;index"`
	// Revisions is the content revision counter kept by v1's admin/comment
	// edit views (judge_comment.revisions); v2's revision table is separate.
	Revisions int `gorm:"column:revisions;not null;default:1"`

	// MPTT tree fields (managed by django-mptt)
	Lft    int `gorm:"column:lft;not null;index"`
	Rght   int `gorm:"column:rght;not null;index"`
	TreeID int `gorm:"column:tree_id;not null;index"`
	Level  int `gorm:"column:level;not null;index"`

	Author Profile  `gorm:"foreignKey:AuthorID"`
	Parent *Comment `gorm:"foreignKey:ParentID"`
}

func (Comment) TableName() string { return "judge_comment" }

// CommentVote mirrors judge_commentvote.
type CommentVote struct {
	ID        uint    `gorm:"primaryKey;column:id"`
	CommentID uint    `gorm:"column:comment_id;not null;index"`
	VoterID   uint    `gorm:"column:voter_id;not null;index"`
	Score     int     `gorm:"column:score;not null"`
	Comment   Comment `gorm:"foreignKey:CommentID"`
	Voter     Profile `gorm:"foreignKey:VoterID"`
}

func (CommentVote) TableName() string { return "judge_commentvote" }

// CommentLock mirrors judge_commentlock.
type CommentLock struct {
	ID   uint   `gorm:"primaryKey;column:id"`
	Page string `gorm:"column:page;size:30;not null;uniqueIndex"`
}

func (CommentLock) TableName() string { return "judge_commentlock" }

// MaxPageCode is the longest problem code or contest key whose comment page
// ("p:<code>") fits the page columns.
const MaxPageCode = 28

// MoveCommentPage moves a page's comments and lock to its new name, for a
// problem or contest whose code changed.
func MoveCommentPage(tx *gorm.DB, from, to string) error {
	for _, model := range []any{&Comment{}, &CommentLock{}} {
		if err := tx.Model(model).Where("page = ?", from).Update("page", to).Error; err != nil {
			return err
		}
	}
	return nil
}

// LessonCommentPage is the page key of a lesson's comments.
func LessonCommentPage(id uint) string { return fmt.Sprintf("l:%d", id) }

// DeleteCommentPages removes the comments and locks of pages that are going away.
func DeleteCommentPages(tx *gorm.DB, pages ...string) error {
	var ids []uint
	if err := tx.Model(&Comment{}).Where("page IN ?", pages).Pluck("id", &ids).Error; err != nil {
		return err
	}
	if len(ids) > 0 {
		if err := tx.Where("comment_id IN ?", ids).Delete(&CommentRevision{}).Error; err != nil {
			return err
		}
		if err := tx.Where("comment_id IN ?", ids).Delete(&CommentVote{}).Error; err != nil {
			return err
		}
		// Replies point at their parent (django-mptt tree); clearing the
		// self-reference inside the set keeps it from blocking the delete.
		if err := tx.Model(&Comment{}).Where("id IN ?", ids).Update("parent_id", nil).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", ids).Delete(&Comment{}).Error; err != nil {
			return err
		}
	}
	return tx.Where("page IN ?", pages).Delete(&CommentLock{}).Error
}

// CommentRevision mirrors judge_commentrevision for tracking comment edits
type CommentRevision struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	CommentID uint      `gorm:"column:comment_id;not null;index"`
	EditorID  uint      `gorm:"column:editor_id;not null;index"`
	Time      time.Time `gorm:"column:time;not null"`
	Body      string    `gorm:"column:body;type:longtext;not null"`
	Reason    string    `gorm:"column:reason;size:200"`
	Comment   Comment   `gorm:"foreignKey:CommentID"`
	Editor    Profile   `gorm:"foreignKey:EditorID"`
}

func (CommentRevision) TableName() string { return "judge_commentrevision" }
