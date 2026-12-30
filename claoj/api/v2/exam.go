package v2

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// EXAM LIBRARY
//
// An exam exists for a viewer when it is published and they may see at least
// one of its problems. Everything below starts from that (visibleExams,
// visibleExam), so nothing tells a hidden exam or problem from a missing one.
// ============================================================

type examPlaceOut struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type examCategoryOut struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type examOut struct {
	Slug          string          `json:"slug"`
	Name          string          `json:"name"`
	Category      examCategoryOut `json:"category"`
	Year          int             `json:"year"`
	Date          *string         `json:"date"`
	Scope         string          `json:"scope"`
	Place         *examPlaceOut   `json:"place"`
	ProblemCount  int             `json:"problem_count"`
	OriginalCount *int            `json:"original_count"`
	SolvedCount   int             `json:"solved_count"`
	PointsMin     float64         `json:"points_min"`
	PointsMax     float64         `json:"points_max"`
	// People with an attempt of at least a quarter of its time.
	TakerCount int `json:"taker_count"`
}

func newExamOut(e models.Exam, category models.ExamCategory) examOut {
	out := examOut{Slug: e.Slug, Name: e.Name, Category: examCategoryOut{category.Slug, category.Name}, Year: e.Year,
		Date: examDate(e.Date), Scope: e.Scope, OriginalCount: e.OriginalCount}
	if p, ok := exam.PlaceByCode(e.Place); ok {
		out.Place = &examPlaceOut{p.Code, p.Name}
	}
	return out
}

func examDate(d *time.Time) *string {
	if d == nil {
		return nil
	}
	s := d.Format(time.DateOnly)
	return &s
}

// examOrder is the order of the library: newest year first, then by date where
// it is known, then by name.
const examOrder = "exam.year DESC, exam.date IS NULL, exam.date DESC, exam.name, exam.id"

// visibleExams returns the exams the viewer can open, in library order, and all
// categories in theirs.
func visibleExams(c *gin.Context, profileID uint) ([]examOut, []models.ExamCategory, error) {
	var categories []models.ExamCategory
	if err := db.DB.Order("position, id").Find(&categories).Error; err != nil {
		return nil, nil, err
	}
	byID := map[uint]models.ExamCategory{}
	for _, cat := range categories {
		byID[cat.ID] = cat
	}
	var exams []models.Exam
	if err := db.DB.Omit("note").Where("is_public = ?", true).Order(examOrder).Find(&exams).Error; err != nil {
		return nil, nil, err
	}
	var totals []struct {
		ExamID    uint
		Problems  int
		Solved    int
		PointsMin float64
		PointsMax float64
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	q := db.DB.Table("exam_problem").
		Select("exam_problem.exam_id, COUNT(*) AS problems, COUNT(solved.problem_id) AS solved, "+
			"MIN(judge_problem.points) AS points_min, MAX(judge_problem.points) AS points_max").
		Joins("JOIN judge_problem ON judge_problem.id = exam_problem.problem_id").
		// Profile id 0 is a guest and matches no submission.
		Joins("LEFT JOIN (SELECT DISTINCT problem_id FROM judge_submission WHERE "+solvedSubmissionSQL+") solved ON solved.problem_id = exam_problem.problem_id", profileID).
		Where(visSQL, visArgs...).
		Group("exam_problem.exam_id")
	if err := q.Scan(&totals).Error; err != nil {
		return nil, nil, err
	}
	at := map[uint]int{}
	for i, t := range totals {
		at[t.ExamID] = i
	}
	takers, err := examTakers()
	if err != nil {
		return nil, nil, err
	}
	out := []examOut{}
	for _, e := range exams {
		i, ok := at[e.ID]
		if !ok {
			continue
		}
		row := newExamOut(e, byID[e.CategoryID])
		row.ProblemCount, row.SolvedCount = totals[i].Problems, totals[i].Solved
		row.TakerCount = takers[e.ID]
		row.PointsMin, row.PointsMax = totals[i].PointsMin, totals[i].PointsMax
		out = append(out, row)
	}
	return out, categories, nil
}

// examTakers counts, for each exam, the people who sat it for at least a quarter of
// its time. An attempt that runs counts once that much of it has passed.
func examTakers() (map[uint]int, error) {
	body, err := cache.Shared("exams", "takers", time.Minute, func() ([]byte, error) {
		// A quarter of the minutes, in seconds.
		lasted := "TIMESTAMPDIFF(SECOND, started_at, LEAST(ends_at, ?))"
		if db.DB.Dialector.Name() == "sqlite" {
			lasted = "ROUND((julianday(MIN(ends_at, ?)) - julianday(started_at)) * 86400)"
		}
		var rows []struct {
			ExamID uint
			N      int
		}
		if err := db.DB.Table("exam_attempt").Select("exam_id, COUNT(DISTINCT user_id) AS n").
			Where(lasted+" >= minutes * 15", time.Now().UTC()).Group("exam_id").Scan(&rows).Error; err != nil {
			return nil, err
		}
		counts := map[uint]int{}
		for _, r := range rows {
			counts[r.ExamID] = r.N
		}
		return json.Marshal(counts)
	})
	counts := map[uint]int{}
	if err == nil {
		err = json.Unmarshal(body, &counts)
	}
	return counts, err
}

type examFilter struct {
	search, category, place string
	year                    int
}

func (f examFilter) matchesSearch(e examOut) bool {
	if f.search == "" {
		return true
	}
	text := e.Name + " " + e.Category.Name + " " + strconv.Itoa(e.Year)
	if e.Place != nil {
		p, _ := exam.PlaceByCode(e.Place.Code)
		text += " " + p.SearchText()
	}
	return exam.Matches(exam.Fold(text), f.search)
}

// matchesPlace takes a present province to include those merged into it.
func (f examFilter) matchesPlace(e examOut) bool {
	if f.place == "" {
		return true
	}
	if e.Place == nil {
		return false
	}
	p, _ := exam.PlaceByCode(e.Place.Code)
	return p.Code == f.place || p.MergedInto == f.place
}

type examCategoryFacet struct {
	examCategoryOut
	Count     int `json:"count"`
	FirstYear int `json:"first_year"`
	LastYear  int `json:"last_year"`
}

type examYearFacet struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

type examPlaceFacet struct {
	examPlaceOut
	Count int `json:"count"`
	// Name of the present province, for a former one.
	MergedInto string `json:"merged_into"`
}

// ExamList - GET /api/exams. Each filter's values count the exams that match
// the search and the other filters, so none of them leads to an empty list.
// ?sort=takers puts the exams that most people sat first.
func ExamList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	if c.Query("page_size") == "" {
		pageSize = 20
	}
	pageSize = min(pageSize, 100)
	f := examFilter{search: exam.Fold(c.Query("search")), category: c.Query("category"), place: c.Query("place")}
	if raw := c.Query("year"); raw != "" {
		var err error
		if f.year, err = strconv.Atoi(raw); err != nil {
			f.year = -1 // no exam has it
		}
	}
	profileID, signedIn := auth.CurrentProfileID(c)
	exams, categories, err := visibleExams(c, profileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	matches := []examOut{}
	byCategory := map[string]*examCategoryFacet{}
	years, places := map[int]int{}, map[string]int{}
	for _, e := range exams {
		if !f.matchesSearch(e) {
			continue
		}
		inCategory := f.category == "" || e.Category.Slug == f.category
		inYear := f.year == 0 || e.Year == f.year
		inPlace := f.matchesPlace(e)
		if inCategory && inYear && inPlace {
			matches = append(matches, e)
		}
		if inYear && inPlace {
			facet := byCategory[e.Category.Slug]
			if facet == nil {
				facet = &examCategoryFacet{FirstYear: e.Year, LastYear: e.Year}
				byCategory[e.Category.Slug] = facet
			}
			facet.Count++
			facet.FirstYear, facet.LastYear = min(facet.FirstYear, e.Year), max(facet.LastYear, e.Year)
		}
		if inCategory && inPlace {
			years[e.Year]++
		}
		if inCategory && inYear && e.Place != nil {
			p, _ := exam.PlaceByCode(e.Place.Code)
			places[p.Code]++
			if p.MergedInto != "" {
				places[p.MergedInto]++
			}
		}
	}

	categoryFacets := []examCategoryFacet{}
	for _, cat := range categories {
		facet := byCategory[cat.Slug]
		if facet == nil {
			if cat.Slug != f.category {
				continue
			}
			facet = &examCategoryFacet{}
		}
		facet.examCategoryOut = examCategoryOut{cat.Slug, cat.Name}
		categoryFacets = append(categoryFacets, *facet)
	}
	if f.year > 0 && years[f.year] == 0 {
		years[f.year] = 0 // a chosen value stays in the list
	}
	yearFacets := []examYearFacet{}
	for year, n := range years {
		yearFacets = append(yearFacets, examYearFacet{year, n})
	}
	slices.SortFunc(yearFacets, func(a, b examYearFacet) int { return cmp.Compare(b.Year, a.Year) })
	placeFacets := []examPlaceFacet{}
	for _, p := range exam.Places {
		if places[p.Code] == 0 && p.Code != f.place {
			continue
		}
		into, _ := exam.PlaceByCode(p.MergedInto)
		placeFacets = append(placeFacets, examPlaceFacet{examPlaceOut{p.Code, p.Name}, places[p.Code], into.Name})
	}

	if c.Query("sort") == "takers" {
		slices.SortStableFunc(matches, func(a, b examOut) int { return b.TakerCount - a.TakerCount })
	}
	from := min(min(page-1, len(matches))*pageSize, len(matches)) // no overflow for a huge page
	body := apiListWithTotal(matches[from:min(from+pageSize, len(matches))], int64(len(matches)))
	body["categories"], body["years"], body["places"], body["signed_in"] = categoryFacets, yearFacets, placeFacets, signedIn
	c.JSON(http.StatusOK, body)
}

type examProblemRow struct {
	ID           uint     `json:"id"`
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Day          int      `json:"day"`
	MaxScore     *float64 `json:"max_score"`
	Points       float64  `json:"points"`
	AcRate       float64  `json:"ac_rate"`
	UserCount    int      `json:"user_count"`
	HasEditorial bool     `json:"has_editorial"`
	IsSolved     bool     `json:"is_solved" gorm:"-"`
	IsAttempted  bool     `json:"is_attempted" gorm:"-"`
}

// openEditorialSQL tells whether the problem has an editorial that readers can
// open. It takes the present time twice.
const openEditorialSQL = "(" + hasPublicEditorialSQL +
	" AND NOT EXISTS (SELECT 1 FROM judge_solution o WHERE o.problem_id = judge_problem.id AND o.valid_until < ?))"

// visibleExamProblems lists the problems of an exam that the viewer may see.
func visibleExamProblems(c *gin.Context, examID uint) ([]examProblemRow, error) {
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	rows := []examProblemRow{}
	err := db.DB.Table("exam_problem").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, exam_problem.day, judge_problem.points, "+
			"exam_problem.max_score, judge_problem.ac_rate, judge_problem.user_count, "+openEditorialSQL+" AS has_editorial", time.Now(), time.Now()).
		Joins("JOIN judge_problem ON judge_problem.id = exam_problem.problem_id").
		Where("exam_problem.exam_id = ?", examID).
		Where(visSQL, visArgs...).
		Order("exam_problem.position, exam_problem.id").
		Scan(&rows).Error
	return rows, err
}

// visibleExam finds the published exam with the slug, or one that had it
// before, and the problems the viewer may see. Without either it writes the
// response and returns ok=false.
func visibleExam(c *gin.Context) (e models.Exam, problems []examProblemRow, ok bool) {
	slug := c.Param("slug")
	err := db.DB.Where("slug = ? AND is_public = ?", slug, true).Take(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = db.DB.Where("id = (SELECT exam_id FROM exam_slug WHERE slug = ?) AND is_public = ?", slug, true).Take(&e).Error
	}
	if err == nil {
		problems, err = visibleExamProblems(c, e.ID)
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return e, nil, false
	}
	if len(problems) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("exam not found"))
		return e, nil, false
	}
	return e, problems, true
}

// ExamDetail - GET /api/exam/:slug. For a former address, "slug" in the answer
// is the present one.
func ExamDetail(c *gin.Context) {
	e, problems, ok := visibleExam(c)
	if !ok {
		return
	}
	var category models.ExamCategory
	if err := db.DB.Limit(1).Find(&category, e.CategoryID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	profileID, signedIn := auth.CurrentProfileID(c)
	if signedIn {
		ids := make([]uint, len(problems))
		for i, p := range problems {
			ids[i] = p.ID
		}
		var tried []struct {
			ProblemID uint
			Solved    bool
		}
		if err := db.DB.Table("judge_submission").
			Select("problem_id, MAX(CASE WHEN "+fullSolveSQL+" THEN 1 ELSE 0 END) AS solved").
			Where("user_id = ? AND problem_id IN ?", profileID, ids).
			Group("problem_id").Scan(&tried).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		solved := map[uint]bool{}
		for _, t := range tried {
			solved[t.ProblemID] = t.Solved
		}
		for i := range problems {
			problems[i].IsSolved, problems[i].IsAttempted = solved[problems[i].ID]
		}
	}
	// Editorials are closed during a contest, as in ProblemSolutionExists.
	_, live := auth.CurrentLiveContest(c)
	for i := range problems {
		if live || auth.ProblemClosed(c, problems[i].ID) {
			problems[i].HasEditorial = false
		}
	}

	out := newExamOut(e, category)
	out.ProblemCount = len(problems)
	out.PointsMin, out.PointsMax = problems[0].Points, problems[0].Points
	for _, p := range problems {
		if p.IsSolved {
			out.SolvedCount++
		}
		out.PointsMin, out.PointsMax = min(out.PointsMin, p.Points), max(out.PointsMax, p.Points)
	}
	c.JSON(http.StatusOK, struct {
		examOut
		Duration *int                `json:"duration"`
		Source   string              `json:"source"`
		Note     string              `json:"note"`
		Cutoffs  []models.ExamCutoff `json:"cutoffs"`
		Problems []examProblemRow    `json:"problems"`
		SignedIn bool                `json:"signed_in"`
	}{out, e.Duration, e.Source, e.Note, append([]models.ExamCutoff{}, e.Cutoffs...), problems, signedIn})
}

// ExamTopics - GET /api/exam/:slug/topics. Apart from ExamDetail, because the
// page must not hold the topics before the reader asks for them.
func ExamTopics(c *gin.Context) {
	_, rows, ok := visibleExam(c)
	if !ok {
		return
	}
	problems := make([]models.Problem, len(rows))
	for i, p := range rows {
		problems[i].ID = p.ID
	}
	types := problemTypesByID(problems)
	out := gin.H{}
	for _, p := range rows {
		shown := []problemTypeItem{}
		if !auth.ProblemClosed(c, p.ID) {
			shown = append(shown, types[p.ID]...)
		}
		out[p.Code] = shown
	}
	c.JSON(http.StatusOK, apiList(out))
}

type problemExamOut struct {
	Slug     string               `json:"slug"`
	Name     string               `json:"name"`
	Problems []problemExamProblem `json:"problems"`
}

type problemExamProblem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ProblemExams - GET /api/problem/:code/exams. The published exams that contain
// the problem, each with the problems the viewer may see. Not part of
// ProblemDetail: the page's HTML is rendered for a guest, and would show the
// exam to someone in a contest.
func ProblemExams(c *gin.Context) {
	out := []problemExamOut{}
	// The page asks again when a signed-in reader gets a guest's answer: with an
	// expired access token a contest participant looks like a guest here.
	_, signedIn := auth.CurrentProfileID(c)
	answer := func() { c.JSON(http.StatusOK, gin.H{"data": out, "signed_in": signedIn}) }
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	var problem models.Problem
	if err := db.DB.Select("judge_problem.id").Where("judge_problem.code = ?", c.Param("code")).Where(visSQL, visArgs...).
		Limit(1).Find(&problem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if problem.ID == 0 || auth.ProblemClosed(c, problem.ID) {
		answer()
		return
	}
	if contest, live := auth.CurrentLiveContest(c); live {
		var n int64
		if err := db.DB.Model(&models.ContestProblem{}).Where("contest_id = ? AND problem_id = ?", contest.ID, problem.ID).
			Count(&n).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if n > 0 {
			answer()
			return
		}
	}
	var rows []struct {
		ExamID                   uint
		Slug, Name               string
		ProblemCode, ProblemName string
	}
	if err := db.DB.Table("exam").
		Select("exam.id AS exam_id, exam.slug, exam.name, judge_problem.code AS problem_code, judge_problem.name AS problem_name").
		Joins("JOIN exam_problem ON exam_problem.exam_id = exam.id").
		Joins("JOIN judge_problem ON judge_problem.id = exam_problem.problem_id").
		Where("exam.is_public = ? AND exam.id IN (SELECT exam_id FROM exam_problem WHERE problem_id = ?)", true, problem.ID).
		Where(visSQL, visArgs...).
		Order(examOrder + ", exam_problem.position, exam_problem.id").
		Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	last := uint(0)
	for _, r := range rows {
		if r.ExamID != last {
			out, last = append(out, problemExamOut{Slug: r.Slug, Name: r.Name}), r.ExamID
		}
		e := &out[len(out)-1]
		e.Problems = append(e.Problems, problemExamProblem{r.ProblemCode, r.ProblemName})
	}
	answer()
}

// SitemapExams - GET /sitemap-exams.xml
// Returns the sitemap of the exams a guest can open
func SitemapExams(c *gin.Context) {
	baseURL := getBaseURL(c)

	var exams []models.Exam
	if err := db.DB.Where("is_public = ? AND EXISTS (SELECT 1 FROM exam_problem JOIN judge_problem ON judge_problem.id = exam_problem.problem_id "+
		"WHERE exam_problem.exam_id = exam.id AND "+models.PublicProblemSQL+")", true).
		Select("slug, updated_at").Order("id").
		Find(&exams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var xml strings.Builder
	xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, e := range exams {
		xml.WriteString(sitemapURLEntry(baseURL+"/exams/"+sitemapPath(e.Slug), e.UpdatedAt.Format(time.DateOnly), "monthly", "0.7"))
	}
	xml.WriteString(`
</urlset>`)

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml.String())
}
