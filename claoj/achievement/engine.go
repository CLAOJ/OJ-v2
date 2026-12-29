package achievement

import (
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Event is one thing that happened and may unlock a badge.
type Event interface{ isEvent() }

type (
	EventAC           struct{ ProfileID, ProblemID uint }
	EventRated        struct{ ContestID uint }
	EventStreak       struct{ ProfileID uint }
	EventContestEnded struct{ ContestID uint }
	EventTicket       struct{ ProfileID uint }
	EventExam         struct{ ProfileID uint } // a mock exam ended
	EventBackfill     struct{}
)

func (EventAC) isEvent()           {}
func (EventRated) isEvent()        {}
func (EventStreak) isEvent()       {}
func (EventContestEnded) isEvent() {}
func (EventTicket) isEvent()       {}
func (EventExam) isEvent()         {}
func (EventBackfill) isEvent()     {}

// Rule computes a profile's current value for one badge.
type Rule interface {
	Match(key string) bool
	Triggers(ev Event) bool
	Value(db *gorm.DB, profileID uint, a models.Achievement) (int, error)
}

// levelFor counts the thresholds reached; one-off achievements have none.
func levelFor(thresholds []int, value int) int {
	if len(thresholds) == 0 {
		if value >= 1 {
			return 1
		}
		return 0
	}
	level := 0
	for _, t := range thresholds {
		if value >= t {
			level++
		}
	}
	return level
}

func eventKind(ev Event) string {
	switch ev.(type) {
	case EventAC:
		return "ac"
	case EventRated:
		return "rated"
	case EventStreak:
		return "streak"
	case EventContestEnded:
		return "ended"
	case EventTicket:
		return "ticket"
	case EventExam:
		return "exam"
	case EventBackfill:
		return "backfill"
	}
	return ""
}

func ruleFor(a models.Achievement) Rule {
	switch a.Kind {
	case "template":
		return templateRule{name: a.Template, params: a.Params}
	case "manual":
		return nil
	}
	for _, r := range builtinRules {
		if r.Match(a.Key) {
			return r
		}
	}
	return nil
}

// Value returns the profile's current value for one achievement (used by the
// API for progress).
func Value(db *gorm.DB, profileID uint, a models.Achievement) (int, error) {
	r := ruleFor(a)
	if r == nil {
		return 0, nil
	}
	return r.Value(db, profileID, a)
}

// onValue is a test hook: it sees the key of every rule evaluated.
var onValue func(key string)

// Check evaluates the rules triggered by ev for one profile, raises (never
// lowers) stored levels and, when notify, sends an unlock notification.
func Check(db *gorm.DB, profileID uint, ev Event, notify bool) error {
	return CheckAt(db, profileID, ev, notify, time.Now())
}

// CheckAt is Check for something that happened at a given time, which dates
// what it unlocks.
func CheckAt(db *gorm.DB, profileID uint, ev Event, notify bool, at time.Time) error {
	var list []models.Achievement
	if err := db.Where("active = ?", true).Order("id ASC").Find(&list).Error; err != nil {
		return err
	}

	// One AC can only move the rules of the problem's own types.
	var typeIDs []uint
	if ac, ok := ev.(EventAC); ok {
		if err := db.Table("judge_problem_types").
			Where("problem_id = ?", ac.ProblemID).Pluck("problemtype_id", &typeIDs).Error; err != nil {
			return err
		}
	}

	for i := range list {
		a := list[i]
		if _, isAC := ev.(EventAC); isAC {
			if id, typed := typedKeyID(a.Key); typed && !containsID(typeIDs, id) {
				continue
			}
		}
		r := ruleFor(a)
		if r == nil || !r.Triggers(ev) {
			continue
		}
		if onValue != nil {
			onValue(a.Key)
		}
		if err := evalAndStore(db, profileID, a, r, notify, at); err != nil {
			return err
		}
	}
	return nil
}

func evalAndStore(db *gorm.DB, profileID uint, a models.Achievement, r Rule, notify bool, now time.Time) error {
	value, err := r.Value(db, profileID, a)
	if err != nil {
		return err
	}
	level := levelFor(a.Thresholds(), value)
	if level <= 0 {
		return nil
	}

	// Look before inserting: on MariaDB, gorm's "insert or do nothing" adds
	// RETURNING id and reports 1 row even when the row already exists, so its
	// RowsAffected can't tell a new unlock from an existing one.
	var existing models.UserAchievement
	if err := db.Where("user_id = ? AND achievement_id = ?", profileID, a.ID).
		Limit(1).Find(&existing).Error; err != nil {
		return err
	}
	raised := false
	if existing.ID == 0 {
		row := models.UserAchievement{
			UserID: profileID, AchievementID: a.ID,
			Level: level, UnlockedAt: now, LevelAt: now,
		}
		// ponytail: two racing first unlocks can both notify; the unique index
		// still keeps one row.
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "achievement_id"}},
			DoNothing: true,
		}).Create(&row).Error; err != nil {
			return err
		}
		raised = true
	} else {
		upd := db.Model(&models.UserAchievement{}).
			Where("id = ? AND level < ?", existing.ID, level).
			Updates(map[string]any{"level": level, "level_at": now, "seen_at": nil})
		if upd.Error != nil {
			return upd.Error
		}
		raised = upd.RowsAffected > 0
	}
	if !raised || !notify {
		return nil
	}
	return notifyUnlock(db, profileID, a, level, time.Now())
}

func notifyUnlock(db *gorm.DB, profileID uint, a models.Achievement, level int, now time.Time) error {
	var owner struct {
		UserID   uint
		Username string
	}
	if err := db.Table("judge_profile AS jp").
		Select("jp.user_id, au.username").
		Joins("JOIN auth_user AS au ON au.id = jp.user_id").
		Where("jp.id = ?", profileID).Scan(&owner).Error; err != nil {
		return err
	}

	if len(a.Thresholds()) == 0 {
		level = 0 // no levels: the web leaves "(level N)" out
	}
	n := models.TemplatedNotification(owner.UserID, "achievement", "achievementUnlocked",
		map[string]any{"nameVi": a.NameVi, "nameEn": a.NameEn, "level": level},
		"/user/"+owner.Username+"?tab=achievements", now)
	return db.Create(&n).Error
}

func typedKeyID(key string) (uint, bool) {
	for _, prefix := range []string{"specialist:", "tag_master:"} {
		if strings.HasPrefix(key, prefix) {
			id, err := strconv.ParseUint(strings.TrimPrefix(key, prefix), 10, 64)
			if err != nil {
				return 0, false
			}
			return uint(id), true
		}
	}
	return 0, false
}

func containsID(ids []uint, id uint) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
