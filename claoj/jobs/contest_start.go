package jobs

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// contestStartWindow is how late a start reminder may still go out. Past it
// (the API was down at the start) the registration is marked without one.
const contestStartWindow = 15 * time.Minute

// NotifyContestStarts sends the "contest started" notification once to every
// registration of a contest that is running at now. Users who turned off
// web_on_contest_start, and contests that started over contestStartWindow
// ago, are marked notified without one.
func NotifyContestStarts(database *gorm.DB, now time.Time) error {
	var due []struct {
		ID         uint
		Key        string
		Name       string
		StartTime  time.Time
		AuthUserID uint
	}
	if err := database.Table("contest_registration r").
		Select("r.id, jc.`key` AS `key`, jc.name, jc.start_time, p.user_id AS auth_user_id").
		Joins("JOIN judge_contest jc ON jc.id = r.contest_id").
		Joins("JOIN judge_profile p ON p.id = r.profile_id").
		Where("r.notified_at IS NULL AND jc.start_time <= ? AND jc.end_time > ?", now, now).
		Scan(&due).Error; err != nil {
		return err
	}
	for _, d := range due {
		var pref models.NotificationPreference
		send := now.Sub(d.StartTime) <= contestStartWindow
		switch err := database.Where("user_id = ?", d.AuthUserID).First(&pref).Error; err {
		case nil:
			send = send && pref.WebOnContestStart
		case gorm.ErrRecordNotFound: // no row: the column defaults to on
		default:
			return err
		}
		err := database.Transaction(func(tx *gorm.DB) error {
			res := tx.Model(&models.ContestRegistration{}).
				Where("id = ? AND notified_at IS NULL", d.ID).Update("notified_at", now)
			if res.Error != nil || res.RowsAffected == 0 || !send {
				return res.Error // 0 rows: another replica already sent it
			}
			n := models.TemplatedNotification(d.AuthUserID, "contest", "contestStarted",
				map[string]any{"name": d.Name}, "/contest/"+d.Key, now)
			return tx.Create(&n).Error
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// RunContestStartLoop checks for started contests every interval until ctx is
// done.
func RunContestStartLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		Safely("jobs: contest start", func() {
			if err := NotifyContestStarts(db.DB, time.Now()); err != nil {
				log.Printf("jobs: contest start: %v", err)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
