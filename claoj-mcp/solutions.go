package main

// check_solutions: submit the setter's local solution files to a problem, wait
// for the verdicts and say whether each one got the expected verdict. The point
// is to find weak tests, so a wrong "matches" is the worst outcome here: a
// solution is reported as matching only when the verdict CLAOJ has is the one
// that was expected, and IE, AB and an unreadable answer are never a match. See
// the '### Test tools' section of
// docs/superpowers/specs/2026-12-22-claoj-mcp-design.md.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolCheckSolutions = "check_solutions"
	// defaultPoll is how long one wait between two polls of a submission is.
	defaultPoll = 2 * time.Second
	// defaultJudgeTimeout is how long one solution may take, counting the waits
	// for a free queue slot and the judging itself.
	defaultJudgeTimeout = 5 * time.Minute
	// maxSolutionsPerCall caps one call: every solution is a real submission.
	maxSolutionsPerCall = 20
	// maxFailedTests is how many failed tests one solution lists in detail.
	maxFailedTests = 20
	// maxCompileLogBytes cuts one compile log, which is text from CLAOJ.
	maxCompileLogBytes = 2 << 10
	// maxFeedbackRunes cuts one test's feedback, also text from CLAOJ.
	maxFeedbackRunes = 200
	// maxSubmitSourceBytes is the source limit claoj's Submit applies to a JSON
	// submission (Django's 65536 bytes).
	maxSubmitSourceBytes = 64 << 10
)

// verdicts are the verdict codes an expect may name.
var verdicts = []string{"AC", "WA", "TLE", "MLE", "RTE", "IR", "OLE", "CE"}

// verdictSet is the same list for a lookup.
var verdictSet = func() map[string]bool {
	set := make(map[string]bool, len(verdicts))
	for _, verdict := range verdicts {
		set[verdict] = true
	}
	return set
}()

// finishedStatuses are the submission statuses that carry a verdict. Any other
// one (QU, P, G) means the submission is still waiting.
var finishedStatuses = map[string]bool{"D": true, "CE": true, "IE": true, "AB": true}

// errWaitDeadline is a wait that reached the deadline of one solution.
var errWaitDeadline = errors.New("the wait ran out")

// solutionInput is one solution of a check_solutions call.
type solutionInput struct {
	Path     string `json:"path" jsonschema:"the solution file inside CLAOJ_DIR, read once before the first submission"`
	Language string `json:"language" jsonschema:"the CLAOJ language key, such as GO, CPP17 or PY3"`
	Expect   string `json:"expect" jsonschema:"the verdict the tests should give: AC, WA, TLE, MLE, RTE, IR, OLE or CE"`
}

// checkSolutionsInput is one call of check_solutions.
type checkSolutionsInput struct {
	Problem   string          `json:"problem" jsonschema:"the problem code: letters, digits, underscore, dot and dash"`
	Solutions []solutionInput `json:"solutions" jsonschema:"up to 20 solution files, each submitted and judged on its own"`
}

// solution is one solution after it was read and checked.
type solution struct {
	number   int
	path     string
	language string
	expect   string
	source   string
}

// submissionCase is one test case of a submission, as the SubmissionDetail of
// claoj/api/v2/submission.go sends it.
type submissionCase struct {
	Case     int      `json:"case"`
	Status   string   `json:"status"`
	Time     *float64 `json:"time"`
	Memory   *float64 `json:"memory"`
	Points   *float64 `json:"points"`
	Total    *float64 `json:"total"`
	Feedback string   `json:"feedback"`
}

// submissionDetail is one submission, as GET /api/submission/{id} answers it.
// Only the fields the report uses are read: Error is the compile log of a CE
// submission.
type submissionDetail struct {
	Error     string           `json:"error"`
	Status    string           `json:"status"`
	Result    *string          `json:"result"`
	TestCases []submissionCase `json:"test_cases"`
}

// outcome is what happened to one solution.
type outcome string

const (
	outcomeChecked   outcome = "checked"    // judged, and compared with the expectation
	outcomeNotJudged outcome = "not-judged" // IE or AB: there is nothing to compare
	outcomeWaiting   outcome = "waiting"    // submitted, still waiting at the deadline
	outcomeUnread    outcome = "unread"     // submitted, the answer would not come
	outcomeUnclear   outcome = "unclear"    // the submit may have gone through, no id
	outcomeRefused   outcome = "refused"    // nothing was submitted
)

// judgedTest is one case of a submission, named from the problem's rows.
type judgedTest struct {
	name     string
	status   string
	points   *float64
	total    *float64
	feedback string
}

// solutionReport is what one solution's checking produced.
type solutionReport struct {
	number   int
	solution solution
	id       uint // the submission on CLAOJ, 0 when none is known
	outcome  outcome
	reason   string // why it is not a match, or why nothing was checked
	note     string // something to say about the submission itself
	halt     string // why the run stopped: "timeout", "cancelled" or "unauthorised"
	limit    string // the judge timeout, as the report says it

	detail     *submissionDetail
	verdict    string // the verdict CLAOJ has: the result, or CE
	matched    bool
	uncaught   bool // expected something other than AC and got AC
	passed     []judgedTest
	skipped    []judgedTest
	failed     []judgedTest
	partial    []judgedTest // AC cases scored below their total
	partially  bool         // at least one of them is there
	pointsSum  float64      // the points of every case, as the report says them
	totalSum   float64      // the totals of every case
	slowest    float64
	timed      bool
	emptyTests bool // CLAOJ judged it with no test cases
}

// solutionRun is what one call of check_solutions did.
type solutionRun struct {
	code    string
	plan    *solutionPlan
	results []solutionReport
	halt    string
	left    []solution // the solutions that were never submitted
	limit   string
}

// submissionID reads the submission_id of one answer. The 500 of the submit
// route carries it, because the submission was created even though the judge
// task could not be queued.
func submissionID(body []byte) (uint, bool) {
	var payload struct {
		SubmissionID uint `json:"submission_id"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.SubmissionID == 0 {
		return 0, false
	}
	return payload.SubmissionID, true
}

// submitAnswer is what one submit produced.
type submitAnswer struct {
	id        uint   // the submission CLAOJ created, 0 when none is known
	note      string // something to say about a submission that was created anyway
	unclear   bool   // a write that may have gone through, with no id
	stopped   bool   // every later submit would fail too
	timedOut  bool   // the deadline came while waiting for a free queue slot
	cancelled bool   // the call ended while the submit or the wait was running
	reason    string // why the submit produced no submission
}

// pollAnswer is what waiting for one submission produced.
type pollAnswer struct {
	detail       submissionDetail // the readable answer
	read         bool             // the submission finished and its answer was read
	stopped      bool             // 403 or 404: the id will not answer again
	unauthorised bool             // 401: every later read would fail too
	timedOut     bool             // the deadline came
	cancelled    bool             // the context was cancelled
	reason       string
}

// wasCancelled reports an error that came from the context ending.
func wasCancelled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// checkSolutions submits every solution, one after another, and reports the
// verdicts against what each one expected.
func (app *App) checkSolutions(ctx context.Context, req *mcp.CallToolRequest, in checkSolutionsInput) (*mcp.CallToolResult, any, error) {
	plan, err := app.solutionPlan(ctx, in)
	if err != nil {
		return nil, nil, err
	}

	run := &solutionRun{code: plan.info.Code, plan: plan, limit: app.judgeTimeout().String()}
	for _, sol := range plan.solutions {
		report := app.judgeSolution(ctx, plan, sol)
		run.results = append(run.results, report)
		app.notifyProgress(ctx, req, sol.number, len(plan.solutions), sol.path)
		if report.halt != "" {
			run.halt, run.left = report.halt, plan.solutions[sol.number:]
			break
		}
	}
	return app.text(run.report()), nil, nil
}

// solutionPlan reads every solution and the problem, and refuses a call that
// would submit something bad. Everything is checked before the first submit, so
// one bad path never costs a submission.
func (app *App) solutionPlan(ctx context.Context, in checkSolutionsInput) (*solutionPlan, error) {
	code, err := checkedCode(toolCheckSolutions, in.Problem)
	if err != nil {
		return nil, err
	}
	if len(in.Solutions) == 0 {
		return nil, fmt.Errorf("%s needs at least one solution to check", toolCheckSolutions)
	}
	if len(in.Solutions) > maxSolutionsPerCall {
		return nil, fmt.Errorf("%s takes at most %d solutions, and %d were given; nothing was submitted", toolCheckSolutions, maxSolutionsPerCall, len(in.Solutions))
	}

	info, err := app.problemInfo(ctx, code)
	if err != nil {
		return nil, err
	}
	if len(info.Rows) == 0 && !info.ManuallyManaged {
		return nil, fmt.Errorf("%s has no test rows, so nothing would be checked against: upload the tests first with upload_tests", code)
	}
	groups, rowsErr := groupRows(info.Rows)
	namer := newCaseNamer(info, groups, rowsErr)

	plan := &solutionPlan{info: info, namer: namer}
	if info.ManuallyManaged {
		plan.notes = append(plan.notes, fmt.Sprintf("%s is marked is_manually_managed: its tests were set up by hand, so its test rows do not describe the tests the judges run.", code))
	}
	if namer.reason != "" {
		plan.notes = append(plan.notes, "Test names: "+namer.reason+", so every test is named by its case number.")
	}
	if info.TimeLimit <= 0 {
		plan.notes = append(plan.notes, "The problem has no time limit, so the slowest time is shown on its own.")
	}

	for i, input := range in.Solutions {
		sol, err := app.readSolution(input, i+1)
		if err != nil {
			return nil, err
		}
		plan.solutions = append(plan.solutions, sol)
	}
	return plan, nil
}

// solutionPlan is one prepared check_solutions call.
type solutionPlan struct {
	info      ProblemInfo
	namer     caseNamer
	notes     []string // warnings that hold for every solution
	solutions []solution
}

// readSolution reads one solution file, the same way readUploadFile reads an
// upload file, and checks what a submit needs. The source text is never changed.
func (app *App) readSolution(in solutionInput, number int) (solution, error) {
	path := strings.TrimSpace(in.Path)
	if path == "" {
		return solution{}, fmt.Errorf("solution %d has no path", number)
	}
	language := strings.TrimSpace(in.Language)
	if language == "" {
		return solution{}, fmt.Errorf("solution %d (%s) has no language", number, path)
	}
	expect, err := checkedVerdict(in.Expect, number)
	if err != nil {
		return solution{}, err
	}
	resolved, err := app.Files.Resolve(path)
	if err != nil {
		return solution{}, fmt.Errorf("solution %d: %w", number, err)
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return solution{}, fmt.Errorf("solution %d: %w", number, err)
	}
	if !info.Mode().IsRegular() {
		return solution{}, fmt.Errorf("solution %d (%s) is not a file", number, path)
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return solution{}, fmt.Errorf("solution %d: %w", number, err)
	}
	if strings.TrimSpace(string(data)) == "" {
		return solution{}, fmt.Errorf("solution %d (%s) is blank", number, path)
	}
	if !utf8.Valid(data) {
		return solution{}, fmt.Errorf("solution %d (%s) is not valid UTF-8", number, path)
	}
	if len(data) > maxSubmitSourceBytes {
		return solution{}, fmt.Errorf("solution %d (%s) is %d bytes, above the %d byte limit of one submission", number, path, len(data), maxSubmitSourceBytes)
	}
	return solution{number: number, path: path, language: language, expect: expect, source: string(data)}, nil
}

// checkedVerdict reads one expectation, ignoring case and the spaces around it.
func checkedVerdict(raw string, number int) (string, error) {
	verdict := strings.ToUpper(strings.TrimSpace(raw))
	if !verdictSet[verdict] {
		return "", fmt.Errorf("solution %d expects %q, which is not one of %s", number, raw, strings.Join(verdicts, " "))
	}
	return verdict, nil
}

// caseNamer names the test a submission's case number refers to.
type caseNamer struct {
	// rows are the C rows in the order the judges run them: the subtask they are
	// in, their position inside that subtask and the input file.
	rows []judgedCase
	// reason says why the case numbers cannot be matched with the rows.
	reason string
}

// judgedCase is one case of the problem, as the rows describe it.
type judgedCase struct {
	subtask  int // 1-based, counting the subtasks in order
	position int // 1-based inside that subtask
	input    string
}

// newCaseNamer builds the namer from the problem's rows. Without pretests the
// judges run the tests in the order of the rows, so a submission's case number
// is the n-th C row. With pretests the pretests go first and the order they land
// in is the judge's own, so the position is not certain and the case is named by
// its number instead. The pretest flag is read from the manifest, because a
// batch carries it on its S row and its C rows do not (judgeCases in
// claoj/api/v2/admin/problem_data.go).
func newCaseNamer(info ProblemInfo, groups grouping, rowsErr error) caseNamer {
	namer := caseNamer{}
	switch {
	case info.ManuallyManaged:
		namer.reason = "the problem is manually managed, so its test rows do not describe the tests the judges run"
	case rowsErr != nil:
		namer.reason = fmt.Sprintf("the test rows could not be read as subtasks (%v)", rowsErr)
	default:
		for _, subtask := range groups.Manifest.Subtasks {
			if subtask.Pretest {
				namer.reason = "the problem has pretests, which are judged before the other tests, so a case number does not line up with the test rows"
				return namer
			}
		}
	}
	if namer.reason != "" {
		return namer
	}
	// groupRows keeps one source per case, in subtask order and then row order,
	// which is the order the judges run them in.
	inSubtask := map[int]int{}
	for index, sources := range groups.Sources {
		for _, row := range sources {
			inSubtask[index]++
			namer.rows = append(namer.rows, judgedCase{subtask: index + 1, position: inSubtask[index], input: row.Input})
		}
	}
	return namer
}

// name names one case number, which counts from 1. A number outside the rows,
// and any problem the rows cannot be read for, is named by its number.
func (n caseNamer) name(number int) string {
	if number < 1 || number > len(n.rows) {
		return fmt.Sprintf("test %d", number)
	}
	row := n.rows[number-1]
	name := fmt.Sprintf("subtask %d, case %d", row.subtask, row.position)
	if row.input != "" {
		name += " (" + row.input + ")"
	}
	return name
}

// submitSolution sends one solution, waiting for a free queue slot. Only a 429
// is retried, because then nothing was created; every wait counts towards the
// deadline of this solution. A submission_id outranks every other reading of the
// answer, and a write whose answer never arrived is never sent again.
func (app *App) submitSolution(ctx context.Context, code string, sol solution, deadline time.Time) submitAnswer {
	for {
		id, err := app.sendSubmit(ctx, code, sol)
		if err == nil {
			if id == 0 {
				return submitAnswer{unclear: true, reason: "CLAOJ accepted the submit but the answer had no submission_id"}
			}
			return submitAnswer{id: id}
		}

		var apiErr *APIError
		errors.As(err, &apiErr)
		if apiErr != nil {
			if id, ok := submissionID(apiErr.rawBody()); ok {
				// The submission was created, so it is reported and polled.
				return submitAnswer{id: id, note: "CLAOJ answered " + apiErr.Error() + " although the submission was created"}
			}
		}
		// A 502, 503, 504 or a Cloudflare timeout arrives as an answer that wraps
		// an APIError, and the submit may have gone through: never send it again.
		if mayHaveApplied(err) {
			return submitAnswer{unclear: true, cancelled: wasCancelled(err), reason: err.Error()}
		}

		if apiErr != nil {
			if apiErr.Status == http.StatusTooManyRequests {
				if waitErr := app.waitBefore(ctx, deadline); waitErr != nil {
					if errors.Is(waitErr, errWaitDeadline) {
						return submitAnswer{timedOut: true, reason: "the queue stayed full until the deadline: " + apiErr.Error()}
					}
					return submitAnswer{timedOut: true, cancelled: wasCancelled(waitErr), reason: waitErr.Error()}
				}
				continue
			}
			return submitAnswer{reason: apiErr.Error(), stopped: apiErr.Status == http.StatusUnauthorized}
		}
		return submitAnswer{reason: err.Error()}
	}
}

// sendSubmit posts one solution to the problem, with the language key and the
// source as claoj's SubmitRequest takes them.
func (app *App) sendSubmit(ctx context.Context, code string, sol solution) (uint, error) {
	path := "/api/problem/" + url.PathEscape(code) + "/submit"
	resp, err := app.Client.JSON(ctx, http.MethodPost, path, nil, map[string]string{"language": sol.language, "source": sol.source})
	if err != nil {
		return 0, err
	}
	id, _ := submissionID(resp.Body)
	return id, nil
}

// pollSubmission waits for one submission to finish, up to the deadline. A
// failed read keeps the id: a 403 or a 404 stops the waiting, and so does a 401,
// because every later read would fail too.
func (app *App) pollSubmission(ctx context.Context, id uint, deadline time.Time) pollAnswer {
	for {
		detail, err := app.readSubmission(ctx, id)
		if err == nil {
			if finishedStatuses[detail.Status] {
				return pollAnswer{detail: detail, read: true}
			}
		} else {
			var apiErr *APIError
			if errors.As(err, &apiErr) {
				switch apiErr.Status {
				case http.StatusForbidden, http.StatusNotFound:
					return pollAnswer{stopped: true, reason: apiErr.Error()}
				case http.StatusUnauthorized:
					return pollAnswer{unauthorised: true, reason: apiErr.Error()}
				}
			}
		}
		if err := app.waitBefore(ctx, deadline); err != nil {
			switch {
			case errors.Is(err, errWaitDeadline):
				return pollAnswer{timedOut: true}
			case wasCancelled(err):
				return pollAnswer{timedOut: true, cancelled: true}
			default:
				return pollAnswer{timedOut: true, reason: err.Error()}
			}
		}
	}
}

// readSubmission reads one submission.
func (app *App) readSubmission(ctx context.Context, id uint) (submissionDetail, error) {
	resp, err := app.Client.JSON(ctx, http.MethodGet, "/api/submission/"+strconv.FormatUint(uint64(id), 10), nil, nil)
	if err != nil {
		return submissionDetail{}, err
	}
	var detail submissionDetail
	if err := json.Unmarshal(resp.Body, &detail); err != nil {
		return submissionDetail{}, fmt.Errorf("the answer is not readable: %w", err)
	}
	return detail, nil
}

// waitBefore waits one poll interval, or reports that the deadline came first.
func (app *App) waitBefore(ctx context.Context, deadline time.Time) error {
	delay := app.pollInterval()
	if !time.Now().Add(delay).Before(deadline) {
		return errWaitDeadline
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// judgeSolution submits one solution, waits for its verdict and compares it.
func (app *App) judgeSolution(ctx context.Context, plan *solutionPlan, sol solution) solutionReport {
	report := solutionReport{number: sol.number, solution: sol, limit: app.judgeTimeout().String()}
	deadline := time.Now().Add(app.judgeTimeout())

	answer := app.submitSolution(ctx, plan.info.Code, sol, deadline)
	if answer.id == 0 {
		switch {
		case answer.unclear:
			report.outcome, report.reason = outcomeUnclear, answer.reason
		case answer.timedOut:
			report.outcome, report.reason, report.halt = outcomeRefused, answer.reason, "timeout"
		default:
			report.outcome, report.reason = outcomeRefused, answer.reason
			if answer.stopped {
				report.halt = "unauthorised"
			}
		}
		// A cancelled call stops the whole run: nothing may be submitted after it.
		if answer.cancelled {
			report.halt = "cancelled"
		}
		return report
	}
	report.id, report.note = answer.id, answer.note

	poll := app.pollSubmission(ctx, answer.id, deadline)
	switch {
	case poll.read:
		report.classify(plan, poll.detail)
	case poll.cancelled:
		report.outcome, report.reason, report.halt = outcomeWaiting, "the call was cancelled", "cancelled"
	case poll.timedOut:
		report.outcome, report.reason, report.halt = outcomeWaiting, "the judging did not finish in time", "timeout"
	case poll.unauthorised:
		report.outcome, report.reason, report.halt = outcomeUnread, poll.reason, "unauthorised"
	default:
		report.outcome, report.reason = outcomeUnread, poll.reason
	}
	return report
}

// classify compares one finished submission with what was expected. CE is
// compared as CE, IE and AB are never a match, and an empty or unknown result
// is not a match either.
func (b *solutionReport) classify(plan *solutionPlan, detail submissionDetail) {
	b.detail = &detail
	switch detail.Status {
	case "CE":
		b.outcome, b.verdict = outcomeChecked, "CE"
		b.collectTests(plan, detail)
		b.matched = b.solution.expect == "CE"
		if !b.matched {
			b.reason = "the submission did not compile, and that is not what was expected"
		}
		return
	case "IE":
		b.outcome, b.verdict, b.reason = outcomeNotJudged, "IE", "an internal error is not a verdict"
		return
	case "AB":
		b.outcome, b.verdict, b.reason = outcomeNotJudged, "AB", "the submission was aborted, so nothing was judged"
		return
	}

	b.outcome = outcomeChecked
	b.collectTests(plan, detail)
	result := ""
	if detail.Result != nil {
		result = strings.ToUpper(strings.TrimSpace(*detail.Result))
	}
	b.verdict = result
	switch {
	case !verdictSet[result]:
		if result == "" {
			b.reason = "CLAOJ reported no result for it"
		} else {
			b.reason = fmt.Sprintf("CLAOJ reported the result %s, which is not one of %s", result, strings.Join(verdicts, " "))
		}
	case result == b.solution.expect:
		// An AC with a case scored below its total is not an AC, so it is not a
		// match for a solution that expected AC.
		b.matched = result != "AC" || !b.partially
		if result == "AC" && b.partially {
			b.reason = b.partialSummary()
		}
	case result == "AC" && b.partially:
		// The AC caught nothing: a partial score is not the verdict that was
		// expected, and it is not a clean AC either.
		b.reason = b.partialSummary()
	default:
		b.uncaught = result == "AC" && b.solution.expect != "AC"
		b.reason = b.mismatchReason()
	}

	// AC on no tests proves nothing: it is not a match, and it is not counted as
	// one, even though the answer says AC.
	if b.emptyTests {
		b.outcome, b.matched, b.uncaught = outcomeNotJudged, false, false
		b.reason = "CLAOJ judged it with no test cases, so AC proves nothing"
	}
}

// partialSummary is the reason an AC with a partial score is not a match.
func (b solutionReport) partialSummary() string {
	return fmt.Sprintf("AC with partial points %s/%s", seconds(b.pointsSum), seconds(b.totalSum))
}

// partialTolerance keeps float points out of a false "partial": a value a billionth
// below its total is the same value.
const partialTolerance = 1e-9

// isPartialPoints reports an AC case scored below its total, which is a partial
// score. A total of 0 has nothing to be partial about.
func isPartialPoints(points, total *float64) bool {
	if points == nil || total == nil || *total <= 0 {
		return false
	}
	return *points < *total-partialTolerance
}

// mismatchReason says why an expected verdict was not the one CLAOJ has.
func (b *solutionReport) mismatchReason() string {
	if len(b.failed) > 0 {
		return fmt.Sprintf("%d of %d tests failed", len(b.failed), len(b.failed)+len(b.passed)+len(b.skipped))
	}
	return fmt.Sprintf("the result is %s, not %s", b.verdict, b.solution.expect)
}

// collectTests sorts the cases of one submission into passed, skipped and
// failed, and keeps the slowest time.
func (b *solutionReport) collectTests(plan *solutionPlan, detail submissionDetail) {
	for _, testCase := range detail.TestCases {
		test := judgedTest{name: plan.namer.name(testCase.Case), status: testCase.Status,
			points: testCase.Points, total: testCase.Total, feedback: testCase.Feedback}
		if testCase.Points != nil {
			b.pointsSum += *testCase.Points
		}
		if testCase.Total != nil {
			b.totalSum += *testCase.Total
		}
		if testCase.Status == "AC" && isPartialPoints(testCase.Points, testCase.Total) {
			b.partial, b.partially = append(b.partial, test), true
		}
		switch testCase.Status {
		case "AC":
			b.passed = append(b.passed, test)
		case "SC":
			b.skipped = append(b.skipped, test)
		default:
			b.failed = append(b.failed, test)
		}
		if testCase.Time != nil && *testCase.Time > b.slowest {
			b.slowest, b.timed = *testCase.Time, true
		}
	}
	if detail.Status == "D" && len(detail.TestCases) == 0 {
		b.emptyTests = true
	}
}

// report is the whole answer: the summary first, so the cap can only cut the
// details, then the tests that caught nothing, then every solution.
func (r *solutionRun) report() string {
	var answer strings.Builder
	r.summary(&answer)
	if uncaught := r.notCaught(); len(uncaught) > 0 {
		answer.WriteString("\nNot caught by any test:\n")
		for _, line := range uncaught {
			answer.WriteString("  " + line + "\n")
		}
	}
	answer.WriteString("\nDetails:\n")
	for _, result := range r.results {
		result.details(&answer, r.plan)
	}
	for _, sol := range r.left {
		fmt.Fprintf(&answer, "  %d. %s (%s, expected %s): not submitted: %s\n",
			sol.number, sol.path, sol.language, sol.expect, r.haltReason())
	}
	return answer.String()
}

// summary is the short answer: one line per solution, and what the run stopped on.
func (r *solutionRun) summary(w *strings.Builder) {
	var matched, mismatched, notJudged, other int
	for _, result := range r.results {
		switch {
		case result.outcome == outcomeChecked && result.matched:
			matched++
		case result.outcome == outcomeChecked:
			mismatched++
		case result.outcome == outcomeNotJudged:
			notJudged++
		default:
			other++
		}
	}
	line := fmt.Sprintf("%d matched, %d mismatched", matched, mismatched)
	if notJudged > 0 {
		line += fmt.Sprintf(", %d not judged", notJudged)
	}
	if other > 0 {
		line += fmt.Sprintf(", %d not checked", other)
	}
	fmt.Fprintf(w, "%s of %s: %s — %s.\n", toolCheckSolutions, r.code, solutionsWord(len(r.results)+len(r.left)), line)
	for _, note := range r.plan.notes {
		w.WriteString(note + "\n")
	}
	if r.halt != "" {
		fmt.Fprintf(w, "Stopped: %s The submissions above stay on CLAOJ; look at them again later.\n", r.haltReason())
	}
	w.WriteString("\n")
	for _, result := range r.results {
		w.WriteString(result.summaryLine() + "\n")
	}
}

// notCaught lists the solutions that expected something other than AC and got AC.
func (r *solutionRun) notCaught() []string {
	var lines []string
	for _, result := range r.results {
		if result.outcome == outcomeChecked && result.uncaught {
			lines = append(lines, fmt.Sprintf("%d. %s: expected %s and got %s", result.number, result.solution.path, result.solution.expect, result.verdict))
		}
	}
	return lines
}

// haltReason says why the run stopped submitting.
func (r *solutionRun) haltReason() string {
	switch r.halt {
	case "timeout":
		return "the wait for one solution ran out (" + r.limit + ")."
	case "cancelled":
		return "the call was cancelled."
	case "unauthorised":
		return "CLAOJ refused the sign-in, so every later submit would fail too."
	default:
		return "the run stopped."
	}
}

// summaryLine is the one line of the summary that describes one solution.
func (b solutionReport) summaryLine() string {
	head := fmt.Sprintf("  %d. %s (%s, expected %s)", b.number, b.solution.path, b.solution.language, b.solution.expect)
	switch b.outcome {
	case outcomeUnclear:
		return head + ": the submit never answered — unclear; look at your submissions on CLAOJ"
	case outcomeRefused:
		return head + ": not submitted: " + b.reason
	case outcomeWaiting:
		if b.halt == "cancelled" {
			return head + fmt.Sprintf(": submission %d — still waiting, the call was cancelled", b.id)
		}
		return head + fmt.Sprintf(": submission %d — still waiting after %s", b.id, b.limit)
	case outcomeUnread:
		return head + fmt.Sprintf(": submission %d — not read: %s", b.id, b.reason)
	case outcomeNotJudged:
		if b.reason == "" {
			return head + fmt.Sprintf(": submission %d — %s — not judged", b.id, b.verdict)
		}
		return head + fmt.Sprintf(": submission %d — %s — not judged: %s", b.id, b.verdict, b.reason)
	case outcomeChecked:
		if b.matched {
			return head + fmt.Sprintf(": submission %d — %s — matches", b.id, b.verdict)
		}
		return head + fmt.Sprintf(": submission %d — %s — does not match: %s", b.id, b.verdictWord(), b.reason)
	}
	return head + ": nothing was checked"
}

// verdictWord is the verdict as the report shows it.
func (b solutionReport) verdictWord() string {
	if b.verdict == "" {
		return "no result"
	}
	return b.verdict
}

// details is the long answer for one solution.
func (b solutionReport) details(w *strings.Builder, plan *solutionPlan) {
	head := fmt.Sprintf("  %d. %s (%s, expected %s)", b.number, b.solution.path, b.solution.language, b.solution.expect)
	if b.id == 0 {
		fmt.Fprintf(w, "%s: %s\n", head, b.reason)
		if b.outcome == outcomeUnclear {
			w.WriteString("       The submit may have gone through: look at the submissions of " + plan.info.Code + " on CLAOJ before submitting again.\n")
		}
		return
	}

	status := "unknown"
	if b.detail != nil {
		status = b.detail.Status
	}
	fmt.Fprintf(w, "%s, submission %d: status %s, verdict %s\n", head, b.id, status, b.verdictWord())
	if b.note != "" {
		w.WriteString("       " + b.note + "\n")
	}
	switch b.outcome {
	case outcomeWaiting:
		w.WriteString("       The submission is still waiting; look at it again later.\n")
		return
	case outcomeUnread:
		w.WriteString("       The submission is there, but its answer did not come: " + b.reason + "\n")
		return
	case outcomeNotJudged:
		w.WriteString("       " + b.reason + "\n")
		if b.emptyTests {
			w.WriteString("       Check the tests of " + plan.info.Code + ": this submission was judged against nothing.\n")
		}
		return
	}

	total := len(b.passed) + len(b.skipped) + len(b.failed)
	if len(b.passed) > 0 {
		fmt.Fprintf(w, "       passed: %d of %d tests\n", len(b.passed), total)
	}
	b.listTests(w, "partial", b.partial)
	b.listTests(w, "failed", b.failed)
	b.listTests(w, "skipped", b.skipped)
	if line := b.slowestLine(plan); line != "" {
		w.WriteString(line + "\n")
	}
	b.compileLog(w)
}

// listTests writes one group of cases: at most maxFailedTests of them, then the
// count of the rest.
func (b solutionReport) listTests(w *strings.Builder, label string, tests []judgedTest) {
	if len(tests) == 0 {
		return
	}
	fmt.Fprintf(w, "       %s: %s\n", label, countWord(len(tests)))
	shown := min(len(tests), maxFailedTests)
	for _, test := range tests[:shown] {
		w.WriteString("         " + testLine(test) + "\n")
	}
	if len(tests) > shown {
		fmt.Fprintf(w, "         ... and %d more\n", len(tests)-shown)
	}
}

// slowestLine is the largest time of the cases, with the problem's limit.
func (b solutionReport) slowestLine(plan *solutionPlan) string {
	if !b.timed {
		return ""
	}
	limit := plan.info.TimeLimit
	if limit <= 0 {
		return fmt.Sprintf("       slowest test: %s s; the problem has no time limit", seconds(b.slowest))
	}
	line := fmt.Sprintf("       slowest test: %s s of the %s s time limit; the limit may differ for some languages",
		seconds(b.slowest), seconds(limit))
	if b.solution.expect == "AC" && b.slowest > limit/2 {
		line += "\n       It is above half of the limit, so a slower language or judge may give TLE."
	}
	return line
}

// compileLog is the compile error of one submission, cut to 2 KB.
func (b solutionReport) compileLog(w *strings.Builder) {
	if b.detail == nil || b.detail.Status != "CE" || strings.TrimSpace(b.detail.Error) == "" {
		return
	}
	w.WriteString("       compile log:\n")
	for _, line := range strings.Split(strings.TrimRight(cutText(b.detail.Error, maxCompileLogBytes), "\n"), "\n") {
		w.WriteString("         " + line + "\n")
	}
}

// testLine is one case, named and with what it scored.
func testLine(test judgedTest) string {
	line := test.name + ": "
	switch test.status {
	case "AC":
		line += "passed"
	case "SC":
		line += "skipped"
	default:
		line += test.status
	}
	if test.points != nil && test.total != nil {
		line += fmt.Sprintf(", %s/%s points", seconds(*test.points), seconds(*test.total))
	}
	if test.feedback != "" {
		line += ", " + firstRunes(test.feedback, maxFeedbackRunes)
	}
	return line
}

// countWord is a count of tests as the report says it.
func countWord(n int) string {
	if n == 1 {
		return "1 test"
	}
	return fmt.Sprintf("%d tests", n)
}

// solutionsWord is a count of solutions as the report says it.
func solutionsWord(n int) string {
	if n == 1 {
		return "1 solution"
	}
	return fmt.Sprintf("%d solutions", n)
}

// cutText cuts text to n bytes on a UTF-8 boundary and says when it was cut.
func cutText(text string, n int) string {
	if len(text) <= n {
		return text
	}
	cut := cutOnRuneBoundary(text, n)
	return cut + fmt.Sprintf(" [cut: the log is %d bytes; only the first %d bytes are shown]", len(text), len(cut))
}

// notifyProgress tells the client that one more solution is finished. A call can
// take many minutes, so a client that asked for progress hears about every
// solution instead of waiting for the answer. Losing a notification does not
// matter: the answer still comes.
func (app *App) notifyProgress(ctx context.Context, req *mcp.CallToolRequest, done, total int, path string) {
	if req == nil || req.Session == nil || req.Params == nil {
		return
	}
	token := req.Params.GetProgressToken()
	if token == nil {
		return
	}
	_ = req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
		ProgressToken: token,
		Progress:      float64(done),
		Total:         float64(total),
		Message:       fmt.Sprintf("%d of %d solutions judged: %s", done, total, path),
	})
}

// pollInterval is how long one wait between two polls is: app.Poll, or 2s.
func (app *App) pollInterval() time.Duration {
	if app.Poll > 0 {
		return app.Poll
	}
	return defaultPoll
}

// judgeTimeout is how long one solution may take: app.JudgeTimeout, or 5 minutes.
func (app *App) judgeTimeout() time.Duration {
	if app.JudgeTimeout > 0 {
		return app.JudgeTimeout
	}
	return defaultJudgeTimeout
}
