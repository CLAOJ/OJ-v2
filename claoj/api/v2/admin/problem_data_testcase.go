package admin

import (
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminProblemDataDeleteTestCase - DELETE /api/v2/admin/problem/:code/data/testcase/:id
// A start or end row takes its whole subtask with it, and so does the last test of one.
func AdminProblemDataDeleteTestCase(c *gin.Context) {
	problemCode := c.Param("code")
	testCaseID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var gone, kept []models.ProblemTestCase
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		var rows []models.ProblemTestCase
		if err := tx.Where("dataset_id = ?", problem.ID).Order("`order` ASC, id ASC").Find(&rows).Error; err != nil {
			return err
		}
		at := slices.IndexFunc(rows, func(r models.ProblemTestCase) bool { return uint64(r.ID) == testCaseID })
		if at < 0 {
			return gorm.ErrRecordNotFound
		}
		from, to := deletedWith(rows, at)
		gone, kept = slices.Clone(rows[from:to]), slices.Concat(rows[:from], rows[to:])
		if gone[0].Type == "S" {
			if err := dropDependency(tx, rows, from); err != nil {
				return err
			}
		}
		ids := make([]uint, len(gone))
		for i, r := range gone {
			ids[i] = r.ID
		}
		return tx.Where("id IN ?", ids).Delete(&models.ProblemTestCase{}).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "test case not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete test case"})
		return
	}

	// Files go after the rows, and only those that no other test uses.
	used := map[string]bool{"": true} // S/E rows have no files
	for _, r := range kept {
		used[r.InputFile], used[r.OutputFile] = true, true
	}
	dataDir := filepath.Join("data", "problems", problemCode, "testcase")
	for _, r := range gone {
		for _, name := range []string{r.InputFile, r.OutputFile} {
			if path := filepath.Join(dataDir, name); !used[name] && strings.HasPrefix(path, dataDir+string(os.PathSeparator)) {
				os.Remove(path)
			}
		}
	}

	resp := judgeSyncDeleted(problem)
	resp["message"], resp["deleted"] = "test case deleted", len(gone)
	c.JSON(http.StatusOK, resp)
}

// deletedWith is the range of rows that go when rows[at] is deleted: itself, or the
// whole subtask when it starts or ends one or is its only test.
func deletedWith(rows []models.ProblemTestCase, at int) (from, to int) {
	from = at
	for from >= 0 && rows[from].Type != "S" {
		if from < at && rows[from].Type == "E" {
			return at, at + 1 // in no subtask
		}
		from--
	}
	if from < 0 {
		return at, at + 1
	}
	to, tests := from+1, 0
	for ; to < len(rows) && rows[to].Type == "C"; to++ {
		tests++
	}
	if to < len(rows) && rows[to].Type == "E" {
		to++
	}
	if rows[at].Type == "C" && tests > 1 {
		return at, at + 1
	}
	return from, to
}

// dropDependency takes the subtask that starts at rows[at] out of the dependencies of
// the later ones, which name subtasks by their number.
func dropDependency(tx *gorm.DB, rows []models.ProblemTestCase, at int) error {
	number := 0
	for _, r := range rows[:at+1] {
		if r.Type == "S" {
			number++
		}
	}
	for _, r := range rows[at+1:] {
		if r.Type != "S" || r.BatchDependencies == "" {
			continue
		}
		var deps []string
		for _, d := range strings.Split(r.BatchDependencies, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(d))
			if err != nil || n == number {
				continue
			}
			if n > number {
				n--
			}
			deps = append(deps, strconv.Itoa(n))
		}
		joined := strings.Join(deps, ",")
		if joined == r.BatchDependencies {
			continue
		}
		if err := tx.Model(&models.ProblemTestCase{}).Where("id = ?", r.ID).
			Update("batch_dependencies", joined).Error; err != nil {
			return err
		}
	}
	return nil
}

// AdminProblemDataDeleteAllTestCases - DELETE /api/v2/admin/problem/:code/data/testcases
// Removes every test case row of the problem and its input/output files; other
// data files (checker, generator) stay.
func AdminProblemDataDeleteAllTestCases(c *gin.Context) {
	problemCode := c.Param("code")
	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var testCases []models.ProblemTestCase
	if err := db.DB.Where("dataset_id = ?", problem.ID).Find(&testCases).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load test cases"})
		return
	}
	if err := db.DB.Where("dataset_id = ?", problem.ID).Delete(&models.ProblemTestCase{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete test cases"})
		return
	}

	// Files go after the rows, so a failed delete never leaves rows without files.
	dataDir := filepath.Clean(filepath.Join("data", "problems", problemCode, "testcase"))
	for _, tc := range testCases {
		for _, name := range []string{tc.InputFile, tc.OutputFile} {
			path := filepath.Join(dataDir, name)
			if name != "" && strings.HasPrefix(path, dataDir+string(os.PathSeparator)) {
				os.Remove(path)
			}
		}
	}

	// Without rows nothing was deleted: the judges may have tests of the old site.
	resp := passOn(problem, len(testCases) > 0)
	resp["message"] = "test cases deleted"
	deleted := 0
	for _, tc := range testCases {
		if tc.Type != "S" && tc.Type != "E" {
			deleted++
		}
	}
	resp["deleted"] = deleted
	c.JSON(http.StatusOK, resp)
}

// TestCaseReorderRequest - PATCH /api/v2/admin/problem/:code/data/reorder
type TestCaseReorderRequest struct {
	TestCases []struct {
		ID    uint `json:"id"`
		Order int  `json:"order"`
	} `json:"test_cases" binding:"required"`
}

// orderRefusal is why tests cannot be put in the order that was asked for.
type orderRefusal struct{ code, text string }

func (r orderRefusal) Error() string { return r.text }

var (
	errTestsChanged    = orderRefusal{"tests_changed", "the tests of this problem have changed; load them again"}
	errDependencyOrder = orderRefusal{"dependency_order", "a subtask must stay after the subtasks it needs"}
	errSubtaskOrder    = orderRefusal{"subtask_order", "every subtask must keep its start, its tests and its end together"}
)

// subtaskOf tells for every test the start row of its subtask, 0 for a loose one.
func subtaskOf(rows []models.ProblemTestCase) map[uint]uint {
	in, open := map[uint]uint{}, uint(0)
	for _, r := range rows {
		switch r.Type {
		case "S":
			open = r.ID
		case "E":
			open = 0
		default:
			in[r.ID] = open
		}
	}
	return in
}

// reordered puts rows, which are in their present order, in the new one. Subtasks
// need others by number, so those numbers follow the subtasks they stand for.
func reordered(rows []models.ProblemTestCase, order map[uint]int) ([]models.ProblemTestCase, error) {
	if len(order) != len(rows) {
		return nil, errTestsChanged
	}
	var old []uint // the subtasks by their present number
	moved, taken := slices.Clone(rows), map[int]bool{}
	for i, r := range rows {
		n, ok := order[r.ID]
		if !ok || taken[n] {
			return nil, errTestsChanged
		}
		taken[n] = true
		moved[i].Order = n
		if r.Type == "S" {
			old = append(old, r.ID)
		}
	}
	slices.SortFunc(moved, func(a, b models.ProblemTestCase) int { return a.Order - b.Order })

	number := make(map[uint]int, len(old))
	for i := range moved {
		r := &moved[i]
		if r.Type != "S" {
			continue
		}
		number[r.ID] = len(number) + 1
		var deps []string
		for _, d := range strings.Split(r.BatchDependencies, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(d))
			if err != nil || n < 1 || n > len(old) {
				continue // it never stood for a subtask
			}
			now, earlier := number[old[n-1]]
			if !earlier || old[n-1] == r.ID {
				return nil, errDependencyOrder
			}
			deps = append(deps, strconv.Itoa(now))
		}
		r.BatchDependencies = strings.Join(deps, ",")
	}
	// A list that was broken before may be put right step by step.
	if _, err := judgeCases(rows); err == nil {
		// A subtask without an end row would take in the loose test after it.
		if _, err := judgeCases(moved); err != nil || !maps.Equal(subtaskOf(rows), subtaskOf(moved)) {
			return nil, errSubtaskOrder
		}
	}
	return moved, nil
}

// AdminProblemDataReorder - PATCH /api/v2/admin/problem/:code/data/reorder
func AdminProblemDataReorder(c *gin.Context) {
	problemCode := c.Param("code")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var req TestCaseReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order := make(map[uint]int, len(req.TestCases))
	for _, tc := range req.TestCases {
		order[tc.ID] = tc.Order
	}
	if len(order) != len(req.TestCases) {
		c.JSON(http.StatusConflict, gin.H{"error": errTestsChanged.text, "code": errTestsChanged.code})
		return
	}
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		var rows []models.ProblemTestCase
		if err := tx.Where("dataset_id = ?", problem.ID).Order("`order`, id").Find(&rows).Error; err != nil {
			return err
		}
		moved, err := reordered(rows, order)
		if err != nil {
			return err
		}
		before := make(map[uint]models.ProblemTestCase, len(rows))
		for _, r := range rows {
			before[r.ID] = r
		}
		for _, r := range moved {
			if r.Order == before[r.ID].Order && r.BatchDependencies == before[r.ID].BatchDependencies {
				continue
			}
			if err := tx.Model(&models.ProblemTestCase{}).Where("id = ?", r.ID).
				Updates(map[string]any{"order": r.Order, "batch_dependencies": r.BatchDependencies}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	var refusal orderRefusal
	if errors.As(err, &refusal) {
		c.JSON(http.StatusConflict, gin.H{"error": refusal.text, "code": refusal.code})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := judgeSync(problem)
	resp["message"] = "test cases reordered"
	c.JSON(http.StatusOK, resp)
}

// TestCaseContentResponse - GET /api/v2/admin/problem/:code/data/testcase/:id/content
type TestCaseContentResponse struct {
	ID         uint   `json:"id"`
	Order      int    `json:"order"`
	InputData  string `json:"input_data"`
	OutputData string `json:"output_data"`
	Encoding   string `json:"encoding"`
}

// AdminProblemDataTestCaseContent - GET /api/v2/admin/problem/:code/data/testcase/:id/content
func AdminProblemDataTestCaseContent(c *gin.Context) {
	problemCode := c.Param("code")
	testCaseID := c.Param("id")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var testCase models.ProblemTestCase
	if err := db.DB.Where("id = ? AND dataset_id = ?", testCaseID, problem.ID).First(&testCase).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "test case not found"})
		return
	}

	inputData, inCut := testCaseFile(problemCode, testCase.InputFile)
	outputData, outCut := testCaseFile(problemCode, testCase.OutputFile)

	c.JSON(http.StatusOK, gin.H{
		"id":          testCase.ID,
		"order":       testCase.Order,
		"input_data":  inputData,
		"output_data": outputData,
		"truncated":   inCut || outCut,
		"encoding":    "utf-8",
	})
}

// testCaseContentLimit caps each file shown in the admin preview.
const testCaseContentLimit = 256 << 10

// testCaseFile reads a test file from the judges' archive (v1 layout), falling
// back to the v2-local data/problems/<code>/testcase/ directory.
func testCaseFile(code, name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if a, err := problemdata.Open(code); err == nil {
		defer a.Close()
		if s, cut, err := a.Read(name, testCaseContentLimit); err == nil {
			return s, cut
		}
	}
	dir := filepath.Clean(filepath.Join("data", "problems", code, "testcase"))
	path := filepath.Join(dir, name)
	if !strings.HasPrefix(path, dir+string(os.PathSeparator)) {
		return "", false
	}
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, testCaseContentLimit+1))
	cut := len(data) > testCaseContentLimit
	if cut {
		data = data[:testCaseContentLimit]
	}
	return strings.ToValidUTF8(string(data), ""), cut
}

// TestCaseUpdateRequest - PATCH /api/v2/admin/problem/:code/data/testcase/:id
type TestCaseUpdateRequest struct {
	InputData  *string `json:"input_data"` // "" empties the file, a missing field leaves it
	OutputData *string `json:"output_data"`
	Order      *int    `json:"order"`
	Points     *int    `json:"points"`
	IsPretest  *bool   `json:"is_pretest"`
	Type       string  `json:"type"`
}

// AdminProblemDataTestCaseUpdate - PATCH /api/v2/admin/problem/:code/data/testcase/:id
func AdminProblemDataTestCaseUpdate(c *gin.Context) {
	problemCode := c.Param("code")
	testCaseID := c.Param("id")

	problem, err := GetProblemByCode(problemCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var testCase models.ProblemTestCase
	if err := db.DB.Where("id = ? AND dataset_id = ?", testCaseID, problem.ID).First(&testCase).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "test case not found"})
		return
	}

	var req TestCaseUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Type != "" && !strings.Contains(",C,S,E,", ","+req.Type+",") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type must be C, S or E"})
		return
	}
	type file struct {
		name    string
		content *string
	}
	var changed []file
	for _, f := range []file{{testCase.InputFile, req.InputData}, {testCase.OutputFile, req.OutputData}} {
		if f.content == nil {
			continue
		}
		if f.name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "this test has no such file"})
			return
		}
		changed = append(changed, f)
	}
	if auth.LimitedAuthor(c) {
		dir := filepath.Join("data", "problems", problemCode, "testcase")
		var grows int64 // what the new content adds to the files it replaces
		for _, f := range changed {
			grows += int64(len(*f.content))
			if info, err := os.Stat(filepath.Join(dir, f.name)); err == nil {
				grows -= info.Size()
			}
		}
		if grows > 0 && folderSize(dir)+grows > draftTestBytes {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": errDraftFull})
			return
		}
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		updates := make(map[string]interface{})

		if req.Order != nil {
			updates["order"] = *req.Order
		}
		if req.Points != nil {
			updates["points"] = *req.Points
		}
		if req.IsPretest != nil {
			updates["is_pretest"] = *req.IsPretest
		}
		if req.Type != "" {
			updates["type"] = req.Type
		}

		if len(updates) > 0 {
			if err := tx.Model(&testCase).Updates(updates).Error; err != nil {
				return err
			}
		}

		// Update file contents
		if len(changed) > 0 {
			dataDir := filepath.Join("data", "problems", problemCode, "testcase")
			if err := os.MkdirAll(dataDir, 0755); err != nil {
				return err
			}
			for _, f := range changed {
				if err := os.WriteFile(filepath.Join(dataDir, f.name), []byte(*f.content), 0600); err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := judgeSync(problem)
	resp["message"] = "test case updated"
	c.JSON(http.StatusOK, resp)
}
