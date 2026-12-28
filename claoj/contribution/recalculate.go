package contribution

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// batchSize is how many profiles one transaction locks.
const batchSize = 500

// Recalculate stores the current total of the given profiles and returns how
// many changed. Call it after the change it follows is committed.
func Recalculate(database *gorm.DB, ids ...uint) (changed int, err error) {
	ids = slices.Clone(ids)
	slices.Sort(ids) // everyone locks in the same order
	for batch := range slices.Chunk(slices.Compact(ids), batchSize) {
		n, err := recalculateBatch(database, batch)
		if err != nil {
			return changed, err
		}
		changed += n
	}
	return changed, nil
}

func recalculateBatch(database *gorm.DB, ids []uint) (changed int, err error) {
	err = db.InTx(database, func(tx *gorm.DB) error {
		// The lock comes before any plain read: InnoDB fixes what a transaction
		// sees at its first one. Waiting here means that whoever recalculates
		// last also sees every vote the others saw.
		var profiles []models.Profile
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "contribution_points").
			Where("id IN ?", ids).Order("id").Find(&profiles).Error; err != nil {
			return err
		}
		computed, err := Compute(tx, ids, time.Now())
		if err != nil {
			return err
		}
		var cases strings.Builder
		var args []any
		var update []uint
		for _, p := range profiles {
			if total := computed[p.ID].Total(); total != p.ContributionPoints {
				cases.WriteString(" WHEN ? THEN ?")
				args = append(args, p.ID, total)
				update = append(update, p.ID)
			}
		}
		if changed = len(update); changed == 0 {
			return nil
		}
		return tx.Model(&models.Profile{}).Where("id IN ?", update).
			UpdateColumn("contribution_points", gorm.Expr("CASE id"+cases.String()+" END", args...)).Error
	})
	if err != nil {
		return 0, err
	}
	return changed, nil
}

// Refresh recalculates after a request's change is committed. That change
// stands whatever happens here, so a failure is only logged; FixDrift repairs it.
func Refresh(database *gorm.DB, ids ...uint) {
	if _, err := Recalculate(database, ids...); err != nil {
		log.Printf("contribution: recalculating profiles %v: %v", ids, err)
	}
}

// Difference is a stored total that is not what the formula gives.
type Difference struct {
	ProfileID   uint
	Stored, New int
}

// Differences finds every stored total that is off. It only reads, without locks.
func Differences(database *gorm.DB) ([]Difference, error) {
	computed, err := Compute(database, nil, time.Now())
	if err != nil {
		return nil, err
	}
	var profiles []struct { // not models.Profile: this loads every user
		ID                 uint
		ContributionPoints int
	}
	if err := database.Model(&models.Profile{}).Select("id", "contribution_points").Order("id").Find(&profiles).Error; err != nil {
		return nil, err
	}
	var off []Difference
	for _, p := range profiles {
		if total := computed[p.ID].Total(); total != p.ContributionPoints {
			off = append(off, Difference{p.ID, p.ContributionPoints, total})
		}
	}
	return off, nil
}

// FixDrift corrects every stored total that is off and returns how many were.
// Recalculate decides what is written, so a newer total is never overwritten.
func FixDrift(database *gorm.DB) (changed int, err error) {
	off, err := Differences(database)
	if err != nil {
		return 0, err
	}
	ids := make([]uint, len(off))
	for i, d := range off {
		ids[i] = d.ProfileID
	}
	return Recalculate(database, ids...)
}

// RecalculateAll corrects every stored total and returns how many changed. It
// locks every profile, where FixDrift locks only those that look wrong: a vote
// that read the values before SaveValues may still be storing its total, and
// waiting for its lock is the only way to see that.
func RecalculateAll(database *gorm.DB) (changed int, err error) {
	var ids []uint
	if err := database.Model(&models.Profile{}).Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	return Recalculate(database, ids...)
}
