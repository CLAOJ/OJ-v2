package bridge

import (
	"errors"
	"regexp"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/solution"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// colours are what compilers paint their messages with for a terminal.
var colours = regexp.MustCompile(`\x1b\[[0-9;]*[mK]`)

// onRun applies a packet about run, the judging of a setter's own code. Nothing but the
// run is written: no submission, points or events. A run that was replaced or deleted
// while the judge had it is ignored.
func onRun(run, subID uint, pkt Packet) error {
	change := func(from []string, values map[string]any) error {
		return db.DB.Model(&models.ProblemSolutionRun{}).Where("id = ? AND status IN ?", run, from).Updates(values).Error
	}
	switch pkt.Name() {
	case "submission-acknowledged":
		return change([]string{"QU"}, map[string]any{"status": "P"})
	case "grading-begin":
		if err := resetBatch(subID); err != nil {
			return err
		}
		if err := db.DB.Where("run_id = ?", run).Delete(&models.ProblemSolutionRunCase{}).Error; err != nil {
			return err
		}
		return change([]string{"QU", "P", "G"}, map[string]any{"status": "G"})
	case "batch-begin":
		return openBatch(subID)
	case "batch-end":
		return onBatchEnd(subID)
	case "test-case-status":
		return onRunCase(run, subID, pkt)
	case "grading-end":
		return solution.Finish(db.DB, run, "D", "")
	case "compile-error":
		return solution.Finish(db.DB, run, "CE", colours.ReplaceAllString(str(pkt["log"]), ""))
	case "internal-error":
		return solution.Finish(db.DB, run, "IE", str(pkt["message"]))
	case "submission-terminated":
		return solution.Finish(db.DB, run, "AB", "")
	}
	return nil
}

func onRunCase(run, subID uint, pkt Packet) error {
	cases, err := readCases(pkt)
	if err != nil || len(cases) == 0 {
		return err
	}
	batch, err := currentBatch(subID)
	if err != nil {
		return err
	}
	rows := make([]models.ProblemSolutionRunCase, len(cases))
	for i, c := range cases {
		rows[i] = models.ProblemSolutionRunCase{RunID: run, Case: c.Case, Batch: batch, Status: c.Status,
			Time: *c.Time, Memory: *c.Memory, Feedback: c.Feedback}
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&models.ProblemSolutionRun{}, run).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		// A packet may come twice.
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&rows).Error
	})
}
