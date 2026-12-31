package jobs

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// contestStartWindow is how late a start notification may still go out. Past
// it (the API was down at the start) the user is still entered, silently.
const contestStartWindow = 15 * time.Minute

type dueRegistration struct {
	ID                     uint
	ContestID              uint
	Key                    string
	Name                   string
	StartTime              time.Time
	AccessCode             string
	TimeLimit              *int64
	LimitJoinOrganizations bool
	ProfileID              uint
	AuthUserID             uint
}

// NotifyContestStarts handles every registration of a visible contest that is running
// at now, once. Registering approves joining, so the user is entered as v1
// Join enters them (a live participation, current contest, user count) unless the contest asks for an access code,
// has a personal time window, or the user is in another contest or a mock exam, banned or
// outside its joining organizations; those who can join on their own get a reminder instead.
// Users who turned off web_on_contest_start, and contests that started over
// contestStartWindow ago, get no notification.
func NotifyContestStarts(database *gorm.DB, now time.Time) error {
	var due []dueRegistration
	if err := database.Table("contest_registration r").
		Select("r.id, r.contest_id, r.profile_id, jc.`key` AS `key`, jc.name, jc.start_time, jc.access_code, "+
			"jc.time_limit, jc.limit_join_organizations, p.user_id AS auth_user_id").
		Joins("JOIN judge_contest jc ON jc.id = r.contest_id").
		Joins("JOIN judge_profile p ON p.id = r.profile_id").
		Where("r.notified_at IS NULL AND jc.is_visible = ? AND jc.start_time <= ? AND jc.end_time > ?", true, now, now).
		Scan(&due).Error; err != nil {
		return err
	}
	for _, d := range due {
		if err := handleContestStart(database, d, now); err != nil {
			return err
		}
	}
	return nil
}

func handleContestStart(database *gorm.DB, d dueRegistration, now time.Time) error {
	blocked, err := contestStartBlocked(database, d)
	if err != nil {
		return err
	}
	send := now.Sub(d.StartTime) <= contestStartWindow && !blocked
	var pref models.NotificationPreference
	switch err := database.Where("user_id = ?", d.AuthUserID).First(&pref).Error; err {
	case nil:
		send = send && pref.WebOnContestStart
	case gorm.ErrRecordNotFound: // no row: the column defaults to on
	default:
		return err
	}
	autoJoin := !blocked && d.AccessCode == "" && (d.TimeLimit == nil || *d.TimeLimit == 0)

	return database.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.ContestRegistration{}).
			Where("id = ? AND notified_at IS NULL", d.ID).Update("notified_at", now)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error // 0 rows: another replica already handled it
		}
		autoJoin, joined := autoJoin, false
		if autoJoin {
			// Starting an exam takes the same lock, so neither misses the other.
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Take(&models.Profile{}, d.ProfileID).Error; err != nil {
				return err
			}
			attempt, err := exam.Running(tx, d.ProfileID, now)
			if err != nil {
				return err
			}
			// They can join when it has ended, or when they have left the other
			// contest. Someone who joined by hand and left does not come back.
			other, _, err := auth.RunningParticipation(tx, d.ProfileID, now)
			if err != nil {
				return err
			}
			var left int64
			if err := tx.Table("contest_participation_state s").
				Joins("JOIN judge_contestparticipation cp ON cp.id = s.participation_id").
				Where("cp.contest_id = ? AND cp.user_id = ? AND cp.virtual = ? AND s.left_at IS NOT NULL", d.ContestID, d.ProfileID, models.ParticipationLive).
				Count(&left).Error; err != nil {
				return err
			}
			if left > 0 {
				return nil
			}
			joined = other != nil && other.ID == d.ContestID // by hand, or as an editor or tester
			autoJoin = attempt == nil && other == nil
		}
		key := "contestStarted"
		if autoJoin {
			part := models.ContestParticipation{}
			created := tx.Where(models.ContestParticipation{ContestID: d.ContestID, UserID: d.ProfileID}).
				Where("virtual = ?", models.ParticipationLive).
				Attrs(models.ContestParticipation{RealStart: d.StartTime, Virtual: models.ParticipationLive}).
				FirstOrCreate(&part)
			if created.Error != nil {
				return created.Error
			}
			if created.RowsAffected > 0 { // not an entry they made by hand
				if err := tx.Model(&models.ContestRegistration{}).Where("id = ?", d.ID).
					Update("participation_id", part.ID).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&models.Profile{}).Where("id = ?", d.ProfileID).
				Update("current_contest_id", part.ID).Error; err != nil {
				return err
			}
			if err := models.RefreshContestUserCount(tx, d.ContestID); err != nil {
				return err
			}
			joined = true
		}
		if joined {
			key = "contestJoined"
		}
		if !send {
			return nil
		}
		n := models.TemplatedNotification(d.AuthUserID, "contest", key,
			map[string]any{"name": d.Name}, "/contest/"+d.Key, now)
		return tx.Create(&n).Error
	})
}

// contestStartBlocked repeats Join's ban and organization checks: either may
// have changed since the user registered.
func contestStartBlocked(database *gorm.DB, d dueRegistration) (bool, error) {
	var n int64
	if err := database.Table("judge_contest_banned_users").
		Where("contest_id = ? AND profile_id = ?", d.ContestID, d.ProfileID).Count(&n).Error; err != nil || n > 0 {
		return n > 0, err
	}
	if !d.LimitJoinOrganizations {
		return false, nil
	}
	err := database.Table("judge_contest_join_organizations jo").
		Joins("JOIN judge_profile_organizations po ON po.organization_id = jo.organization_id").
		Where("jo.contest_id = ? AND po.profile_id = ?", d.ContestID, d.ProfileID).Count(&n).Error
	return n == 0, err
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
