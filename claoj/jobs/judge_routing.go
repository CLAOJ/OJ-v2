package jobs

import (
	"fmt"
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
)

// contestQueueGrace keeps dedicated judges on a contest's queue after it ends,
// so a submission queued in its last seconds is still graded there.
const contestQueueGrace = 24 * time.Hour

// ContestQueue is the asynq queue only contest id's dedicated judges read.
func ContestQueue(id uint) string { return fmt.Sprintf("contest-%d", id) }

// submissionContest returns the contest a submission was made in, 0 if none.
func submissionContest(subID uint) (id uint, end time.Time) {
	var row struct {
		ContestID uint
		EndTime   time.Time
	}
	if err := db.DB.Table("judge_contestsubmission cs").
		Select("p.contest_id, c.end_time").
		Joins("JOIN judge_contestparticipation p ON p.id = cs.participation_id").
		Joins("JOIN judge_contest c ON c.id = p.contest_id").
		Where("cs.submission_id = ?", subID).Limit(1).Scan(&row).Error; err != nil {
		log.Printf("jobs: contest of submission %d: %v", subID, err)
	}
	return row.ContestID, row.EndTime
}

// judgeQueue picks where a submission is graded: its contest's queue while
// that contest runs and has dedicated judges (they may all be offline; it
// then waits for them), otherwise the shared queue.
func judgeQueue(subID uint) string {
	id, end := submissionContest(subID)
	if id == 0 || !end.After(time.Now()) {
		return QueueJudge
	}
	var n int64
	db.DB.Model(&models.ContestJudge{}).Where("contest_id = ?", id).Count(&n)
	if n == 0 {
		return QueueJudge
	}
	return ContestQueue(id)
}

// candidateQueues are every queue a submission's task may sit in, in case
// the contest's judges changed after it was queued.
func candidateQueues(subID uint) []string {
	if id, _ := submissionContest(subID); id != 0 {
		return []string{ContestQueue(id), QueueJudge}
	}
	return []string{QueueJudge}
}

// JudgeQueues lists the queues judge id reads, contest queues first (the agent
// gives them priority): its dedicated contests that are running or ended
// within contestQueueGrace, then the shared queue and that of the setters' own codes
// if it serves normal work.
func JudgeQueues(judgeID uint) ([]string, error) {
	var ids []uint
	if err := db.DB.Table("contest_judge cj").
		Joins("JOIN judge_contest c ON c.id = cj.contest_id").
		Where("cj.judge_id = ? AND c.end_time > ?", judgeID, time.Now().Add(-contestQueueGrace)).
		// id breaks end_time ties: an unstable order looks like a change to
		// the agent, which then restarts its queue reader every poll.
		Order("c.end_time, c.id").Pluck("cj.contest_id", &ids).Error; err != nil {
		return nil, err
	}
	queues := make([]string, 0, len(ids)+1)
	for _, id := range ids {
		queues = append(queues, ContestQueue(id))
	}
	normal := true
	var role models.JudgeRole
	if res := db.DB.Where("judge_id = ?", judgeID).Limit(1).Find(&role); res.Error != nil {
		return nil, res.Error
	} else if res.RowsAffected > 0 {
		normal = role.Normal
	}
	if normal {
		queues = append(queues, QueueJudge, QueueRun)
	}
	return queues, nil
}
