package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Whatever makes a new problem holds it to the same rules, and says at which field
// it fails.
func TestNewProblem_Refusals(t *testing.T) {
	group := setupAdminProblemDB(t)
	t.Chdir(t.TempDir())
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = t.TempDir()
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	require.NoError(t, os.Mkdir(filepath.Join(config.C.App.ProblemDataRoot, "deleted"), 0o755))

	body := func(change obj) string {
		b := obj{"code": "fine", "name": "P", "description": "x", "points": 1, "time_limit": 1, "memory_limit": 262144, "group_id": group.ID}
		for k, v := range change {
			b[k] = v
		}
		raw, err := json.Marshal(b)
		require.NoError(t, err)
		return string(raw)
	}
	create := func(change obj) *httptest.ResponseRecorder {
		return doRequest(superRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate), http.MethodPost, "/admin/problems", body(change))
	}
	suggest := func(change obj) *httptest.ResponseRecorder {
		return doRequest(superRouter(1, http.MethodPost, "/problems/suggest", SuggestProblemCreate), http.MethodPost, "/problems/suggest", body(change))
	}
	clone := func(change obj) *httptest.ResponseRecorder {
		b := obj{"new_code": "copy", "new_name": "P"}
		for k, v := range change {
			b["new_"+k] = v
		}
		raw, _ := json.Marshal(b)
		return doRequest(superRouter(1, http.MethodPost, "/admin/problem/:code/clone", AdminProblemClone), http.MethodPost, "/admin/problem/taken/clone", string(raw))
	}
	w := create(obj{"code": "taken"})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	refused := func(w *httptest.ResponseRecorder, status int, code, field string) {
		t.Helper()
		require.Equal(t, status, w.Code, w.Body.String())
		var got map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		require.Equal(t, code, got["code"])
		require.Equal(t, field, got["field"])
		require.NotEmpty(t, got["error"])
	}
	for _, c := range []struct {
		change      obj
		status      int
		code, field string
		clones      bool
	}{
		{obj{"code": "a/b"}, 400, "code_invalid", "code", true},
		{obj{"code": "a b"}, 400, "code_invalid", "code", true},
		{obj{"code": strings.Repeat("a", 29)}, 400, "code_invalid", "code", true},
		{obj{"code": "TAKEN"}, 400, "code_taken", "code", false}, // case: see the collation of MariaDB
		{obj{"code": "deleted"}, 409, "code_files", "code", true},
		{obj{"name": strings.Repeat("ế", 101)}, 400, "name_long", "name", true},
		{obj{"points": -1}, 400, "points", "points", false},
		{obj{"time_limit": 61}, 400, "time_limit", "time_limit", false},
		{obj{"memory_limit": 1}, 400, "memory_limit", "memory_limit", false},
		{obj{"source": strings.Repeat("s", 201)}, 400, "source_long", "source", false},
		{obj{"description": " "}, 400, "statement_missing", "description", false},
	} {
		if c.code == "code_taken" {
			c.change["code"] = "taken"
		}
		refused(create(c.change), c.status, c.code, c.field)
		refused(suggest(c.change), c.status, c.code, c.field)
		if c.clones {
			refused(clone(c.change), c.status, c.code, c.field)
		}
	}
	refused(clone(obj{"code": "taken"}), 400, "code_taken", "code")
	refused(create(obj{"pdf_url": "../x"}), 400, "pdf_url", "pdf_url")
	refused(create(obj{"og_image": strings.Repeat("s", 151)}), 400, "og_image_long", "og_image")
	w = create(obj{"description": "", "pdf_later": true, "is_public": true})
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"code":"not_ready"`)
	require.Contains(t, w.Body.String(), `"missing":["statement","languages","tests"]`)
	var n int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Count(&n).Error)
	require.EqualValues(t, 1, n, "nothing stored")

	// The PDF follows, or is there.
	w = create(obj{"code": "pdf1", "description": "", "pdf_later": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	w = suggest(obj{"code": "pdf2", "description": "", "pdf_later": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	// Its files may be there first when they are managed by hand.
	w = create(obj{"code": "deleted", "is_manually_managed": true})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// A long Vietnamese name is stored whole.
	name := strings.Repeat("ế", 100)
	w = create(obj{"code": "long", "name": name})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "long").First(&p).Error)
	require.Equal(t, name, p.Name)

	// An older code against the rule does not get in the way of editing.
	require.NoError(t, db.DB.Model(&p).Update("code", "old-code").Error)
	edit := func(body string) *httptest.ResponseRecorder {
		return doRequest(superRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate), http.MethodPatch, "/admin/problem/old-code", body)
	}
	require.Equal(t, http.StatusOK, edit(`{"code":"old-code","name":"New"}`).Code)
	refused(edit(`{"code":"other-code"}`), 400, "code_invalid", "code")
	refused(edit(`{"name":"`+strings.Repeat("a", 101)+`"}`), 400, "name_long", "name")

	// Setters of an organization have lower limits.
	for body, field := range map[[2]float64]string{{11, 262144}: "time_limit", {1, 2 << 20}: "memory_limit"} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		require.False(t, limitsWithin(c, body[0], uint(body[1]), 0, 0))
		refused(w, 400, "limits_capped", field)
	}
	// What only concerns renaming, or a right.
	for err, field := range map[error]string{problem.ErrProblemJudging: "code", errPublicDenied: "is_public"} {
		require.Equal(t, field, atField(obj{}, err)["field"])
	}
}
