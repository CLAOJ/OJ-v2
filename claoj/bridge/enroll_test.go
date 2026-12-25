package bridge

import (
	"archive/tar"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterHandler(t *testing.T) {
	setupEventDB(t)
	old := config.C.App.JudgeEnrollKey
	t.Cleanup(func() { config.C.App.JudgeEnrollKey = old })
	r := gin.New()
	r.POST("/r", RegisterHandler)
	r.GET("/q", QueuesHandler)
	do := func(method, path, user, pass string) int {
		req := httptest.NewRequest(method, path, nil)
		req.SetBasicAuth(user, pass)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	register := func(user, pass string) int { return do(http.MethodPost, "/r", user, pass) }
	count := func() (n int64) {
		require.NoError(t, db.DB.Model(&models.Judge{}).Count(&n).Error)
		return
	}
	before := count()

	// Off by default, and with a key too short to be a secret.
	for _, k := range []string{"", "short"} {
		config.C.App.JudgeEnrollKey = k
		assert.Equal(t, http.StatusNotFound, register("xa-1", ""), "enroll key %q", k)
	}

	config.C.App.JudgeEnrollKey = strings.Repeat("k", 32)
	key, ok := jobs.EnrolledJudgeKey("xa-1")
	require.True(t, ok)
	assert.Equal(t, http.StatusUnauthorized, register("xa-1", "wrong"))
	assert.Equal(t, http.StatusUnauthorized, register("xa-2", key), "a key is good for one name only")
	for _, bad := range []string{"", " xa", strings.Repeat("x", 51)} {
		k, _ := jobs.EnrolledJudgeKey(bad)
		assert.Equal(t, http.StatusBadRequest, register(bad, k), "name %q", bad)
	}
	require.Equal(t, before, count(), "nothing refused may leave a row")

	assert.Equal(t, http.StatusNoContent, register("xa-1", key))
	assert.Equal(t, http.StatusNoContent, register("xa-1", key), "a restart registers again")
	require.Equal(t, before+1, count())
	require.NoError(t, db.DB.AutoMigrate(&models.Contest{}, &models.ContestJudge{}, &models.JudgeRole{}))
	assert.Equal(t, http.StatusOK, do(http.MethodGet, "/q", "xa-1", key))

	// Registering again must not undo an admin's decision.
	require.NoError(t, db.DB.Model(&models.Judge{}).Where("name = ?", "xa-1").Update("is_disabled", true).Error)
	assert.Equal(t, http.StatusNoContent, register("xa-1", key))
	assert.Equal(t, http.StatusUnauthorized, do(http.MethodGet, "/q", "xa-1", key))

	// The enroll key does not take over a judge that has its own key.
	k, _ := jobs.EnrolledJudgeKey(judgeName)
	assert.Equal(t, http.StatusConflict, register(judgeName, k))
	assert.Equal(t, http.StatusOK, do(http.MethodGet, "/q", judgeName, "secret"))
}

func TestProblemHandler(t *testing.T) {
	setupEventDB(t)
	root := t.TempDir()
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	write := func(name, body string) {
		p := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	}
	write("judge.yml", "key: secret")
	write("aplusb/init.yml", "archive: a.zip")
	write("aplusb/a.zip", "zipzip")
	write("aplusb/sub/check.cpp", "int main(){}")
	write("noinit/a.zip", "x")

	r := gin.New()
	r.GET("/p/:code", ProblemHandler)
	get := func(code, pass, etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/p/"+code, nil)
		req.SetBasicAuth(judgeName, pass)
		req.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	assert.Equal(t, http.StatusUnauthorized, get("aplusb", "wrong", "").Code)
	for _, code := range []string{"nope", "noinit", "judge.yml", "..", "%2e%2e", "..%2faplusb", "aplusb%2fsub"} {
		assert.Equal(t, http.StatusNotFound, get(code, "secret", "").Code, code)
	}

	w := get("aplusb", "secret", "")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "3", w.Header().Get("X-File-Count"))
	got := map[string]string{}
	for tr := tar.NewReader(w.Body); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		b, err := io.ReadAll(tr)
		require.NoError(t, err)
		got[h.Name] = string(b)
	}
	assert.Equal(t, map[string]string{"init.yml": "archive: a.zip", "a.zip": "zipzip", "sub/check.cpp": "int main(){}"}, got)

	etag := w.Header().Get("ETag")
	w = get("aplusb", "secret", etag)
	assert.Equal(t, http.StatusNotModified, w.Code)
	assert.Zero(t, w.Body.Len())

	// Same size, new content: only the time tells.
	write("aplusb/a.zip", "ZIPZIP")
	require.NoError(t, os.Chtimes(filepath.Join(root, "aplusb/a.zip"), time.Now(), time.Now().Add(time.Second)))
	assert.Equal(t, http.StatusOK, get("aplusb", "secret", etag).Code)
}

// The agent (CLAOJ/claoj-judge, enroll.go) must compute the same value; it has
// this test too.
func TestEnrolledJudgeKey(t *testing.T) {
	old := config.C.App.JudgeEnrollKey
	config.C.App.JudgeEnrollKey = "0123456789abcdef0123456789abcdef"
	t.Cleanup(func() { config.C.App.JudgeEnrollKey = old })
	key, ok := jobs.EnrolledJudgeKey("Vịt 1")
	require.True(t, ok)
	assert.Equal(t, "bdd4204678c7a9719f3e854ec19bef2e6e3ee1a9117782a27ec5b29f19316926", key)
}
