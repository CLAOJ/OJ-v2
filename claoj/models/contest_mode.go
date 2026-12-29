package models

import (
	"time"

	"gorm.io/gorm"
)

// Which submission of a problem counts in a contest with delayed results.
const (
	CountedLast = "last"
	CountedBest = "best" // whatever the contest's format does by itself
)

// ContestMode holds the contest settings that Django's judge_contest does not
// have. A contest without a row has none of them.
type ContestMode struct {
	ContestID uint `gorm:"primaryKey;autoIncrement:false;column:contest_id"` // judge_contest.id
	// Strict keeps participants inside the contest; a rated contest does so anyway.
	Strict bool `gorm:"column:strict;not null;default:0"`
	// DelayedResults hides every result until the contest, or the virtual run, is over.
	DelayedResults bool   `gorm:"column:delayed_results;not null;default:0"`
	Counted        string `gorm:"column:counted;size:4;not null;default:'best'"` // CountedBest without DelayedResults
	// Unlisted keeps the contest out of lists for whoever has not joined it; its
	// address works for everyone who may see it.
	Unlisted bool `gorm:"column:unlisted;not null;default:0"`
}

func (ContestMode) TableName() string { return "contest_mode" }

// ContestUnlistedSQL tells whether a contest is unlisted. t is the name of
// judge_contest in the query.
func ContestUnlistedSQL(t string) string {
	return "EXISTS (SELECT 1 FROM contest_mode cm WHERE cm.contest_id = " + t + ".id AND cm.unlisted = 1)"
}

// ContestParticipationState is what judge_contestparticipation does not have.
type ContestParticipationState struct {
	ParticipationID uint `gorm:"primaryKey;autoIncrement:false;column:participation_id"` // judge_contestparticipation.id
	Strict          bool `gorm:"column:strict;not null;default:0"`                       // of a virtual run, fixed at its start
	// LeftAt is when the user left for good: a strict contest, or a virtual run.
	LeftAt *time.Time `gorm:"column:left_at;precision:6"`
}

func (ContestParticipationState) TableName() string { return "contest_participation_state" }

// ContestModes loads the modes of the contests, by contest id. Contests without
// a row are there too, with the defaults.
func ContestModes(db *gorm.DB, contestIDs ...uint) (map[uint]ContestMode, error) {
	out := make(map[uint]ContestMode, len(contestIDs))
	for _, id := range contestIDs {
		out[id] = ContestMode{ContestID: id, Counted: CountedBest}
	}
	if len(contestIDs) == 0 {
		return out, nil
	}
	var rows []ContestMode
	if err := db.Where("contest_id IN ?", contestIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ContestID] = r
	}
	return out, nil
}

// ContestModeOf is ContestModes for one contest.
func ContestModeOf(db *gorm.DB, contestID uint) (ContestMode, error) {
	modes, err := ContestModes(db, contestID)
	return modes[contestID], err
}

// ParticipationState is the zero state for a participation without a row.
func ParticipationState(db *gorm.DB, participationID uint) (ContestParticipationState, error) {
	state := ContestParticipationState{ParticipationID: participationID}
	err := db.Where("participation_id = ?", participationID).Limit(1).Find(&state).Error
	return state, err
}

// HeldLiveResults counts the results of a contest's live participations that are
// not out yet, the ones still being judged included. Only contests with delayed
// results have any.
func HeldLiveResults(db *gorm.DB, contestID uint) (int64, error) {
	var n int64
	err := db.Table("exam_held_submission h").
		Joins("JOIN judge_contestsubmission cs ON cs.submission_id = h.submission_id").
		Joins("JOIN judge_contestparticipation cp ON cp.id = cs.participation_id").
		Where("cp.contest_id = ? AND cp.virtual = ?", contestID, ParticipationLive).Count(&n).Error
	return n, err
}
