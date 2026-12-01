package models

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// JudgeRole is v2's routing setting for one judge (judge_judge is Django-era,
// so it lives in its own table). A judge without a row serves normal work only.
// No `default` tags: GORM would then drop an explicit false on insert.
type JudgeRole struct {
	JudgeID uint `gorm:"primaryKey;autoIncrement:false;column:judge_id"`
	// Normal: the judge grades the shared queue (practice, contests without
	// dedicated judges).
	Normal bool `gorm:"column:normal;not null"`
	// NewContests: every contest created from now on gets this judge.
	NewContests bool `gorm:"column:new_contests;not null"`
}

func (JudgeRole) TableName() string { return "judge_role" }

// ContestJudge dedicates a judge to a contest. While the contest runs, its
// submissions are graded only by its dedicated judges (if it has any).
type ContestJudge struct {
	ContestID uint `gorm:"primaryKey;autoIncrement:false;column:contest_id"`
	JudgeID   uint `gorm:"primaryKey;autoIncrement:false;column:judge_id;index"`
}

func (ContestJudge) TableName() string { return "contest_judge" }

// AddNewContestJudges gives a just-created contest every judge marked
// NewContests.
func AddNewContestJudges(tx *gorm.DB, contestID uint) error {
	var ids []uint
	if err := tx.Model(&JudgeRole{}).Where("new_contests = ?", true).Pluck("judge_id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	rows := make([]ContestJudge, len(ids))
	for i, id := range ids {
		rows[i] = ContestJudge{ContestID: contestID, JudgeID: id}
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}
