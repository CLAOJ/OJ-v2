package announce

import (
	"log"
	"math"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// scoreQuiet is how long a score has to stay the same before its owner is told.
const scoreQuiet = 2 * time.Minute

// NoteScore remembers the score of a participation before it is calculated again,
// if the contest is over and that is not because of a first result. part needs its
// Contest; submissionID is the submission that was judged, 0 if one was deleted.
// Best effort.
func NoteScore(db *gorm.DB, part *models.ContestParticipation, submissionID uint) {
	now := time.Now()
	if part.Virtual != models.ParticipationLive || !now.After(part.Contest.EndTime) {
		return
	}
	if submissionID != 0 {
		var again int64
		if err := db.Model(&models.Submission{}).Where("id = ? AND rejudged_date > ?", submissionID, part.Contest.EndTime).Count(&again).Error; err != nil || again == 0 {
			return
		}
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "participation_id"}}, DoUpdates: clause.AssignmentColumns([]string{"changed_at"})}).
		Create(&models.ContestScoreChange{ParticipationID: part.ID, OldScore: part.Score, ChangedAt: now}).Error; err != nil {
		log.Printf("announce: score of participation %d: %v", part.ID, err)
	}
}

// scores tells changed scores of finished contests once nothing is being judged.
func scores(db *gorm.DB, now time.Time) error {
	var rows []struct {
		ParticipationID, ContestID, UserID uint
		OldScore, Score                    float64
		Key, Name                          string
		PointsPrecision                    int
	}
	if err := db.Table("contest_score_change s").
		Select("s.participation_id, s.old_score, cp.score, cp.contest_id, p.user_id, c.`key` AS `key`, c.name, c.points_precision").
		Joins("JOIN judge_contestparticipation cp ON cp.id = s.participation_id").
		Joins("JOIN judge_contest c ON c.id = cp.contest_id").Joins("JOIN judge_profile p ON p.id = cp.user_id").
		Where("s.changed_at <= ?", now.Add(-scoreQuiet)).
		Where("NOT EXISTS (SELECT 1 FROM judge_contestsubmission cs JOIN judge_submission j ON j.id = cs.submission_id WHERE cs.participation_id = cp.id AND j.status IN ?)", []string{"QU", "P", "G"}).
		Where("NOT EXISTS (SELECT 1 FROM judge_contestsubmission cs JOIN exam_held_submission h ON h.submission_id = cs.submission_id WHERE cs.participation_id = cp.id)").
		Order("s.changed_at").Limit(batch).Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		scale := math.Pow10(r.PointsPrecision)
		was, is := math.Round(r.OldScore*scale)/scale, math.Round(r.Score*scale)/scale
		if err := db.Transaction(func(tx *gorm.DB) error {
			res := tx.Where("participation_id = ?", r.ParticipationID).Delete(&models.ContestScoreChange{})
			if res.Error != nil || res.RowsAffected == 0 || was == is {
				return res.Error
			}
			if wants, err := models.WantsNotification(tx, r.UserID, "web_on_contest_score"); err != nil || !wants {
				return err
			}
			// Submissions that are judged again one after the other are one change.
			unread, err := takeUnread[struct{ Old string }](tx, models.SubjectContest, r.ContestID, r.UserID, "@contestScore")
			if err != nil {
				return err
			}
			if first, err := strconv.ParseFloat(unread[r.UserID].Old, 64); err == nil {
				was = first
			}
			if was == is {
				return nil
			}
			text := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
			return models.SaveNotifications(tx, []models.NotificationAbout{{Kind: models.SubjectContest, SubjectID: r.ContestID,
				Notification: models.TemplatedNotification(r.UserID, "contest", "contestScore", map[string]any{"name": r.Name, "old": text(was), "new": text(is)}, "/contest/"+r.Key+"/rank", now)}})
		}); err != nil {
			return err
		}
	}
	// Participations that no longer exist.
	return db.Where("changed_at < ? AND participation_id NOT IN (SELECT id FROM judge_contestparticipation)", now.Add(-24*time.Hour)).Delete(&models.ContestScoreChange{}).Error
}
