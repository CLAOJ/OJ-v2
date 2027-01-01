package admin

import (
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxExamples     = 50
	maxExampleBytes = 1 << 20 // the whole request
)

// example is an example of a statement. Only the web client can take a statement apart,
// so it sends them along.
type example struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// What the check looks for. None of it keeps a problem from being published.
const (
	checkSample     = "sample"      // the sample code is not confirmed; state says how it stands
	checkCodes      = "check_code"  // a check code did something else than expected
	checkTime       = "time_limit"  // the sample code needs more than half the time limit
	checkExamples   = "examples"    // examples of the statement are not among the tests
	checkSameInput  = "same_input"  // tests that count together have the same input
	checkEmptyTests = "empty_tests" // tests with an empty input or output
	checkPoints     = "points"      // unusual points of a hidden problem
)

type checkRemark struct {
	Code     string   `json:"code"`
	State    string   `json:"state,omitempty"`    // sample
	Name     string   `json:"name,omitempty"`     // check_code
	Expected string   `json:"expected,omitempty"` // check_code
	Result   string   `json:"result,omitempty"`   // check_code
	Slowest  float64  `json:"slowest,omitempty"`  // time_limit, seconds
	Limit    float64  `json:"limit,omitempty"`    // time_limit, seconds
	Propose  float64  `json:"propose,omitempty"`  // time_limit, seconds
	Language uint     `json:"language,omitempty"` // time_limit: the language whose own limit it is
	Examples []int    `json:"examples,omitempty"` // examples: their numbers, from 1
	Tests    []string `json:"tests,omitempty"`    // same_input, empty_tests: names of input files
	Points   float64  `json:"points,omitempty"`   // points
}

// AdminProblemCheck - POST /api/v2/admin/problem/:code/check
// What keeps the problem from being public, and what its setters may want to look at.
func AdminProblemCheck(c *gin.Context) {
	p, ok := solutionProblem(c)
	if !ok {
		return
	}
	var req struct {
		Examples *[]example `json:"examples"` // null: they cannot be read
	}
	if !readExamples(c, &req) {
		return
	}
	if req.Examples != nil && len(*req.Examples) > maxExamples {
		tooManyExamples(c)
		return
	}
	var languages int64
	err := db.DB.Table("judge_problem_allowed_languages").Where("problem_id = ?", p.ID).Count(&languages).Error
	if err != nil {
		refuseSolution(c, err)
		return
	}
	checked, skipped, remarks := []string{}, []string{}, []checkRemark{}
	note := func(code string, found ...checkRemark) {
		if len(found) == 0 {
			checked = append(checked, code)
		}
		for _, r := range found {
			r.Code = code
			remarks = append(remarks, r)
		}
	}
	if err := checkSolutions(p, note); err != nil {
		refuseSolution(c, err)
		return
	}
	switch tests, err := readTests(p); {
	case err != nil:
		refuseSolution(c, err)
		return
	case tests == nil:
		skipped = append(skipped, checkExamples, checkSameInput, checkEmptyTests)
	default:
		defer tests.Close()
		if req.Examples == nil {
			skipped = append(skipped, checkExamples)
		} else if len(*req.Examples) > 0 {
			var found []checkRemark
			if absent := tests.without(*req.Examples); len(absent) > 0 {
				found = append(found, checkRemark{Examples: absent})
			}
			note(checkExamples, found...)
		}
		if len(tests.cases) > 0 {
			same, empty := tests.faults()
			note(checkSameInput, same...)
			note(checkEmptyTests, empty...)
		}
	}
	if !p.IsPublic {
		if p.Points < 1 || p.Points > 5 {
			note(checkPoints, checkRemark{Points: p.Points})
		} else {
			note(checkPoints)
		}
	}
	c.JSON(http.StatusOK, gin.H{"missing": problem.Missing(&p, int(languages)), "remarks": remarks, "checked": checked, "skipped": skipped})
}

// checkSolutions looks at the last runs of the codes; it starts none.
func checkSolutions(p models.Problem, note func(string, ...checkRemark)) error {
	states, err := solution.SampleStates([]models.Problem{p})
	if err != nil {
		return err
	}
	codes, err := solution.List(p)
	if err != nil {
		return err
	}
	switch state := states[p.ID]; state {
	case "": // every language takes files
	case solution.StateOK:
		note(checkSample)
	default:
		note(checkSample, checkRemark{State: state})
	}
	var others []checkRemark
	checks := 0
	for _, s := range codes {
		if !s.IsMain {
			checks++
			if s.State == solution.StateFailed {
				others = append(others, checkRemark{Name: s.Name, Expected: s.Expected, Result: s.Run.Result()})
			} else if s.State != solution.StateOK {
				others = append(others, checkRemark{Name: s.Name, State: s.State})
			}
			continue
		}
		if s.State != solution.StateOK {
			continue
		}
		slowest := 0.0
		for _, test := range s.Run.Cases {
			slowest = max(slowest, test.Time)
		}
		if slowest*2 <= s.Limits.Time {
			note(checkTime)
			continue
		}
		r := checkRemark{Slowest: slowest, Limit: s.Limits.Time,
			Propose: min(problem.MaxTimeLimit, math.Ceil(slowest*30)/10)} // three times as much, in tenths
		var own int64
		if err := db.DB.Model(&models.LanguageLimit{}).Where("problem_id = ? AND language_id = ?", p.ID, s.LanguageID).Count(&own).Error; err != nil {
			return err
		}
		if own > 0 {
			r.Language = s.LanguageID
		}
		if r.Propose <= r.Limit { // the limit is as high as it goes
			r.Propose = 0
		}
		note(checkTime, r)
	}
	if checks > 0 {
		note(checkCodes, others...)
	}
	return nil
}

// testFiles are the tests of a problem with their files: those the judges have, or else
// those that wait to be handed over.
type testFiles struct {
	cases   []models.ProblemTestCase // the tests in order, without the rows around subtasks
	subtask []int                    // of each test, from 1; 0 outside of any
	dir     string
	archive *problemdata.Archive
}

// readTests gives nil when the tests are not known here: managed by hand, or only the
// judges have them, as for problems of the old site.
func readTests(p models.Problem) (*testFiles, error) {
	if p.IsManuallyManaged {
		return nil, nil
	}
	var rows []models.ProblemTestCase
	if err := db.DB.Where("dataset_id = ?", p.ID).Order("`order`, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	t := &testFiles{dir: filepath.Join("data", "problems", p.Code, "testcase")}
	number, in := 0, 0
	for _, r := range rows {
		switch r.Type {
		case "S":
			number++
			in = number
		case "E":
			in = 0
		default:
			t.cases, t.subtask = append(t.cases, r), append(t.subtask, in)
		}
	}
	if len(t.cases) == 0 && !problem.LacksTests(&p) {
		return nil, nil
	}
	t.archive, _ = problemdata.Open(p.Code)
	return t, nil
}

func (t *testFiles) Close() {
	if t.archive != nil {
		t.archive.Close()
	}
}

func (t *testFiles) open(name string) (io.ReadCloser, error) {
	if t.archive != nil {
		if f := t.archive.Files[name]; f != nil {
			return f.Open()
		}
	}
	if name == "" || filepath.Base(name) != name {
		return nil, os.ErrNotExist
	}
	return os.Open(filepath.Join(t.dir, name))
}

type fileSum struct {
	size int64
	crc  uint32
}

// sum is what the zip says about a file, without unpacking it.
func (t *testFiles) sum(name string) (fileSum, bool) {
	if t.archive != nil {
		if f := t.archive.Files[name]; f != nil {
			return fileSum{int64(f.UncompressedSize64), f.CRC32}, true
		}
	}
	f, err := t.open(name)
	if err != nil {
		return fileSum{}, false
	}
	defer f.Close()
	h := crc32.NewIEEE()
	n, err := io.Copy(h, f)
	return fileSum{n, h.Sum32()}, err == nil
}

// faults finds the tests with the same input, and those with an empty file. The same
// input in two subtasks is no fault: one often contains the tests of another.
func (t *testFiles) faults() (same, empty []checkRemark) {
	type key struct {
		subtask int
		sum     fileSum
	}
	var order []key
	names := map[key][]string{}
	var none []string
	for i, test := range t.cases {
		in, known := t.sum(test.InputFile)
		if out, ok := t.sum(test.OutputFile); test.InputFile == "" || test.OutputFile == "" || known && in.size == 0 || ok && out.size == 0 {
			none = append(none, testName(test))
		}
		if !known || in.size == 0 {
			continue
		}
		k := key{t.subtask[i], in}
		if names[k] == nil {
			order = append(order, k)
		}
		names[k] = append(names[k], test.InputFile)
	}
	for _, k := range order {
		if len(names[k]) > 1 {
			same = append(same, checkRemark{Tests: names[k]})
		}
	}
	if len(none) > 0 {
		empty = append(empty, checkRemark{Tests: none})
	}
	return same, empty
}

func testName(test models.ProblemTestCase) string {
	if test.InputFile != "" {
		return test.InputFile
	}
	return test.OutputFile
}

// plainText leaves out what nobody sees in an example: spaces at the ends of lines, and
// empty lines at the end.
func plainText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// without gives the numbers, from 1, of the examples whose input no test has. It reads
// only inputs that are about as long as an example.
func (t *testFiles) without(examples []example) []int {
	wanted := map[string]bool{}
	longest := 0
	for _, e := range examples {
		wanted[plainText(e.Input)] = true
		longest = max(longest, len(e.Input))
	}
	limit := int64(longest + longest/2 + 64)
	seen := map[string]bool{}
	for _, test := range t.cases {
		if len(seen) == len(wanted) {
			break
		}
		if sum, ok := t.size(test.InputFile); !ok || sum > limit {
			continue
		}
		f, err := t.open(test.InputFile)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		f.Close()
		if text := plainText(string(data)); err == nil && wanted[text] {
			seen[text] = true
		}
	}
	var absent []int
	for i, e := range examples {
		if !seen[plainText(e.Input)] {
			absent = append(absent, i+1)
		}
	}
	return absent
}

func (t *testFiles) size(name string) (int64, bool) {
	if t.archive != nil {
		if f := t.archive.Files[name]; f != nil {
			return int64(f.UncompressedSize64), true
		}
	}
	if name == "" || filepath.Base(name) != name {
		return 0, false
	}
	info, err := os.Stat(filepath.Join(t.dir, name))
	if err != nil {
		return 0, false
	}
	return info.Size(), true
}

func readExamples(c *gin.Context, into any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxExampleBytes)
	err := c.ShouldBindJSON(into)
	var tooLong *http.MaxBytesError
	if errors.As(err, &tooLong) {
		tooManyExamples(c)
	} else if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the request cannot be read"})
	}
	return err == nil
}

func tooManyExamples(c *gin.Context) {
	c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": fmt.Sprintf("at most %d examples and 1 MB at once", maxExamples)})
}

// subtaskNeeded: every test is in one of so many subtasks, so somebody must say which
// one the examples belong to.
type subtaskNeeded int

func (subtaskNeeded) Error() string { return "name the subtask that the examples belong to" }

// AdminProblemDataExamples - POST /api/v2/admin/problem/:code/data/examples
// Adds the examples that no test has yet: in front of the tests, or of those of a subtask.
func AdminProblemDataExamples(c *gin.Context) {
	p, ok := solutionProblem(c)
	if !ok {
		return
	}
	var req struct {
		Examples []example `json:"examples"`
		Subtask  int       `json:"subtask"` // its number, from 1; 0 for none
	}
	if !readExamples(c, &req) {
		return
	}
	if len(req.Examples) > maxExamples {
		tooManyExamples(c)
		return
	}
	tests, err := readTests(p)
	if err != nil {
		refuseSolution(c, err)
		return
	}
	if tests == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "the tests of this problem are not managed here", "code": "tests_elsewhere"})
		return
	}
	defer tests.Close()
	var add []example
	size := 0
	seen := map[string]bool{}
	for _, n := range tests.without(req.Examples) {
		e := req.Examples[n-1]
		e.Input, e.Output = fileText(e.Input), fileText(e.Output)
		if key := plainText(e.Input); (e.Input != "" || e.Output != "") && !seen[key] {
			seen[key] = true
			add = append(add, e)
			size += len(e.Input) + len(e.Output)
		}
	}
	if len(add) == 0 {
		c.JSON(http.StatusOK, gin.H{"added": 0, "judge_synced": true})
		return
	}
	if auth.LimitedAuthor(c) && folderSize(tests.dir)+int64(size) > draftTestBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": errDraftFull})
		return
	}
	err = os.MkdirAll(tests.dir, 0o755)
	if err == nil {
		err = db.DB.Transaction(func(tx *gorm.DB) error { return addExamples(tx, p.ID, tests.dir, add, req.Subtask) })
	}
	var which subtaskNeeded
	switch {
	case errors.As(err, &which):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "subtask_needed", "subtasks": int(which)})
		return
	case err != nil:
		refuseSolution(c, err)
		return
	}
	resp := judgeSync(p)
	resp["added"] = len(add)
	c.JSON(http.StatusOK, resp)
}

// fileText is an example as a test file: lines end as judges expect, the last one too.
func fileText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return s
}

func addExamples(tx *gorm.DB, problemID uint, dir string, examples []example, subtask int) error {
	var rows []models.ProblemTestCase
	if err := tx.Where("dataset_id = ?", problemID).Order("`order`, id").Find(&rows).Error; err != nil {
		return err
	}
	at, number, loose, inside := 0, 0, len(rows) == 0, false
	found := subtask == 0
	for i, r := range rows {
		switch r.Type {
		case "S":
			number++
			inside = true
			if number == subtask {
				at, found = i+1, true
			}
		case "E":
			inside = false
		default:
			loose = loose || !inside
		}
	}
	if !found || subtask == 0 && !loose {
		return subtaskNeeded(number)
	}
	order := 1
	if at > 0 {
		order = rows[at-1].Order + 1
	} else if len(rows) > 0 {
		order = rows[0].Order
	}
	// The later rows move on by the same, so that they stay in order.
	if later := rows[at:]; len(later) > 0 && later[0].Order < order+len(examples) {
		ids := make([]uint, len(later))
		for i, r := range later {
			ids[i] = r.ID
		}
		if err := tx.Model(&models.ProblemTestCase{}).Where("id IN ?", ids).
			Update("order", gorm.Expr("`order` + ?", order+len(examples)-later[0].Order)).Error; err != nil {
			return err
		}
	}
	free := freeTestNames(rows, dir)
	for i, e := range examples {
		in, out := free()
		if err := os.WriteFile(filepath.Join(dir, in), []byte(e.Input), 0o600); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, out), []byte(e.Output), 0o600); err != nil {
			return err
		}
		row := models.ProblemTestCase{DatasetID: problemID, Order: order + i, Type: "C", InputFile: in, OutputFile: out}
		if at > 0 {
			row.IsPretest = rows[at-1].IsPretest // the subtask scores them together
		} else {
			points := 1
			row.Points = &points
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}
