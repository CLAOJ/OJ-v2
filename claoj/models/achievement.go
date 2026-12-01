package models

import (
	"encoding/json"
	"time"
)

// Achievement is one badge. Built-in rows are seeded by key; custom rows get
// key "custom:{id}". UserID columns elsewhere key by judge_profile id.
type Achievement struct {
	ID        uint      `gorm:"primaryKey;column:id"`
	Key       string    `gorm:"column:key;size:64;not null;uniqueIndex"`
	Builtin   bool      `gorm:"column:builtin;not null;default:0"`
	Kind      string    `gorm:"column:kind;size:16;not null;default:'builtin'"` // builtin|manual|template
	Template  string    `gorm:"column:template;size:32;not null;default:''"`
	Params    string    `gorm:"column:params;type:text;not null"`
	NameVi    string    `gorm:"column:name_vi;size:150;not null;default:''"`
	NameEn    string    `gorm:"column:name_en;size:150;not null;default:''"`
	DescVi    string    `gorm:"column:desc_vi;type:text;not null"`
	DescEn    string    `gorm:"column:desc_en;type:text;not null"`
	Icon      string    `gorm:"column:icon;size:32;not null;default:''"`
	Colour    string    `gorm:"column:colour;size:16;not null;default:''"`
	Hidden    bool      `gorm:"column:hidden;not null;default:0"`
	Active    bool      `gorm:"column:active;not null;default:1"`
	Levels    string    `gorm:"column:levels;type:text;not null"`
	Holders   string    `gorm:"column:holders;type:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
}

func (Achievement) TableName() string { return "achievement" }

// Thresholds returns the levelled thresholds, nil for a one-off achievement.
func (a Achievement) Thresholds() []int {
	if a.Levels == "" {
		return nil
	}
	var out []int
	if err := json.Unmarshal([]byte(a.Levels), &out); err != nil {
		return nil
	}
	return out
}

// UserAchievement is one profile's unlocked badge. Level only ever rises for
// built-in and template achievements; manual awards can be revoked.
type UserAchievement struct {
	ID            uint      `gorm:"primaryKey;column:id"`
	UserID        uint      `gorm:"column:user_id;not null;uniqueIndex:idx_user_achievement"`
	AchievementID uint      `gorm:"column:achievement_id;not null;uniqueIndex:idx_user_achievement;index"`
	Level         int       `gorm:"column:level;not null;default:1"`
	UnlockedAt    time.Time `gorm:"column:unlocked_at;not null"`
	LevelAt       time.Time `gorm:"column:level_at;not null"`
	AwardedBy     *uint     `gorm:"column:awarded_by"`
	// SeenAt is nil while the unlock or its latest level is new to the owner.
	SeenAt *time.Time `gorm:"column:seen_at"`
}

func (UserAchievement) TableName() string { return "user_achievement" }

// FeaturedAchievement pins up to three badges to the top of a profile.
type FeaturedAchievement struct {
	ID            uint `gorm:"primaryKey;column:id"`
	UserID        uint `gorm:"column:user_id;not null;uniqueIndex:idx_featured_position"`
	AchievementID uint `gorm:"column:achievement_id;not null;index"`
	Position      int  `gorm:"column:position;not null;uniqueIndex:idx_featured_position"`
}

func (FeaturedAchievement) TableName() string { return "profile_featured_achievement" }
