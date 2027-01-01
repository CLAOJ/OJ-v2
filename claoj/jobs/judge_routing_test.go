package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// putInContest makes submission 7 a submission of a new contest ending at end.
func putInContest(t *testing.T, id uint, end time.Time) {
	t.Helper()
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Contest{
		ID: id, Key: "c" + string(rune('a'+id)), Name: "c", StartTime: end.Add(-time.Hour), EndTime: end,
	}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestParticipation{ID: id, ContestID: id, UserID: 1, RealStart: end.Add(-time.Hour)}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: 7, ProblemID: 1, ParticipationID: id}).Error)
}

func TestJudgeQueue_Routing(t *testing.T) {
	t.Run("practice submission: shared queue", func(t *testing.T) {
		setupJudgeDB(t)
		assert.Equal(t, QueueJudge, judgeQueue(7))
	})
	t.Run("running contest without dedicated judges: shared queue", func(t *testing.T) {
		setupJudgeDB(t)
		putInContest(t, 3, time.Now().Add(time.Hour))
		assert.Equal(t, QueueJudge, judgeQueue(7))
	})
	t.Run("running contest with dedicated judges: its own queue", func(t *testing.T) {
		setupJudgeDB(t)
		putInContest(t, 3, time.Now().Add(time.Hour))
		require.NoError(t, db.DB.Create(&models.ContestJudge{ContestID: 3, JudgeID: 1}).Error)
		assert.Equal(t, "contest-3", judgeQueue(7))
		assert.Equal(t, []string{"contest-3", QueueJudge}, candidateQueues(7))

		s := useStubQueue(t)
		require.NoError(t, EnqueueJudgeSubmission(7))
		assert.Equal(t, "contest-3", optValue(s.enqueues[0], asynq.QueueOpt))
	})
	t.Run("ended contest (rejudge): shared queue", func(t *testing.T) {
		setupJudgeDB(t)
		putInContest(t, 3, time.Now().Add(-time.Hour))
		require.NoError(t, db.DB.Create(&models.ContestJudge{ContestID: 3, JudgeID: 1}).Error)
		assert.Equal(t, QueueJudge, judgeQueue(7))
	})
}

func TestAbortJudgeSubmission_FindsContestQueue(t *testing.T) {
	setupJudgeDB(t)
	putInContest(t, 3, time.Now().Add(time.Hour))
	s := useStubQueue(t)
	s.state = asynq.TaskStatePending
	require.NoError(t, AbortJudgeSubmission(7))
	assert.Equal(t, []string{"contest-3/sub-7"}, s.deleted)
}

func TestJudgeQueues(t *testing.T) {
	setupJudgeDB(t)
	now := time.Now()
	for id, end := range map[uint]time.Time{1: now.Add(2 * time.Hour), 2: now.Add(time.Hour), 4: now.Add(-time.Hour), 5: now.Add(-48 * time.Hour)} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Contest{
			ID: id, Key: "k" + string(rune('a'+id)), Name: "c", StartTime: end.Add(-time.Hour), EndTime: end,
		}).Error)
		require.NoError(t, db.DB.Create(&models.ContestJudge{ContestID: id, JudgeID: 9}).Error)
	}

	// No role row: normal work only (plus its contests).
	q, err := JudgeQueues(9)
	require.NoError(t, err)
	// Soonest-ending first; contest 4 ended an hour ago (grace), 5 is long over.
	assert.Equal(t, []string{"contest-4", "contest-2", "contest-1", QueueJudge, QueueRun}, q)

	require.NoError(t, db.DB.Create(&models.JudgeRole{JudgeID: 9, Normal: false}).Error)
	q, err = JudgeQueues(9)
	require.NoError(t, err)
	assert.Equal(t, []string{"contest-4", "contest-2", "contest-1"}, q)

	q, err = JudgeQueues(10)
	require.NoError(t, err)
	assert.Equal(t, []string{QueueJudge, QueueRun}, q)
}

func TestAddNewContestJudges(t *testing.T) {
	setupJudgeDB(t)
	require.NoError(t, db.DB.Create(&models.JudgeRole{JudgeID: 5, Normal: false, NewContests: true}).Error)
	require.NoError(t, db.DB.Create(&models.JudgeRole{JudgeID: 6, Normal: true}).Error)
	require.NoError(t, models.AddNewContestJudges(db.DB, 42))
	require.NoError(t, models.AddNewContestJudges(db.DB, 42)) // idempotent
	var rows []models.ContestJudge
	require.NoError(t, db.DB.Find(&rows).Error)
	assert.Equal(t, []models.ContestJudge{{ContestID: 42, JudgeID: 5}}, rows)

	var role models.JudgeRole
	require.NoError(t, db.DB.First(&role, "judge_id = ?", 5).Error)
	assert.False(t, role.Normal, "an explicit false must survive the insert")
}
