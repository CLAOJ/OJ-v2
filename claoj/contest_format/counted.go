package contest_format

import (
	"strconv"
	"strings"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
)

// onlyCounted limits a query to the contest submissions that count for a
// participation. It takes the alias of judge_contestsubmission and gives a
// condition to append, empty when the format's own rule decides.
//
// When only the last submission counts, a format sees exactly one per problem,
// so its times, penalties and bonuses follow. Compile errors, internal errors
// and aborted submissions never count (their status is not D).
func onlyCounted(contestID, participationID uint) (func(alias string) string, error) {
	mode, err := models.ContestModeOf(db.DB, contestID)
	if err != nil {
		return nil, err
	}
	if mode.Counted != models.CountedLast {
		return func(string) string { return "" }, nil
	}
	var ids []uint
	if err := db.DB.Table("judge_contestsubmission cs").
		Joins("JOIN judge_submission s ON s.id = cs.submission_id").
		Where("cs.participation_id = ? AND s.status = ?", participationID, "D").
		Group("cs.problem_id").Pluck("MAX(cs.id)", &ids).Error; err != nil {
		return nil, err
	}
	list := []string{"0"} // never an empty IN ()
	for _, id := range ids {
		list = append(list, strconv.FormatUint(uint64(id), 10))
	}
	in := ".id IN (" + strings.Join(list, ",") + ")"
	return func(alias string) string { return " AND " + alias + in }, nil
}
