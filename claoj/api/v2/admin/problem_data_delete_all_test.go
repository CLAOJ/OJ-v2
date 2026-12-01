package admin

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestAdminProblemDataDeleteAllTestCases(t *testing.T) {
	r := setupUploadTest(t)
	r.DELETE("/problem/:code/data/testcases", AdminProblemDataDeleteAllTestCases)

	var p1 models.Problem
	require.NoError(t, db.DB.Where("code = ?", "P1").First(&p1).Error)
	other := models.Problem{Code: "P2", Name: "P2"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)

	dir := filepath.Join("data", "problems", "P1", "testcase")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for _, f := range []string{"1.in", "1.out", "2.in", "2.out", "checker.cpp"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644))
	}
	ins := "INSERT INTO judge_problemtestcase (`order`, type, input_file, output_file, generator_args, is_pretest, checker, checker_args, dataset_id, batch_dependencies) VALUES (?, 'C', ?, ?, '', 0, '', '', ?, '')"
	require.NoError(t, db.DB.Exec(ins, 1, "1.in", "1.out", p1.ID).Error)
	require.NoError(t, db.DB.Exec(ins, 2, "2.in", "2.out", p1.ID).Error)
	require.NoError(t, db.DB.Exec(ins, 1, "a.in", "a.out", other.ID).Error)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/problem/P1/data/testcases", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"deleted":2`)

	var n int64
	db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", p1.ID).Count(&n)
	require.Zero(t, n)
	db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", other.ID).Count(&n)
	require.EqualValues(t, 1, n, "other problems keep their cases")
	for _, f := range []string{"1.in", "1.out", "2.in", "2.out"} {
		require.NoFileExists(t, filepath.Join(dir, f))
	}
	require.FileExists(t, filepath.Join(dir, "checker.cpp"), "non-case files stay")

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/problem/NOPE/data/testcases", nil))
	require.Equal(t, http.StatusNotFound, w.Code)
}
