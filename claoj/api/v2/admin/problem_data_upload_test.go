package admin

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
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
	require.NoError(t, database.AutoMigrate(&models.Problem{}, &models.ProblemData{}))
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
	five := 5
	require.NoError(t, db.DB.Create(&models.ProblemTestCase{DatasetID: p.ID, Order: 1, Type: "C", Points: &five, InputFile: "t/1.inp", OutputFile: "t/1.out"}).Error)

	w := postForm(t, r, map[string]string{"type": "single", "input": "new in", "output": "new out"}, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"judge_synced":true`)

	var init struct {
		Archive   string `yaml:"archive"`
		Checker   string `yaml:"checker"`
		TestCases []struct {
			In, Out string
			Points  int
		} `yaml:"test_cases"`
	}
	raw, err := os.ReadFile(filepath.Join(dir, "init.yml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &init))
	require.Equal(t, "P1_v2.zip", init.Archive)
	require.Equal(t, "checker_x.py", init.Checker, "non-case keys are kept")
	require.Len(t, init.TestCases, 2)
	require.Equal(t, 5, init.TestCases[0].Points)
	require.Equal(t, 1, init.TestCases[1].Points)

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
