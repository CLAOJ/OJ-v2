package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSubmission is one submission a check_solutions run creates on the fake
// site: the answer its polling gives once it is judged.
type fakeSubmission struct {
	id         uint // filled in by the site
	language   string
	status     string // the status it ends in: D, CE, IE or AB
	result     *string
	compileLog string
	cases      []fakeCase
	// finishOnPoll is the number of polls before the answer carries a verdict.
	// Zero means it never finishes.
	finishOnPoll int
}

// fakeCase is one test case of a submission, in the shape
// claoj/api/v2/submission.go sends it.
type fakeCase struct {
	Number   int
	Status   string
	Time     *float64
	Points   *float64
	Total    *float64
	Feedback string
}

// solutionSite is a fake CLAOJ that answers the two endpoints check_solutions
// uses, in the real JSON shapes. Every problem read goes to the same
// problemSite the upload tests use.
type solutionSite struct {
	mu       sync.Mutex
	problem  *problemSite
	requests []string
	created  []fakeSubmission
	polled   map[uint]int
	sources  []string

	// submissions are the submissions the next submits create, in order: their
	// verdicts and cases. An answer with no submission_id creates none.
	submissions []fakeSubmission
	// submitAnswer overrides the answer of one submit, given the number of
	// submissions made so far and the request body.
	submitAnswer func(number int, body map[string]any) (int, string)
	// pollAnswer overrides the answer of one poll, given the id and the attempt.
	pollAnswer func(id uint, attempt int) (int, string)
	// dropFirstSubmit closes the connection instead of answering the first submit,
	// the way a dropped connection does.
	dropFirstSubmit bool
	dropped         bool // the first submit was dropped already
	// hook runs before every request, so a test can cancel or record.
	hook func(method, path string)
}

func newSolutionSite(rows []Row, timeLimit float64) *solutionSite {
	return &solutionSite{
		problem: &problemSite{rows: rows, timeLimit: timeLimit, isPublic: false},
		polled:  map[uint]int{},
	}
}

// made returns the submissions the run created, in order.
func (s *solutionSite) made() []fakeSubmission {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]fakeSubmission(nil), s.created...)
}

// submits counts the POST /api/problem/.../submit requests.
func (s *solutionSite) submits() int { return s.count("POST /api/problem/") }

// polls counts the GET /api/submission/... requests.
func (s *solutionSite) polls() int { return s.count("GET /api/submission/") }

func (s *solutionSite) count(prefix string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, request := range s.requests {
		if strings.HasPrefix(request, prefix) {
			count++
		}
	}
	return count
}

// sourcesSent returns the source text every submit carried, in order.
func (s *solutionSite) sourcesSent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.sources...)
}

// order returns every request in order.
func (s *solutionSite) order() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

func (s *solutionSite) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, req.Method+" "+req.URL.RequestURI())
		number := len(s.created)
		s.mu.Unlock()
		if s.hook != nil {
			s.hook(req.Method, req.URL.Path)
		}
		switch {
		case strings.HasPrefix(req.URL.Path, "/api/problem/"):
			s.submitRequest(w, req, number)
		case strings.HasPrefix(req.URL.Path, "/api/submission/"):
			s.submissionRequest(w, req)
		default:
			s.problem.handler()(w, req)
		}
	}
}

// submitRequest answers POST /api/problem/{code}/submit the way claoj's Submit
// handler does: 200 with a submission_id, or the answer a test asked for. An
// answer that carries a submission_id created a submission, so the site keeps
// one to answer polls with.
func (s *solutionSite) submitRequest(w http.ResponseWriter, req *http.Request, number int) {
	var body map[string]any
	_ = json.NewDecoder(req.Body).Decode(&body)
	language, _ := body["language"].(string)
	source, _ := body["source"].(string)

	if s.dropFirstSubmit && number == 0 && !s.dropped {
		s.dropped = true
		// A dropped connection: no answer at all, so the write may or may not
		// have gone through.
		if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
			conn.Close()
			return
		}
	}

	s.mu.Lock()
	s.sources = append(s.sources, source)
	s.mu.Unlock()

	status, text := http.StatusOK, fmt.Sprintf(`{"message":"submitted successfully","submission_id":%d}`, number+1)
	if s.submitAnswer != nil {
		status, text = s.submitAnswer(number, body)
	}
	if id, ok := submissionID([]byte(text)); ok {
		stub := fakeSubmission{id: id, language: language, status: "D", result: ptrString("AC"), finishOnPoll: 1}
		if number < len(s.submissions) {
			stub = s.submissions[number]
			stub.id = id
		}
		s.mu.Lock()
		s.created = append(s.created, stub)
		s.mu.Unlock()
	}
	respond(w, status, "application/json", text)
}

// submissionRequest answers GET /api/submission/{id}.
func (s *solutionSite) submissionRequest(w http.ResponseWriter, req *http.Request) {
	id, err := parseSubmissionID(req.URL.Path)
	if err != nil {
		respond(w, http.StatusBadRequest, "application/json", `{"error":"invalid submission id"}`)
		return
	}

	s.mu.Lock()
	attempt := s.polled[id] + 1
	s.polled[id] = attempt
	stub, known := fakeSubmission{}, false
	for _, candidate := range s.created {
		if candidate.id == id {
			stub, known = candidate, true
		}
	}
	s.mu.Unlock()

	if s.pollAnswer != nil {
		status, text := s.pollAnswer(id, attempt)
		respond(w, status, "application/json", text)
		return
	}
	if !known {
		respond(w, http.StatusNotFound, "application/json", `{"error":"submission not found"}`)
		return
	}
	if stub.finishOnPoll != 0 && attempt < stub.finishOnPoll {
		respond(w, http.StatusOK, "application/json",
			fmt.Sprintf(`{"id":%d,"status":"P","result":"QU","test_cases":[]}`, id))
		return
	}
	respond(w, http.StatusOK, "application/json", string(jsonOf(s.detail(stub))))
}

// detail is the submission answer in the JSON shape of
// claoj/api/v2/submission.go's SubmissionDetail.
func (s *solutionSite) detail(sub fakeSubmission) map[string]any {
	cases := make([]map[string]any, 0, len(sub.cases))
	for _, testCase := range sub.cases {
		cases = append(cases, map[string]any{
			"case": testCase.Number, "status": testCase.Status, "time": testCase.Time,
			"memory": 4096.0, "points": testCase.Points, "total": testCase.Total,
			"feedback": testCase.Feedback,
		})
	}
	return map[string]any{
		"id": sub.id, "error": sub.compileLog, "problem": "A", "problem_name": "a problem",
		"problem_points": 100, "user": "setter", "date": time.Now(), "language": sub.language,
		"status": sub.status, "result": sub.result, "points": 100.0, "time": 0.94,
		"memory": 4096.0, "source": "", "case_points": 20.0, "case_total": 30.0,
		"test_cases": cases, "can_view_testcases": true,
		"judged_on": "Vịt Toàn Năng", "event_channel": "sub_0123abcd",
	}
}

func parseSubmissionID(path string) (uint, error) {
	rest, ok := strings.CutPrefix(path, "/api/submission/")
	if !ok || rest == "" {
		return 0, fmt.Errorf("not a submission path: %s", path)
	}
	id := uint(0)
	for _, digit := range rest {
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("not a submission id: %s", rest)
		}
		id = id*10 + uint(digit-'0')
	}
	if id == 0 {
		return 0, fmt.Errorf("not a submission id: %s", rest)
	}
	return id, nil
}

// solutionFixture is a connected server over a fake CLAOJ with one problem.
type solutionFixture struct {
	session *mcp.ClientSession
	app     *App
	site    *solutionSite
	root    string
}

// newFixture connects the tools to a fake CLAOJ whose problem has the given rows,
// and shortens the poll and the judge timeout so a test runs quickly.
func newFixture(t *testing.T, rows []Row) *solutionFixture {
	t.Helper()
	return newFixtureWith(t, rows, nil)
}

func newFixtureWith(t *testing.T, rows []Row, options *mcp.ClientOptions) *solutionFixture {
	t.Helper()
	site := newSolutionSite(rows, 1)
	fakeAPI := httptest.NewServer(site.handler())
	t.Cleanup(fakeAPI.Close)

	cfg := Config{Token: testToken, BaseURL: fakeAPI.URL, Dir: t.TempDir()}
	catalog, err := LoadCatalog([]byte(testDescription))
	require.NoError(t, err)
	files, err := NewSandbox(cfg.Dir)
	require.NoError(t, err)

	app := &App{Cfg: cfg, Client: NewClient(cfg), Catalog: catalog, Files: files, Confirm: NewConfirmer(),
		Poll: time.Millisecond, JudgeTimeout: 100 * time.Millisecond}
	serverTransports, clientTransports := mcp.NewInMemoryTransports()
	server, err := NewServer(app).Connect(context.Background(), serverTransports, nil)
	require.NoError(t, err)
	t.Cleanup(func() { server.Close() })

	session, err := mcp.NewClient(&mcp.Implementation{Name: "claoj-mcp-test"}, options).Connect(context.Background(), clientTransports, nil)
	require.NoError(t, err)
	t.Cleanup(func() { session.Close() })
	return &solutionFixture{session: session, app: app, site: site, root: files.root}
}

// solution writes one solution file inside CLAOJ_DIR and returns its path.
func (f *solutionFixture) solution(t *testing.T, name, content string) string {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(f.root, name), []byte(content), 0o644))
	return name
}

// run calls check_solutions with the given problem and solutions.
func (f *solutionFixture) run(t *testing.T, problem string, solutions []solutionInput) (string, bool) {
	t.Helper()
	return call(t, f.session, toolCheckSolutions, map[string]any{"problem": problem, "solutions": solutions})
}

func ptrString(s string) *string  { return &s }
func ptrFloat(f float64) *float64 { return &f }

// acceptedCases is the normal answer of a submission: every case accepted, each
// taking the given time.
func acceptedCases(times ...float64) []fakeCase {
	cases := make([]fakeCase, 0, len(times))
	for i, took := range times {
		cases = append(cases, fakeCase{Number: i + 1, Status: "AC", Time: ptrFloat(took), Points: ptrFloat(10), Total: ptrFloat(10)})
	}
	return cases
}

func TestCheckSolutionsReportsAMatch(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.84, 0.1)},
	}
	path := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "ac"}})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — AC — matches")
	assert.Contains(t, text, "passed: 2 of 2 tests")
	assert.Contains(t, text, "slowest test: 0.84 s of the 1 s time limit")
	assert.Contains(t, text, "the limit may differ for some languages")
	// Expected AC and above half of the limit: the note has to be there.
	assert.Contains(t, text, "above half of the limit")
}

func TestCheckSolutionsNamesTheFailedTest(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("WA"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(10), Total: ptrFloat(10)},
			{Number: 2, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(10), Total: ptrFloat(10)},
			{Number: 3, Status: "WA", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(10), Feedback: "wrong on test 3"},
		}},
	}
	path := fixture.solution(t, "wrong.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "WA"}})
	require.False(t, isError)
	assert.Contains(t, text, "matches")
	// The third C row of the rows is the third case of the first subtask.
	assert.Contains(t, text, "subtask 1, case 3")
	assert.Contains(t, text, "3.in")
	assert.Contains(t, text, "wrong on test 3")
}

func TestCheckSolutionsListsWhatNoTestCaught(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01, 0.01)},
		{status: "D", result: ptrString("TLE"), finishOnPoll: 1, cases: acceptedCases(1.4)},
	}
	wrong := fixture.solution(t, "wrong.go", "package main\n")
	slow := fixture.solution(t, "slow.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: wrong, Language: "GO", Expect: "WA"},
		{Path: slow, Language: "GO", Expect: "TLE"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "Not caught by any test:")
	assert.Contains(t, text, "wrong.go: expected WA and got AC")
	// Expected TLE and got TLE is a match. A WA that got TLE would be a
	// mismatch and not uncaught, so only wrong.go is listed.
	assert.Contains(t, text, "slow.go (GO, expected TLE): submission 2 — TLE — matches")
	assert.NotContains(t, text, "slow.go: expected")
}

func TestCheckSolutionsReportsSkippedTests(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("SC"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(10), Total: ptrFloat(10)},
			{Number: 2, Status: "SC", Time: ptrFloat(0), Points: ptrFloat(0), Total: ptrFloat(10)},
			{Number: 3, Status: "SC", Time: ptrFloat(0), Points: ptrFloat(0), Total: ptrFloat(10)},
		}},
	}
	path := fixture.solution(t, "wrong.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "passed: 1 of 3 tests")
	assert.Contains(t, text, "skipped: 2 tests")
	assert.Contains(t, text, "subtask 1, case 2")
}

func TestCheckSolutionsComparesCompileError(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	log := strings.Repeat("main.go:3: undefined symbol\n", 200) // far above 2 KB
	fixture.site.submissions = []fakeSubmission{
		{status: "CE", result: ptrString("CE"), finishOnPoll: 1, compileLog: log},
	}
	path := fixture.solution(t, "broken.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "CE"}})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — CE — matches")
	assert.Contains(t, text, "main.go:3: undefined symbol")
	assert.Contains(t, text, "compile log")
	// The log is cut to 2 KB and says so, so the whole answer stays small.
	assert.Less(t, len(text), maxCompileLogBytes+2000)
	assert.Contains(t, text, "cut")
}

func TestCheckSolutionsNeverMatchesInternalErrorOrAbort(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "IE", result: ptrString("AC"), finishOnPoll: 1},
		{status: "AB", result: ptrString("AC"), finishOnPoll: 1},
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — IE — not judged")
	assert.Contains(t, text, "submission 2 — AB — not judged")
	assert.Contains(t, text, "0 matched")
	assert.NotContains(t, text, "matches")
}

func TestCheckSolutionsSubmitsOneSolutionAtATime(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 2, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "2 matched")

	// The second submit comes only after the first submission finished.
	order := fixture.site.order()
	secondSubmit, lastPoll := 0, 0
	for i, request := range order {
		if strings.HasPrefix(request, "POST /api/problem/") {
			secondSubmit = i
		}
		if strings.HasPrefix(request, "GET /api/submission/1") {
			lastPoll = i
		}
	}
	require.Positive(t, secondSubmit)
	assert.Less(t, lastPoll, secondSubmit, "the second submit waits for the first verdict")
	ids := []uint{}
	for _, submission := range fixture.site.made() {
		ids = append(ids, submission.id)
	}
	assert.Equal(t, []uint{1, 2}, ids)
}

func TestCheckSolutionsWaitsOutATooManySubmissions(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	try := 0
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		if try == 0 {
			try++
			return http.StatusTooManyRequests, `{"error":"you have too many submissions waiting to be judged"}`
		}
		return 200, `{"message":"submitted successfully","submission_id":1}`
	}
	path := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — AC — matches")
	assert.Equal(t, 2, fixture.site.submits(), "the 429 was retried and nothing else was sent")
}

func TestCheckSolutionsReportsOneRefusedSolution(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	try := 0
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		try++
		if try == 1 {
			return http.StatusForbidden, `{"error":"this language is not allowed for this problem"}`
		}
		return 200, `{"message":"submitted successfully","submission_id":1}`
	}
	refused := fixture.solution(t, "py3.go", "print(1)\n")
	accepted := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: refused, Language: "PY3", Expect: "AC"},
		{Path: accepted, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "this language is not allowed for this problem")
	assert.Contains(t, text, "not submitted")
	assert.Contains(t, text, "submission 1 — AC — matches")
	assert.Equal(t, 2, fixture.site.submits())
}

func TestCheckSolutionsKeepsTheIDOfAFailedSubmit(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		// The submission was created, but the judge task could not be queued.
		return http.StatusInternalServerError, `{"error":"submission saved but failed to enqueue judge task","submission_id":7}`
	}
	path := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "submission 7")
	assert.Contains(t, text, "matches")
	assert.Equal(t, 1, fixture.site.submits(), "the submission was not sent again")
	assert.Positive(t, fixture.site.polls(), "the submission that was created is still polled")
}

func TestCheckSolutionsStopsOnTimeoutAndKeepsTheIDs(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.app.JudgeTimeout = 20 * time.Millisecond
	fixture.site.submissions = []fakeSubmission{
		{status: "P", result: nil, finishOnPoll: 0}, // never finishes
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	first := fixture.solution(t, "slow.go", "package main\n")
	second := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — still waiting")
	assert.Contains(t, text, "20ms")
	assert.Contains(t, text, "ac.go")
	assert.Contains(t, text, "not submitted")
	assert.Equal(t, 1, fixture.site.submits(), "nothing more is submitted after the timeout")
}

func TestCheckSolutionsStopsWhenTheCallIsCancelled(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "P", result: nil, finishOnPoll: 0},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	ctx, cancel := context.WithCancel(context.Background())
	polls := 0
	fixture.site.hook = func(method, path string) {
		if strings.HasPrefix(path, "/api/submission/") {
			polls++
			if polls == 1 {
				cancel()
			}
		}
	}
	first := fixture.solution(t, "slow.go", "package main\n")
	second := fixture.solution(t, "ac.go", "package main\n")

	result, _, err := fixture.app.checkSolutions(ctx, &mcp.CallToolRequest{}, checkSolutionsInput{
		Problem: "A",
		Solutions: []solutionInput{
			{Path: first, Language: "GO", Expect: "AC"},
			{Path: second, Language: "GO", Expect: "AC"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	text := result.Content[0].(*mcp.TextContent).Text
	assert.Contains(t, text, "cancelled")
	assert.Contains(t, text, "not submitted")
	assert.Equal(t, 1, fixture.site.submits())
}

func TestCheckSolutionsNeverResubmitsADroppedWrite(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	fixture.site.dropFirstSubmit = true
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "unclear")
	assert.Contains(t, text, "look at your submissions")
	assert.Contains(t, text, "submission 1 — AC — matches")
	assert.Equal(t, 2, fixture.site.submits(), "the dropped submit was not sent again")
}

func TestCheckSolutionsStopsOnUnauthorized(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		return http.StatusUnauthorized, `{"error":"unauthorized"}`
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "unauthorized")
	assert.Contains(t, text, "not submitted")
	assert.Equal(t, 1, fixture.site.submits(), "every later submit would fail too")
}

func TestCheckSolutionsChecksEveryPathBeforeSubmitting(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	good := fixture.solution(t, "ac.go", "package main\n")

	for _, bad := range []solutionInput{
		{Path: "outside/ac.go", Language: "GO", Expect: "AC"},
		{Path: "missing.go", Language: "GO", Expect: "AC"},
		{Path: "notes.txt", Language: "GO", Expect: "AC"}, // not written by the test: does not exist either
		{Path: good, Language: "", Expect: "AC"},
		{Path: good, Language: "GO", Expect: "maybe"},
		{Path: good, Language: "GO", Expect: ""},
		{Path: good, Language: "GO", Expect: "A C"},
	} {
		text, isError := fixture.run(t, "A", []solutionInput{{Path: good, Language: "GO", Expect: "AC"}, bad})
		assert.True(t, isError, "%v was accepted", bad)
		assert.NotEmpty(t, text)
	}
	assert.Zero(t, fixture.site.submits(), "nothing was submitted")
}

func TestCheckSolutionsSendsTheSourceUnchanged(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	source := "package main\r\n// vi: set ft=go\r\nfunc main() {}\r\n"
	path := fixture.solution(t, "ac.go", source)

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "matches")
	assert.Equal(t, []string{source}, fixture.site.sourcesSent())
}

func TestCheckSolutionsRefusesAProblemWithNoTests(t *testing.T) {
	plain := newFixture(t, nil)
	path := plain.solution(t, "ac.go", "package main\n")

	text, isError := plain.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	assert.True(t, isError)
	assert.Contains(t, text, "no test rows")
	assert.Zero(t, plain.site.submits())

	// A hand-managed problem may be checked anyway: its tests were set up by hand.
	hand := newFixture(t, nil)
	hand.site.problem.rows = nil
	hand.site.problem.manuallyManaged = true
	hand.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	path = hand.solution(t, "ac.go", "package main\n")
	text, isError = hand.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "matches")
}

func TestCheckSolutionsWarnsOnNoTestCases(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1}, // no test cases at all
	}
	path := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	// AC on no tests proves nothing, so it is not a match and not counted as one.
	assert.Contains(t, text, "0 matched")
	assert.Contains(t, text, "1 not judged")
	assert.Contains(t, text, "not judged: CLAOJ judged it with no test cases")
	assert.Contains(t, text, "AC proves nothing")
	assert.NotContains(t, text, "matches")
	assert.NotContains(t, text, "Not caught by any test")
}

func TestCheckSolutionsNamesTestsOfAPretestProblem(t *testing.T) {
	rows := []Row{
		{ID: 1, Order: 1, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{ID: 2, Order: 2, Type: "C", IsPretest: true, InputFile: "2.in", OutputFile: "2.out"},
		{ID: 3, Order: 3, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
	}
	fixture := newFixture(t, rows)
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("WA"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(1), Total: ptrFloat(1)},
			{Number: 2, Status: "WA", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(1)},
		}},
	}
	path := fixture.solution(t, "wrong.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "WA"}})
	require.False(t, isError)
	assert.Contains(t, text, "test 2")
	assert.NotContains(t, text, "subtask 1, case 2")
	assert.Contains(t, text, "pretest")
}

func TestCheckSolutionsRefusesTooManySolutions(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	paths := make([]solutionInput, 0, maxSolutionsPerCall+1)
	for i := range maxSolutionsPerCall + 1 {
		paths = append(paths, solutionInput{Path: fmt.Sprintf("ac%d.go", i), Language: "GO", Expect: "AC"})
	}
	text, isError := fixture.run(t, "A", paths)
	assert.True(t, isError)
	assert.Contains(t, text, "20")
	assert.Zero(t, fixture.site.submits())
}

func TestCheckSolutionsRefusesBadCodes(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	path := fixture.solution(t, "ac.go", "package main\n")
	for _, code := range []string{"", ".", "..", "a/b"} {
		text, isError := fixture.run(t, code, []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
		assert.True(t, isError, "code %q was accepted", code)
		assert.NotEmpty(t, text)
	}
	assert.Zero(t, fixture.site.submits())
}

func TestCheckSolutionsReportsProgress(t *testing.T) {
	var progress []float64
	options := &mcp.ClientOptions{ProgressNotificationHandler: func(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
		progress = append(progress, req.Params.Progress)
	}}
	fixture := newFixtureWith(t, solutionRows(), options)
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	fixture.solution(t, "one.go", "package main\n")
	fixture.solution(t, "two.go", "package main\n")

	params := &mcp.CallToolParams{
		Name: toolCheckSolutions,
		Arguments: map[string]any{
			"problem":   "A",
			"solutions": []map[string]string{{"path": "one.go", "language": "GO", "expect": "AC"}, {"path": "two.go", "language": "GO", "expect": "AC"}},
		},
	}
	params.SetProgressToken("solve")
	result, err := fixture.session.CallTool(context.Background(), params)
	require.NoError(t, err)
	require.False(t, result.IsError)
	assert.Equal(t, []float64{1, 2}, progress, "one notification per finished solution")
}

func TestCheckSolutionsNeverResubmitsAGatewayError(t *testing.T) {
	for _, status := range []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, 524} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			fixture := newFixture(t, solutionRows())
			fixture.site.submissions = []fakeSubmission{
				{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
			}
			fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
				// The POST may have reached the server; the answer is the proxy's own.
				return status, `{"error":"upstream response timed out"}`
			}
			first := fixture.solution(t, "one.go", "package main\n")
			second := fixture.solution(t, "two.go", "package main\n")

			text, isError := fixture.run(t, "A", []solutionInput{
				{Path: first, Language: "GO", Expect: "AC"},
				{Path: second, Language: "GO", Expect: "AC"},
			})
			require.False(t, isError)
			assert.Contains(t, text, "unclear")
			assert.Contains(t, text, "look at your submissions")
			assert.NotContains(t, text, "not submitted: CLAOJ answered")
			assert.Equal(t, 2, fixture.site.submits(), "one POST per solution: nothing was sent again")
		})
	}
}

func TestCheckSolutionsStopsWhenCancelledDuringASubmit(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	ctx, cancel := context.WithCancel(context.Background())
	fixture.site.hook = func(method, path string) {
		if strings.HasPrefix(path, "/api/problem/") {
			cancel()
		}
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	result, _, err := fixture.app.checkSolutions(ctx, &mcp.CallToolRequest{}, checkSolutionsInput{
		Problem: "A",
		Solutions: []solutionInput{
			{Path: first, Language: "GO", Expect: "AC"},
			{Path: second, Language: "GO", Expect: "AC"},
		},
	})
	require.NoError(t, err)
	text := result.Content[0].(*mcp.TextContent).Text
	assert.Contains(t, text, "cancelled")
	assert.Contains(t, text, "not submitted")
	assert.Contains(t, text, "two.go")
	assert.Equal(t, 1, fixture.site.submits())
}

func TestCheckSolutionsStopsWhenCancelledWhileWaitingForTheQueue(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	ctx, cancel := context.WithCancel(context.Background())
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		cancel() // the queue is full, and the call ends while it is waited out
		return http.StatusTooManyRequests, `{"error":"you have too many submissions waiting to be judged"}`
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	result, _, err := fixture.app.checkSolutions(ctx, &mcp.CallToolRequest{}, checkSolutionsInput{
		Problem: "A",
		Solutions: []solutionInput{
			{Path: first, Language: "GO", Expect: "AC"},
			{Path: second, Language: "GO", Expect: "AC"},
		},
	})
	require.NoError(t, err)
	text := result.Content[0].(*mcp.TextContent).Text
	assert.Contains(t, text, "cancelled")
	assert.NotContains(t, text, "still waiting after")
	assert.Contains(t, text, "two.go")
	assert.Equal(t, 1, fixture.site.submits())
}

func TestCheckSolutionsStopsOnUnauthorizedWhilePolling(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	fixture.site.pollAnswer = func(id uint, attempt int) (int, string) {
		return http.StatusUnauthorized, `{"error":"unauthorized"}`
	}
	first := fixture.solution(t, "one.go", "package main\n")
	second := fixture.solution(t, "two.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — not read: CLAOJ answered 401")
	assert.Contains(t, text, "not submitted")
	assert.Contains(t, text, "two.go")
	assert.Equal(t, 1, fixture.site.polls(), "the waiting stops at once")
	assert.Equal(t, 1, fixture.site.submits())
}

func TestCheckSolutionsNamesTestsOfAPretestBatch(t *testing.T) {
	rows := []Row{
		{ID: 1, Order: 1, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{ID: 2, Order: 2, Type: "S", Points: ptrInt(10), IsPretest: true},
		{ID: 3, Order: 3, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
		{ID: 4, Order: 4, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
		{ID: 5, Order: 5, Type: "E"},
	}
	fixture := newFixture(t, rows)
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("WA"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(1), Total: ptrFloat(1)},
			{Number: 2, Status: "WA", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(10)},
		}},
	}
	path := fixture.solution(t, "wrong.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "WA"}})
	require.False(t, isError)
	assert.Contains(t, text, "test 2")
	assert.NotContains(t, text, "subtask 2, case 1")
	assert.Contains(t, text, "pretest")
}

func TestCheckSolutionsStopsWhenTheQueueStaysFull(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.app.JudgeTimeout = 20 * time.Millisecond
	fixture.site.submitAnswer = func(number int, body map[string]any) (int, string) {
		return http.StatusTooManyRequests, `{"error":"you have too many submissions waiting to be judged"}`
	}
	first := fixture.solution(t, "one.go", "one\n")
	second := fixture.solution(t, "two.go", "two\n")

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "Stopped: the wait for one solution ran out (20ms)")
	assert.Contains(t, text, "the queue stayed full until the deadline")
	assert.Contains(t, text, "two.go")
	assert.Contains(t, text, "not submitted")
	// Only the first solution was submitted; the extra POSTs are its own 429 waits.
	sent := fixture.site.sourcesSent()
	require.NotEmpty(t, sent)
	for _, source := range sent {
		assert.Equal(t, "one\n", source)
	}
}

func TestCheckSolutionsToolIsNotReadOnlyAndNotDestructive(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	tools, err := fixture.session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	var tool *mcp.Tool
	for _, candidate := range tools.Tools {
		if candidate.Name == toolCheckSolutions {
			tool = candidate
		}
	}
	require.NotNil(t, tool)
	require.NotNil(t, tool.Annotations)
	assert.False(t, tool.Annotations.ReadOnlyHint)
	require.NotNil(t, tool.Annotations.DestructiveHint)
	assert.False(t, *tool.Annotations.DestructiveHint)
	assert.Contains(t, tool.Description, "real submissions")
	assert.Contains(t, tool.Description, "statistics")
	assert.Contains(t, tool.Description, "live contest")
}

func TestCheckSolutionsKeepsPollingAfterAFailedRead(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.pollAnswer = func(id uint, attempt int) (int, string) {
		if attempt == 1 {
			return http.StatusInternalServerError, `{"error":"bridge server not available"}`
		}
		return 200, string(jsonOf(fixture.site.detail(fakeSubmission{id: id, status: "D", result: ptrString("AC"), cases: acceptedCases(0.01)})))
	}
	path := fixture.solution(t, "ac.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — AC — matches")
	assert.GreaterOrEqual(t, fixture.site.polls(), 2, "the id was kept and polled again")
}

func TestCheckSolutionsReportsASubmissionItCannotRead(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: acceptedCases(0.01)},
	}
	first := fixture.solution(t, "hidden.go", "package main\n")
	second := fixture.solution(t, "ac.go", "package main\n")
	attempts := 0
	fixture.site.pollAnswer = func(id uint, attempt int) (int, string) {
		attempts++
		if id == 1 {
			return http.StatusForbidden, `{"error":"you do not have permission to view this submission"}`
		}
		return 200, string(jsonOf(fixture.site.detail(fixture.site.made()[1])))
	}

	text, isError := fixture.run(t, "A", []solutionInput{
		{Path: first, Language: "GO", Expect: "AC"},
		{Path: second, Language: "GO", Expect: "AC"},
	})
	require.False(t, isError)
	assert.Contains(t, text, "submission 1 — not read: CLAOJ answered 403")
	assert.Contains(t, text, "submission 2 — AC — matches")
}

func TestCheckSolutionsListsOnlyTwentyFailedTests(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	cases := make([]fakeCase, 0, 25)
	for i := range 25 {
		cases = append(cases, fakeCase{Number: i + 1, Status: "WA", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(10)})
	}
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("WA"), finishOnPoll: 1, cases: cases},
	}
	path := fixture.solution(t, "wrong.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "failed: 25 tests")
	assert.Contains(t, text, "... and 5 more")
	assert.Equal(t, maxFailedTests, testLines(text))
}

// testLines counts the indented test lines of one answer.
func testLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "         ") && !strings.HasPrefix(line, "         ...") {
			count++
		}
	}
	return count
}

// solutionRows is the problem a check_solutions test runs on: a first subtask of
// three cases and a second of two, each worth its own points.
func solutionRows() []Row {
	return []Row{
		{ID: 1, Order: 1, Type: "S", Points: ptrInt(10)},
		{ID: 2, Order: 2, Type: "C", InputFile: "1.in", OutputFile: "1.out"},
		{ID: 3, Order: 3, Type: "C", InputFile: "2.in", OutputFile: "2.out"},
		{ID: 4, Order: 4, Type: "C", InputFile: "3.in", OutputFile: "3.out"},
		{ID: 5, Order: 5, Type: "E"},
		{ID: 6, Order: 6, Type: "S", Points: ptrInt(20)},
		{ID: 7, Order: 7, Type: "C", InputFile: "4.in", OutputFile: "4.out"},
		{ID: 8, Order: 8, Type: "C", InputFile: "5.in", OutputFile: "5.out"},
		{ID: 9, Order: 9, Type: "E"},
	}
}

func jsonOf(payload map[string]any) []byte {
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return data
}

// An AC case whose points are below its total is partial, and a submission with a
// partial case is never a match for AC.
func TestCheckSolutionsTreatsPartialPointsAsNotAC(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(0.5), Total: ptrFloat(1)},
			{Number: 2, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(1), Total: ptrFloat(1)},
			{Number: 3, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(1), Total: ptrFloat(1)},
		}},
	}
	path := fixture.solution(t, "partial.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "AC with partial points 2.5/3")
	assert.Contains(t, text, "does not match")
	assert.NotContains(t, text, "— matches")
	assert.NotContains(t, text, "Not caught by any test", "an AC with partial points is not a catch")
	// The partial case is listed.
	assert.Contains(t, text, "partial: 1 test")
	assert.Contains(t, text, "0.5/1 points")
}

// Full points still match, and a total of 0 is not partial.
func TestCheckSolutionsMatchesWhenEveryCaseIsFull(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(1), Total: ptrFloat(1)},
			{Number: 2, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(0)},
		}},
	}
	path := fixture.solution(t, "full.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "AC"}})
	require.False(t, isError)
	assert.Contains(t, text, "AC — matches")
	assert.NotContains(t, text, "partial")
}

// An AC with partial points is not a catch for another expected verdict either.
func TestCheckSolutionsPartialACIsNotACatch(t *testing.T) {
	fixture := newFixture(t, solutionRows())
	fixture.site.submissions = []fakeSubmission{
		{status: "D", result: ptrString("AC"), finishOnPoll: 1, cases: []fakeCase{
			{Number: 1, Status: "AC", Time: ptrFloat(0.01), Points: ptrFloat(0.5), Total: ptrFloat(1)},
			{Number: 2, Status: "WA", Time: ptrFloat(0.01), Points: ptrFloat(0), Total: ptrFloat(1), Feedback: "wrong"},
		}},
	}
	path := fixture.solution(t, "mixed.go", "package main\n")

	text, isError := fixture.run(t, "A", []solutionInput{{Path: path, Language: "GO", Expect: "WA"}})
	require.False(t, isError)
	assert.NotContains(t, text, "Not caught by any test")
	assert.Contains(t, text, "AC with partial points 0.5/2")
}
