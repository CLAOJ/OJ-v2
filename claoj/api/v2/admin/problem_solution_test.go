package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// setupSolutions has problem "sum" with a test, asked for by auth user 41, whose profile is 7.
func setupSolutions(t *testing.T) (send func(method, path, body string) (int, string, []solutionItem)) {
	t.Helper()
	root, groupID, _ := setupPolygonTest(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserRestriction{}, &models.Judge{}))
	require.NoError(t, db.DB.Create(&models.Judge{Name: "j", AuthKey: "k", Created: time.Now()}).Error)
	require.NoError(t, db.DB.Create(&models.Profile{ID: 7, UserID: 41, Timezone: "UTC", LanguageID: 1}).Error)
	problem := models.Problem{Code: "sum", Name: "Sum", GroupID: groupID, TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_allowed_languages (problem_id, language_id) VALUES (?, 1)", problem.ID).Error)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sum"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sum", "init.yml"), []byte("archive: a.zip\n"), 0o644))

	redis := asynq.RedisClientOpt{Addr: miniredis.RunT(t).Addr()}
	oldClient, oldInspector := jobs.Client, jobs.Inspector
	jobs.Client, jobs.Inspector = asynq.NewClient(redis), asynq.NewInspector(redis)
	t.Cleanup(func() { jobs.Client, jobs.Inspector = oldClient, oldInspector })

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", uint(41)) })
	r.GET("/p/:code/solutions", AdminProblemSolutionList)
	r.POST("/p/:code/solutions", AdminProblemSolutionCreate)
	r.POST("/p/:code/solutions/run", AdminProblemSolutionRun)
	r.PATCH("/p/:code/solution/:id", AdminProblemSolutionUpdate)
	r.DELETE("/p/:code/solution/:id", AdminProblemSolutionDelete)
	return func(method, path, body string) (int, string, []solutionItem) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/p/"+path, strings.NewReader(body)))
		var answer struct {
			Data []solutionItem
			Code string
		}
		_ = json.Unmarshal(w.Body.Bytes(), &answer)
		return w.Code, answer.Code, answer.Data
	}
}

func queuedRuns(t *testing.T) int {
	t.Helper()
	tasks, err := jobs.Inspector.ListPendingTasks(jobs.QueueRun)
	if err != nil {
		return 0
	}
	return len(tasks)
}

func TestSolutions(t *testing.T) {
	send := setupSolutions(t)
	main := `{"is_main":true,"language_id":1,"source":"int main(){}"}`

	status, _, codes := send("POST", "sum/solutions", main)
	require.Equal(t, http.StatusOK, status)
	require.Len(t, codes, 1)
	require.Equal(t, "new", codes[0].State)
	status, _, codes = send("POST", "sum/solutions/run", fmt.Sprintf(`{"ids":[%d]}`, codes[0].ID))
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "running", codes[0].State)
	require.Equal(t, 1, queuedRuns(t))
	require.Equal(t, "CPP17", codes[0].Language["key"])
	var row models.ProblemSolution
	require.NoError(t, db.DB.First(&row).Error)
	require.EqualValues(t, 7, row.SavedByID, "the profile, not the user")

	status, code, _ := send("POST", "sum/solutions", main)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "solution_exists", code)

	one := fmt.Sprintf("sum/solution/%d", codes[0].ID)
	status, _, codes = send("PATCH", one, `{"version":1,"language_id":1,"source":"int main(){return 0;}"}`)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, 2, codes[0].Version)
	status, code, _ = send("PATCH", one, `{"version":1,"language_id":1,"source":"x"}`)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "solution_changed", code)

	status, _, codes = send("POST", "sum/solutions", `{"name":"slow","expected":"TLE","language_id":1,"source":"x"}`)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "new", codes[1].State)
	status, _, codes = send("POST", "sum/solutions/run", `{"ids":[]}`)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "running", codes[1].State)
	require.Equal(t, 2, queuedRuns(t), "the new run of the first code replaced the one that waited")

	status, _, codes = send("DELETE", one, "")
	require.Equal(t, http.StatusOK, status)
	require.Len(t, codes, 1)
	require.Equal(t, 1, queuedRuns(t))

	for _, path := range []string{"nope/solutions", "sum/solutions/../../nope/solutions"} {
		status, _, _ = send("GET", path, "")
		require.Equal(t, http.StatusNotFound, status)
	}
	status, code, _ = send("DELETE", "sum/solution/abc", "")
	require.Equal(t, http.StatusNotFound, status)
	require.Equal(t, "solution_missing", code)
}

func TestSolutionRunIsRefused(t *testing.T) {
	send := setupSolutions(t)
	body := `{"is_main":true,"language_id":1,"source":"x"}`

	status, _, _ := send("POST", "sum/solutions", body)
	require.Equal(t, http.StatusOK, status)
	init := filepath.Join("problems", "data", "sum", "init.yml")
	require.NoError(t, os.Rename(init, init+".away"))
	status, code, _ := send("POST", "sum/solutions/run", `{}`)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "no_tests", code)
	require.NoError(t, os.Rename(init+".away", init))

	// Tests that the judges did not get are handed over first, or nothing is judged.
	require.NoError(t, problemdata.SetSyncError("sum", "the disk is full"))
	require.NoError(t, os.WriteFile(init, []byte("a: [\n"), 0o644)) // cannot be written anew
	require.NoError(t, db.DB.Create(&models.ProblemTestCase{DatasetID: 1, Order: 1, Type: "C", InputFile: "1.in", OutputFile: "1.out"}).Error)
	status, code, _ = send("POST", "sum/solutions/run", `{}`)
	require.Equal(t, http.StatusConflict, status)
	require.Equal(t, "tests_not_synced", code)
	require.NotEmpty(t, problemdata.SyncError("sum"))

	require.NoError(t, db.DB.Create(&models.UserRestriction{UserID: 7, Kind: "submit", Reason: "r", StartsAt: time.Now().Add(-time.Hour)}).Error)
	status, _, _ = send("POST", "sum/solutions/run", `{}`)
	require.Equal(t, http.StatusForbidden, status)
	require.Zero(t, queuedRuns(t))
}
