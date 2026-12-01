package streak

import (
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Sweep refreshes every streak row that can change without a new solve and
// sends the day's reminders. On its first run (empty user_streak) it backfills
// every profile with an AC.
func Sweep(db *gorm.DB, now time.Time) error {
	var rows int64
	if err := db.Model(&models.UserStreak{}).Count(&rows).Error; err != nil {
		return err
	}

	var ids []uint
	if rows == 0 {
		if err := db.Model(&models.Submission{}).
			Where("result = ? AND is_archived = ?", "AC", false).
			Distinct().Pluck("user_id", &ids).Error; err != nil {
			return err
		}
	} else {
		if err := db.Model(&models.UserStreak{}).
			Where("`current` > 0 OR state IN ?", []string{string(Paused), string(Grace)}).
			Pluck("user_id", &ids).Error; err != nil {
			return err
		}
		// Plus anyone with a recent AC: one graded where no hook ran (v1's
		// judges, a restart mid-grading) still reaches the streak.
		var recent []uint
		if err := db.Model(&models.Submission{}).
			Where("result = ? AND is_archived = ? AND date >= ?", "AC", false, now.Add(-48*time.Hour)).
			Distinct().Pluck("user_id", &recent).Error; err != nil {
			return err
		}
		seen := make(map[uint]bool, len(ids))
		for _, id := range ids {
			seen[id] = true
		}
		for _, id := range recent {
			if !seen[id] {
				ids = append(ids, id)
			}
		}
	}

	for _, id := range ids {
		if _, err := Refresh(db, id, now); err != nil {
			return err
		}
	}
	return remind(db, now)
}

// remind sends the 20:00 local nudge to users whose streak is at risk. The
// reminded_on update is conditional, so a second API replica's sweep sends
// nothing.
func remind(db *gorm.DB, now time.Time) error {
	var cands []struct {
		UserID     uint
		AuthUserID uint
		Current    int
		Timezone   string
		LastSolve  dateValue
		RemindedOn dateValue
	}
	if err := db.Table("user_streak AS us").
		Select("us.user_id, us.current, us.last_solve_day AS last_solve, us.reminded_on, jp.timezone, jp.user_id AS auth_user_id").
		Joins("JOIN judge_profile AS jp ON jp.id = us.user_id").
		Where("us.current >= ? AND us.state = ?", 3, string(Normal)).
		Scan(&cands).Error; err != nil {
		return err
	}

	for _, c := range cands {
		loc := time.UTC
		if l, err := time.LoadLocation(c.Timezone); err == nil {
			loc = l
		}
		if now.In(loc).Hour() != 20 {
			continue
		}
		today := DayOf(now, loc)
		if c.LastSolve.Valid && DayOf(c.LastSolve.Time, loc) == today {
			continue
		}
		if c.RemindedOn.Valid && DayOf(c.RemindedOn.Time, loc) == today {
			continue
		}

		var pref models.NotificationPreference
		switch err := db.Where("user_id = ?", c.AuthUserID).First(&pref).Error; err {
		case nil:
			if !pref.WebOnStreakReminder {
				continue
			}
		case gorm.ErrRecordNotFound: // no row: the column defaults to on
		default:
			return err
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			res := tx.Model(&models.UserStreak{}).
				Where("user_id = ? AND (reminded_on IS NULL OR reminded_on < ?)", c.UserID, today.Time()).
				Update("reminded_on", today.Time())
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return nil // another replica already sent it
			}
			n := models.TemplatedNotification(c.AuthUserID, "streak", "streakReminder",
				map[string]any{"days": c.Current}, "/problems", now)
			return tx.Create(&n).Error
		})
		if err != nil {
			return err
		}
	}
	return nil
}