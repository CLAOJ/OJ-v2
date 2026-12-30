package v2

import (
	"errors"
	"log"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// EXAM LIBRARY: EDITING
//
// judge.edit_exam covers drafts; anything that touches a published exam needs
// judge.publish_exam. Lock order, to avoid deadlocks: category before exam.
// ============================================================

const (
	maxExamProblems = 100
	maxExamCutoffs  = 10
)

type examProblemInput struct {
	ProblemID uint     `json:"problem_id"`
	Day       int      `json:"day"`
	MaxScore  *float64 `json:"max_score"`
}

type examRequest struct {
	Name          string              `json:"name"`
	Slug          string              `json:"slug"`
	CategoryID    uint                `json:"category_id"`
	Year          int                 `json:"year"`
	Date          *string             `json:"date"`
	Scope         string              `json:"scope"`
	Place         string              `json:"place"`
	Duration      *int                `json:"duration"`
	Source        string              `json:"source"`
	Note          string              `json:"note"`
	OriginalCount *int                `json:"original_count"`
	Cutoffs       []models.ExamCutoff `json:"cutoffs"`
	IsPublic      bool                `json:"is_public"`
	Problems      []examProblemInput  `json:"problems"`
	Version       int                 `json:"version"`

	date *time.Time
}

// check returns the field at fault and why; "" when the request is fine.
func (r *examRequest) check() (field, msg string) {
	r.Name, r.Source = strings.TrimSpace(r.Name), strings.TrimSpace(r.Source)
	if r.Date != nil {
		d, err := time.Parse(time.DateOnly, *r.Date)
		if err != nil {
			return "date", "date must look like 2026-03-05"
		}
		r.date = &d
	}
	_, known := exam.PlaceByCode(r.Place)
	switch {
	case r.Name == "" || utf8.RuneCountInString(r.Name) > 150:
		return "name", "name is required (max 150 characters)"
	case len(r.Slug) > 100 || !lessonSlugRe.MatchString(r.Slug):
		return "slug", "slug must be at most 100 characters of a-z, 0-9 and single hyphens between them"
	case r.Year < 1980 || r.Year > 2100:
		return "year", "year must be from 1980 to 2100"
	case !slices.Contains([]string{"", "province", "national", "international"}, r.Scope):
		return "scope", "scope must be empty, province, national or international"
	case r.Scope == "province" && !known:
		return "place", "choose a province"
	case r.Scope != "province" && r.Place != "":
		return "place", "only a provincial exam has a province"
	case r.Duration != nil && (*r.Duration < 1 || *r.Duration > 1440):
		return "duration", "duration must be from 1 to 1440 minutes"
	case utf8.RuneCountInString(r.Source) > 200:
		return "source", "source must be at most 200 characters"
	case len(r.Note) > 65535: // a TEXT column, limited in bytes
		return "note", "note is too long"
	case len(r.Problems) > maxExamProblems:
		return "problems", "an exam has at most 100 problems"
	case r.IsPublic && len(r.Problems) == 0:
		return "problems", "a published exam needs a problem"
	case r.OriginalCount != nil && (*r.OriginalCount < max(1, len(r.Problems)) || *r.OriginalCount > maxExamProblems):
		return "original_count", "the original number of problems must not be lower than the number in the exam, nor above 100"
	}
	seen := map[uint]bool{}
	day := 0
	for i, p := range r.Problems {
		if seen[p.ProblemID] {
			return "problems", "a problem is listed twice"
		}
		seen[p.ProblemID] = true
		if p.Day < 0 || p.Day > 9 || (i > 0 && (p.Day < day || (p.Day == 0) != (day == 0))) {
			return "problems", "days must be 1 to 9, in order, and set for every problem or for none"
		}
		day = p.Day
		if (p.MaxScore == nil) != (r.Problems[0].MaxScore == nil) {
			return "max_score", "give every problem a maximum score, or none"
		}
		if p.MaxScore != nil && (*p.MaxScore <= 0 || *p.MaxScore > 1000 || !twoDecimals(*p.MaxScore)) {
			return "max_score", "a maximum score is above 0, at most 1000, with at most 2 decimals"
		}
	}
	return r.checkCutoffs()
}

func twoDecimals(x float64) bool { return math.Abs(x*100-math.Round(x*100)) < 1e-6 }

func (r *examRequest) checkCutoffs() (field, msg string) {
	if len(r.Cutoffs) == 0 {
		return "", ""
	}
	if len(r.Problems) == 0 || r.Problems[0].MaxScore == nil {
		return "cutoffs", "cutoffs need the maximum score of every problem"
	}
	if len(r.Cutoffs) > maxExamCutoffs {
		return "cutoffs", "an exam has at most 10 cutoffs"
	}
	total := 0.0
	for _, p := range r.Problems {
		total += *p.MaxScore
	}
	complete := r.OriginalCount != nil && *r.OriginalCount == len(r.Problems)
	for i := range r.Cutoffs {
		cut := &r.Cutoffs[i]
		cut.Name = strings.TrimSpace(cut.Name)
		switch {
		case cut.Name == "" || utf8.RuneCountInString(cut.Name) > 50:
			return "cutoffs", "a cutoff needs a name (max 50 characters)"
		case cut.Score < 0 || cut.Score > 1e6 || !twoDecimals(cut.Score):
			return "cutoffs", "a cutoff is a score of 0 or more, with at most 2 decimals"
		case slices.ContainsFunc(r.Cutoffs[:i], func(c models.ExamCutoff) bool { return strings.EqualFold(c.Name, cut.Name) }):
			return "cutoffs", "each cutoff needs its own name"
		case i > 0 && cut.Score >= r.Cutoffs[i-1].Score:
			return "cutoffs", "each cutoff must be lower than the one before it"
		case complete && cut.Score > total+1e-6:
			return "cutoffs", "a cutoff is above the highest possible score"
		}
	}
	return "", ""
}

func bindExam(c *gin.Context) (examRequest, bool) {
	var req examRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return req, false
	}
	if field, msg := req.check(); msg != "" {
		body := apiUserError(msg)
		body["field"] = field
		c.JSON(http.StatusBadRequest, body)
		return req, false
	}
	return req, true
}

func (r examRequest) apply(e *models.Exam) {
	e.Name, e.Slug, e.CategoryID, e.Year, e.Date = r.Name, r.Slug, r.CategoryID, r.Year, r.date
	e.Scope, e.Place, e.Duration, e.Source, e.Note = r.Scope, r.Place, r.Duration, r.Source, r.Note
	e.OriginalCount, e.Cutoffs, e.IsPublic = r.OriginalCount, r.Cutoffs, r.IsPublic
	if r.IsPublic && e.PublishedAt == nil {
		now := time.Now()
		e.PublishedAt = &now
	}
}

// saveExamProblems replaces the problems of a locked exam. A problem that the
// caller may not see is refused like an unknown one, unless the exam has it.
func saveExamProblems(tx *gorm.DB, examID uint, in []examProblemInput, visSQL string, visArgs []any) error {
	var old []models.ExamProblem
	if err := tx.Where("exam_id = ?", examID).Order("position").Find(&old).Error; err != nil {
		return err
	}
	had := map[uint]bool{}
	for _, p := range old {
		had[p.ProblemID] = true
	}
	rows := make([]models.ExamProblem, len(in))
	added := []uint{}
	for i, p := range in {
		rows[i] = models.ExamProblem{ExamID: examID, ProblemID: p.ProblemID, Position: i + 1, Day: p.Day, MaxScore: p.MaxScore}
		if !had[p.ProblemID] {
			added = append(added, p.ProblemID)
		}
	}
	if len(added) > 0 {
		var n int64
		if err := tx.Model(&models.Problem{}).Where("judge_problem.id IN ?", added).Where(visSQL, visArgs...).Count(&n).Error; err != nil {
			return err
		}
		if int(n) != len(added) {
			return refuseField(http.StatusBadRequest, "problems", "problem not found")
		}
	}
	// No DELETE without rows: InnoDB would lock the gap (deleteLessonProblems).
	if len(old) > 0 {
		if err := tx.Where("exam_id = ?", examID).Delete(&models.ExamProblem{}).Error; err != nil {
			return err
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return tx.Create(&rows).Error
}

var errExamSlugTaken = refuseField(http.StatusConflict, "slug", "this address is already used by another exam")

func examWriteError(err error) error {
	var r lessonRefusal
	if errors.As(lessonWriteError(err), &r) {
		return errExamSlugTaken
	}
	return err
}

// checkExamSlug keeps former addresses to their exam. It runs after the exam is
// written: the unique index has by then made it wait for an exam that is giving
// the address up, and the locking read sees that exam's row.
func checkExamSlug(tx *gorm.DB, e models.Exam) error {
	var former models.ExamSlug
	if err := tx.Clauses(forUpdate).Where("slug = ?", e.Slug).Limit(1).Find(&former).Error; err != nil || former.Slug == "" {
		return err
	}
	if former.ExamID != e.ID {
		return errExamSlugTaken
	}
	return tx.Delete(&former).Error
}

func lockExamCategory(tx *gorm.DB, id uint) error {
	var category models.ExamCategory
	err := tx.Clauses(forUpdate).Where("id = ?", id).Take(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return refuseField(http.StatusBadRequest, "category_id", "choose a category")
	}
	return err
}

type examCategoryRow struct {
	ID   uint   `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type examPlaceRow struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	MergedInto string `json:"merged_into"`
}

// examChoices are the categories and provinces that the editing pages offer.
func examChoices() ([]examCategoryRow, []examPlaceRow, error) {
	categories := []examCategoryRow{}
	if err := db.DB.Model(&models.ExamCategory{}).Order("position, id").Scan(&categories).Error; err != nil {
		return nil, nil, err
	}
	places := make([]examPlaceRow, len(exam.Places))
	for i, p := range exam.Places {
		into, _ := exam.PlaceByCode(p.MergedInto)
		places[i] = examPlaceRow{p.Code, p.Name, into.Name}
	}
	return categories, places, nil
}

// AdminExamList - GET /api/admin/exams
func AdminExamList(c *gin.Context) {
	categories, places, err := examChoices()
	var exams []models.Exam
	if err == nil {
		err = db.DB.Omit("note").Order(examOrder).Find(&exams).Error
	}
	var counts []struct {
		ExamID uint
		N      int
	}
	if err == nil {
		err = db.DB.Model(&models.ExamProblem{}).Select("exam_id, COUNT(*) AS n").Group("exam_id").Scan(&counts).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	n := map[uint]int{}
	for _, r := range counts {
		n[r.ExamID] = r.N
	}
	out := make([]gin.H, len(exams))
	for i, e := range exams {
		p, _ := exam.PlaceByCode(e.Place)
		out[i] = gin.H{"id": e.ID, "slug": e.Slug, "name": e.Name, "category_id": e.CategoryID, "year": e.Year,
			"place": p.Name, "is_public": e.IsPublic, "problem_count": n[e.ID], "original_count": e.OriginalCount,
			"updated_at": e.UpdatedAt}
	}
	c.JSON(http.StatusOK, gin.H{"data": out, "categories": categories, "places": places})
}

// AdminExamDetail - GET /api/admin/exam/:id
func AdminExamDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	var e models.Exam
	if err := db.DB.Where("id = ?", id).Take(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("exam not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	problems := []struct {
		ProblemID uint     `json:"problem_id"`
		Day       int      `json:"day"`
		MaxScore  *float64 `json:"max_score"`
		Code      string   `json:"code"`
		Name      string   `json:"name"`
		IsPublic  bool     `json:"is_public"`
	}{}
	// A problem the viewer may not see keeps its row, without code and name.
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if err := db.DB.Table("exam_problem").
		Select("exam_problem.problem_id, exam_problem.day, exam_problem.max_score, "+
			"CASE WHEN "+visSQL+" THEN judge_problem.code ELSE '' END AS code, "+
			"CASE WHEN "+visSQL+" THEN judge_problem.name ELSE '' END AS name, "+
			"CASE WHEN "+models.PublicProblemSQL+" THEN 1 ELSE 0 END AS is_public",
			append(append([]any{}, visArgs...), visArgs...)...).
		Joins("JOIN judge_problem ON judge_problem.id = exam_problem.problem_id").
		Where("exam_problem.exam_id = ?", e.ID).
		Order("exam_problem.position, exam_problem.id").
		Scan(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id": e.ID, "slug": e.Slug, "name": e.Name, "category_id": e.CategoryID, "year": e.Year, "date": examDate(e.Date),
		"scope": e.Scope, "place": e.Place, "duration": e.Duration, "source": e.Source, "note": e.Note,
		"original_count": e.OriginalCount, "cutoffs": append([]models.ExamCutoff{}, e.Cutoffs...),
		"is_public": e.IsPublic, "version": e.Version, "problems": problems,
	})
}

// AdminExamCreate - POST /api/admin/exams
func AdminExamCreate(c *gin.Context) {
	req, ok := bindExam(c)
	if !ok {
		return
	}
	if req.IsPublic && !auth.GetAccess(c).HasPerm("judge.publish_exam") {
		c.JSON(http.StatusForbidden, apiUserError("publishing an exam needs the publish permission"))
		return
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	var e models.Exam
	if !lessonTx(c, func(tx *gorm.DB) error {
		if err := lockExamCategory(tx, req.CategoryID); err != nil {
			return err
		}
		e = models.Exam{Version: 1}
		req.apply(&e)
		if err := tx.Create(&e).Error; err != nil {
			return examWriteError(err)
		}
		if err := checkExamSlug(tx, e); err != nil {
			return err
		}
		return saveExamProblems(tx, e.ID, req.Problems, visSQL, visArgs)
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": e.ID})
}

// AdminExamUpdate - PATCH /api/admin/exam/:id. The body is the whole exam.
func AdminExamUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	req, ok := bindExam(c)
	if !ok {
		return
	}
	canPublish := auth.GetAccess(c).HasPerm("judge.publish_exam")
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if !lessonTx(c, func(tx *gorm.DB) error {
		if err := lockExamCategory(tx, req.CategoryID); err != nil {
			return err
		}
		var e models.Exam
		if err := lockRow(tx, &e, id, http.StatusNotFound, "exam not found"); err != nil {
			return err
		}
		if (e.IsPublic || req.IsPublic) && !canPublish {
			return refuse(http.StatusForbidden, "publishing an exam or changing a published one needs the publish permission")
		}
		if e.Version != req.Version {
			return refuseField(http.StatusConflict, "version", "this exam was changed by someone else; reload it before saving")
		}
		oldSlug, wasPublished := e.Slug, e.PublishedAt != nil
		req.apply(&e)
		e.Version++
		if err := tx.Save(&e).Error; err != nil {
			return examWriteError(err)
		}
		if e.IsPublic { // no longer its suggester's draft, even if hidden again
			if err := models.EndDraft(tx, models.SuggestExam, e.ID); err != nil {
				return err
			}
		}
		if e.Slug != oldSlug {
			if err := checkExamSlug(tx, e); err != nil {
				return err
			}
			if wasPublished {
				if err := tx.Create(&models.ExamSlug{Slug: oldSlug, ExamID: e.ID}).Error; err != nil {
					return err
				}
			}
		}
		return saveExamProblems(tx, e.ID, req.Problems, visSQL, visArgs)
	}) {
		return
	}
	refreshExamContribution(id)
	c.JSON(http.StatusOK, gin.H{"version": req.Version + 1})
}

// refreshExamContribution recalculates the points of whoever suggested the exam.
func refreshExamContribution(id string) {
	people, err := contribution.ExamPeople(db.DB, id)
	if err != nil {
		log.Printf("exam %s: people for contribution points: %v", id, err)
	}
	contribution.Refresh(db.DB, people...)
}

// AdminExamDelete - DELETE /api/admin/exam/:id. The problems stay.
func AdminExamDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var e models.Exam
		if err := lockRow(tx, &e, id, http.StatusNotFound, "exam not found"); err != nil {
			return err
		}
		if err := tx.Where("exam_id = ?", e.ID).Delete(&models.ExamProblem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("exam_id = ?", e.ID).Delete(&models.ExamSlug{}).Error; err != nil {
			return err
		}
		if err := models.EndDraft(tx, models.SuggestExam, e.ID); err != nil {
			return err
		}
		return tx.Delete(&e).Error
	}) {
		return
	}
	refreshExamContribution(id)
	c.JSON(http.StatusOK, gin.H{"message": "exam deleted"})
}

func bindExamCategory(c *gin.Context) (models.ExamCategory, bool) {
	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return models.ExamCategory{}, false
	}
	req.Name = strings.TrimSpace(req.Name)
	field, msg := "", ""
	switch {
	case req.Name == "" || utf8.RuneCountInString(req.Name) > 100:
		field, msg = "name", "name is required (max 100 characters)"
	case len(req.Slug) > 100 || !lessonSlugRe.MatchString(req.Slug):
		field, msg = "slug", "slug must be at most 100 characters of a-z, 0-9 and single hyphens between them"
	}
	if msg != "" {
		body := apiUserError(msg)
		body["field"] = field
		c.JSON(http.StatusBadRequest, body)
		return models.ExamCategory{}, false
	}
	return models.ExamCategory{Name: req.Name, Slug: req.Slug}, true
}

func examCategoryWriteError(err error) error {
	var r lessonRefusal
	if errors.As(lessonWriteError(err), &r) {
		return refuseField(http.StatusConflict, "slug", "this address is already used by another category")
	}
	return err
}

// AdminExamCategoryCreate - POST /api/admin/exam-categories
func AdminExamCategoryCreate(c *gin.Context) {
	in, ok := bindExamCategory(c)
	if !ok {
		return
	}
	var row models.ExamCategory
	if !lessonTx(c, func(tx *gorm.DB) error {
		position, err := nextPosition(tx.Model(&models.ExamCategory{}))
		if err != nil {
			return err
		}
		row = in
		row.Position = position
		return examCategoryWriteError(tx.Create(&row).Error)
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": row.ID})
}

// AdminExamCategoryUpdate - PATCH /api/admin/exam-category/:id
func AdminExamCategoryUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	in, ok := bindExamCategory(c)
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var row models.ExamCategory
		if err := lockRow(tx, &row, id, http.StatusNotFound, "category not found"); err != nil {
			return err
		}
		return examCategoryWriteError(tx.Model(&row).Updates(map[string]any{"name": in.Name, "slug": in.Slug}).Error)
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category saved"})
}

// AdminExamCategoryDelete - DELETE /api/admin/exam-category/:id
func AdminExamCategoryDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var row models.ExamCategory
		if err := lockRow(tx, &row, id, http.StatusNotFound, "category not found"); err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&models.Exam{}).Where("category_id = ?", row.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return refuse(http.StatusConflict, "this category still has exams: "+strconv.FormatInt(n, 10))
		}
		return tx.Delete(&row).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category deleted"})
}

// AdminExamCategoryOrder - PUT /api/admin/exam-category-order. The body names
// every category once; anything else means that the page is out of date.
func AdminExamCategoryOrder(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Model(&models.ExamCategory{}).Clauses(forUpdate).Order("id").Pluck("id", &ids).Error; err != nil {
			return err
		}
		sorted := slices.Sorted(slices.Values(req.IDs))
		if !slices.Equal(sorted, ids) {
			return refuse(http.StatusConflict, "the categories changed; reload them before reordering")
		}
		for i, id := range req.IDs {
			if err := tx.Model(&models.ExamCategory{}).Where("id = ?", id).Update("position", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "order saved"})
}
