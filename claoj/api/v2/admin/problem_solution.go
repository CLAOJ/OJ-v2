package admin

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type solutionInput struct {
	IsMain     bool   `json:"is_main"`
	Name       string `json:"name"`
	LanguageID uint   `json:"language_id"`
	Source     string `json:"source"`
	Expected   string `json:"expected"`
	Version    int    `json:"version"` // that the editor saw; only for a change
}

func (in solutionInput) service() solution.Input {
	return solution.Input{IsMain: in.IsMain, Name: in.Name, LanguageID: in.LanguageID, Source: in.Source, Expected: in.Expected}
}

type solutionRunCase struct {
	Case     int     `json:"case"`
	Batch    *int    `json:"batch"`
	Status   string  `json:"status"`
	Time     float64 `json:"time"`
	Memory   float64 `json:"memory"`
	Feedback string  `json:"feedback"`
}

type solutionRun struct {
	Status      string            `json:"status"`
	Result      string            `json:"result"` // "" while it runs
	Slowest     float64           `json:"slowest"`
	SlowestCase int               `json:"slowest_case"`
	Memory      float64           `json:"memory"`
	FirstFailed int               `json:"first_failed"` // 0 when every test passed
	Passed      int               `json:"passed"`
	Total       int               `json:"total"` // tests judged so far
	Error       string            `json:"error"`
	FinishedAt  *time.Time        `json:"finished_at"`
	Cases       []solutionRunCase `json:"cases"`
}

type solutionItem struct {
	ID          uint         `json:"id"`
	IsMain      bool         `json:"is_main"`
	Name        string       `json:"name"`
	Language    gin.H        `json:"language"`
	Source      string       `json:"source"`
	Expected    string       `json:"expected"`
	Version     int          `json:"version"`
	State       string       `json:"state"`
	TimeLimit   float64      `json:"time_limit"`
	MemoryLimit uint         `json:"memory_limit"` // KB
	Run         *solutionRun `json:"run"`
}

func showRun(r *solution.Run) *solutionRun {
	if r == nil {
		return nil
	}
	out := &solutionRun{Status: r.Status, Total: len(r.Cases), Error: r.Error, FinishedAt: r.FinishedAt, Cases: []solutionRunCase{}}
	if r.FinishedAt != nil {
		out.Result = r.Result()
	}
	for _, c := range r.Cases {
		out.Cases = append(out.Cases, solutionRunCase{c.Case, c.Batch, c.Status, c.Time, c.Memory, c.Feedback})
		if c.Time > out.Slowest || out.SlowestCase == 0 {
			out.Slowest, out.SlowestCase = c.Time, c.Case
		}
		out.Memory = max(out.Memory, c.Memory)
		switch {
		case c.Status == "AC":
			out.Passed++
		case c.Status != "SC" && out.FirstFailed == 0:
			out.FirstFailed = c.Case
		}
	}
	return out
}

// AdminProblemSolutionList - GET /api/v2/admin/problem/:code/solutions
// The sample code and the check codes of a problem, with their last runs.
func AdminProblemSolutionList(c *gin.Context) {
	if p, ok := solutionProblem(c); ok {
		showSolutions(c, p)
	}
}

// AdminProblemSolutionCreate - POST /api/v2/admin/problem/:code/solutions
func AdminProblemSolutionCreate(c *gin.Context) { saveSolution(c, false) }

// AdminProblemSolutionUpdate - PATCH /api/v2/admin/problem/:code/solution/:id
func AdminProblemSolutionUpdate(c *gin.Context) { saveSolution(c, true) }

func saveSolution(c *gin.Context, change bool) {
	p, ok := solutionProblem(c)
	if !ok {
		return
	}
	var in solutionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the request cannot be read"})
		return
	}
	by, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "user profile not found"})
		return
	}
	var err error
	if change {
		_, err = solution.Update(p.ID, solutionID(c), in.Version, in.service(), by)
	} else {
		_, err = solution.Create(p.ID, in.service(), by)
	}
	if err != nil {
		refuseSolution(c, err)
		return
	}
	showSolutions(c, p)
}

// AdminProblemSolutionDelete - DELETE /api/v2/admin/problem/:code/solution/:id
func AdminProblemSolutionDelete(c *gin.Context) {
	p, ok := solutionProblem(c)
	if !ok {
		return
	}
	runs, err := solution.Delete(p.ID, solutionID(c))
	if err != nil {
		refuseSolution(c, err)
		return
	}
	dropRuns(runs)
	showSolutions(c, p)
}

// AdminProblemSolutionRun queues codes of the problem for the judges.
// POST /api/v2/admin/problem/:code/solutions/run
func AdminProblemSolutionRun(c *gin.Context) {
	p, ok := solutionProblem(c)
	if !ok {
		return
	}
	var in struct {
		IDs []uint `json:"ids"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "the request cannot be read"})
		return
	}
	// Running code is submitting: who may not do that cannot do it here either.
	if by, ok := auth.CurrentProfileID(c); ok {
		row, err := restriction.Active(db.DB, by, restriction.KindSubmit, time.Now())
		if err != nil {
			refuseSolution(c, err)
			return
		}
		if row != nil {
			auth.RestrictedJSON(c, row)
			return
		}
	}
	// The tests that are saved are judged, not those that the judges still have.
	if problemdata.SyncError(p.Code) != "" {
		if reason, failed := judgeSync(p)["judge_sync_error"]; failed {
			c.JSON(http.StatusConflict, gin.H{"error": reason, "code": "tests_not_synced"})
			return
		}
	}
	if problem.LacksTests(&p) {
		c.JSON(http.StatusConflict, gin.H{"error": "this problem has no tests yet, so it cannot be judged", "code": "no_tests"})
		return
	}
	started, replaced, err := solution.Start(p, in.IDs)
	if err != nil {
		refuseSolution(c, err)
		return
	}
	dropRuns(replaced)
	for _, run := range started {
		if err := jobs.EnqueueRun(run); err != nil {
			// It is saved: jobs.RunLostSubmissionLoop queues it once Redis is back.
			log.Printf("queue run %d: %v", run, err)
		}
	}
	showSolutions(c, p)
}

func dropRuns(runs []uint) {
	for _, run := range runs {
		jobs.DropRun(run)
	}
}

func solutionProblem(c *gin.Context) (models.Problem, bool) {
	p, err := GetProblemByCode(c.Param("code"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
	} else if err != nil {
		refuseSolution(c, err)
	}
	return p, err == nil
}

// solutionID is 0, which no code has, for anything but a number.
func solutionID(c *gin.Context) uint {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	return uint(id)
}

func showSolutions(c *gin.Context, p models.Problem) {
	codes, err := solution.List(p)
	if err != nil {
		refuseSolution(c, err)
		return
	}
	items := make([]solutionItem, len(codes))
	for i, s := range codes {
		items[i] = solutionItem{
			ID: s.ID, IsMain: s.IsMain, Name: s.Name, Source: s.Source, Expected: s.Expected, Version: s.Version,
			Language: gin.H{"id": s.Language.ID, "key": s.Language.Key, "name": s.Language.Name},
			State:    s.State, TimeLimit: s.Limits.Time, MemoryLimit: s.Limits.Memory, Run: showRun(s.Run),
		}
	}
	languages, err := solution.Languages(p.ID)
	if err != nil {
		refuseSolution(c, err)
		return
	}
	choices := make([]gin.H, len(languages))
	for i, l := range languages {
		choices[i] = gin.H{"id": l.ID, "key": l.Key, "name": l.Name}
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "languages": choices})
}

func refuseSolution(c *gin.Context, err error) {
	for _, r := range []struct {
		err    error
		status int
		code   string
	}{
		{solution.ErrNotFound, http.StatusNotFound, "solution_missing"},
		{solution.ErrChanged, http.StatusConflict, "solution_changed"},
		{solution.ErrExists, http.StatusConflict, "solution_exists"},
		{solution.ErrFull, http.StatusConflict, "solutions_full"},
		{solution.ErrSource, http.StatusBadRequest, "solution_source"},
		{solution.ErrLanguage, http.StatusBadRequest, "solution_language"},
		{solution.ErrName, http.StatusBadRequest, "solution_name"},
		{solution.ErrExpected, http.StatusBadRequest, "solution_expected"},
	} {
		if errors.Is(err, r.err) {
			c.JSON(r.status, gin.H{"error": r.err.Error(), "code": r.code})
			return
		}
	}
	log.Printf("problem solutions: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
}
