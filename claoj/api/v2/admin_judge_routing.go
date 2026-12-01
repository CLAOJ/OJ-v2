package v2

import (
	"errors"

	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// judgeRoutingInput is the routing part of the judge create/update bodies
// (jobs.JudgeQueues reads it). Omitted fields keep their value.
type judgeRoutingInput struct {
	Normal      *bool   `json:"normal"`       // grade the shared queue
	NewContests *bool   `json:"new_contests"` // join every contest created later
	ContestIDs  *[]uint `json:"contest_ids"`  // dedicated to these contests
}

var errUnknownContest = errors.New("unknown contest id")

func (in judgeRoutingInput) empty() bool {
	return in.Normal == nil && in.NewContests == nil && in.ContestIDs == nil
}

// save applies the input to judge id inside tx.
func (in judgeRoutingInput) save(tx *gorm.DB, judgeID uint) error {
	if in.Normal != nil || in.NewContests != nil {
		role := models.JudgeRole{JudgeID: judgeID, Normal: true}
		if err := tx.Where("judge_id = ?", judgeID).Limit(1).Find(&role).Error; err != nil {
			return err
		}
		if in.Normal != nil {
			role.Normal = *in.Normal
		}
		if in.NewContests != nil {
			role.NewContests = *in.NewContests
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&role).Error; err != nil {
			return err
		}
	}
	if in.ContestIDs != nil {
		ids := dedupeIDs(*in.ContestIDs)
		var n int64
		if err := tx.Model(&models.Contest{}).Where("id IN ?", ids).Count(&n).Error; err != nil {
			return err
		}
		if int(n) != len(ids) {
			return errUnknownContest
		}
		if err := tx.Where("judge_id = ?", judgeID).Delete(&models.ContestJudge{}).Error; err != nil {
			return err
		}
		if len(ids) > 0 {
			rows := make([]models.ContestJudge, len(ids))
			for i, id := range ids {
				rows[i] = models.ContestJudge{ContestID: id, JudgeID: judgeID}
			}
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// judgeRouting is the routing part of the judge detail payload.
func judgeRouting(tx *gorm.DB, judgeID uint) (gin.H, error) {
	role := models.JudgeRole{Normal: true}
	if err := tx.Where("judge_id = ?", judgeID).Limit(1).Find(&role).Error; err != nil {
		return nil, err
	}
	type contestRef struct {
		ID   uint   `json:"id"`
		Key  string `json:"key"`
		Name string `json:"name"`
	}
	contests := []contestRef{}
	if err := tx.Table("contest_judge cj").Select("c.id, c.`key`, c.name").
		Joins("JOIN judge_contest c ON c.id = cj.contest_id").
		Where("cj.judge_id = ?", judgeID).Order("c.start_time DESC").Scan(&contests).Error; err != nil {
		return nil, err
	}
	ids := make([]uint, len(contests))
	for i, c := range contests {
		ids[i] = c.ID
	}
	return gin.H{"normal": role.Normal, "new_contests": role.NewContests, "contest_ids": ids, "contests": contests}, nil
}
