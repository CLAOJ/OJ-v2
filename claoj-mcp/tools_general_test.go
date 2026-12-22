package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testDescription is a small description with one action per shape the tools
// care about.
const testDescription = `
paths:
  /api/admin/problem/{code}:
    get:
      operationId: adminProblem
      summary: Read one problem
      x-required-permission: judge.edit_own_problem
      parameters:
        - name: code
          in: path
          required: true
          description: Problem code.
        - name: expand
          in: query
          description: What else to return.
    patch:
      operationId: adminProblemUpdate
      summary: Edit one problem
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                title:
                  type: string
  /api/admin/problem/{code}/data:
    get:
      operationId: adminProblemData
    delete:
      operationId: adminProblemDataDeleteAll
  /api/admin/problem/{code}/data/chunk:
    post:
      operationId: adminProblemDataChunk
  /api/admin/problem/{code}/data/upload:
    post:
      operationId: adminProblemDataUpload
  /api/admin/problem-group/{id}:
    get:
      operationId: adminProblemGroup
    delete:
      operationId: adminProblemGroupDelete
  /api/admin/submissions:
    get:
      operationId: adminSubmissionList
      parameters:
        - name: page
          in: query
          required: true
        - name: state
          in: query
        - name: limit
          in: query
  /api/admin/user/{id}:
    patch:
      operationId: adminUserUpdate
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UserUpdate'
  /api/contest/{id}:
    delete:
      operationId: contestDelete
components:
  schemas:
    UserUpdate:
      type: object
      properties:
        display_name:
          type: string
        is_staff:
          type: boolean
`

// fakeCLAOJ records every request a tool sends and answers each one.
type fakeCLAOJ struct {
	mu       sync.Mutex
	requests []string

	bodies []string
	answer func(req *http.Request, number int) (int, string, string)
}

func (f *fakeCLAOJ) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		data, _ := io.ReadAll(req.Body)
		f.mu.Lock()
		f.requests = append(f.requests, req.Method+" "+req.URL.RequestURI())
		f.bodies = append(f.bodies, string(data))
		number := len(f.requests)
		f.mu.Unlock()

		status, contentType, body := http.StatusOK, "application/json", `{"ok":true}`
		if f.answer != nil {
			status, contentType, body = f.answer(req, number)
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

func (f *fakeCLAOJ) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeCLAOJ) log() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...)
}

func (f *fakeCLAOJ) bodiesSent() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.bodies...)
}

// connectTools puts a server over a fake CLAOJ and returns a connected session.
func connectTools(t *testing.T, description []byte, fake *fakeCLAOJ) (*mcp.ClientSession, *App) {
	t.Helper()
	api := httptest.NewServer(fake.handler())
	t.Cleanup(api.Close)

	cfg := Config{Token: testToken, BaseURL: api.URL, Dir: t.TempDir()}
	catalog, err := LoadCatalog(description)
	require.NoError(t, err)
	files, err := NewSandbox(cfg.Dir)
	require.NoError(t, err)

	app := &App{Cfg: cfg, Client: NewClient(cfg), Catalog: catalog, Files: files, Confirm: NewConfirmer()}
	serverTransports, clientTransports := mcp.NewInMemoryTransports()
	server, err := NewServer(app).Connect(context.Background(), serverTransports, nil)
	require.NoError(t, err)
	t.Cleanup(func() { server.Close() })

	session, err := mcp.NewClient(&mcp.Implementation{Name: "claoj-mcp-test"}, nil).Connect(context.Background(), clientTransports, nil)
	require.NoError(t, err)
	t.Cleanup(func() { session.Close() })
	return session, app
}

// call runs one tool and returns its text and whether it failed.
func call(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) (string, bool) {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	require.NoError(t, err)
	var texts []string
	for _, content := range result.Content {
		text, ok := content.(*mcp.TextContent)
		require.True(t, ok, "%s returned %T", name, content)
		texts = append(texts, text.Text)
	}
	return strings.Join(texts, "\n"), result.IsError
}

var confirmCodeRe = regexp.MustCompile(`confirm "([0-9a-f]+)"`)

// confirmCode reads the code out of a preview.
func confirmCode(t *testing.T, text string) string {
	t.Helper()
	match := confirmCodeRe.FindStringSubmatch(text)
	require.Len(t, match, 2, "no confirm code in: %s", text)
	return match[1]
}

func TestToolList(t *testing.T) {
	session, _ := connectTools(t, []byte(testDescription), &fakeCLAOJ{})

	tools, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	byName := map[string]*mcp.Tool{}
	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		byName[tool.Name] = tool
		names = append(names, tool.Name)
	}
	assert.ElementsMatch(t, []string{"change", "delete", "describe_action", "find_actions", "read"}, names)

	for _, name := range []string{toolRead, toolFindActions, toolDescribeAction} {
		require.NotNil(t, byName[name].Annotations, name)
		assert.True(t, byName[name].Annotations.ReadOnlyHint, "%s is read-only", name)
	}
	require.NotNil(t, byName[toolDelete].Annotations)
	require.NotNil(t, byName[toolDelete].Annotations.DestructiveHint)
	assert.True(t, *byName[toolDelete].Annotations.DestructiveHint)
	require.NotNil(t, byName[toolChange].Annotations)
	assert.False(t, byName[toolChange].Annotations.ReadOnlyHint)

	assert.Equal(t, serverInstructions, session.InitializeResult().Instructions)
}

func TestReadRefusesWrites(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)

	text, isError := call(t, session, toolRead, map[string]any{"action": "adminProblemUpdate"})
	assert.True(t, isError)
	assert.Contains(t, text, "read")
	assert.Contains(t, text, "change")
	assert.Zero(t, fake.count())
}

func TestChangeRefusesReadsAndDeletes(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)

	for _, action := range []string{"adminProblem", "adminProblemGroupDelete"} {
		text, isError := call(t, session, toolChange, map[string]any{"action": action})
		assert.True(t, isError, action)
		assert.Contains(t, text, "change")
	}
	assert.Zero(t, fake.count())
}

func TestDeleteRefusesOthers(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)

	for _, action := range []string{"adminProblem", "adminProblemUpdate"} {
		text, isError := call(t, session, toolDelete, map[string]any{"action": action})
		assert.True(t, isError, action)
		assert.Contains(t, text, "delete")
	}
	assert.Zero(t, fake.count())
}

// TestEveryActionHasOneTool checks the real description: every action belongs to
// exactly one of the three tools.
func TestEveryActionHasOneTool(t *testing.T) {
	catalog, err := LoadCatalog(bundledSpec)
	require.NoError(t, err)
	all := catalog.All()
	require.NotEmpty(t, all)

	for _, action := range all {
		accepted := make([]string, 0, 3)
		for _, tool := range []string{toolRead, toolChange, toolDelete} {
			if toolForAction(Action{Method: action.Method}) == tool {
				accepted = append(accepted, tool)
			}
		}
		assert.Len(t, accepted, 1, "%s %s (%s)", action.Method, action.Path, action.ID)
	}
}

func TestRawTestUploadRefused(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)

	for _, arguments := range []map[string]any{
		{"action": actionDataChunk, "path_params": map[string]string{"code": "A"}},
		{"action": actionDataUpload, "path_params": map[string]string{"code": "A"}, "body": map[string]any{"test_case_count": 4}},
		{"action": actionDataUpload, "path_params": map[string]string{"code": "A"}, "form": map[string]any{"type": "batch"}},
	} {
		text, isError := call(t, session, toolChange, arguments)
		assert.True(t, isError, "%v", arguments)
		assert.Contains(t, text, "upload_tests", "%v", arguments)
	}
	assert.Zero(t, fake.count(), "nothing was sent")

	text, isError := call(t, session, toolChange, map[string]any{
		"action":      actionDataUpload,
		"path_params": map[string]string{"code": "A"},
		"form":        map[string]any{"type": "config", "checker": "checker.cpp"},
	})
	assert.False(t, isError, text)
	assert.Equal(t, []string{"POST /api/admin/problem/A/data/upload"}, fake.log())
}

func TestChangeBlockedField(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)
	user := func(arguments map[string]any) map[string]any {
		arguments["action"] = "adminUserUpdate"
		arguments["path_params"] = map[string]string{"id": "7"}
		return arguments
	}

	refused := []map[string]any{
		user(map[string]any{"body": map[string]any{"is_staff": true}}),
		user(map[string]any{"body": map[string]any{"profile": map[string]any{"IS_STAFF": true}}}),
		user(map[string]any{"body": map[string]any{"email": "someone@example.com"}}),
		user(map[string]any{"form": map[string]any{"email": "someone@example.com"}}),
		user(map[string]any{"files": map[string]string{"email": "answer.txt"}}),
	}
	for _, arguments := range refused {
		text, isError := call(t, session, toolChange, arguments)
		assert.True(t, isError, "%v", arguments)
		assert.Contains(t, text, "refused", "%v", arguments)
	}
	assert.Zero(t, fake.count(), "nothing was sent")

	text, isError := call(t, session, toolChange, user(map[string]any{"body": map[string]any{"display_name": "someone"}}))
	assert.False(t, isError, text)
	assert.Equal(t, 1, fake.count())
}

func TestDeleteTwoSteps(t *testing.T) {
	fake := &fakeCLAOJ{answer: func(req *http.Request, number int) (int, string, string) {
		return http.StatusOK, "application/json", `{"id":7,"name":"group"}`
	}}
	session, _ := connectTools(t, []byte(testDescription), fake)
	remove := map[string]any{"action": "adminProblemGroupDelete", "path_params": map[string]string{"id": "7"}}

	preview, isError := call(t, session, toolDelete, remove)
	require.False(t, isError, preview)
	code := confirmCode(t, preview)
	assert.Contains(t, preview, `"id":7`)
	assert.Equal(t, []string{"GET /api/admin/problem-group/7"}, fake.log(), "the first call sends no DELETE")

	done, isError := call(t, session, toolDelete, withConfirm(remove, code))
	require.False(t, isError, done)
	assert.Equal(t, []string{"GET /api/admin/problem-group/7", "DELETE /api/admin/problem-group/7"}, fake.log())

	other := map[string]any{"action": "adminProblemGroupDelete", "path_params": map[string]string{"id": "8"}}
	otherPreview, isError := call(t, session, toolDelete, other)
	require.False(t, isError, otherPreview)
	moved, isError := call(t, session, toolDelete, withConfirm(remove, confirmCode(t, otherPreview)))
	assert.True(t, isError)
	assert.Contains(t, moved, "different request")
	assert.Equal(t, []string{"GET /api/admin/problem-group/7", "DELETE /api/admin/problem-group/7", "GET /api/admin/problem-group/8"}, fake.log(), "another request sends no DELETE")

	reused, isError := call(t, session, toolDelete, withConfirm(remove, code))
	assert.True(t, isError)
	assert.Contains(t, reused, "already used")
	assert.Equal(t, 3, fake.count(), "the DELETE went once")
}

func withConfirm(arguments map[string]any, code string) map[string]any {
	confirmed := make(map[string]any, len(arguments)+1)
	for name, value := range arguments {
		confirmed[name] = value
	}
	confirmed["confirm"] = code
	return confirmed
}

func TestDeleteWithoutPreview(t *testing.T) {
	fake := &fakeCLAOJ{answer: func(req *http.Request, number int) (int, string, string) {
		if req.Method == http.MethodGet {
			return http.StatusInternalServerError, "application/json", `{"error":"database is down"}`
		}
		return http.StatusOK, "application/json", `{"ok":true}`
	}}
	session, _ := connectTools(t, []byte(testDescription), fake)

	// No GET action on this path at all.
	preview, isError := call(t, session, toolDelete, map[string]any{"action": "contestDelete", "path_params": map[string]string{"id": "3"}})
	require.False(t, isError, preview)
	assert.Contains(t, preview, "could not be loaded")
	code := confirmCode(t, preview)
	assert.Empty(t, fake.log(), "there is no GET action to run")

	done, isError := call(t, session, toolDelete, withConfirm(map[string]any{"action": "contestDelete", "path_params": map[string]string{"id": "3"}}, code))
	require.False(t, isError, done)
	assert.Equal(t, []string{"DELETE /api/contest/3"}, fake.log())

	// A GET action that fails.
	fake.answer = func(req *http.Request, number int) (int, string, string) {
		return http.StatusInternalServerError, "application/json", `{"error":"database is down"}`
	}
	broken, isError := call(t, session, toolDelete, map[string]any{"action": "adminProblemDataDeleteAll", "path_params": map[string]string{"code": "A"}})
	require.False(t, isError, broken)
	assert.Contains(t, broken, "could not be loaded")
	assert.NotEmpty(t, confirmCode(t, broken))
}

func TestReadLargeResponse(t *testing.T) {
	big := strings.Repeat("é", 30000) // 60 000 bytes of two-byte characters
	fake := &fakeCLAOJ{answer: func(req *http.Request, number int) (int, string, string) {
		return http.StatusOK, "text/plain; charset=utf-8", big
	}}
	session, app := connectTools(t, []byte(testDescription), fake)
	read := map[string]any{"action": "adminProblem", "path_params": map[string]string{"code": "A"}}

	text, isError := call(t, session, toolRead, read)
	require.False(t, isError, text)
	assert.LessOrEqual(t, len(text), maxResultBytes)
	assert.Contains(t, text, "cut")
	assert.True(t, utf8.ValidString(text), "the cut landed inside a character")
	assert.Contains(t, text, "60000", "the notice names what was cut")

	require.NoError(t, os.MkdirAll(filepath.Join(app.Cfg.Dir, "answers"), 0o755))
	saved, isError := call(t, session, toolRead, withSaveTo(read, filepath.Join("answers", "big.txt")))
	require.False(t, isError, saved)
	data, err := os.ReadFile(filepath.Join(app.Cfg.Dir, "answers", "big.txt"))
	require.NoError(t, err)
	assert.Len(t, data, len(big), "the file holds the whole answer")
	assert.Contains(t, saved, "60000")
	assert.Contains(t, saved, "big.txt")

	again, isError := call(t, session, toolRead, withSaveTo(read, filepath.Join("answers", "big.txt")))
	assert.True(t, isError)
	assert.Contains(t, again, "already exists")

	fake.answer = func(req *http.Request, number int) (int, string, string) {
		return http.StatusOK, "application/zip", string(big)
	}
	binary, isError := call(t, session, toolRead, read)
	assert.True(t, isError)
	assert.Contains(t, binary, "save_to")
}

func withSaveTo(arguments map[string]any, saveTo string) map[string]any {
	saving := make(map[string]any, len(arguments)+1)
	for name, value := range arguments {
		saving[name] = value
	}
	saving["save_to"] = saveTo
	return saving
}

// TestTokenNeverReturned checks that no tool answer, error or preview carries the
// token, including the SDK's own text.
func TestTokenNeverReturned(t *testing.T) {
	fake := &fakeCLAOJ{answer: func(req *http.Request, number int) (int, string, string) {
		if req.Method == http.MethodGet {
			return http.StatusOK, "application/json", `{"statement":"use ` + testToken + `","header":"` + testToken + `"}`
		}
		return http.StatusBadRequest, "application/json", `{"error":"bad request from ` + testToken + `"}`
	}}
	session, _ := connectTools(t, []byte(testDescription), fake)
	remove := map[string]any{"action": "adminProblemGroupDelete", "path_params": map[string]string{"id": "7"}}

	calls := []struct {
		name      string
		arguments map[string]any
	}{
		{toolFindActions, map[string]any{"query": "problem"}},
		{toolFindActions, map[string]any{"query": "problem", "limit": testToken}},
		{toolDescribeAction, map[string]any{"action": testToken}},
		{toolRead, map[string]any{"action": "adminProblem", "path_params": map[string]string{"code": testToken}}},
		{toolRead, map[string]any{"action": "adminProblemData", "path_params": map[string]string{"code": "A"}}},
		{toolChange, map[string]any{"action": "adminProblemUpdate", "path_params": map[string]string{"code": "A"}, "body": map[string]any{"title": testToken}}},
		{toolDelete, remove},
	}
	for _, c := range calls {
		text, _ := call(t, session, c.name, c.arguments)
		assert.NotContains(t, text, testToken, "%s", c.name)
	}

	preview, isError := call(t, session, toolDelete, remove)
	require.False(t, isError, preview)
	code := confirmCode(t, preview)
	confirmed, isError := call(t, session, toolDelete, withConfirm(remove, code))
	assert.True(t, isError, "the fake CLAOJ answers 400")
	assert.NotContains(t, confirmed, testToken)
	assert.Contains(t, confirmed, "[token]", "the error message is shown with the token replaced")
}

func TestQueryValues(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)
	list := map[string]any{"action": "adminSubmissionList"}

	missing, isError := call(t, session, toolRead, list)
	assert.True(t, isError)
	assert.Contains(t, missing, `needs the query parameter "page"`)
	assert.Zero(t, fake.count())

	unknown, isError := call(t, session, toolRead, withQueryParam(list, map[string]any{"zzz": 1}))
	assert.True(t, isError)
	assert.Contains(t, unknown, "limit, page, state")
	assert.Zero(t, fake.count())

	bad, isError := call(t, session, toolRead, withQueryParam(list, map[string]any{"page": 1, "state": map[string]any{"a": 1}}))
	assert.True(t, isError)
	assert.Contains(t, bad, "the query parameter \"state\"")

	ok, isError := call(t, session, toolRead, withQueryParam(list, map[string]any{"page": 2, "state": []any{"pending", "marked"}, "limit": 1.5}))
	assert.False(t, isError, ok)
	assert.Equal(t, []string{"GET /api/admin/submissions?limit=1.5&page=2&state=pending&state=marked"}, fake.log())
}

func withQueryParam(arguments map[string]any, query map[string]any) map[string]any {
	asking := make(map[string]any, len(arguments)+1)
	for name, value := range arguments {
		asking[name] = value
	}
	asking["query"] = query
	return asking
}

func TestFilesStayInsideSandbox(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, app := connectTools(t, []byte(testDescription), fake)
	require.NoError(t, os.WriteFile(filepath.Join(app.Cfg.Dir, "checker.cpp"), []byte("int main(){}"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(app.Cfg.Dir, "deep"), 0o755))

	upload := map[string]any{
		"action":      actionDataUpload,
		"path_params": map[string]string{"code": "A"},
		"form":        map[string]any{"type": formTypeConfig},
		"files":       map[string]string{"custom_checker": "checker.cpp"},
	}
	done, isError := call(t, session, toolChange, upload)
	require.False(t, isError, done)
	assert.Contains(t, fake.bodiesSent()[0], "checker.cpp")
	assert.Contains(t, fake.bodiesSent()[0], "int main(){}")

	outside, isError := call(t, session, toolChange, withFile(upload, filepath.Join("..", "checker.cpp")))
	assert.True(t, isError)
	assert.Contains(t, outside, "outside CLAOJ_DIR")

	missingFolder, isError := call(t, session, toolChange, withFile(upload, filepath.Join("deep", "missing", "checker.cpp")))
	assert.True(t, isError, missingFolder)

	absent, isError := call(t, session, toolChange, withFile(upload, filepath.Join("absent.cpp")))
	assert.True(t, isError, absent)
	assert.Equal(t, 1, fake.count(), "only the good upload was sent")
}

func withFile(arguments map[string]any, path string) map[string]any {
	uploading := make(map[string]any, len(arguments))
	for name, value := range arguments {
		uploading[name] = value
	}
	uploading["files"] = map[string]string{"custom_checker": path}
	return uploading
}

func TestUploadFileAboveTheSizeLimit(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, app := connectTools(t, []byte(testDescription), fake)
	require.NoError(t, os.MkdirAll(filepath.Join(app.Cfg.Dir, "big"), 0o755))
	huge := filepath.Join(app.Cfg.Dir, "big", "huge.zip")
	require.NoError(t, writeFileOfSize(huge, maxUploadBytes+1))

	text, isError := call(t, session, toolChange, withFile(map[string]any{
		"action":      actionDataUpload,
		"path_params": map[string]string{"code": "A"},
		"form":        map[string]any{"type": formTypeConfig},
	}, huge))
	assert.True(t, isError)
	assert.Contains(t, text, "100 MB")
	assert.Zero(t, fake.count())
}

// writeFileOfSize makes a file of exactly n bytes without writing n bytes.
func writeFileOfSize(path string, n int64) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := file.Truncate(n); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func TestDescribeActionListsTheToolAndTheSchema(t *testing.T) {
	fake := &fakeCLAOJ{}
	session, _ := connectTools(t, []byte(testDescription), fake)

	text, isError := call(t, session, toolDescribeAction, map[string]any{"action": "adminProblemUpdate"})
	require.False(t, isError, text)
	assert.Contains(t, text, "runs with: change")
	assert.Contains(t, text, "PATCH /api/admin/problem/{code}")
	assert.Contains(t, text, "title")

	user, isError := call(t, session, toolDescribeAction, map[string]any{"action": "adminUserUpdate"})
	require.False(t, isError, user)
	assert.Contains(t, user, "runs with: change")
	assert.Contains(t, user, "display_name")
	assert.Contains(t, user, "is_staff")
	assert.NotContains(t, user, "$ref")

	unknown, isError := call(t, session, toolDescribeAction, map[string]any{"action": "noSuchAction"})
	assert.True(t, isError)
	assert.Contains(t, unknown, "find_actions")
	assert.Zero(t, fake.count())
}
