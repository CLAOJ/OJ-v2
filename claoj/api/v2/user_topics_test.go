package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// The profile's topic and difficulty charts count fully accepted,
// unarchived solves of public, non-organization-private problems (the
// problem_count rule). Each topic also counts its visible problems.
func TestUserSolvedStats_TopicsAndDifficulty(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProblemType{}))

	topic := func(slug, name string, problems ...models.Problem) {
		pt := models.ProblemType{Name: slug, FullName: name}
		require.NoError(t, db.DB.Create(&pt).Error)
		for _, p := range problems {
			require.NoError(t, db.DB.Table("judge_problem_types").
				Create(map[string]any{"problem_id": p.ID, "problemtype_id": pt.ID}).Error)
		}
	}
	topic("dp", "DP", fx.visibleA, fx.visibleB, fx.orgPrivate)
	topic("greedy", "Greedy", fx.visibleA, fx.archivedProblem)
	topic("adhoc", "Ad hoc", fx.visibleB)
	topic("uncategorized", "Uncategorized", fx.visibleA)
	require.NoError(t, db.DB.Model(&fx.visibleB).Update("points", 2.5).Error)

	now := time.Now()
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, now)
	partial := addSubmission(t, fx.visibleB, fx.profile, 1, "AC", false, now) // partial: not solved
	require.NoError(t, db.DB.Model(&partial).Update("case_points", 40).Error)
	addSubmission(t, fx.orgPrivate, fx.profile, 100, "AC", false, now)     // org-private: not counted
	addSubmission(t, fx.archivedProblem, fx.profile, 100, "AC", true, now) // archived: not counted

	w, body := profileGet(t, 0, "/user/solver/solved-stats", "/user/:user/solved-stats", UserSolvedStats)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	type row struct {
		slug          string
		solved, total float64
	}
	topics := []row{}
	for _, r := range body["topics"].([]any) {
		m := r.(map[string]any)
		topics = append(topics, row{m["slug"].(string), m["solved"].(float64), m["total"].(float64)})
	}
	require.Equal(t, []row{
		{"dp", 1, 2}, // visa solved; visb partial; orgpriv not visible
		{"greedy", 1, 2},
		{"adhoc", 0, 1},
	}, topics, "uncategorized is left out")

	difficulty := body["difficulty"].([]any)
	require.Len(t, difficulty, 1)
	require.Equal(t, map[string]any{"points": float64(100), "solved": float64(1)}, difficulty[0])
}
