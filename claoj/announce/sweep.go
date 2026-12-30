package announce

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	reminderBefore   = time.Hour
	invitationBefore = 3 * 24 * time.Hour
)

var pause = 50 * time.Millisecond // between batches, for the other queries

func uintText(id uint) string { return strconv.FormatUint(uint64(id), 10) }

func startVersion(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }

// Sweep tells what is new. The first one ever only marks what is there as told.
func Sweep(db *gorm.DB, now time.Time) error {
	var begun int64
	if err := db.Model(&models.NotificationEvent{}).Where("kind = ?", kindBaseline).Count(&begun).Error; err != nil {
		return err
	}
	first := begun == 0
	if err := find(db, now, first); err != nil {
		return err
	}
	if first {
		if err := moved(db, now, true); err != nil {
			return err
		}
		return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.NotificationEvent{Kind: kindBaseline, CreatedAt: now, DoneAt: &now}).Error
	}
	var open []models.NotificationEvent
	err := db.Where("done_at IS NULL").Order("created_at").Find(&open).Error
	// One that fails does not hold up the others.
	for _, e := range open {
		err = errors.Join(err, deliver(db, e, now))
	}
	return errors.Join(err, moved(db, now, false), scores(db, now), clean(db, now))
}

// find stores an event for everything that people have to be told and were not.
func find(db *gorm.DB, now time.Time, told bool) error {
	const unlisted = "cm.contest_id = judge_contest.id AND cm.unlisted = 1"
	contests := func() *gorm.DB {
		return db.Model(&models.Contest{}).Where("judge_contest.is_visible = ? AND judge_contest.end_time > ?", true, now)
	}
	listed := func() *gorm.DB {
		return contests().Where("NOT EXISTS (SELECT 1 FROM contest_mode cm WHERE " + unlisted + ")")
	}
	posts := func() *gorm.DB {
		return db.Model(&models.BlogPost{}).Where("judge_blogpost.visible = ? AND judge_blogpost.publish_on <= ? AND judge_blogpost.publish_on > ?", true, now, now.Add(-models.AnnouncementLife))
	}
	var err error
	add := func(kind, table string, query *gorm.DB) {
		var ids []uint
		if e := query.Where("NOT EXISTS (SELECT 1 FROM notification_event e WHERE e.kind = ? AND e.subject_id = "+table+".id)", kind).Pluck(table+".id", &ids).Error; e != nil {
			err = errors.Join(err, e)
			return
		}
		err = errors.Join(err, store(db, kind, ids, "", now, told))
	}
	add(kindRated, "judge_contest", listed().Where("judge_contest.is_rated = ?", true))
	add(kindOrgContest, "judge_contest", listed().Where("judge_contest.is_rated = ? AND EXISTS (SELECT 1 FROM judge_contest_organizations co WHERE co.contest_id = judge_contest.id)", false))
	add(kindOfficialPost, "judge_blogpost", posts().Where("judge_blogpost.organization_id IS NULL AND judge_blogpost.global_post = ?", true))
	add(kindOrgPost, "judge_blogpost", posts().Where("judge_blogpost.organization_id IS NOT NULL"))
	add(kindUpdate, "site_update", db.Model(&models.SiteUpdate{}).Where("site_update.published_at > ?", now.Add(-models.AnnouncementLife)))
	add(kindInvitation, "organization_invitation", db.Model(&models.OrganizationInvitation{}).
		Where("organization_invitation.state = ? AND organization_invitation.expires_at > ? AND organization_invitation.expires_at <= ?", models.InvitationWaiting, now, now.Add(invitationBefore)).
		Where("organization_invitation.organization_id NOT IN (SELECT organization_id FROM organization_dissolution)"))

	var soon []models.Contest
	err = errors.Join(err, contests().Select("id", "start_time").Where("judge_contest.start_time > ? AND judge_contest.start_time <= ?", now, now.Add(reminderBefore)).
		Where("EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = judge_contest.id)").Find(&soon).Error)
	for _, c := range soon {
		err = errors.Join(err, store(db, kindReminder, []uint{c.ID}, startVersion(c.StartTime), now, told))
	}
	return err
}

func store(db *gorm.DB, kind string, ids []uint, version string, now time.Time, told bool) error {
	if len(ids) == 0 {
		return nil
	}
	rows := make([]models.NotificationEvent, len(ids))
	for i, id := range ids {
		rows[i] = models.NotificationEvent{Kind: kind, SubjectID: id, Version: version, CreatedAt: now}
		if told {
			rows[i].DoneAt = &now
		}
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&rows, 500).Error
}

// clean deletes announcements that are no longer shown. It goes by what was told, so
// that it does not read all old notifications.
func clean(db *gorm.DB, now time.Time) error {
	var old []models.NotificationEvent
	if err := db.Where("kind IN ? AND done_at < ? AND cleared_at IS NULL", []string{kindRated, kindOfficialPost, kindUpdate}, now.Add(-models.AnnouncementLife)).
		Limit(20).Find(&old).Error; err != nil {
		return err
	}
	for _, e := range old {
		about := map[string]string{kindRated: models.SubjectContest, kindOfficialPost: models.SubjectPost, kindUpdate: models.SubjectUpdate}[e.Kind]
		var ids []uint
		if err := db.Table("notification_subject s").Joins("JOIN notification n ON n.id = s.notification_id").
			Where("s.kind = ? AND s.subject_id = ? AND n.title IN ?", about, e.SubjectID, models.AnnouncementTitles).Pluck("n.id", &ids).Error; err != nil {
			return err
		}
		// Not in one transaction: what is left after a failure is deleted next time.
		if err := models.DeleteNotifications(db, ids); err != nil {
			return err
		}
		if err := db.Model(&models.NotificationEvent{}).Where("kind = ? AND subject_id = ? AND version = ?", e.Kind, e.SubjectID, e.Version).Update("cleared_at", now).Error; err != nil {
			return err
		}
	}
	return nil
}

// RunLoop sweeps until ctx is done.
func RunLoop(ctx context.Context, db *gorm.DB, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("announce: panic: %v", r)
				}
			}()
			if err := Sweep(db, time.Now()); err != nil {
				log.Printf("announce: %v", err)
			}
		}()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
