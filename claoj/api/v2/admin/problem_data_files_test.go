package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// dataTestRouter serves the two data-file routes on their real patterns, so the
// handlers see the same catch-all param they see in production.
func dataTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	r := setupUploadTest(t)
	r.GET("/api/admin/problem/:code/data", AdminProblemData)
	r.GET("/api/admin/problem/:code/data/file/*path", AdminProblemDataFileContent)
	r.DELETE("/api/admin/problem/:code/data/file/*path", AdminProblemDataFileDelete)
	return r
}

func doDataRequest(r *gin.Engine, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// The web client and the MCP client send relative segments; the handlers must
// resolve them inside the problem directory, never through it.
func TestAdminProblemDataFile_ReadsAndDeletes(t *testing.T) {
	r := dataTestRouter(t)

	dir := filepath.Join("data", "problems", "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "checker.cpp"), []byte("int main(){}"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join("data", "problems", "P2"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join("data", "problems", "P2", "x"), []byte("other"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "testcase"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "testcase", "1.in"), []byte("1"), 0o644))

	w := doDataRequest(r, http.MethodGet, "/api/admin/problem/P1/data/file/checker.cpp")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var read struct{ Content, Encoding string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &read))
	require.Equal(t, "int main(){}", read.Content)

	for _, target := range []string{
		"/api/admin/problem/P1/data/file/../P2/x",
		"/api/admin/problem/P1/data/file/../../P2/x",
	} {
		require.NotEqual(t, http.StatusOK, doDataRequest(r, http.MethodGet, target).Code, target)
		require.NotEqual(t, http.StatusOK, doDataRequest(r, http.MethodDelete, target).Code, target)
	}
	content, err := os.ReadFile(filepath.Join("data", "problems", "P2", "x"))
	require.NoError(t, err)
	require.Equal(t, "other", string(content), "the file outside the problem is untouched")

	// A sibling problem whose code shares a prefix is not inside this one.
	require.NoError(t, os.MkdirAll(filepath.Join("data", "problems", "P10"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join("data", "problems", "P10", "x"), []byte("ten"), 0o644))
	require.NotEqual(t, http.StatusOK, doDataRequest(r, http.MethodGet, "/api/admin/problem/P1/data/file/../P10/x").Code)

	// The testcase directory has its own endpoints.
	require.Equal(t, http.StatusBadRequest,
		doDataRequest(r, http.MethodDelete, "/api/admin/problem/P1/data/file/testcase/1.in").Code)
	if _, err := os.Stat(filepath.Join(dir, "testcase", "1.in")); err != nil {
		require.NoError(t, err)
	}

	require.Equal(t, http.StatusOK,
		doDataRequest(r, http.MethodDelete, "/api/admin/problem/P1/data/file/checker.cpp").Code)
	_, err = os.Stat(filepath.Join(dir, "checker.cpp"))
	require.True(t, os.IsNotExist(err), "the file is gone: %v", err)
}

// The testcase guard has to see the path the file system will use, not the raw
// one: "." and an empty segment clean away and still name the testcase folder.
func TestAdminProblemDataFileDelete_GuardRunsOnTheCleanedPath(t *testing.T) {
	r := dataTestRouter(t)

	dir := filepath.Join("data", "problems", "P1", "testcase")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for _, name := range []string{"1.in", "2.in"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644))
	}

	for _, target := range []string{
		"/api/admin/problem/P1/data/file/testcase/1.in",
		"/api/admin/problem/P1/data/file/testcase",
		"/api/admin/problem/P1/data/file/./testcase/1.in",
		"/api/admin/problem/P1/data/file//testcase/1.in",
		"/api/admin/problem/P1/data/file/./testcase",
	} {
		w := doDataRequest(r, http.MethodDelete, target)
		require.Equal(t, http.StatusBadRequest, w.Code, "the testcase folder is guarded: %s", target)
	}
	for _, name := range []string{"1.in", "2.in"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			require.NoError(t, err, "%s is still there", name)
		}
	}

	// A normal file inside the problem folder is still deleted.
	require.NoError(t, os.WriteFile(filepath.Join("data", "problems", "P1", "checker.cpp"), []byte("x"), 0o644))
	w := doDataRequest(r, http.MethodDelete, "/api/admin/problem/P1/data/file/checker.cpp")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	if _, err := os.Stat(filepath.Join("data", "problems", "P1", "checker.cpp")); err != nil {
		require.True(t, os.IsNotExist(err), "the file is gone: %v", err)
	}
}

func TestAdminProblemData_ReturnsBatchDependencies(t *testing.T) {
	r := dataTestRouter(t)

	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "P1").First(&p).Error)
	require.NoError(t, db.DB.Create(&models.ProblemTestCase{
		DatasetID: p.ID, Order: 1, Type: "S", InputFile: "t/1.inp", OutputFile: "t/1.out",
		BatchDependencies: "1",
	}).Error)

	w := doDataRequest(r, http.MethodGet, "/api/admin/problem/P1/data")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		TestCaseCount int `json:"test_case_count"`
		TestCases     []struct {
			ID                uint   `json:"id"`
			BatchDependencies string `json:"batch_dependencies"`
		} `json:"test_cases"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, 1, body.TestCaseCount)
	require.Len(t, body.TestCases, 1)
	require.Equal(t, "1", body.TestCases[0].BatchDependencies)
}
// The problem folder itself is not a file: deleting it through this endpoint is
// refused, whatever the path cleans down to.
func TestAdminProblemDataFileDelete_RefusesTheProblemFolder(t *testing.T) {
	r := dataTestRouter(t)

	dir := filepath.Join("data", "problems", "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))

	for _, target := range []string{
		"/api/admin/problem/P1/data/file/",
		"/api/admin/problem/P1/data/file/.",
		"/api/admin/problem/P1/data/file/x/..",
	} {
		w := doDataRequest(r, http.MethodDelete, target)
		require.Equal(t, http.StatusBadRequest, w.Code, "the problem folder is not a file: %s", target)
	}
	info, err := os.Stat(dir)
	require.NoError(t, err, "the folder is still there")
	require.True(t, info.IsDir())
}
