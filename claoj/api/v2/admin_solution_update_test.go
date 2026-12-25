package v2

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// solutionByCode returns the editorial row of a fixture problem.
func solutionByCode(t *testing.T, code string) models.Solution {
	t.Helper()
	var solution models.Solution
	require.NoError(t, db.DB.
		Joins("JOIN judge_problem ON judge_problem.id = judge_solution.problem_id").
		Where("judge_problem.code = ?", code).
		First(&solution).Error)
	return solution
}

func patchSolution(t *testing.T, adminID, solutionID uint, body string) int {
	t.Helper()
	router := authedRouter(adminID, http.MethodPatch, "/admin/solution/:id", AdminSolutionUpdate)
	w := doRequest(router, http.MethodPatch, "/admin/solution/"+strconv.FormatUint(uint64(solutionID), 10), body)
	return w.Code
}

// The editorial editor sends an explicit null when the admin empties the
// publish/expiry field. A plain *string cannot tell null from an absent key
// (both unmarshal to nil), so the handler used to drop the column from the
// update map and the stored timestamp survived the save.
func TestAdminSolutionUpdate_NullPublishOnMeansNow(t *testing.T) {
	fx := setupProblemListDB(t)

	solution := solutionByCode(t, "typed")
	require.NotNil(t, solution.PublishOn, "fixture precondition: a published editorial")
	require.Nil(t, solution.ValidUntil)

	require.Equal(t, http.StatusOK, patchSolution(t, fx.admin.ID, solution.ID, `{"publish_on":null}`))

	solution = solutionByCode(t, "typed")
	// The production column is NOT NULL, so there is nothing to clear it to.
	require.NotNil(t, solution.PublishOn)
	require.WithinDuration(t, time.Now(), *solution.PublishOn, time.Minute)
}

func TestAdminSolutionCreate_WithoutPublishOn(t *testing.T) {
	fx := setupProblemListDB(t)
	solution := solutionByCode(t, "typed")
	require.NoError(t, db.DB.Delete(&models.Solution{}, solution.ID).Error)

	router := authedRouter(fx.admin.ID, http.MethodPost, "/admin/solutions", AdminSolutionCreate)
	body := `{"problem_id":` + strconv.FormatUint(uint64(solution.ProblemID), 10) + `,"content":"draft"}`
	require.Equal(t, http.StatusOK, doRequest(router, http.MethodPost, "/admin/solutions", body).Code)

	created := solutionByCode(t, "typed")
	require.False(t, created.IsPublic)
	require.NotNil(t, created.PublishOn, "the column is NOT NULL in production")
}

// The same for the expiry date, and for the older "" spelling the API
// already accepted.
func TestAdminSolutionUpdate_EmptyStringAndNullClearValidUntil(t *testing.T) {
	fx := setupProblemListDB(t)

	solution := solutionByCode(t, "typed")
	expiry := time.Now().Add(48 * time.Hour)
	require.NoError(t, db.DB.Model(&models.Solution{}).
		Where("id = ?", solution.ID).
		Update("valid_until", expiry).Error)
	require.NotNil(t, solutionByCode(t, "typed").ValidUntil)

	require.Equal(t, http.StatusOK, patchSolution(t, fx.admin.ID, solution.ID, `{"valid_until":""}`))
	require.Nil(t, solutionByCode(t, "typed").ValidUntil)

	require.NoError(t, db.DB.Model(&models.Solution{}).
		Where("id = ?", solution.ID).
		Update("valid_until", expiry).Error)
	require.Equal(t, http.StatusOK, patchSolution(t, fx.admin.ID, solution.ID, `{"valid_until":null}`))
	require.Nil(t, solutionByCode(t, "typed").ValidUntil)
}

// An omitted key still means "leave it alone", and a value still sets it.
func TestAdminSolutionUpdate_OmittedKeepsAndValueSetsTimestamps(t *testing.T) {
	fx := setupProblemListDB(t)

	solution := solutionByCode(t, "typed")
	publishOn := *solution.PublishOn

	require.Equal(t, http.StatusOK, patchSolution(t, fx.admin.ID, solution.ID, `{"content":"kept"}`))
	require.NotNil(t, solutionByCode(t, "typed").PublishOn)

	when := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Second)
	body := `{"publish_on":"` + when.Format(time.RFC3339) + `"}`
	require.Equal(t, http.StatusOK, patchSolution(t, fx.admin.ID, solution.ID, body))

	updated := solutionByCode(t, "typed")
	require.NotNil(t, updated.PublishOn)
	require.True(t, updated.PublishOn.Equal(when), "got %s, want %s", updated.PublishOn, when)
	require.False(t, updated.PublishOn.Equal(publishOn))
}
