package achievement

import (
	"encoding/json"
	"sync/atomic"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// rarityTotal is the sweep's cached count of profiles with at least one AC.
// Not persisted: RarityDenominator computes it lazily after a restart.
var rarityTotal atomic.Int64

// Denominator returns the rarity denominator: profiles with >= 1 AC.
func Denominator(db *gorm.DB) (int, error) {
	if n := rarityTotal.Load(); n > 0 {
		return int(n), nil
	}
	n, err := countActiveProfiles(db)
	if err != nil {
		return 0, err
	}
	rarityTotal.Store(int64(n))
	return n, nil
}

func countActiveProfiles(db *gorm.DB) (int, error) {
	var n int64
	err := db.Model(&models.Submission{}).
		Where("result = ?", "AC").Distinct("user_id").Count(&n).Error
	return int(n), err
}

// backfillDoneKey marks a finished backfill. Not "user_achievement is empty":
// live events write rows before the first sweep, and a restart can cut a
// backfill short; both used to leave it never run.
const backfillDoneKey = "achievement_backfill_done"

// polyglotRegradeKey marks the one-off Polyglot regrade done. judge_miscconfig.key
// is varchar(30): a longer key fails the insert and the sweep with it.
const polyglotRegradeKey = "ach_polyglot_families_done"

func backfillDone(db *gorm.DB) bool {
	var cfg models.MiscConfig
	return db.Where("`key` = ?", backfillDoneKey).First(&cfg).Error == nil && cfg.Value == "1"
}

// Sweep runs from the hourly loop: it backfills until one run finishes, checks the
// contests that ended since lastRun, and refreshes the rarity holders cache.
func Sweep(db *gorm.DB, now, lastRun time.Time) error {
	if !backfillDone(db) {
		if err := Backfill(db); err != nil {
			return err
		}
		if err := db.Where(models.MiscConfig{Key: backfillDoneKey}).
			Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error; err != nil {
			return err
		}
	}
	// Polyglot came to count language families instead of versions.
	if err := regradeOnce(db, "polyglot", polyglotRegradeKey); err != nil {
		return err
	}

	var contests []models.Contest
	if err := db.Where("end_time > ? AND end_time <= ?", lastRun, now).
		Order("end_time ASC").Find(&contests).Error; err != nil {
		return err
	}
	for _, c := range contests {
		var ids []uint
		if err := db.Model(&models.ContestParticipation{}).
			Where("contest_id = ? AND virtual = 0 AND is_disqualified = 0", c.ID).
			Distinct().Pluck("user_id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := Check(db, id, EventContestEnded{ContestID: c.ID}, true); err != nil {
				return err
			}
		}
	}

	return recomputeRarity(db)
}

// Backfill evaluates every rule for every profile with an AC, silently.
func Backfill(db *gorm.DB) error {
	ids, err := activeProfileIDs(db)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := Check(db, id, EventBackfill{}, false); err != nil {
			return err
		}
	}
	return nil
}

// BackfillAchievement evaluates one achievement (used after an admin saves a
// template), silently.
func BackfillAchievement(db *gorm.DB, achievementID uint) error {
	var a models.Achievement
	if err := db.First(&a, achievementID).Error; err != nil {
		return err
	}
	ids, err := activeProfileIDs(db)
	if err != nil {
		return err
	}
	r := ruleFor(a)
	if r == nil {
		return nil
	}
	for _, id := range ids {
		if err := evalAndStore(db, id, a, r, false, time.Now()); err != nil {
			return err
		}
	}
	return nil
}

func activeProfileIDs(db *gorm.DB) ([]uint, error) {
	var ids []uint
	err := db.Model(&models.Submission{}).Where("result = ?", "AC").
		Distinct().Pluck("user_id", &ids).Error
	return ids, err
}

func recomputeRarity(db *gorm.DB) error {
	total, err := countActiveProfiles(db)
	if err != nil {
		return err
	}
	rarityTotal.Store(int64(total))

	var list []models.Achievement
	if err := db.Find(&list).Error; err != nil {
		return err
	}
	for _, a := range list {
		var rows []struct {
			Level int
			N     int
		}
		if err := db.Table("user_achievement").
			Select("level, COUNT(*) AS n").
			Where("achievement_id = ?", a.ID).
			Group("level").Scan(&rows).Error; err != nil {
			return err
		}
		count := len(a.Thresholds())
		if count == 0 {
			count = 1
		}
		holders := make([]int, count)
		for _, r := range rows {
			for i := 0; i < r.Level && i < count; i++ {
				holders[i] += r.N
			}
		}
		raw, err := json.Marshal(holders)
		if err != nil {
			return err
		}
		if err := db.Model(&models.Achievement{}).Where("id = ?", a.ID).
			Update("holders", string(raw)).Error; err != nil {
			return err
		}
	}
	return nil
}
