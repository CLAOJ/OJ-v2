package admin

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupUploadTest(t *testing.T) *gin.Engine {
	t.Chdir(t.TempDir())
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ProblemData{}))
	// v1's real judge_problemtestcase (prod SHOW COLUMNS): NOT NULL columns with
	// no default, so a column the model forgets fails here as it does on MariaDB.
	require.NoError(t, database.Exec("CREATE TABLE judge_problemtestcase (id integer PRIMARY KEY AUTOINCREMENT, `order` int NOT NULL, type varchar(1) NOT NULL, input_file varchar(100) NOT NULL, output_file varchar(100) NOT NULL, generator_args longtext NOT NULL, points int NULL, is_pretest bool NOT NULL, output_prefix int NULL, output_limit int NULL, checker varchar(10) NOT NULL, checker_args longtext NOT NULL, dataset_id int NOT NULL, batch_dependencies longtext NOT NULL)").Error)
	db.DB = database
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "P1", Name: "P1"}).Error)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/problem/:code/data", AdminProblemDataUpload)
	return r
}

// Mirrors claoj-web admin/problems/[code]/data/page.tsx handleBatchUpload.
func TestAdminProblemDataUpload_BatchMultipart(t *testing.T) {
	r := setupUploadTest(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("type", "batch")
	for i, f := range []struct{ name, data string }{{"1.in", "1 2\n"}, {"1.out", "3\n"}, {"2.in", "4 5\n"}, {"2.out", "9\n"}} {
		fw, _ := mw.CreateFormFile("file_"+string(rune('0'+i)), f.name)
		fw.Write([]byte(f.data))
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/problem/P1/data", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var n int64
	db.DB.Model(&models.ProblemTestCase{}).Count(&n)
	require.EqualValues(t, 2, n)
}

// Mirrors handleSingleUpload.
func TestAdminProblemDataUpload_SingleMultipart(t *testing.T) {
	r := setupUploadTest(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("type", "single")
	mw.WriteField("input", "1 2\n")
	mw.WriteField("output", "3\n")
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/problem/P1/data", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var n int64
	db.DB.Model(&models.ProblemTestCase{}).Count(&n)
	require.EqualValues(t, 1, n)
}

func postForm(t *testing.T, r *gin.Engine, fields map[string]string, files map[string][]byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	i := 0
	for name, data := range files {
		fw, _ := mw.CreateFormFile(fmt.Sprintf("file_%d", i), name)
		fw.Write(data)
		i++
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/problem/P1/data", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminProblemDataUpload_BatchZipThenSingleAppends(t *testing.T) {
	r := setupUploadTest(t)
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for name, data := range map[string]string{"1.in": "a", "1.out": "A", "2.in": "b", "2.out": "B", "3.in": "c", "3.out": "C"} {
		f, _ := zw.Create(name)
		f.Write([]byte(data))
	}
	zw.Close()
	w := postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"tests.zip": zbuf.Bytes()})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = postForm(t, r, map[string]string{"type": "single", "input": "d\r\ne\r\n", "output": "D"}, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var tcs []models.ProblemTestCase
	db.DB.Order("`order`").Find(&tcs)
	require.Len(t, tcs, 4)
	last := tcs[3]
	require.Equal(t, tcs[2].Order+1, last.Order)
	got, err := os.ReadFile(filepath.Join("data", "problems", "P1", "testcase", last.InputFile))
	require.NoError(t, err)
	require.Equal(t, "d\ne\n", string(got), "CRLF from the browser form is stored as LF")
	got, _ = os.ReadFile(filepath.Join("data", "problems", "P1", "testcase", tcs[1].OutputFile))
	require.Equal(t, "B", string(got))
	_, err = os.Stat(filepath.Join("data", "problems", "P1", "init.yml"))
	require.NoError(t, err)
}

func TestAdminProblemDataUpload_BatchRejectsUnpaired(t *testing.T) {
	r := setupUploadTest(t)
	w := postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"1.in": []byte("a"), "2.in": []byte("b"), "1.out": []byte("A")})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	w = postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"evil.sh": []byte("x")})
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

// A zip with no usable tests must not touch the tests already on the problem,
// on any of the upload routes.
func TestAdminProblemDataUpload_UnusableZipKeepsTests(t *testing.T) {
	makeZip := func(names ...string) []byte {
		var b bytes.Buffer
		zw := zip.NewWriter(&b)
		for _, n := range names {
			f, err := zw.Create(n)
			require.NoError(t, err)
			_, err = f.Write([]byte(n))
			require.NoError(t, err)
		}
		require.NoError(t, zw.Close())
		return b.Bytes()
	}
	polygon := makeZip("problem.xml", "tests/01", "tests/01.a")
	for name, send := range map[string]func(*testing.T, *gin.Engine) *httptest.ResponseRecorder{
		"replace": func(t *testing.T, r *gin.Engine) *httptest.ResponseRecorder {
			return postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"p.zip": polygon})
		},
		"subtask": func(t *testing.T, r *gin.Engine) *httptest.ResponseRecorder {
			return postForm(t, r, map[string]string{"type": "batch", "subtask_points": "10"}, map[string][]byte{"p.zip": polygon})
		},
		"json": func(t *testing.T, r *gin.Engine) *httptest.ResponseRecorder {
			body, err := json.Marshal(map[string]any{"checker": "standard", "grader": "standard", "zip_data": base64.StdEncoding.EncodeToString(polygon)})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/problem/P1/data", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			return w
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := setupUploadTest(t)
			w := postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"t.zip": makeZip("1.in", "1.out", "2.in", "2.out")})
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			w = send(t, r)
			require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			require.Contains(t, w.Body.String(), "Polygon")
			var n int64
			require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Count(&n).Error)
			require.EqualValues(t, 2, n)
			got, err := os.ReadFile(filepath.Join("data", "problems", "P1", "testcase", "0.in"))
			require.NoError(t, err)
			require.Equal(t, "1.in", string(got))
		})
	}
}

// Uploads must reach the judges: v1-format archive + init.yml under the
// problem data root, keeping v1 files and non-case keys like the checker.
func TestAdminProblemDataUpload_SyncsJudgeData(t *testing.T) {
	r := setupUploadTest(t)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })

	// A v1 problem: archive with a nested case, checker in init.yml, DB row.
	dir := filepath.Join(root, "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for name, data := range map[string]string{"t/1.inp": "old in", "t/1.out": "old out"} {
		f, _ := zw.Create(name)
		f.Write([]byte(data))
	}
	zw.Close()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "old.zip"), zbuf.Bytes(), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "init.yml"), []byte("archive: old.zip\nchecker: checker_x.py\ntest_cases:\n- {in: t/1.inp, out: t/1.out, points: 5}\n"), 0o644))
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "P1").First(&p).Error)
	five := 2.5
	require.NoError(t, db.DB.Create(&models.ProblemTestCase{DatasetID: p.ID, Order: 1, Type: "C", Points: &five, InputFile: "t/1.inp", OutputFile: "t/1.out"}).Error)

	w := postForm(t, r, map[string]string{"type": "single", "input": "new in", "output": "new out"}, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"judge_synced":true`)

	var init struct {
		Archive   string `yaml:"archive"`
		Checker   string `yaml:"checker"`
		TestCases []struct {
			In, Out string
			Points  float64
		} `yaml:"test_cases"`
	}
	raw, err := os.ReadFile(filepath.Join(dir, "init.yml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &init))
	require.Equal(t, "P1_v2.zip", init.Archive)
	require.Equal(t, "checker_x.py", init.Checker, "non-case keys are kept")
	require.Len(t, init.TestCases, 2)
	require.Equal(t, 2.5, init.TestCases[0].Points)
	require.Equal(t, 1.0, init.TestCases[1].Points)

	zr, err := zip.OpenReader(filepath.Join(dir, "P1_v2.zip"))
	require.NoError(t, err)
	defer zr.Close()
	got := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		got[f.Name] = string(b)
	}
	require.Equal(t, "old in", got["t/1.inp"], "v1 files carried over from the old archive")
	require.Equal(t, "new in", got[init.TestCases[1].In])
	require.Equal(t, "new out", got[init.TestCases[1].Out])

	var pd models.ProblemData
	require.NoError(t, db.DB.Where("problem_id = ?", p.ID).First(&pd).Error)
	require.Equal(t, "P1/P1_v2.zip", pd.Zipfile)
}

// A v1 problem with a batch whose files live only in the old archive; a
// subtask upload appends a second batch without reusing those names.
func TestAdminProblemDataUpload_SubtaskBatches(t *testing.T) {
	r := setupUploadTest(t)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })

	dir := filepath.Join(root, "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	for name, data := range map[string]string{"1.in": "old in", "1.out": "old out"} {
		f, _ := zw.Create(name)
		f.Write([]byte(data))
	}
	zw.Close()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "old.zip"), zbuf.Bytes(), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "init.yml"), []byte("archive: old.zip\n"), 0o644))
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "P1").First(&p).Error)
	three := 3.0
	for i, tc := range []models.ProblemTestCase{
		{Type: "S", Points: &three},
		{Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{Type: "E"},
	} {
		tc.DatasetID, tc.Order = p.ID, i+1
		require.NoError(t, db.DB.Create(&tc).Error)
	}

	w := postForm(t, r, map[string]string{"type": "batch", "subtask_points": "7.25"},
		map[string][]byte{"a.in": []byte("x"), "a.out": []byte("X"), "b.in": []byte("y"), "b.out": []byte("Y")})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"judge_synced":true`)

	var init struct {
		TestCases []struct {
			Points  float64
			Batched []struct{ In, Out string }
		} `yaml:"test_cases"`
	}
	raw, err := os.ReadFile(filepath.Join(dir, "init.yml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &init), string(raw))
	require.Len(t, init.TestCases, 2, string(raw))
	require.Equal(t, 3.0, init.TestCases[0].Points)
	require.Equal(t, "1.in", init.TestCases[0].Batched[0].In)
	require.Equal(t, 7.25, init.TestCases[1].Points)
	require.Len(t, init.TestCases[1].Batched, 2)
	require.NotEqual(t, "1.in", init.TestCases[1].Batched[0].In, "must not shadow the v1 archive's 1.in")

	zr, err := zip.OpenReader(filepath.Join(dir, "P1_v2.zip"))
	require.NoError(t, err)
	defer zr.Close()
	got := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		got[f.Name] = string(b)
	}
	require.Equal(t, "old in", got["1.in"])
	// postForm sends files in map order, so either case may come first.
	require.ElementsMatch(t, []string{"x", "y"}, []string{got[init.TestCases[1].Batched[0].In], got[init.TestCases[1].Batched[1].In]})
}

func TestAdminProblemDataUpload_RefusesBadPoints(t *testing.T) {
	r := setupUploadTest(t)
	for _, points := range []string{"0", "-1", "1000001", "NaN", "Inf", "x"} {
		w := postForm(t, r, map[string]string{"type": "batch", "subtask_points": points},
			map[string][]byte{"a.in": []byte("x"), "a.out": []byte("X")})
		require.Equal(t, http.StatusBadRequest, w.Code, points)
	}
	for _, points := range []string{"-0.5", "1000000.5"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/problem/P1/data", strings.NewReader(
			`{"test_cases":[{"order":1,"type":"C","points":`+points+`}]}`)))
		require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), "points must be")
	}
	var n int64
	require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Count(&n).Error)
	require.Zero(t, n)
}

func TestJudgeCases_BatchRules(t *testing.T) {
	two := 2.0
	rows := func(types ...string) []models.ProblemTestCase {
		var out []models.ProblemTestCase
		for _, ty := range types {
			out = append(out, models.ProblemTestCase{Type: ty, Points: &two, InputFile: "i", OutputFile: "o"})
		}
		return out
	}
	cases, err := judgeCases(rows("C", "S", "C", "C", "S", "C"))
	require.NoError(t, err, "next S and the end close a batch, as in v1")
	require.Len(t, cases, 3)
	require.Nil(t, cases[0].Batched)
	require.Len(t, cases[1].Batched, 2)
	require.Len(t, cases[2].Batched, 1)

	_, err = judgeCases(rows("E"))
	require.Error(t, err)
	_, err = judgeCases(rows("S", "E"))
	require.ErrorContains(t, err, "empty")

	deps := rows("S", "C", "E", "S", "C", "E")
	deps[3].BatchDependencies = "1"
	cases, err = judgeCases(deps)
	require.NoError(t, err)
	require.Equal(t, []int{1}, cases[1].Dependencies)
	deps[3].BatchDependencies = "2"
	_, err = judgeCases(deps)
	require.Error(t, err, "a batch can only depend on earlier ones")
}

// type=config: a custom testlib checker reaches the judge init.yml, keeping the
// case list; a grader missing its file is refused.
func TestAdminProblemDataUpload_GradingConfig(t *testing.T) {
	r := setupUploadTest(t)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })
	dir := filepath.Join(root, "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "init.yml"), []byte("archive: a.zip\ntest_cases:\n- {in: 1.in, out: 1.out, points: 1}\n"), 0o644))

	post := func(fields map[string]string, file string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		mw.WriteField("type", "config")
		for k, v := range fields {
			mw.WriteField(k, v)
		}
		if file != "" {
			fw, _ := mw.CreateFormFile("custom_checker", file)
			fw.Write([]byte("int main(){}"))
		}
		mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/problem/P1/data", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := post(map[string]string{"checker": "bridged", "checker_args": `{"type":"testlib"}`, "grader": "standard"}, "chk.cpp")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.FileExists(t, filepath.Join(dir, "chk.cpp"))
	raw, _ := os.ReadFile(filepath.Join(dir, "init.yml"))
	var init map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &init))
	require.Equal(t, "a.zip", init["archive"])
	require.Len(t, init["test_cases"], 1)
	require.Equal(t, map[string]any{"name": "bridged", "args": map[string]any{"files": "chk.cpp", "lang": "CPP17", "type": "testlib"}}, init["checker"])
	var pd models.ProblemData
	require.NoError(t, db.DB.First(&pd).Error)
	require.Equal(t, "P1/chk.cpp", pd.CustomChecker)

	// A plain checker drops the custom one from init.yml.
	require.Equal(t, http.StatusOK, post(map[string]string{"checker": "floatsabs", "checker_args": `{"precision":6}`}, "").Code)
	raw, _ = os.ReadFile(filepath.Join(dir, "init.yml"))
	init = nil
	require.NoError(t, yaml.Unmarshal(raw, &init))
	require.Equal(t, map[string]any{"name": "floatsabs", "args": map[string]any{"precision": 6}}, init["checker"])

	require.Equal(t, http.StatusBadRequest, post(map[string]string{"checker": "standard", "grader": "interactive"}, "").Code)
	require.Equal(t, http.StatusBadRequest, post(map[string]string{"checker": "nope"}, "").Code)
	require.Equal(t, http.StatusBadRequest, post(map[string]string{"checker": "standard", "checker_args": "{bad"}, "").Code)

	// An option that the judges cannot use is refused before the file is stored.
	w = post(map[string]string{"checker": "bridged", "checker_args": `{"lang":"c++17"}`}, "late.cpp")
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), `"option":"lang"`)
	require.NoFileExists(t, filepath.Join(dir, "late.cpp"))
}

// Deleting what a subtask needs takes the whole subtask, and deleting the last test
// takes the tests away from the judges too.
func TestAdminProblemDataDelete_SubtasksAndLastTest(t *testing.T) {
	r := setupUploadTest(t)
	r.DELETE("/problem/:code/data/testcase/:id", AdminProblemDataDeleteTestCase)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })
	require.NoError(t, os.MkdirAll(filepath.Join(root, "P1"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "P1", "init.yml"), []byte("checker: floats\n"), 0o644))

	rows := func() (out []models.ProblemTestCase) {
		require.NoError(t, db.DB.Order("`order`").Find(&out).Error)
		return out
	}
	types := func() (s string) {
		for _, row := range rows() {
			s += row.Type
		}
		return s
	}
	del := func(at int) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/problem/P1/data/testcase/%d", rows()[at].ID), nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), `"judge_synced":true`)
	}
	for range 3 {
		w := postForm(t, r, map[string]string{"type": "batch", "subtask_points": "5"}, map[string][]byte{"a.in": []byte("1"), "a.out": []byte("1")})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}
	require.Equal(t, "SCESCESCE", types())
	require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Where("id = ?", rows()[6].ID).Update("batch_dependencies", "1,2").Error)

	del(1) // the only test of the first subtask
	require.Equal(t, "SCESCE", types())
	require.Equal(t, "1", rows()[3].BatchDependencies, "the second subtask is now the first")
	del(2) // an end row
	require.Equal(t, "SCE", types())
	require.Empty(t, rows()[0].BatchDependencies)
	require.True(t, problemdata.HasTests("P1"))

	del(0)
	require.Empty(t, types())
	require.False(t, problemdata.HasTests("P1"))
	require.NoFileExists(t, filepath.Join(root, "P1", "P1_v2.zip"))
	raw, err := os.ReadFile(filepath.Join(root, "P1", "init.yml"))
	require.NoError(t, err)
	require.Contains(t, string(raw), "checker: floats")
}

// A change the judges could not be given stays on the page until it is passed on. Only
// a deletion may empty the judges' files.
func TestAdminProblemDataSync(t *testing.T) {
	r := setupUploadTest(t)
	r.GET("/problem/:code/data", AdminProblemData)
	r.GET("/problem/:code/data/files", AdminProblemDataFiles)
	r.GET("/problem/:code/data/file/*path", AdminProblemDataFileContent)
	r.DELETE("/problem/:code/data/file/*path", AdminProblemDataFileDelete)
	r.POST("/problem/:code/data/sync", AdminProblemDataSync)
	r.DELETE("/problem/:code/data/testcases", AdminProblemDataDeleteAllTestCases)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })
	dir := filepath.Join(root, "P1")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	do := func(method, path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/problem/P1/data"+path, nil))
		return w.Body.String()
	}
	good := []byte("archive: old.zip\ntest_cases:\n- {in: 1.in, out: 1.out, points: 1}\n")
	init := filepath.Join(dir, "init.yml")

	// Tests that only the judges know, as on the old site.
	require.NoError(t, os.WriteFile(init, good, 0o644))
	require.Contains(t, do(http.MethodPost, "/sync"), `"judge_synced":true`)
	require.Contains(t, do(http.MethodDelete, "/testcases"), `"deleted":0`)
	require.True(t, problemdata.HasTests("P1"), "nobody deleted them")

	w := postForm(t, r, map[string]string{"type": "batch"}, map[string][]byte{"a.in": []byte("1"), "a.out": []byte("1")})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, do(http.MethodGet, ""), `"judge_error":""`)

	// An init.yml that cannot be read makes passing the deletion on fail.
	require.NoError(t, os.WriteFile(init, []byte(": not yaml: ["), 0o644))
	require.Contains(t, do(http.MethodDelete, "/testcases"), `"judge_synced":false`)
	require.Contains(t, do(http.MethodGet, ""), clearPending)
	require.NotContains(t, do(http.MethodGet, "/files"), problemdata.SyncErrorFile)
	require.Contains(t, do(http.MethodGet, "/file/./.sync-error"), "invalid path")
	require.Contains(t, do(http.MethodDelete, "/file/.sync-error"), "invalid path")
	require.Contains(t, do(http.MethodPost, "/sync"), `"judge_synced":false`)

	require.NoError(t, os.WriteFile(init, good, 0o644))
	require.Contains(t, do(http.MethodPost, "/sync"), `"judge_synced":true`)
	require.False(t, problemdata.HasTests("P1"))
	require.Contains(t, do(http.MethodGet, ""), `"judge_error":""`)

	// Judge files managed by hand are never emptied.
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "P1").Update("is_manually_managed", true).Error)
	require.NoError(t, os.WriteFile(init, good, 0o644))
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "P1").First(&p).Error)
	require.NoError(t, db.DB.Create(&models.ProblemTestCase{DatasetID: p.ID, Order: 1, Type: "C", InputFile: "1.in", OutputFile: "1.out"}).Error)
	require.Contains(t, do(http.MethodDelete, "/testcases"), `"deleted":1`)
	require.True(t, problemdata.HasTests("P1"))

	// Rows that were broken before failures were recorded.
	require.NoError(t, db.DB.Create(&[]models.ProblemTestCase{{DatasetID: p.ID, Order: 1, Type: "S"}, {DatasetID: p.ID, Order: 2, Type: "E"}}).Error)
	require.Contains(t, do(http.MethodGet, ""), "batch 1 is empty")
}

func TestDeletedWith(t *testing.T) {
	for _, tc := range []struct {
		rows         string
		at, from, to int
	}{
		{"CCC", 1, 1, 2},
		{"SCCE", 1, 1, 2},
		{"SCCE", 0, 0, 4},
		{"SCCE", 3, 0, 4},
		{"SCEC", 3, 3, 4},  // after a subtask
		{"SE", 1, 0, 2},    // already empty
		{"CE", 1, 1, 2},    // an end without a start
		{"SCSCE", 1, 0, 2}, // never closed
	} {
		rows := make([]models.ProblemTestCase, len(tc.rows))
		for i, c := range tc.rows {
			rows[i].Type = string(c)
		}
		from, to := deletedWith(rows, tc.at)
		require.Equal(t, []int{tc.from, tc.to}, []int{from, to}, "%s at %d", tc.rows, tc.at)
	}
}

// A test may have an empty input or output, and a saved "" empties a file.
func TestAdminProblemData_EmptyFiles(t *testing.T) {
	r := setupUploadTest(t)
	r.PATCH("/problem/:code/data/testcase/:id", AdminProblemDataTestCaseUpdate)
	r.GET("/problem/:code/data/testcase/:id/content", AdminProblemDataTestCaseContent)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })
	require.NoError(t, os.MkdirAll(filepath.Join(root, "P1"), 0o755))

	single := func(in, out string) int {
		return postForm(t, r, map[string]string{"type": "single", "input": in, "output": out}, nil).Code
	}
	require.Equal(t, http.StatusBadRequest, single("", ""))
	require.Equal(t, http.StatusOK, single("", "1"))
	require.Equal(t, http.StatusOK, single("2", ""))
	require.Equal(t, http.StatusOK, single("\n", " "), "line breaks and spaces are content")

	content := func() string {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/problem/P1/data/testcase/1/content", nil))
		return w.Body.String()
	}
	patch := func(body string) {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/problem/P1/data/testcase/1", strings.NewReader(body)))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), `"judge_synced":true`)
	}
	patch(`{"input_data":"5"}`)
	require.Contains(t, content(), `"input_data":"5","order":1,"output_data":"1"`, "a missing field leaves the file")
	patch(`{"output_data":""}`)
	require.Contains(t, content(), `"input_data":"5","order":1,"output_data":""`)
}

func TestAdminProblemDataReorder(t *testing.T) {
	r := setupUploadTest(t)
	r.PATCH("/problem/:code/data/reorder", AdminProblemDataReorder)
	root, _ := filepath.Abs("problems")
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })
	require.NoError(t, os.MkdirAll(filepath.Join(root, "P1"), 0o755))
	for range 3 { // ids 1-3, 4-6, 7-9
		w := postForm(t, r, map[string]string{"type": "batch", "subtask_points": "5"}, map[string][]byte{"a.in": []byte("1"), "a.out": []byte("1")})
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}
	require.Equal(t, http.StatusOK, postForm(t, r, map[string]string{"type": "single", "input": "1", "output": "1"}, nil).Code) // 10
	require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Where("id = ?", 7).Update("batch_dependencies", "1").Error)

	rows := func() (out []models.ProblemTestCase) {
		require.NoError(t, db.DB.Order("`order`").Find(&out).Error)
		return out
	}
	ids := func() (out []uint) {
		for _, row := range rows() {
			out = append(out, row.ID)
		}
		return out
	}
	reorder := func(ids ...uint) *httptest.ResponseRecorder {
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = fmt.Sprintf(`{"id":%d,"order":%d}`, id, i+1)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/problem/P1/data/reorder", strings.NewReader(`{"test_cases":[`+strings.Join(parts, ",")+`]}`)))
		return w
	}

	// The second subtask goes first, and the loose test between the others.
	w := reorder(4, 5, 6, 1, 2, 3, 10, 7, 8, 9)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"judge_synced":true`)
	require.Equal(t, []uint{4, 5, 6, 1, 2, 3, 10, 7, 8, 9}, ids())
	require.Equal(t, "2", rows()[7].BatchDependencies, "the same subtask as before")
	raw, err := os.ReadFile(filepath.Join(root, "P1", "init.yml"))
	require.NoError(t, err)
	require.Contains(t, string(raw), "dependencies")

	for name, c := range map[string]struct {
		code string
		ids  []uint
	}{
		"before what it needs":  {"dependency_order", []uint{7, 8, 9, 4, 5, 6, 1, 2, 3, 10}},
		"a test left out":       {"tests_changed", []uint{4, 5, 6, 1, 2, 3, 7, 8, 9}},
		"a test that is gone":   {"tests_changed", []uint{4, 5, 6, 1, 2, 3, 99, 7, 8, 9}},
		"a test twice":          {"tests_changed", []uint{4, 5, 6, 1, 2, 3, 10, 7, 8, 9, 9}},
		"a start without tests": {"subtask_order", []uint{5, 4, 6, 1, 2, 3, 10, 7, 8, 9}},
	} {
		w := reorder(c.ids...)
		require.Equal(t, http.StatusConflict, w.Code, name)
		require.Contains(t, w.Body.String(), c.code, name)
		require.Equal(t, []uint{4, 5, 6, 1, 2, 3, 10, 7, 8, 9}, ids(), name)
	}

	// The last subtask has no end row: a loose test after it would be in it.
	require.NoError(t, db.DB.Delete(&models.ProblemTestCase{}, 9).Error)
	w = reorder(4, 5, 6, 1, 2, 3, 7, 8, 10)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Contains(t, w.Body.String(), "subtask_order")
	require.Equal(t, http.StatusOK, reorder(10, 4, 5, 6, 1, 2, 3, 7, 8).Code)
}
