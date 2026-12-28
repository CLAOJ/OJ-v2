package contribution

import (
	"log"
	"slices"
	"strings"
	"time"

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
	err = database.Transaction(func(tx *gorm.DB) error {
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

// FixDrift corrects every stored total that is off and returns how many were.
// It looks for them without locks and lets Recalculate decide, so it cannot
// overwrite a newer total.
func FixDrift(database *gorm.DB) (changed int, err error) {
	computed, err := Compute(database, nil, time.Now())
	if err != nil {
		return 0, err
	}
	var profiles []struct { // not models.Profile: this loads every user
		ID                 uint
		ContributionPoints int
	}
	if err := database.Model(&models.Profile{}).Select("id", "contribution_points").Find(&profiles).Error; err != nil {
		return 0, err
	}
	var off []uint
	for _, p := range profiles {
		if computed[p.ID].Total() != p.ContributionPoints {
			off = append(off, p.ID)
		}
	}
	return Recalculate(database, off...)
}
