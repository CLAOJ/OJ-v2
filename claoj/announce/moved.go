package announce

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// moved tells registered people when their contest has other times, is cancelled or
// takes place after all. silent only stores the times.
func moved(db *gorm.DB, now time.Time, silent bool) error {
	var notices []models.ContestNotice
	if err := db.Where("end_time > ?", now).Find(&notices).Error; err != nil {
		return err
	}
	known := map[uint]models.ContestNotice{}
	ids := []uint{0}
	for _, n := range notices {
		known[n.ContestID] = n
		ids = append(ids, n.ContestID)
	}
	var contests []models.Contest
	if err := db.Select("id", "key", "name", "start_time", "end_time", "time_limit", "is_visible").
		Where("id IN ? OR (end_time > ? AND EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = judge_contest.id))", ids, now).Find(&contests).Error; err != nil {
		return err
	}
	var err error
	for _, c := range contests {
		n, ok := known[c.ID]
		delete(known, c.ID)
		next := models.ContestNotice{ContestID: c.ID, Name: c.Name, StartTime: c.StartTime, EndTime: c.EndTime, TimeLimit: models.PersonalLimit(c), Cancelled: !c.IsVisible}
		if !ok {
			// One that ended before was not in the list: its new time is news too.
			var old models.ContestNotice
			if e := db.Where("contest_id = ?", c.ID).Limit(1).Find(&old).Error; e != nil {
				err = errors.Join(err, e)
				continue
			}
			if old.ContestID == 0 && !c.IsVisible {
				continue // hidden before anybody was told anything
			}
			if old.ContestID == 0 {
				err = errors.Join(err, db.Clauses(clause.OnConflict{DoNothing: true}).Create(&next).Error)
				continue
			}
			n = old
		}
		err = errors.Join(err, compare(db, c, n, next, now, silent))
	}
	for _, n := range known { // deleted for good
		next := n
		next.Cancelled = true
		err = errors.Join(err, compare(db, models.Contest{ID: n.ContestID, Name: n.Name}, n, next, now, silent))
	}
	return err
}

func compare(db *gorm.DB, c models.Contest, was, is models.ContestNotice, now time.Time, silent bool) error {
	sameTime := was.StartTime.Equal(is.StartTime) && was.EndTime.Equal(is.EndTime) && was.TimeLimit == is.TimeLimit
	if is.Cancelled {
		// What changes while it is hidden is told when it is shown again.
		if was.Cancelled || !was.StartTime.After(now) {
			return nil
		}
		is.StartTime, is.EndTime, is.TimeLimit = was.StartTime, was.EndTime, was.TimeLimit
	} else if sameTime && !was.Cancelled {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.ContestNotice{}).
			Where("contest_id = ? AND start_time = ? AND end_time = ? AND time_limit = ? AND cancelled = ?", was.ContestID, was.StartTime, was.EndTime, was.TimeLimit, was.Cancelled).
			Updates(map[string]any{"name": is.Name, "start_time": is.StartTime, "end_time": is.EndTime, "time_limit": is.TimeLimit, "cancelled": is.Cancelled})
		if res.Error != nil || res.RowsAffected == 0 || silent {
			return res.Error // 0 rows: another replica tells it
		}
		// Should it move back, the reminder for that time comes again.
		if err := tx.Where("kind = ? AND subject_id = ? AND version <> ?", kindReminder, c.ID, startVersion(is.StartTime)).Delete(&models.NotificationEvent{}).Error; err != nil {
			return err
		}
		var registered []person
		if err := people(tx, "").Where("EXISTS (SELECT 1 FROM contest_registration r WHERE r.contest_id = ? AND r.profile_id = p.id)", c.ID).
			Where("NOT EXISTS (SELECT 1 FROM judge_contest_authors a WHERE a.contest_id = ? AND a.profile_id = p.id)", c.ID).
			Where("NOT EXISTS (SELECT 1 FROM judge_contest_curators a WHERE a.contest_id = ? AND a.profile_id = p.id)", c.ID).
			Order("p.id").Scan(&registered).Error; err != nil {
			return err
		}
		unreadMoved, err := takeUnread[times](tx, models.SubjectContest, c.ID, 0, "@contestMoved")
		if err != nil {
			return err
		}
		unreadCancelled, err := takeUnread[times](tx, models.SubjectCancelled, c.ID, 0, "@contestCancelled")
		if err != nil {
			return err
		}
		link := "/contest/" + c.Key
		var rows []models.NotificationAbout
		for _, p := range registered {
			n := models.NotificationAbout{Kind: models.SubjectContest, SubjectID: c.ID}
			_, unaware := unreadCancelled[p.UserID]
			from := times{was.StartTime, was.EndTime, was.TimeLimit}
			if first, ok := unreadMoved[p.UserID]; ok && !first.OldStart.IsZero() {
				from = first
			}
			switch {
			case is.Cancelled:
				n.Kind = models.SubjectCancelled
				n.Notification = models.TemplatedNotification(p.UserID, "contest", "contestCancelled", map[string]any{"name": is.Name, "start": from.OldStart}, "/contests", now)
			case was.Cancelled && !unaware:
				n.Notification = models.TemplatedNotification(p.UserID, "contest", "contestRestored", map[string]any{"name": is.Name, "start": is.StartTime, "end": is.EndTime, "limit": is.TimeLimit}, link, now)
			case from.OldStart.Equal(is.StartTime) && from.OldEnd.Equal(is.EndTime) && from.OldLimit == is.TimeLimit:
				continue // back to what they knew
			default:
				n.Notification = models.TemplatedNotification(p.UserID, "contest", "contestMoved",
					map[string]any{"name": is.Name, "oldStart": from.OldStart, "oldEnd": from.OldEnd, "oldLimit": from.OldLimit, "start": is.StartTime, "end": is.EndTime, "limit": is.TimeLimit}, link, now)
			}
			rows = append(rows, n)
		}
		return models.SaveNotifications(tx, rows)
	})
}

type times struct {
	OldStart time.Time `json:"oldStart"`
	OldEnd   time.Time `json:"oldEnd"`
	OldLimit int64     `json:"oldLimit"`
}

// takeUnread deletes the unread notifications of a kind about a subject and returns
// the values in them, by auth_user id. userID 0 means those of everybody.
func takeUnread[T any](tx *gorm.DB, kind string, subjectID, userID uint, title string) (map[uint]T, error) {
	about := tx.Table("notification_subject").Select("notification_id").Where("kind = ? AND subject_id = ?", kind, subjectID)
	if userID != 0 {
		about = about.Where("user_id = ?", userID)
	}
	var rows []models.Notification
	if err := tx.Where("title = ? AND `read` = ? AND id IN (?)", title, false, about).Find(&rows).Error; err != nil {
		return nil, err
	}
	out, ids := map[uint]T{}, make([]uint, len(rows))
	for i, n := range rows {
		var v T
		_ = json.Unmarshal([]byte(n.Message), &v) // unreadable: the zero value is not used
		out[n.UserID], ids[i] = v, n.ID
	}
	return out, models.DeleteNotifications(tx, ids)
}
