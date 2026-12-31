package jobs

import (
	"log"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

const (
	// DecayFloor is the rating decay never pushes a player below.
	DecayFloor = 1900
	// DecayBase is the first skipped contest's penalty; it doubles per
	// consecutive skip.
	DecayBase = 30
)

// decayAmount is the k-th consecutive skip's penalty: 30, 60, 120, …, capped so
// the displayed rating never falls below DecayFloor.
func decayAmount(displayed, k int) int {
	room := displayed - DecayFloor
	if room <= 0 {
		return 0
	}
	amount := DecayBase
	for i := 1; i < k && amount < room; i++ {
		amount <<= 1
	}
	if amount > room {
		amount = room
	}
	return amount
}

// applyDecay inserts a rating_decay row for every profile eligible for contest
// c that did not compete in it. It returns the profile ids it decayed.
func applyDecay(tx *gorm.DB, c models.Contest, rated map[uint]bool) ([]uint, error) {
	// Private contests never penalise anyone: nobody can tell who could enter.
	if c.IsPrivate {
		return nil, nil
	}
	if c.IsOrganizationPrivate {
		// Unless it was public when it was held: rebuilt ratings stay as they were.
		var closed int64
		if err := tx.Model(&models.OrganizationClosed{}).Where("kind = ? AND item_id = ?", models.ClosedContest, c.ID).Count(&closed).Error; err != nil || closed == 0 {
			return nil, err
		}
	}

	type candidate struct {
		UserID  uint
		Rating  int
		LastEnd time.Time
	}
	// Latest real rating of every profile before c (real rating = the rating of
	// their most recent rated contest, never judge_profile.rating).
	var cands []candidate
	if err := tx.Raw(`
		SELECT r.user_id, r.rating, rc.end_time AS last_end
		FROM judge_rating r
		JOIN judge_contest rc ON rc.id = r.contest_id
		WHERE rc.end_time < ? AND r.rating >= ?
		  AND NOT EXISTS (
		    SELECT 1 FROM judge_rating r2
		    JOIN judge_contest rc2 ON rc2.id = r2.contest_id
		    WHERE r2.user_id = r.user_id AND rc2.end_time < ?
		      AND (rc2.end_time > rc.end_time OR (rc2.end_time = rc.end_time AND r2.id > r.id))
		  )
	`, c.EndTime, DecayFloor, c.EndTime).Scan(&cands).Error; err != nil {
		return nil, err
	}

	excluded := map[uint]bool{}
	for _, table := range []string{
		"judge_contest_authors", "judge_contest_curators",
		"judge_contest_testers", "judge_contest_banned_users",
	} {
		var ids []uint
		if err := tx.Table(table).Where("contest_id = ?", c.ID).Pluck("profile_id", &ids).Error; err != nil {
			return nil, err
		}
		for _, id := range ids {
			excluded[id] = true
		}
	}

	var decayed []uint
	for _, cand := range cands {
		if rated[cand.UserID] || excluded[cand.UserID] {
			continue
		}
		if c.RatingFloor != nil && cand.Rating < *c.RatingFloor {
			continue
		}
		if c.RatingCeiling != nil && cand.Rating > *c.RatingCeiling {
			continue
		}

		// Decay rows already applied since their last rated contest: the
		// doubling counter and the displayed rating both come from these.
		var prior []int
		if err := tx.Model(&models.RatingDecay{}).
			Joins("JOIN judge_contest jc ON jc.id = rating_decay.contest_id").
			Where("rating_decay.user_id = ? AND jc.end_time > ? AND jc.end_time < ?", cand.UserID, cand.LastEnd, c.EndTime).
			Pluck("rating_decay.amount", &prior).Error; err != nil {
			return nil, err
		}
		displayed := cand.Rating
		for _, amount := range prior {
			displayed -= amount
		}

		amount := decayAmount(displayed, len(prior)+1)
		if amount <= 0 {
			continue
		}
		row := models.RatingDecay{UserID: cand.UserID, ContestID: c.ID, Amount: amount}
		if err := tx.Create(&row).Error; err != nil {
			return nil, err
		}
		decayed = append(decayed, cand.UserID)
	}

	log.Printf("jobs: contest %d decayed %d profiles", c.ID, len(decayed))
	return decayed, nil
}

// DecayEnabledKey is the judge_miscconfig key holding the global decay switch
// ("1" = on). Missing or anything else = off.
const DecayEnabledKey = "rating_decay_enabled"

// DecayEnabled reports whether rating decay is switched on. A read error
// (missing row or table) means off.
func DecayEnabled(tx *gorm.DB) bool {
	var cfg models.MiscConfig
	return tx.Where("`key` = ?", DecayEnabledKey).First(&cfg).Error == nil && cfg.Value == "1"
}

// SetDecayEnabled stores the switch and recomputes the displayed rating of
// every profile with decay rows, so the change shows at once.
func SetDecayEnabled(database *gorm.DB, on bool) error {
	value := "0"
	if on {
		value = "1"
	}
	return database.Transaction(func(tx *gorm.DB) error {
		cfg := models.MiscConfig{Key: DecayEnabledKey}
		if err := tx.Where("`key` = ?", DecayEnabledKey).Assign(models.MiscConfig{Value: value}).FirstOrCreate(&cfg).Error; err != nil {
			return err
		}
		var ids []uint
		if err := tx.Model(&models.RatingDecay{}).Distinct().Pluck("user_id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := refreshDisplayedRating(tx, id); err != nil {
				return err
			}
		}
		return nil
	})
}
