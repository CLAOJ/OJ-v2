package jobs

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestEnqueueJudgeSubmission_PretestMode(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		contestOn, problemOn, pretests, grade bool
	}{
		{"pretest-only with pretests", true, true, true, true},
		{"pretest-only without pretests", true, true, false, false},
		{"problem not ticked", true, false, false, true},
		{"contest switch off", false, true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupJudgeDB(t)
			q := useStubQueue(t)
			create := func(v any) { require.NoError(t, db.DB.Omit(clause.Associations).Create(v).Error) }
			create(&models.Contest{ID: 3, Key: "c", Name: "C", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour), RunPretestsOnly: tc.contestOn})
			create(&models.ContestProblem{ID: 5, ContestID: 3, ProblemID: 1, Points: 100, IsPretested: tc.problemOn})
			create(&models.ContestParticipation{ID: 9, ContestID: 3, UserID: 1, RealStart: time.Now()})
			create(&models.ContestSubmission{SubmissionID: 7, ProblemID: 5, ParticipationID: 9, Points: 40})
			create(&models.ProblemTestCase{DatasetID: 1, Order: 1, Type: "C", IsPretest: tc.pretests})
			// An earlier full grade, as a rescore would find it.
			require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Updates(map[string]any{"result": "WA", "points": 40}).Error)

			require.NoError(t, EnqueueJudgeSubmission(7))

			var sub models.Submission
			require.NoError(t, db.DB.First(&sub, 7).Error)
			var cs models.ContestSubmission
			require.NoError(t, db.DB.First(&cs, "submission_id = 7").Error)
			require.Equal(t, tc.contestOn && tc.problemOn, sub.IsPretested)
			if tc.grade {
				require.Len(t, q.enqueues, 1)
				require.Equal(t, "QU", sub.Status)
				return
			}
			require.Empty(t, q.enqueues)
			require.Equal(t, models.StatusSubmitted, sub.Status)
			require.Nil(t, sub.Result)
			require.Zero(t, cs.Points)
		})
	}
}
