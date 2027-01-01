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

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// setupCheck is problem "sum" of setupSolutions with the given tests, each "input>output";
// "S" and "E" stand around a subtask.
func setupCheck(t *testing.T, tests ...string) (models.Problem, func(path, body string) (int, map[string]any)) {
	t.Helper()
	setupSolutions(t)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = 'sum'").Updates(map[string]any{"points": 2, "description": "x"}).Error)
	p, err := GetProblemByCode("sum")
	require.NoError(t, err)
	dir := filepath.Join("data", "problems", "sum", "testcase")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for i, test := range tests {
		row := models.ProblemTestCase{DatasetID: p.ID, Order: i, Type: test}
		if in, out, ok := strings.Cut(test, ">"); ok {
			row.Type, row.InputFile, row.OutputFile = "C", fmt.Sprintf("t%d.in", i), fmt.Sprintf("t%d.out", i)
			require.NoError(t, os.WriteFile(filepath.Join(dir, row.InputFile), []byte(in), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, row.OutputFile), []byte(out), 0o600))
		}
		require.NoError(t, db.DB.Create(&row).Error)
	}
	if len(tests) > 0 {
		require.Equal(t, true, judgeSync(p)["judge_synced"])
	}
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", uint(41)) })
	r.POST("/p/:code/check", AdminProblemCheck)
	r.POST("/p/:code/examples", AdminProblemDataExamples)
	return p, func(path, body string) (int, map[string]any) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/p/sum/"+path, strings.NewReader(body)))
		var answer map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &answer), w.Body.String())
		return w.Code, answer
	}
}

// remarkOf is the only remark with that code, or nil.
func remarkOf(t *testing.T, answer map[string]any, code string) map[string]any {
	t.Helper()
	var found map[string]any
	for _, r := range answer["remarks"].([]any) {
		if r := r.(map[string]any); r["code"] == code {
			require.Nil(t, found, "two remarks %s", code)
			found = r
		}
	}
	return found
}

// ran stores a finished run of a new code, with one test that took so long.
func ran(t *testing.T, p models.Problem, in solution.Input, status string, took float64) {
	t.Helper()
	s, err := solution.Create(p.ID, in, 7)
	require.NoError(t, err)
	started, _, err := solution.Start(p, []uint{s.ID})
	require.NoError(t, err)
	require.Len(t, started, 1)
	require.NoError(t, db.DB.Create(&models.ProblemSolutionRunCase{RunID: started[0], Case: 1, Status: status, Time: took}).Error)
	now := time.Now()
	require.NoError(t, db.DB.Model(&models.ProblemSolutionRun{}).Where("id = ?", started[0]).
		Updates(map[string]any{"status": "D", "finished_at": &now}).Error)
}

func TestProblemCheck_Tests(t *testing.T) {
	_, send := setupCheck(t, "1 2\n>3\n", "1 2\n>3\n", "5\n>", "S", "1 2\n>3\n", "7 7\n>14\n", "E")
	status, answer := send("check", `{"examples":[{"input":"1 2","output":"3"},{"input":"9 9","output":"18"},{"input":"7 7 \r\n","output":"14"}]}`)
	require.Equal(t, http.StatusOK, status)
	require.Empty(t, answer["missing"])
	require.Equal(t, []any{float64(2)}, remarkOf(t, answer, "examples")["examples"])
	require.Equal(t, []any{"t0.in", "t1.in"}, remarkOf(t, answer, "same_input")["tests"], "the same test in a subtask is no fault")
	require.Equal(t, []any{"t2.in"}, remarkOf(t, answer, "empty_tests")["tests"])
	require.Equal(t, "none", remarkOf(t, answer, "sample")["state"])
	require.Contains(t, answer["checked"], "points")

	_, answer = send("check", `{"examples":null}`)
	require.Nil(t, remarkOf(t, answer, "examples"))
	require.Equal(t, []any{"examples"}, answer["skipped"])
}

func TestProblemCheck_Points(t *testing.T) {
	p, send := setupCheck(t, "1>1")
	require.NoError(t, db.DB.Model(&p).Update("points", 100).Error)
	_, answer := send("check", `{"examples":[]}`)
	require.EqualValues(t, 100, remarkOf(t, answer, "points")["points"])
	require.NoError(t, db.DB.Model(&p).Update("is_public", true).Error)
	_, answer = send("check", `{"examples":[]}`)
	require.Nil(t, remarkOf(t, answer, "points"), "a public problem keeps its points")
}

func TestProblemCheck_Missing(t *testing.T) {
	p, send := setupCheck(t)
	require.NoError(t, os.WriteFile(filepath.Join(judgeRoot(t), "sum", "init.yml"), []byte("test_cases: []\n"), 0o644))
	require.NoError(t, db.DB.Model(&p).Update("description", " ").Error)
	_, answer := send("check", `{"examples":[{"input":"1","output":"1"}]}`)
	require.Equal(t, []any{"statement", "tests"}, answer["missing"])
	require.Equal(t, []any{float64(1)}, remarkOf(t, answer, "examples")["examples"], "examples can be the first tests")

	require.NoError(t, db.DB.Model(&p).Update("is_manually_managed", true).Error)
	_, answer = send("check", `{"examples":[]}`)
	require.Equal(t, []any{"statement"}, answer["missing"])
	require.Contains(t, answer["skipped"], "same_input")
}

func TestProblemCheck_Codes(t *testing.T) {
	p, send := setupCheck(t, "1>1")
	ran(t, p, solution.Input{IsMain: true, LanguageID: 1, Source: "a"}, "AC", 0.51)
	ran(t, p, solution.Input{Name: "slow", LanguageID: 1, Source: "b", Expected: "TLE"}, "AC", 0.9)
	ran(t, p, solution.Input{Name: "wrong", LanguageID: 1, Source: "c", Expected: "WA"}, "WA", 0.1)
	_, answer := send("check", `{"examples":[]}`)
	require.Nil(t, remarkOf(t, answer, "sample"))
	check := remarkOf(t, answer, "check_code")
	require.Equal(t, []any{"slow", "TLE", "AC"}, []any{check["name"], check["expected"], check["result"]})
	slow := remarkOf(t, answer, "time_limit")
	require.Equal(t, []any{0.51, 1.0, 1.6, nil}, []any{slow["slowest"], slow["limit"], slow["propose"], slow["language"]})

	// The language gets a limit of its own: the runs are outdated, and nothing is proposed.
	require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: p.ID, LanguageID: 1, TimeLimit: 1, MemoryLimit: 65536}).Error)
	_, answer = send("check", `{"examples":[]}`)
	require.EqualValues(t, 1, remarkOf(t, answer, "time_limit")["language"], "the same limits as before keep the run")
	require.NoError(t, db.DB.Model(&models.LanguageLimit{}).Where("problem_id = ?", p.ID).Update("time_limit", 3).Error)
	_, answer = send("check", `{"examples":[]}`)
	require.Equal(t, "outdated", remarkOf(t, answer, "sample")["state"])
	require.Nil(t, remarkOf(t, answer, "time_limit"))
}

// order gives the inputs of the tests as judges read them, with the rows of subtasks.
func order(t *testing.T, p models.Problem) (list []string) {
	t.Helper()
	var rows []models.ProblemTestCase
	require.NoError(t, db.DB.Where("dataset_id = ?", p.ID).Order("`order`, id").Find(&rows).Error)
	for _, r := range rows {
		if r.Type != "C" {
			list = append(list, r.Type)
			continue
		}
		text, _ := testCaseFile(p.Code, r.InputFile)
		list = append(list, strings.TrimSpace(text))
	}
	return list
}

func TestAddExamples(t *testing.T) {
	two := `"examples":[{"input":"1","output":"1"},{"input":"8","output":"8"},{"input":"9\r\n","output":"9"},{"input":"8","output":"8"}]`

	t.Run("in front, without those that are there", func(t *testing.T) {
		p, send := setupCheck(t, "5>5", "1>1")
		status, answer := send("examples", `{`+two+`}`)
		require.Equal(t, http.StatusOK, status)
		require.EqualValues(t, 2, answer["added"])
		require.Equal(t, true, answer["judge_synced"])
		require.Equal(t, []string{"8", "9", "5", "1"}, order(t, p))
		var numbers []int
		require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", p.ID).Order("`order`").Pluck("order", &numbers).Error)
		require.Equal(t, []int{0, 1, 2, 3}, numbers)
		_, answer = send("examples", `{`+two+`}`)
		require.EqualValues(t, 0, answer["added"])
		_, answer = send("check", `{`+two+`}`)
		require.Nil(t, remarkOf(t, answer, "examples"))
	})
	t.Run("the first tests", func(t *testing.T) {
		p, send := setupCheck(t)
		require.NoError(t, os.WriteFile(filepath.Join(judgeRoot(t), "sum", "init.yml"), []byte("test_cases: []\n"), 0o644))
		status, _ := send("examples", `{`+two+`}`)
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []string{"1", "8", "9"}, order(t, p))
	})
	t.Run("into a subtask", func(t *testing.T) {
		p, send := setupCheck(t, "S", "5>5", "E", "S", "6>6", "E")
		for _, subtask := range []string{"", `,"subtask":3`} {
			status, answer := send("examples", `{`+two+subtask+`}`)
			require.Equal(t, http.StatusConflict, status)
			require.Equal(t, "subtask_needed", answer["code"])
			require.EqualValues(t, 2, answer["subtasks"])
		}
		status, _ := send("examples", `{`+two+`,"subtask":2}`)
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []string{"S", "5", "E", "S", "1", "8", "9", "6", "E"}, order(t, p))
	})
	t.Run("only the judges have the tests", func(t *testing.T) {
		_, send := setupCheck(t)
		status, answer := send("examples", `{`+two+`}`)
		require.Equal(t, http.StatusConflict, status)
		require.Equal(t, "tests_elsewhere", answer["code"])
	})
}

func judgeRoot(t *testing.T) string {
	t.Helper()
	return config.C.App.ProblemDataRoot
}
