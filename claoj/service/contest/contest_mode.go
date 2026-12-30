package contest

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// modeChange holds the new values of a contest's mode; nil means unchanged.
type modeChange struct {
	strict, delayedResults, unlisted *bool
	counted                          *string
}

// saveMode applies the change. How results are shown and counted is settled by
// the first submission: a later change would show results that participants were
// told are hidden, or score them by another rule than the one they were told.
func saveMode(tx *gorm.DB, contestID uint, change modeChange) error {
	cur, err := models.ContestModeOf(tx, contestID)
	if err != nil {
		return err
	}
	next := cur
	if change.strict != nil {
		next.Strict = *change.strict
	}
	if change.delayedResults != nil {
		next.DelayedResults = *change.delayedResults
	}
	if change.unlisted != nil {
		next.Unlisted = *change.unlisted
	}
	switch {
	case !next.DelayedResults:
		next.Counted = models.CountedBest
	case change.counted != nil && *change.counted != "":
		next.Counted = *change.counted
	case !cur.DelayedResults:
		next.Counted = models.CountedLast
	}
	if next.Counted != models.CountedLast && next.Counted != models.CountedBest {
		return ErrInvalidCounted
	}
	if next == cur {
		return nil
	}
	if next.DelayedResults != cur.DelayedResults || next.Counted != cur.Counted {
		var n int64
		if err := tx.Table("judge_contestsubmission cs").
			Joins("JOIN judge_contestparticipation cp ON cp.id = cs.participation_id").
			Where("cp.contest_id = ?", contestID).Limit(1).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return ErrResultsModeSettled
		}
	}
	return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&next).Error
}

func (p *ContestProfile) setMode(m models.ContestMode) {
	p.Strict, p.DelayedResults, p.Counted, p.Unlisted = m.Strict, m.DelayedResults, m.Counted, m.Unlisted
}
