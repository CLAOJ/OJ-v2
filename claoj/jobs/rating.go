package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/announce"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const (
	TypeRateContest = "rate_contest"
)

// RatingPayload contains the contest ID to rate.
type RatingPayload struct {
	ContestID uint `json:"contest_id"`
}

// EnqueueRating queues a background task to calculate ratings after a contest ends.
func EnqueueRating(contestID uint) error {
	payload, err := json.Marshal(RatingPayload{ContestID: contestID})
	if err != nil {
		return err
	}

	task := asynq.NewTask(TypeRateContest, payload, asynq.MaxRetry(3), asynq.Timeout(30*time.Minute))
	info, err := Client.Enqueue(task, asynq.Queue("default"))
	if err != nil {
		return err
	}

	log.Printf("jobs: enqueued rating task %s for contest %d", info.ID, contestID)
	return nil
}

// HandleRateContestTask processes the rating calculation.
func HandleRateContestTask(ctx context.Context, t *asynq.Task) error {
	var payload RatingPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}

	log.Printf("jobs: rating contest %d", payload.ContestID)
	return RateFrom(db.DB, payload.ContestID)
}

// RateFrom rates contest contestID, then recomputes every later contest that
// already has ratings, in end_time order - like v1. Re-running it is
// idempotent: the old rows are deleted first, so a rerun equals a fresh run.
func RateFrom(database *gorm.DB, contestID uint) error {
	var first models.Contest
	if err := database.First(&first, contestID).Error; err != nil {
		return err
	}
	if !first.IsRated {
		return fmt.Errorf("jobs: contest %d is not rated", contestID)
	}
	if held, err := models.HeldLiveResults(database, contestID); err != nil {
		return err
	} else if held > 0 {
		return fmt.Errorf("jobs: contest %d still has %d held results", contestID, held)
	}

	seq := []models.Contest{first}
	var later []models.Contest
	if err := database.
		Where("end_time > ?", first.EndTime).
		Where("EXISTS (SELECT 1 FROM judge_rating r WHERE r.contest_id = judge_contest.id)").
		Order("end_time ASC, id ASC").Find(&later).Error; err != nil {
		return err
	}
	seq = append(seq, later...)

	ids := make([]uint, len(seq))
	for i := range seq {
		ids[i] = seq[i].ID
	}

	err := database.Transaction(func(tx *gorm.DB) error {
		before, err := announce.BeforeRating(tx, first, ids)
		if err != nil {
			return err
		}
		// Everyone holding a row we are about to delete needs their displayed
		// rating recomputed, even if this run gives them nothing back: a profile
		// must never keep a rating that no row backs any more.
		var affected []uint
		if err := tx.Model(&models.Rating{}).Where("contest_id IN ?", ids).
			Distinct().Pluck("user_id", &affected).Error; err != nil {
			return err
		}
		var previouslyDecayed []uint
		if err := tx.Model(&models.RatingDecay{}).Where("contest_id IN ?", ids).
			Distinct().Pluck("user_id", &previouslyDecayed).Error; err != nil {
			return err
		}
		affected = append(affected, previouslyDecayed...)

		if err := tx.Where("contest_id IN ?", ids).Delete(&models.Rating{}).Error; err != nil {
			return err
		}
		if err := tx.Where("contest_id IN ?", ids).Delete(&models.RatingDecay{}).Error; err != nil {
			return err
		}

		var touched []uint
		seen := map[uint]bool{}
		add := func(id uint) {
			if !seen[id] {
				seen[id] = true
				touched = append(touched, id)
			}
		}
		for _, id := range affected {
			add(id)
		}
		for _, c := range seq {
			changed, err := rateContest(tx, c)
			if err != nil {
				return err
			}
			for _, id := range changed {
				add(id)
			}
		}

		for _, id := range touched {
			if err := refreshDisplayedRating(tx, id); err != nil {
				return err
			}
		}
		return before.Tell(tx, time.Now())
	})
	if err != nil {
		return err
	}

	// Achievement checks are best-effort: a broken rule never fails rating.
	for _, c := range seq {
		var ids []uint
		if err := database.Model(&models.Rating{}).Where("contest_id = ?", c.ID).
			Distinct().Pluck("user_id", &ids).Error; err != nil {
			log.Printf("jobs: achievement check contest %d: %v", c.ID, err)
			continue
		}
		for _, id := range ids {
			if err := achievement.Check(database, id, achievement.EventRated{ContestID: c.ID}, true); err != nil {
				log.Printf("jobs: achievement check profile %d contest %d: %v", id, c.ID, err)
			}
		}
	}
	return nil
}

// rateContest runs Elo-MMR for one contest and writes its judge_rating rows,
// using only rows for contests that ended before c as history. It returns the
// profile ids it rated.
func rateContest(tx *gorm.DB, c models.Contest) ([]uint, error) {
	query := tx.Where("contest_id = ? AND virtual = 0 AND is_disqualified = 0", c.ID).
		Where("user_id NOT IN (SELECT profile_id FROM judge_contest_rate_exclude WHERE contest_id = ?)", c.ID).
		Order("score DESC, cumtime ASC, tiebreaker ASC")

	// judge_submission has no contest_id; contest submissions link via
	// judge_contestsubmission.participation_id.
	const submitted = "EXISTS (SELECT 1 FROM judge_contestsubmission cs WHERE cs.participation_id = judge_contestparticipation.id)"
	if !c.RateAll {
		query = query.Where(submitted)
	} else {
		// A registered user entered automatically who never submitted is a
		// no-show, not a participant: rate-all still skips them.
		query = query.Where("NOT EXISTS (SELECT 1 FROM contest_registration r WHERE r.participation_id = judge_contestparticipation.id) OR " + submitted)
	}

	if c.RatingFloor != nil {
		query = query.Where("EXISTS (SELECT 1 FROM judge_profile p WHERE p.id = judge_contestparticipation.user_id AND (p.rating >= ? OR p.rating IS NULL))", *c.RatingFloor)
	}
	if c.RatingCeiling != nil {
		query = query.Where("EXISTS (SELECT 1 FROM judge_profile p WHERE p.id = judge_contestparticipation.user_id AND (p.rating <= ? OR p.rating IS NULL))", *c.RatingCeiling)
	}

	var participations []models.ContestParticipation
	if err := query.Find(&participations).Error; err != nil {
		return nil, err
	}

	userIDs := make([]uint, len(participations))
	if len(participations) == 0 {
		log.Printf("jobs: no eligible participants for contest %d", c.ID)
	} else {
		n := len(participations)
		ranking := make([]float64, n)
		oldMeans := make([]float64, n)
		timesRanked := make([]int, n)

		// Calculate ranking (averaging ties)
		rank := 0.0
		delta := 0
		for i := 0; i < n; i++ {
			if i > 0 && (participations[i].Score != participations[i-1].Score ||
				participations[i].Cumtime != participations[i-1].Cumtime ||
				participations[i].Tiebreaker != participations[i-1].Tiebreaker) {
				for j := i - delta; j < i; j++ {
					ranking[j] = rank + float64(delta-1)/2.0
				}
				rank += float64(delta)
				delta = 0
			}
			delta++
			userIDs[i] = participations[i].UserID
		}
		for j := n - delta; j < n; j++ {
			ranking[j] = rank + float64(delta-1)/2.0
		}

		// Fetch historical data: only contests that ended before this one, so a
		// re-rate of an old contest never sees the future.
		historicalPs := make([][]float64, n)
		for i, uid := range userIDs {
			var lastRating models.Rating
			err := tx.Joins("JOIN judge_contest jc ON jc.id = judge_rating.contest_id").
				Where("judge_rating.user_id = ? AND jc.end_time < ?", uid, c.EndTime).
				Order("jc.end_time DESC, judge_rating.id DESC").First(&lastRating).Error
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					oldMeans[i] = scoring.MeanInit
					timesRanked[i] = 0
				} else {
					return nil, err
				}
			} else {
				oldMeans[i] = lastRating.Mean
				var count int64
				tx.Model(&models.Rating{}).
					Joins("JOIN judge_contest jc ON jc.id = judge_rating.contest_id").
					Where("judge_rating.user_id = ? AND jc.end_time < ?", uid, c.EndTime).
					Count(&count)
				timesRanked[i] = int(count)
			}

			var history []float64
			tx.Model(&models.Rating{}).
				Joins("JOIN judge_contest jc ON jc.id = judge_rating.contest_id").
				Where("judge_rating.user_id = ? AND jc.end_time < ?", uid, c.EndTime).
				Order("jc.end_time DESC").Pluck("judge_rating.performance", &history)
			historicalPs[i] = history
		}

		newRatings, newMeans, newPerformances := scoring.RecalculateRatings(ranking, oldMeans, timesRanked, historicalPs)

		for i := 0; i < n; i++ {
			r := models.Rating{
				UserID:          userIDs[i],
				ContestID:       c.ID,
				ParticipationID: participations[i].ID,
				Rank:            int(math.Round(ranking[i])) + 1,
				RatingVal:       newRatings[i],
				Mean:            newMeans[i],
				Performance:     newPerformances[i],
				LastRated:       c.EndTime,
			}
			if err := tx.Create(&r).Error; err != nil {
				return nil, err
			}
		}
	}

	rated := make(map[uint]bool, len(userIDs))
	for _, id := range userIDs {
		rated[id] = true
	}
	// Contests rated while decay is off never decay anyone, even after it is
	// switched back on.
	if !DecayEnabled(tx) {
		return userIDs, nil
	}
	decayed, err := applyDecay(tx, c, rated)
	if err != nil {
		return nil, err
	}
	return append(userIDs, decayed...), nil
}

// refreshDisplayedRating writes judge_profile.rating = the real rating of the
// profile's last rated contest, minus decay for every contest after it. NULL if
// the profile has never been rated.
func refreshDisplayedRating(tx *gorm.DB, profileID uint) error {
	var lastRating models.Rating
	err := tx.Joins("JOIN judge_contest jc ON jc.id = judge_rating.contest_id").
		Where("judge_rating.user_id = ?", profileID).
		Order("jc.end_time DESC, judge_rating.id DESC").First(&lastRating).Error
	if err == gorm.ErrRecordNotFound {
		return tx.Model(&models.Profile{}).Where("id = ?", profileID).Update("rating", nil).Error
	}
	if err != nil {
		return err
	}

	var lastEnd time.Time
	if err := tx.Model(&models.Contest{}).Select("end_time").
		Where("id = ?", lastRating.ContestID).Row().Scan(&lastEnd); err != nil {
		return err
	}

	var decayed int
	if !DecayEnabled(tx) {
		return tx.Model(&models.Profile{}).Where("id = ?", profileID).
			Update("rating", lastRating.RatingVal).Error
	}
	if err := tx.Model(&models.RatingDecay{}).
		Joins("JOIN judge_contest jc ON jc.id = rating_decay.contest_id").
		Where("rating_decay.user_id = ? AND jc.end_time > ?", profileID, lastEnd).
		Select("COALESCE(SUM(rating_decay.amount), 0)").Row().Scan(&decayed); err != nil {
		return err
	}

	return tx.Model(&models.Profile{}).Where("id = ?", profileID).
		Update("rating", lastRating.RatingVal-decayed).Error
}
