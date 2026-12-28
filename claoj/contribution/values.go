// Package contribution computes contribution points: what a user earns for
// making and testing problems and contests, for editorials, suggestions, bug
// reports, comments and posts. It holds the only formula, and Recalculate is
// the only writer of judge_profile.contribution_points.
package contribution

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"slices"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ValuesKey is the judge_miscconfig key holding the point values as JSON.
const ValuesKey = "contribution_values"

// Keys of the point values.
const (
	ProblemAuthor   = "problem_author"
	ProblemCurator  = "problem_curator"
	ProblemTester   = "problem_tester"
	ContestAuthor   = "contest_author"
	ContestCurator  = "contest_curator"
	ContestTester   = "contest_tester"
	EditorialAuthor = "editorial_author"
	Suggestion      = "suggestion"
	Ticket          = "ticket"
	CommentVote     = "comment_vote"
	BlogVote        = "blog_vote"
)

const maxValue = 1000

// Values says how many points each source is worth. It always has every key.
type Values map[string]int

func DefaultValues() Values {
	return Values{
		ProblemAuthor: 20, ProblemCurator: 10, ProblemTester: 5,
		ContestAuthor: 30, ContestCurator: 15, ContestTester: 10,
		EditorialAuthor: 10, Suggestion: 20, Ticket: 10,
		CommentVote: 1, BlogVote: 1,
	}
}

func parseValue(key string, raw json.RawMessage) (int, error) {
	var n *int
	if err := json.Unmarshal(raw, &n); err != nil || n == nil || *n < 0 || *n > maxValue {
		return 0, fmt.Errorf("%s must be a whole number from 0 to %d", key, maxValue)
	}
	return *n, nil
}

// ParseValues reads a full set of values: every key once, nothing else. The
// error names the first key that is wrong.
func ParseValues(raw map[string]json.RawMessage) (Values, error) {
	values := DefaultValues()
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if _, ok := values[key]; !ok {
			return nil, fmt.Errorf("%q is not a contribution value", key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		n, err := parseValue(key, raw[key])
		if err != nil {
			return nil, err
		}
		values[key] = n
	}
	return values, nil
}

// SaveValues stores the values. Call RecalculateAll afterwards.
func SaveValues(database *gorm.DB, values Values) error {
	raw, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return db.InTx(database, func(tx *gorm.DB) error {
		// The key is not unique, so an upsert would add a row each time. The lock
		// also covers a missing row: of two first saves, one is retried.
		var ids []uint
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&models.MiscConfig{}).
			Where("`key` = ?", ValuesKey).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return tx.Create(&models.MiscConfig{Key: ValuesKey, Value: string(raw)}).Error
		}
		return tx.Model(&models.MiscConfig{}).Where("id IN ?", ids).UpdateColumn("value", string(raw)).Error
	})
}

// LoadValues reads the values in use. The generic config editor can store
// anything in the row, so each entry that is missing or invalid is replaced by
// its default. Only a database error is returned.
func LoadValues(tx *gorm.DB) (Values, error) {
	values := DefaultValues()
	var row models.MiscConfig
	if err := tx.Where("`key` = ?", ValuesKey).Order("id").Limit(1).Find(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return values, nil
	}
	var stored map[string]json.RawMessage
	if err := json.Unmarshal([]byte(row.Value), &stored); err != nil {
		log.Printf("contribution: %s is not a JSON object, using the defaults: %v", ValuesKey, err)
		return values, nil
	}
	for key := range values {
		raw, ok := stored[key]
		if !ok {
			continue
		}
		n, err := parseValue(key, raw)
		if err != nil {
			log.Printf("contribution: %s: %v, using the default", ValuesKey, err)
			continue
		}
		values[key] = n
	}
	return values, nil
}
