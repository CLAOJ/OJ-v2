package v2

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	problemsvc "github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProblemList – GET /api/v2/problems
// @Description List all public problems with pagination, filtering, and sorting.
// @Tags Problems
// @Summary List problems
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(20)
// @Param search query string false "Search by problem code or name"
// @Param group query string false "Filter by problem group (id or full name)"
// @Param type query []int false "Filter by problem type ids (repeated or comma-separated)"
// @Param has_editorial query string false "Filter by a public editorial: 1/true or 0/false"
// @Param points_min query float64 false "Minimum points"
// @Param points_max query float64 false "Maximum points"
// @Param status query string false "Filter by status: solved, unsolved (requires login)"
// @Param sort query string false "Sort field: code, name, points, ac_rate, user_count" default(code)
// @Param order query string false "Sort order: asc, desc" default(asc)
// @Success 200 {object} map[string]interface{} "Paginated list of problems"
// @Router /problems [get]
// solvedSubmissionSQL is v1's "completed" rule (user_completed_ids): a fully
// solved, unarchived AC by the bound profile id.
const solvedSubmissionSQL = "user_id = ? AND " + fullSolveSQL

const fullSolveSQL = "result = 'AC' AND is_archived = 0 AND case_points >= case_total"

func ProblemList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	search := c.Query("search")
	group := c.Query("group")
	pointsMin := c.Query("points_min")
	pointsMax := c.Query("points_max")
	status := c.Query("status") // solved, unsolved
	sortField := c.DefaultQuery("sort", "code")
	order := c.DefaultQuery("order", "asc")

	// judge_submission.user_id is a judge_profile.id FK - resolve the
	// request user's profile id, not the auth_user id from the context.
	profileID := uint(0)
	if pid, ok := auth.CurrentProfileID(c); ok {
		profileID = pid
	}

	// Restrict to problems the requesting user may see. Without this,
	// organization-private problems (is_public + is_organization_private) leak
	// to every user (Django parity: Problem.get_visible_problems).
	// Filters are applied to a bare Model query so the same statement can be
	// branched (via Session) into both a COUNT and the page fetch. Counting a
	// query that carries an explicit multi-column Select produces invalid SQL.
	// Unlike v1, taking part in a contest does not narrow this list; it adds the
	// contest's private problems, which the participant may open.
	visExpr, visArgs := auth.VisibleProblemFilter(c)
	if live, ok := auth.CurrentLiveContest(c); ok {
		visExpr = "(" + visExpr + " OR judge_problem.id IN (SELECT problem_id FROM judge_contestproblem WHERE contest_id = ?))"
		visArgs = append(visArgs, live.ID)
	}
	q := db.DB.Model(&models.Problem{}).Where(visExpr, visArgs...)

	if search != "" {
		q = q.Where("(judge_problem.code LIKE ? OR judge_problem.name LIKE ?)", "%"+search+"%", "%"+search+"%")
	}
	if group != "" {
		// The list sends a group id; a name substring is still accepted for
		// bookmarked v1-style URLs.
		if gid, err := strconv.ParseUint(group, 10, 64); err == nil {
			q = q.Where("judge_problem.group_id = ?", gid)
		} else {
			q = q.Joins("JOIN judge_problemgroup ON judge_problemgroup.id = judge_problem.group_id").
				Where("judge_problemgroup.full_name LIKE ?", "%"+group+"%")
		}
	}
	// A problem matches when it carries any of the selected types. The
	// subquery keeps one row per problem, so COUNT stays correct.
	if typeIDs, requested := problemTypeIDs(c); requested {
		if len(typeIDs) == 0 {
			// v1 narrows on an all-invalid type filter; it never widens it
			// back to every problem.
			q = q.Where("1 = 0")
		} else {
			q = q.Where("judge_problem.id IN (SELECT problem_id FROM judge_problem_types WHERE problemtype_id IN ?)", typeIDs)
			// Matching would tell the topic of a problem of the running mock exam.
			if ids := auth.ClosedProblemIDs(c); len(ids) > 0 {
				q = q.Where("judge_problem.id NOT IN ?", ids)
			}
		}
	}
	switch c.Query("has_editorial") {
	case "1", "true":
		q = q.Where(hasPublicEditorialSQL, time.Now())
	case "0", "false":
		q = q.Where("NOT "+hasPublicEditorialSQL, time.Now())
	}
	if pointsMin != "" {
		q = q.Where("judge_problem.points >= ?", pointsMin)
	}
	if pointsMax != "" {
		q = q.Where("judge_problem.points <= ?", pointsMax)
	}

	// v1 user_completed_ids: a fully solved, unarchived AC.
	if status == "solved" && profileID > 0 {
		q = q.Where("judge_problem.id IN (SELECT problem_id FROM judge_submission WHERE "+solvedSubmissionSQL+")", profileID)
	} else if status == "unsolved" && profileID > 0 {
		q = q.Where("judge_problem.id NOT IN (SELECT problem_id FROM judge_submission WHERE "+solvedSubmissionSQL+")", profileID)
	}

	// Validate sort field
	validSorts := map[string]string{
		"code":       "code",
		"name":       "name",
		"points":     "points",
		"ac_rate":    "ac_rate",
		"user_count": "user_count",
		// v1's problem list opens newest first.
		"date": "date",
	}
	dbField, ok := validSorts[sortField]
	// sort=solved: the viewer's solved problems first (asc) or last (desc),
	// then easiest first. The profile's topic links open the list this way.
	bySolved := sortField == "solved"
	if bySolved {
		dbField = "points"
	} else if !ok {
		dbField = "code"
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	fetch := q.Session(&gorm.Session{})
	secondary := order
	if bySolved {
		secondary = "asc"
		if profileID > 0 {
			// A distinct derived table: at most one row per problem, so the
			// join keeps the page's rows (the COUNT above runs without it).
			fetch = fetch.
				Joins("LEFT JOIN (SELECT DISTINCT problem_id FROM judge_submission WHERE "+solvedSubmissionSQL+") solved ON solved.problem_id = judge_problem.id", profileID).
				Order("solved.problem_id IS NULL " + order)
		}
	}
	var problems []models.Problem
	if err := fetch.
		Preload("Group").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problem.points, judge_problem.partial, judge_problem.is_public, judge_problem.is_organization_private, judge_problem.user_count, judge_problem.ac_rate, judge_problem.group_id, judge_problem.date").
		Order("judge_problem." + dbField + " " + secondary).
		Order("judge_problem.id " + secondary). // stable pages when dates tie or are NULL
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, apiListWithTotal(problemListItems(c, problems, profileID), total))
}

// problemListItem is the public problem-list row shape, shared with the
// organization problems tab so both lists always look the same.
type problemListItem struct {
	ID        uint    `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Points    float64 `json:"points"`
	Partial   bool    `json:"partial"`
	UserCount int     `json:"user_count"`
	AcRate    float64 `json:"ac_rate"`
	Group     string  `json:"group"`
	// Type full names, sorted; [] when the problem has none. The list page
	// shows them in a column the visitor can turn on.
	Types    []problemTypeItem `json:"types"`
	IsSolved bool              `json:"is_solved"`
	// The list tags these: solves here do not count for the streak.
	IsOrganizationPrivate bool                      `json:"is_organization_private"`
	Organizations         []problemOrganizationItem `json:"organizations"`
}

// problemListItems builds those rows, flagging what profileID already solved
// (0 = anonymous, nothing is flagged).
func problemListItems(c *gin.Context, problems []models.Problem, profileID uint) []problemListItem {
	solvedIDs := make(map[uint]bool)
	if profileID > 0 {
		var solved []uint
		db.DB.Table("judge_submission").
			Where(solvedSubmissionSQL, profileID).
			Distinct("problem_id").
			Pluck("problem_id", &solved)
		for _, id := range solved {
			solvedIDs[id] = true
		}
	}

	typesByProblem := problemTypesByID(problems)
	orgsByProblem := problemOrganizationsByID(problems)

	items := make([]problemListItem, len(problems))
	for i, p := range problems {
		types := typesByProblem[p.ID]
		if types == nil || auth.ProblemClosed(c, p.ID) {
			types = []problemTypeItem{}
		}
		orgs := orgsByProblem[p.ID]
		if orgs == nil {
			orgs = []problemOrganizationItem{}
		}
		items[i] = problemListItem{
			ID:        p.ID,
			Code:      p.Code,
			Name:      p.Name,
			Points:    p.Points,
			Partial:   p.Partial,
			UserCount: p.UserCount,
			AcRate:    p.AcRate,
			Group:     p.Group.FullName,
			Types:     types,
			IsSolved:  solvedIDs[p.ID],

			IsOrganizationPrivate: p.IsOrganizationPrivate,
			Organizations:         orgs,
		}
	}
	return items
}

// problemTypesByID loads the types of every listed problem in one query,
// keyed by problem id and sorted by full name.
func problemTypesByID(problems []models.Problem) map[uint][]problemTypeItem {
	byID := make(map[uint][]problemTypeItem)
	if len(problems) == 0 {
		return byID
	}
	ids := make([]uint, len(problems))
	for i, p := range problems {
		ids[i] = p.ID
	}
	var rows []struct {
		ProblemID uint
		Name      string
		FullName  string
	}
	db.DB.Table("judge_problem_types").
		Select("judge_problem_types.problem_id, judge_problemtype.name, judge_problemtype.full_name").
		Joins("JOIN judge_problemtype ON judge_problemtype.id = judge_problem_types.problemtype_id").
		Where("judge_problem_types.problem_id IN ?", ids).
		Order("judge_problemtype.full_name").
		Scan(&rows)
	for _, r := range rows {
		byID[r.ProblemID] = append(byID[r.ProblemID], problemTypeItem{Slug: r.Name, Name: r.FullName})
	}
	return byID
}

type problemOrganizationItem struct {
	ID   uint   `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// problemOrganizationsByID loads the organizations of the organization-private
// problems among these, keyed by problem id. Unlisted organizations stay
// unnamed, like in the contest ranking.
func problemOrganizationsByID(problems []models.Problem) map[uint][]problemOrganizationItem {
	byID := make(map[uint][]problemOrganizationItem)
	var ids []uint
	for _, p := range problems {
		if p.IsOrganizationPrivate {
			ids = append(ids, p.ID)
		}
	}
	if len(ids) == 0 {
		return byID
	}
	var rows []struct {
		ProblemID uint
		ID        uint
		Slug      string
		Name      string
	}
	db.DB.Table("judge_organization o").
		Select("po.problem_id, o.id, o.slug, o.name").
		Joins("JOIN judge_problem_organizations po ON po.organization_id = o.id").
		Where("po.problem_id IN ? AND o.is_unlisted = ?", ids, false).
		Order("o.name").
		Scan(&rows)
	for _, r := range rows {
		byID[r.ProblemID] = append(byID[r.ProblemID], problemOrganizationItem{ID: r.ID, Slug: r.Slug, Name: r.Name})
	}
	return byID
}

// publicEditorialCondition is the v1 editorial visibility rule
// (Solution.is_accessible_by): public and already published. A NULL publish_on
// is unpublished, so it does not count. Shared with ProblemSolutionExists so
// the editorial tab and the has_editorial filter always agree.
const publicEditorialCondition = `is_public = 1 AND publish_on <= ?`

const hasPublicEditorialSQL = `EXISTS (SELECT 1 FROM judge_solution s` +
	` WHERE s.problem_id = judge_problem.id AND ` + publicEditorialCondition + `)`

// problemTypeIDs reads the `type` filter as repeated params (?type=1&type=2)
// or as one comma-separated value (?type=1,2) and reports whether the filter
// was sent at all. Bad values are dropped; a filter with no valid id stays
// requested so the caller can narrow to nothing instead of widening.
func problemTypeIDs(c *gin.Context) (ids []uint, requested bool) {
	raws := c.QueryArray("type")
	for _, raw := range raws {
		for _, part := range strings.Split(raw, ",") {
			if id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64); err == nil {
				ids = append(ids, uint(id))
			}
		}
	}
	return ids, len(raws) > 0
}

// SuggestProblemList - GET /api/v2/problems/suggest
// @Description Problems still hidden but carrying a suggester, i.e.
// @Description suggestions awaiting review (v1 SuggestList parity). Metadata
// @Description only: no statement content is returned.
// @Tags Problems
// @Summary List suggested problems
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Items per page" default(100)
// @Success 200 {object} map[string]interface{} "Paginated list of suggestions"
// @Failure 403 {object} map[string]interface{} "judge.suggest_new_problem required"
// @Router /problems/suggest [get]
func SuggestProblemList(c *gin.Context) {
	reviewer := auth.HasPerm(c, auth.PermManageSuggestions)
	profileID, ok := auth.CurrentProfileID(c)
	if !ok || (!reviewer && !auth.HasPerm(c, "judge.suggest_new_problem")) {
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to view problem suggestions"))
		return
	}
	page, pageSize := parsePagination(c)

	// v1: Q(is_public=False) & ~Q(suggester=None).
	q := db.DB.Model(&models.Problem{}).
		Where("is_public = ? AND suggester_id IS NOT NULL", false)
	if reviewer {
		// Drafts made from a suggestion are found through it, and one that a contest
		// uses is not a matter of suggestions (auth.CanEditProblem).
		q = q.Where("id NOT IN (SELECT object_id FROM suggestion_draft WHERE kind = ?)", models.SuggestProblem).
			Where("NOT EXISTS (SELECT 1 FROM judge_contestproblem cp WHERE cp.problem_id = judge_problem.id)")
	} else {
		q = q.Where("suggester_id = ?", profileID)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var problems []models.Problem
	if err := q.Session(&gorm.Session{}).
		Preload("Suggester.User").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problem.points, judge_problem.date, judge_problem.suggester_id").
		Order("judge_problem.date DESC, judge_problem.id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type SuggestItem struct {
		Code      string     `json:"code"`
		Name      string     `json:"name"`
		Points    float64    `json:"points"`
		Date      *time.Time `json:"date"`
		Suggester string     `json:"suggester"`
	}

	items := make([]SuggestItem, len(problems))
	for i, p := range problems {
		items[i] = SuggestItem{Code: p.Code, Name: p.Name, Points: p.Points, Date: p.Date}
		if p.Suggester != nil {
			items[i].Suggester = p.Suggester.User.Username
		}
	}
	// Per-user and permission-gated: no shared cache may keep it.
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, apiListWithTotal(items, total))
}

// trendingWindow is how far back the trending box counts solvers.
const trendingWindow = 7 * 24 * time.Hour

// TrendingProblems – GET /api/v2/problems/trending
// The public problems that the most distinct users fully solved in the last 7
// days. user_count in each row is that weekly count, not the all-time column.
// Public problems only, so every visitor (and the anonymous SSR copy) sees the
// same list.
func TrendingProblems(c *gin.Context) {
	var problems []models.Problem
	if err := db.DB.Model(&models.Problem{}).
		Joins(`JOIN (SELECT problem_id, COUNT(DISTINCT user_id) AS solvers FROM judge_submission
			WHERE result = 'AC' AND is_archived = 0 AND case_points >= case_total AND date >= ?
			  AND user_id NOT IN (?)
			GROUP BY problem_id) t ON t.problem_id = judge_problem.id`, time.Now().Add(-trendingWindow), unlistedProfiles()).
		Where("judge_problem.is_public = ? AND judge_problem.is_organization_private = ?", true, false).
		Preload("Group").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problem.points, judge_problem.partial, judge_problem.ac_rate, judge_problem.group_id, t.solvers AS user_count").
		Order("t.solvers DESC, judge_problem.id DESC").
		Limit(5).
		Find(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	pid, _ := auth.CurrentProfileID(c)
	c.JSON(http.StatusOK, apiListWithTotal(problemListItems(c, problems, pid), int64(len(problems))))
}

// RandomProblem – GET /api/v2/problems/random
func RandomProblem(c *gin.Context) {
	var p models.Problem
	visExpr, visArgs := auth.VisibleProblemFilter(c)
	q := db.DB.Where(visExpr, visArgs...)
	// Pick only from what the user has not solved yet.
	if pid, ok := auth.CurrentProfileID(c); ok {
		q = q.Where("judge_problem.id NOT IN (SELECT problem_id FROM judge_submission WHERE "+solvedSubmissionSQL+")", pid)
	}
	if err := q.Order("RAND()").First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("no problem found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiUserError("failed to find a random problem"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": p.Code})
}

// Nested DTOs for the problem detail payload. The json tags are load-bearing:
// claoj-web reads these as lowercase (`languages: {key, name}[]`, `types:
// {name}[]`, `authors: {username}[]` in claoj-web/src/types/index.ts). Without
// tags, encoding/json emits the Go field names and every field reads as
// undefined on the client - which blanked out the submit-language <select>.
type problemLangItem struct {
	Key           string `json:"key"`
	Name          string `json:"name"`
	Extension     string `json:"extension"`
	FileOnly      bool   `json:"file_only"`
	FileSizeLimit int    `json:"file_size_limit"`
}

type problemTypeItem struct {
	// Slug is judge_problemtype.name: the web app keys its English topic
	// names on it. Name is the full (Vietnamese) name.
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type problemAuthorItem struct {
	Username string `json:"username"`
}

// ProblemDetail – GET /api/v2/problem/:code
func ProblemDetail(c *gin.Context) {
	code := c.Param("code")
	var p models.Problem
	if err := db.DB.
		Preload("Types").
		Preload("Group").
		Preload("AllowedLangs").
		Preload("Authors.User").
		Preload("Curators").
		Preload("Testers").
		Preload("License").
		Where("code = ?", code).
		First(&p).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}
	// Django parity (Problem.is_accessible_by): hidden problems stay 404
	// unless the viewer is privileged (superuser, see_private_problem,
	// editor, or tester).
	if !auth.CanViewProblem(c, &p) {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}

	// v1 problem.html shows the ticket link to editors ("Manage tickets") and to
	// users with tickets of their own ("My tickets"); the page decides which
	// one from these two flags.
	canEdit := auth.CanEditProblem(c, &p)
	hasTickets := problemHasTickets(c, &p, canEdit)

	langs := make([]problemLangItem, len(p.AllowedLangs))
	for i, l := range p.AllowedLangs {
		langs[i] = problemLangItem{
			Key:           l.Key,
			Name:          l.Name,
			Extension:     l.Extension,
			FileOnly:      l.FileOnly,
			FileSizeLimit: l.FileSizeLimit,
		}
	}

	types := make([]problemTypeItem, len(p.Types))
	for i, t := range p.Types {
		types[i] = problemTypeItem{Slug: t.Name, Name: t.FullName}
	}
	if auth.ProblemClosed(c, p.ID) {
		types = []problemTypeItem{}
	}

	authors := make([]problemAuthorItem, len(p.Authors))
	for i, a := range p.Authors {
		authors[i] = problemAuthorItem{Username: a.User.Username}
	}

	isSolved := false
	isAttempted := false
	// judge_submission.user_id is a judge_profile.id FK
	if profileID, ok := auth.CurrentProfileID(c); ok {
		var result string
		err := db.DB.Table("judge_submission").
			Select("result").
			Where("user_id = ? AND problem_id = ?", profileID, p.ID).
			Order("points DESC, date DESC").
			Limit(1).
			Pluck("result", &result).Error
		if err == nil && result != "" {
			isAttempted = true
			if result == "AC" {
				isSolved = true
			}
		}
	}

	// v1 problem.html shows the license as a link to /license/<key>, labelled
	// with display (falling back to name). nil when the problem has none.
	var licensePayload interface{}
	if p.License != nil {
		licensePayload = gin.H{
			"id":      p.License.ID,
			"key":     p.License.Key,
			"name":    p.License.Name,
			"link":    p.License.Link,
			"display": p.License.Display,
		}
	}

	ownLimits, err := problemOwnLimits(&p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	sample := "" // only for editors: others need not know that a problem is unproven
	if canEdit {
		if sample, err = sampleState(p); err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}

	orgs := problemOrganizationsByID([]models.Problem{p})[p.ID]
	if orgs == nil {
		orgs = []problemOrganizationItem{}
	}

	c.JSON(http.StatusOK, gin.H{
		"id":             p.ID,
		"code":           p.Code,
		"name":           p.Name,
		"description":    p.Description,
		"is_full_markup": p.IsFullMarkup,
		"points":         p.Points,
		"partial":        p.Partial,
		"time_limit":     p.TimeLimit,
		"memory_limit":   p.MemoryLimit,
		"group":          p.Group.FullName,
		"languages":      langs,
		// The languages that do not follow the limits above.
		"language_limits": ownLimits,
		// Why nobody can submit: "tests", "languages" or "".
		"locked":         problemsvc.Locked(&p, len(p.AllowedLangs)),
		"types":          types,
		"authors":        authors,
		"user_count":     p.UserCount,
		"ac_rate":        p.AcRate,
		"date":           p.Date,
		"is_solved":      isSolved,
		"is_attempted":   isAttempted,
		"pdf_url":        p.PdfURL,
		"license":        licensePayload,
		"can_edit":       canEdit,
		"is_public":      p.IsPublic, // tells an editor that others cannot see it yet
		"sample":         sample,
		// v1 problem.html hides "Edit test data" for these; editors only.
		"is_manually_managed": canEdit && p.IsManuallyManaged,
		"has_tickets":         hasTickets,
		"file_io":             problemFileIO(p.Code),
		// Solves here earn no streak, points or achievements; the page says so.
		"is_organization_private": p.IsOrganizationPrivate,
		"organizations":           orgs,
	})
}

type problemOwnLimit struct {
	Language    string  `json:"language"` // its key
	TimeLimit   float64 `json:"time_limit"`
	MemoryLimit int     `json:"memory_limit"` // KB
}

// problemOwnLimits are the limits of single languages, of those that are allowed.
func problemOwnLimits(p *models.Problem) ([]problemOwnLimit, error) {
	var rows []models.LanguageLimit
	if err := db.DB.Where("problem_id = ?", p.ID).Find(&rows).Error; err != nil {
		return nil, err
	}
	limits := []problemOwnLimit{}
	for _, row := range rows {
		for _, l := range p.AllowedLangs {
			if l.ID == row.LanguageID {
				limits = append(limits, problemOwnLimit{l.Key, row.TimeLimit, row.MemoryLimit})
			}
		}
	}
	return limits, nil
}

// problemFileIO is v1 problem.html's IO line: the file names the judge uses
// (init.yml file_io), nil for standard I/O. grader_args is not used: on prod
// it disagrees with init.yml for some problems, and the judge reads init.yml.
func problemFileIO(code string) gin.H {
	in, out, ok := problemdata.FileIO(code)
	if !ok {
		return nil
	}
	return gin.H{"input": in, "output": out}
}

// problemHasTickets reports whether the request user has any ticket to see on
// this problem: all of them for editors, otherwise only the ones they opened or
// are assigned to (v1 Problem.is_editable_by + own_ticket_filter). Anonymous
// visitors have none.
func problemHasTickets(c *gin.Context, problem *models.Problem, canEdit bool) bool {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		return false
	}
	contentTypeID, ok := ticketContentTypeID("problem")
	if !ok {
		return false
	}
	q := db.DB.Model(&models.Ticket{}).
		Where("content_type_id = ? AND object_id = ?", contentTypeID, problem.ID)
	if !canEdit {
		q = q.Where("(user_id = ? OR EXISTS (SELECT 1 FROM judge_ticket_assignees a "+
			"WHERE a.ticket_id = judge_ticket.id AND a.profile_id = ?))", profileID, profileID)
	}
	var count int64
	return q.Count(&count).Error == nil && count > 0
}

var (
	errPDFMediaUnavailable = errors.New("pdf only in object storage")
	errPDFInvalidPath      = errors.New("invalid PDF path")
)

// resolveStatementPDFPath maps a v2-native pdf_url (a bare filename) to
// data/problems/<code>/<file>. A v1-migrated "/pdf/<uuid>.pdf" lives only in
// R2 (migrated 2026-12-01), so it has no local file: errPDFMediaUnavailable.
// Any path escaping the problem directory yields errPDFInvalidPath.
func resolveStatementPDFPath(pdfURL, code string) (string, error) {
	if strings.HasPrefix(pdfURL, "/") {
		return "", errPDFMediaUnavailable
	}
	base := filepath.Clean(filepath.Join("data", "problems", code))
	clean := filepath.Clean(filepath.Join(base, pdfURL))
	if clean == base || !strings.HasPrefix(clean, base+string(os.PathSeparator)) {
		return "", errPDFInvalidPath
	}
	return clean, nil
}

// ProblemStatementPDF - GET /api/v2/problem/:code/pdf
// Serves the PDF statement file for a problem
func ProblemStatementPDF(c *gin.Context) {
	code := c.Param("code")

	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").Where("code = ?", code).First(&problem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	// Access first, and the same 404 as a missing problem (v1 ProblemMixin),
	// so the endpoint cannot be used to probe hidden problem codes.
	if !auth.CanViewProblem(c, &problem) {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	// Check if problem has a PDF URL configured
	if problem.PdfURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "no PDF statement available"})
		return
	}

	// In R2: hand out a short-lived signed link (the permission check above is
	// what guards it). ?url=1 answers JSON for the in-page viewer, which fetches
	// the link itself; otherwise redirect, for plain download links.
	if link, ok, err := storage.PDFLink(c.Request.Context(), storage.PDFKey(problem.PdfURL, code), code+".pdf"); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "PDF storage unavailable"})
		return
	} else if ok {
		c.Header("Cache-Control", "private, no-store")
		if c.Query("url") == "1" {
			c.JSON(http.StatusOK, gin.H{"url": link})
		} else {
			c.Redirect(http.StatusFound, link)
		}
		return
	}

	// Not in R2: a v2-native PDF may still be on local disk.
	cleanPath, err := resolveStatementPDFPath(problem.PdfURL, code)
	if err != nil {
		if errors.Is(err, errPDFMediaUnavailable) {
			c.JSON(http.StatusNotFound, gin.H{"error": "PDF statement not available"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid PDF path"})
		}
		return
	}

	// Check if file exists
	fileInfo, err := os.Stat(cleanPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "PDF file not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to access PDF file"})
		}
		return
	}

	// Check file size (limit to 10MB)
	if fileInfo.Size() > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "PDF file too large"})
		return
	}

	// Read and serve file
	content, err := os.ReadFile(cleanPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read PDF file"})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "inline; filename=\""+filepath.Base(cleanPath)+"\"")
	c.Header("Content-Length", strconv.Itoa(len(content)))
	c.Data(http.StatusOK, "application/pdf", content)
}
