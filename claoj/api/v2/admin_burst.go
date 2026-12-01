package v2

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/burst"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type adminBurstItem struct {
	ID          uint      `json:"id"`
	UserID      uint      `json:"user_id"`
	Username    string    `json:"username"`
	Problems    int       `json:"problems"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	Score       float64   `json:"score"`
	Status      string    `json:"status"`
	Signals     string    `gorm:"column:signals" json:"-"`
}

type adminBurstSubmission struct {
	ID          uint      `json:"id"`
	ProblemID   uint      `json:"problem_id"`
	Problem     string    `json:"problem"`
	ProblemName string    `json:"problem_name"`
	Time        time.Time `json:"time"`
	Verdict     string    `json:"verdict"`
	Language    string    `json:"language"`
	Source      string    `json:"source"`
}

type adminBurstRef struct {
	ProblemID uint   `json:"problem_id"`
	Problem   string `json:"problem"`
	Name      string `json:"name"`
	Language  string `json:"language"`
	Cached    bool   `json:"cached"`
}

// AdminBurstFlagList - GET /admin/burst-flags
func AdminBurstFlagList(c *gin.Context) {
	status := c.DefaultQuery("status", "open")
	switch status {
	case "open", "dismissed", "actioned":
	default:
		c.JSON(http.StatusBadRequest, apiUserError("status must be open, dismissed or actioned"))
		return
	}
	rows := []adminBurstItem{} // JSON [] not null: the web reads .length
	if err := db.DB.Table("burst_flag f").
		Select("f.id, f.user_id, au.username AS username, f.window_start, f.window_end, f.score, f.status, f.signals").
		Joins("JOIN judge_profile p ON p.id = f.user_id").
		Joins("JOIN auth_user au ON au.id = p.user_id").
		Where("f.status = ?", status).
		Order("f.score DESC, f.id DESC").Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	for i := range rows {
		rows[i].Problems = burstProblemCount(rows[i].Signals)
	}
	var open int64
	if err := db.DB.Model(&models.BurstFlag{}).Where("status = ?", "open").Count(&open).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "open_count": open})
}

func burstProblemCount(signals string) int {
	var s burst.Signals
	if json.Unmarshal([]byte(signals), &s) != nil {
		return 0
	}
	return s.Problems
}

// rawJSON keeps an empty stored column from breaking the response encoder.
func rawJSON(s string) json.RawMessage {
	if !json.Valid([]byte(s)) {
		return json.RawMessage("null")
	}
	return json.RawMessage(s)
}

// AdminBurstFlagDetail - GET /admin/burst-flag/:id
func AdminBurstFlagDetail(c *gin.Context) {
	flag, ok := loadBurstFlag(c)
	if !ok {
		return
	}
	ids := burstIDs(flag.SubmissionIDs)
	var username string
	if err := db.DB.Table("judge_profile p").Select("au.username AS username").
		Joins("JOIN auth_user au ON au.id = p.user_id").Where("p.id = ?", flag.UserID).
		Scan(&username).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	subs := []adminBurstSubmission{}
	if len(ids) > 0 {
		if err := db.DB.Raw(`
SELECT s.id, s.problem_id, p.code AS problem, p.name AS problem_name, s.date AS time,
       COALESCE(s.result, '') AS verdict, COALESCE(l.common_name, '') AS language,
       COALESCE(src.source, '') AS source
FROM judge_submission s
JOIN judge_problem p ON p.id = s.problem_id
LEFT JOIN judge_language l ON l.id = s.language_id
LEFT JOIN judge_submissionsource src ON src.submission_id = s.id
WHERE s.id IN ?
ORDER BY s.date ASC, s.id ASC`, ids).Scan(&subs).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}

	var history []adminRestrictionItem
	if err := restrictionHistory(flag.UserID, &history); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	now := time.Now()
	for i := range history {
		history[i].Active = history[i].LiftedAt == nil &&
			!history[i].StartsAt.After(now) && (history[i].EndsAt == nil || history[i].EndsAt.After(now))
	}

	plan, err := burstRefPlan(db.DB, ids, burst.RefMaxProblems())
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	llmCalls := 0
	for _, r := range plan {
		if !r.Cached {
			llmCalls += len(jobs.BurstEfforts)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"id": flag.ID, "user_id": flag.UserID, "username": username,
		"status": flag.Status, "window_start": flag.WindowStart, "window_end": flag.WindowEnd,
		"score": flag.Score, "signals": rawJSON(flag.Signals),
		"decision_note": flag.DecisionNote, "decided_by": flag.DecidedBy, "decided_at": flag.DecidedAt,
		"reference_status": flag.ReferenceStatus, "reference_report": rawJSON(flag.ReferenceReport),
		"created_at":  flag.CreatedAt,
		"submissions": subs, "restrictions": history,
		"reference_plan": plan, "llm_calls": llmCalls,
	})
}

// AdminBurstFlagDecision - POST /admin/burst-flag/:id/decision
func AdminBurstFlagDecision(c *gin.Context) {
	flag, ok := loadBurstFlag(c)
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if input.Status != "dismissed" && input.Status != "actioned" {
		c.JSON(http.StatusBadRequest, apiUserError(`status must be "dismissed" or "actioned"`))
		return
	}
	if flag.Status != "open" {
		c.JSON(http.StatusConflict, apiUserError("flag is already decided"))
		return
	}
	actor, _ := auth.CurrentProfileID(c)
	now := time.Now()
	if err := db.DB.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
		"status": input.Status, "decided_by": actor, "decided_at": now, "decision_note": input.Note,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminBurstFlagArchive - POST /admin/burst-flag/:id/archive
func AdminBurstFlagArchive(c *gin.Context) {
	flag, ok := loadBurstFlag(c)
	if !ok {
		return
	}
	if flag.Status != "open" {
		c.JSON(http.StatusConflict, apiUserError("flag is already decided"))
		return
	}
	ids := burstIDs(flag.SubmissionIDs)
	actor, _ := auth.CurrentProfileID(c)
	now := time.Now()
	var problemIDs []uint
	// Archive first but decide last: a failure in the recompute leaves the flag
	// open, so the same request can be retried instead of stranding stale points.
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Model(&models.Submission{}).Where("id IN ?", ids).
			Update("is_archived", true).Error; err != nil {
			return err
		}
		return tx.Model(&models.Submission{}).Where("id IN ?", ids).
			Distinct().Pluck("problem_id", &problemIDs).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := scoring.CalculateProfilePoints(db.DB, flag.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := achievement.Recompute(db.DB, flag.UserID); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := achievement.RecheckFirstSolvers(db.DB, problemIDs); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := db.DB.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
		"status": "actioned", "decided_by": actor, "decided_at": now, "decision_note": "archived",
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminBurstFlagReferenceCheck - POST /admin/burst-flag/:id/reference-check
func AdminBurstFlagReferenceCheck(c *gin.Context) {
	flag, ok := loadBurstFlag(c)
	if !ok {
		return
	}
	if flag.ReferenceStatus == "running" {
		c.JSON(http.StatusConflict, apiUserError("a reference check is already running"))
		return
	}
	if flag.Status != "open" {
		c.JSON(http.StatusConflict, apiUserError("flag is already decided"))
		return
	}
	if jobs.BurstGenerator() == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "llm_not_configured"})
		return
	}
	var input struct {
		ProblemIDs []uint `json:"problem_ids"`
	}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, apiBindError(err))
			return
		}
	}
	ids := burstIDs(flag.SubmissionIDs)
	plan, err := burstRefPlan(db.DB, ids, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	allowed := map[uint]bool{}
	var order []uint
	for _, r := range plan {
		if !allowed[r.ProblemID] {
			allowed[r.ProblemID] = true
			order = append(order, r.ProblemID)
		}
	}
	var chosen []uint
	if len(input.ProblemIDs) > 0 {
		for _, id := range input.ProblemIDs {
			if allowed[id] && !containsUint(chosen, id) {
				chosen = append(chosen, id)
			}
		}
	} else {
		chosen = order
	}
	if max := burst.RefMaxProblems(); len(chosen) > max {
		chosen = chosen[:max]
	}
	if len(chosen) == 0 {
		c.JSON(http.StatusBadRequest, apiUserError("no problems to check"))
		return
	}
	if err := db.DB.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
		"reference_status": "running", "reference_report": "",
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := jobs.EnqueueBurstReference(flag.ID, chosen); err != nil {
		raw, _ := json.Marshal(map[string]string{"error": err.Error()})
		db.DB.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
			"reference_status": "failed", "reference_report": string(raw),
		})
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func containsUint(ids []uint, id uint) bool {
	for _, have := range ids {
		if have == id {
			return true
		}
	}
	return false
}

// AdminBurstFlagReport - GET /admin/burst-flag/:id/report/*path
func AdminBurstFlagReport(c *gin.Context) {
	flag, ok := loadBurstFlag(c)
	if !ok {
		return
	}
	serveReportFile(c, jobs.BurstReportDir(flag.ID))
}

func loadBurstFlag(c *gin.Context) (models.BurstFlag, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid flag ID"))
		return models.BurstFlag{}, false
	}
	var flag models.BurstFlag
	if err := db.DB.First(&flag, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("flag not found"))
			return flag, false
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return flag, false
	}
	return flag, true
}

func burstIDs(raw string) []uint {
	var ids []uint
	_ = json.Unmarshal([]byte(raw), &ids)
	return ids
}

// burstRefPlan lists the flag's problems hardest first (fewest distinct
// solvers), each with the burst's languages and whether a reference is cached.
// maxProblems <= 0 means every problem.
func burstRefPlan(database *gorm.DB, ids []uint, maxProblems int) ([]adminBurstRef, error) {
	plan := []adminBurstRef{}
	if len(ids) == 0 {
		return plan, nil
	}
	var probs []struct {
		ProblemID uint
		Problem   string
		Name      string
	}
	if err := database.Raw(`
SELECT DISTINCT s.problem_id, p.code AS problem, p.name AS name
FROM judge_submission s JOIN judge_problem p ON p.id = s.problem_id
WHERE s.id IN ? AND s.result = 'AC'`, ids).Scan(&probs).Error; err != nil {
		return nil, err
	}
	if len(probs) == 0 {
		return plan, nil
	}
	problemIDs := make([]uint, len(probs))
	for i, p := range probs {
		problemIDs[i] = p.ProblemID
	}
	// judge_problem.ac_rate is stale on v2 (0 on problems with ACs), so the
	// rate is computed live: AC submissions / all submissions, archived excluded.
	var counts []struct {
		ProblemID uint
		N         int
		Rate      float64
	}
	if err := database.Raw(`SELECT problem_id,
  COUNT(DISTINCT CASE WHEN result = 'AC' THEN user_id END) AS n,
  SUM(CASE WHEN result = 'AC' THEN 1 ELSE 0 END) * 1.0 / COUNT(*) AS rate
FROM judge_submission WHERE problem_id IN ? AND is_archived = 0 GROUP BY problem_id`, problemIDs).
		Scan(&counts).Error; err != nil {
		return nil, err
	}
	solvers := map[uint]int{}
	rate := map[uint]float64{}
	for _, c := range counts {
		solvers[c.ProblemID] = c.N
		rate[c.ProblemID] = c.Rate
	}
	// Lowest AC rate first (points do not track difficulty here);
	// fewest solvers breaks ties.
	sort.Slice(probs, func(i, j int) bool {
		if rate[probs[i].ProblemID] != rate[probs[j].ProblemID] {
			return rate[probs[i].ProblemID] < rate[probs[j].ProblemID]
		}
		if solvers[probs[i].ProblemID] != solvers[probs[j].ProblemID] {
			return solvers[probs[i].ProblemID] < solvers[probs[j].ProblemID]
		}
		return probs[i].ProblemID < probs[j].ProblemID
	})
	if maxProblems > 0 && len(probs) > maxProblems {
		probs = probs[:maxProblems]
	}
	problemIDs = problemIDs[:0]
	for _, p := range probs {
		problemIDs = append(problemIDs, p.ProblemID)
	}

	var langs []struct {
		ProblemID uint
		Language  string
	}
	if err := database.Raw(`SELECT DISTINCT s.problem_id, l.common_name AS language
FROM judge_submission s JOIN judge_language l ON l.id = s.language_id
WHERE s.id IN ? AND s.result = 'AC' ORDER BY s.problem_id, language`, ids).Scan(&langs).Error; err != nil {
		return nil, err
	}
	var refs []struct {
		ProblemID uint
		Language  string
	}
	if err := database.Table("plagiarism_ai_reference").
		Select("problem_id, language").Where("problem_id IN ?", problemIDs).
		Scan(&refs).Error; err != nil {
		return nil, err
	}
	cached := map[uint]map[string]bool{}
	for _, r := range refs {
		if cached[r.ProblemID] == nil {
			cached[r.ProblemID] = map[string]bool{}
		}
		cached[r.ProblemID][r.Language] = true
	}
	for _, p := range probs {
		for _, l := range langs {
			if l.ProblemID != p.ProblemID {
				continue
			}
			plan = append(plan, adminBurstRef{ProblemID: p.ProblemID, Problem: p.Problem,
				Name: p.Name, Language: l.Language, Cached: cached[p.ProblemID][l.Language]})
		}
	}
	return plan, nil
}
