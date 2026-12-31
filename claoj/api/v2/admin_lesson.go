package v2

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ============================================================
// LESSON AUTHORING (stages, drafts, publishing, order)
//
// Lock order, to avoid deadlocks: course rows, stage rows, lesson rows.
// ============================================================

var lessonSlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var forUpdate = clause.Locking{Strength: "UPDATE"}

// lessonRefusal is a user-safe answer that also rolls the transaction back.
type lessonRefusal struct {
	status int
	msg    string
	field  string // the input at fault, if the page needs to know
}

func (r lessonRefusal) Error() string { return r.msg }

func refuse(status int, msg string) error { return lessonRefusal{status: status, msg: msg} }

func refuseField(status int, field, msg string) error { return lessonRefusal{status, msg, field} }

// lessonTx runs fn in a transaction, again after a deadlock, so fn must start
// clean each time. On failure it writes the response and returns false.
func lessonTx(c *gin.Context, fn func(tx *gorm.DB) error) bool {
	err := db.InTx(db.DB, fn)
	var r lessonRefusal
	switch {
	case err == nil:
		return true
	case errors.As(err, &r):
		body := apiUserError(r.msg)
		if r.field != "" {
			body["field"] = r.field
		}
		c.JSON(r.status, body)
	default:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	}
	return false
}

// lockRow loads one row FOR UPDATE, answering a missing one with status and msg.
func lockRow(tx *gorm.DB, out any, id any, status int, msg string) error {
	err := tx.Clauses(forUpdate).Where("id = ?", id).Take(out).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return refuse(status, msg)
	}
	return err
}

// nextPosition is one past the last position among the rows of q.
func nextPosition(q *gorm.DB) (int, error) {
	var last int
	err := q.Select("COALESCE(MAX(position), 0)").Scan(&last).Error
	return last + 1, err
}

type lessonProblemInput struct {
	ProblemID  uint `json:"problem_id"`
	IsRequired bool `json:"is_required"`
}

type lessonRequest struct {
	StageID  uint                 `json:"stage_id"`
	Slug     string               `json:"slug"`
	Title    string               `json:"title"`
	Summary  string               `json:"summary"`
	Content  string               `json:"content"`
	AuthorID *uint                `json:"author_id"`
	Problems []lessonProblemInput `json:"problems"`
	// Lessons to learn first. Left out (or null) keeps the stored list.
	Requires []uint `json:"requires"`
	Version  int    `json:"version"`
}

func bindLesson(c *gin.Context) (lessonRequest, bool) {
	var req lessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return req, false
	}
	req.Title = strings.TrimSpace(req.Title)
	msg := ""
	switch {
	case len(req.Slug) > 100 || !lessonSlugRe.MatchString(req.Slug):
		msg = "slug must be at most 100 characters of a-z, 0-9 and single hyphens between them"
	case req.Title == "" || utf8.RuneCountInString(req.Title) > 150:
		msg = "title is required (max 150 characters)"
	case utf8.RuneCountInString(req.Summary) > 300:
		msg = "summary must be at most 300 characters"
	}
	seen := map[uint]bool{}
	for _, p := range req.Problems {
		if seen[p.ProblemID] {
			msg = "a problem is listed twice"
		}
		seen[p.ProblemID] = true
	}
	bases := map[uint]bool{}
	for _, id := range req.Requires {
		if bases[id] {
			msg = "a required lesson is listed twice"
		}
		bases[id] = true
	}
	if msg != "" {
		c.JSON(http.StatusBadRequest, apiUserError(msg))
		return req, false
	}
	return req, true
}

// checkLessonRefs refuses an unknown author, and a problem the caller may not
// see (visSQL) unless lessonID already holds it. A hidden problem answers like
// an unknown one, so its existence does not leak.
func checkLessonRefs(tx *gorm.DB, req lessonRequest, lessonID uint, visSQL string, visArgs []any) error {
	var n int64
	if req.AuthorID != nil {
		if err := tx.Model(&models.Profile{}).Where("id = ?", *req.AuthorID).Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return refuse(http.StatusBadRequest, "author not found")
		}
	}
	if len(req.Problems) == 0 {
		return nil
	}
	ids := make([]uint, len(req.Problems))
	for i, p := range req.Problems {
		ids[i] = p.ProblemID
	}
	attached := "judge_problem.id IN (SELECT problem_id FROM lesson_problem WHERE lesson_id = ?)"
	if err := tx.Model(&models.Problem{}).Where("judge_problem.id IN ?", ids).
		Where("("+visSQL+" OR "+attached+")", append(append([]any{}, visArgs...), lessonID)...).
		Count(&n).Error; err != nil {
		return err
	}
	if int(n) != len(ids) {
		return refuse(http.StatusBadRequest, "problem not found")
	}
	return nil
}

func lessonProblemRows(lessonID uint, in []lessonProblemInput) []models.LessonProblem {
	rows := make([]models.LessonProblem, len(in))
	for i, p := range in {
		rows[i] = models.LessonProblem{LessonID: lessonID, ProblemID: p.ProblemID, Position: i + 1, IsRequired: p.IsRequired}
	}
	return rows
}

// deleteLessonProblems empties a locked lesson's practice list. It skips the
// DELETE when there is nothing to remove: on no rows InnoDB locks the index gap,
// and two such transactions deadlock when they insert.
func deleteLessonProblems(tx *gorm.DB, lessonID uint) error {
	var n int64
	if err := tx.Model(&models.LessonProblem{}).Where("lesson_id = ?", lessonID).Count(&n).Error; err != nil || n == 0 {
		return err
	}
	return tx.Where("lesson_id = ?", lessonID).Delete(&models.LessonProblem{}).Error
}

// lessonPublishProblem says why a lesson may not be live ("" when it may). A
// problem the caller may not see (visSQL) is named by id, not by code.
func lessonPublishProblem(tx *gorm.DB, lesson models.Lesson, problems []models.LessonProblem, visSQL string, visArgs []any) (string, error) {
	if strings.TrimSpace(lesson.Content) == "" {
		return "a published lesson needs content", nil
	}
	ids := make([]uint, len(problems))
	for i, p := range problems {
		ids[i] = p.ProblemID
	}
	var hidden []struct {
		ID   uint
		Code string
	}
	if err := tx.Table("judge_problem").
		Select("judge_problem.id, CASE WHEN "+visSQL+" THEN judge_problem.code ELSE '' END AS code", visArgs...).
		Where("judge_problem.id IN ? AND NOT ("+models.PublicProblemSQL+")", ids).
		Order("judge_problem.id").
		Scan(&hidden).Error; err != nil {
		return "", err
	}
	if len(hidden) > 0 {
		names := make([]string, len(hidden))
		for i, p := range hidden {
			if names[i] = p.Code; p.Code == "" {
				names[i] = "problem #" + strconv.FormatUint(uint64(p.ID), 10) + " (hidden from you)"
			}
		}
		return "these problems are not public: " + strings.Join(names, ", "), nil
	}
	return "", nil
}

// requirePublishable turns a publish rule failure into a 400.
func requirePublishable(tx *gorm.DB, lesson models.Lesson, problems []models.LessonProblem, visSQL string, visArgs []any) error {
	msg, err := lessonPublishProblem(tx, lesson, problems, visSQL, visArgs)
	if err == nil && msg != "" {
		return refuse(http.StatusBadRequest, msg)
	}
	return err
}

// lessonWriteError maps a lost slug race or a taken slug to 409. gorm does not
// classify driver errors, so match MariaDB's and SQLite's texts.
func lessonWriteError(err error) error {
	if err != nil && (strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "UNIQUE constraint failed")) {
		return refuse(http.StatusConflict, "this slug is already used")
	}
	return err
}

func lessonAuthor(id *uint, usernames map[uint]string) any {
	if id == nil {
		return nil
	}
	return gin.H{"id": *id, "username": usernames[*id]}
}

// AdminLessonList - GET /api/v2/admin/lessons?course=<id>
func AdminLessonList(c *gin.Context) {
	courseID, ok := adminCourseID(c)
	if !ok {
		return
	}
	var stages []models.LessonStage
	var lessons []models.Lesson
	var counts []struct {
		LessonID uint
		N        int
	}
	err := db.DB.Where("course_id = ?", courseID).Order("position, id").Find(&stages).Error
	if err == nil {
		err = db.DB.Omit("content").Where("stage_id IN (SELECT id FROM lesson_stage WHERE course_id = ?)", courseID).
			Order("position, id").Find(&lessons).Error
	}
	if err == nil {
		err = db.DB.Model(&models.LessonProblem{}).Select("lesson_id, COUNT(*) AS n").Group("lesson_id").Scan(&counts).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	problemCount := map[uint]int{}
	for _, r := range counts {
		problemCount[r.LessonID] = r.N
	}
	var authorIDs []uint
	for _, l := range lessons {
		if l.AuthorID != nil {
			authorIDs = append(authorIDs, *l.AuthorID)
		}
	}
	usernames := loadProfileUsernames(authorIDs)
	byStage := map[uint][]gin.H{}
	for _, l := range lessons {
		byStage[l.StageID] = append(byStage[l.StageID], gin.H{
			"id": l.ID, "slug": l.Slug, "title": l.Title, "is_public": l.IsPublic,
			"author": lessonAuthor(l.AuthorID, usernames), "problem_count": problemCount[l.ID], "updated_at": l.UpdatedAt,
		})
	}
	out := make([]gin.H, len(stages))
	for i, s := range stages {
		items := byStage[s.ID]
		if items == nil {
			items = []gin.H{}
		}
		out[i] = gin.H{"id": s.ID, "title": s.Title, "summary": s.Summary, "lessons": items}
	}
	c.JSON(http.StatusOK, gin.H{"stages": out})
}

// AdminLessonStats - GET /api/admin/lesson-stats?course=<id>
//
// How many people joined a course and how many of them completed each lesson
// and stage, by the rules the reader's own page uses (lessonPath).
func AdminLessonStats(c *gin.Context) {
	courseID, ok := adminCourseID(c)
	if !ok {
		return
	}
	stages, err := lessonPath(courseID, nil)
	var enrolled int64
	if err == nil {
		err = enrolledIn(courseID).Count(&enrolled).Error
	}
	var solvedBy map[uint]map[uint]int
	if err == nil {
		solvedBy, err = lessonSolves(courseID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// A lesson with nothing to solve cannot be completed, so it is not counted.
	total := 0
	lessonsDone := map[uint]int{} // profile -> lessons completed
	out := make([]gin.H, len(stages))
	for i, s := range stages {
		counted := 0
		stageDone := map[uint]int{}
		lessons := make([]gin.H, len(s.Lessons))
		for j, l := range s.Lessons {
			completed := 0
			if l.RequiredTotal > 0 {
				counted++
				for user, n := range solvedBy[l.id] {
					if n == l.RequiredTotal {
						completed++
						stageDone[user]++
						lessonsDone[user]++
					}
				}
			}
			lessons[j] = gin.H{"slug": l.Slug, "title": l.Title, "number": l.Number,
				"required_total": l.RequiredTotal, "completed": completed}
		}
		total += counted
		out[i] = gin.H{"id": s.ID, "title": s.Title, "total": counted,
			"completed": countEqual(stageDone, counted), "lessons": lessons}
	}
	c.JSON(http.StatusOK, gin.H{
		"enrolled": enrolled, "started": len(lessonsDone), "completed": countEqual(lessonsDone, total),
		"total": total, "stages": out,
	})
}

// lessonSolves counts, per lesson of a course and per listed profile taking it,
// the required problems solved: lesson -> profile -> count.
func lessonSolves(courseID uint) (map[uint]map[uint]int, error) {
	var solved []struct {
		UserID   uint
		LessonID uint
		N        int
	}
	err := db.DB.Table("lesson_course_enrollment").
		Select("judge_submission.user_id, lesson_problem.lesson_id, COUNT(DISTINCT lesson_problem.problem_id) AS n").
		Joins("JOIN judge_submission ON judge_submission.user_id = lesson_course_enrollment.profile_id").
		Joins("JOIN lesson_problem ON lesson_problem.problem_id = judge_submission.problem_id").
		Joins("JOIN judge_problem ON judge_problem.id = lesson_problem.problem_id").
		Where("lesson_problem.is_required = ? AND "+fullSolveSQL+" AND "+models.PublicProblemSQL, true).
		Where("lesson_problem.lesson_id IN (SELECT lesson.id FROM lesson JOIN lesson_stage ON lesson_stage.id = lesson.stage_id WHERE lesson_stage.course_id = ?)", courseID).
		Where("lesson_course_enrollment.course_id = ? AND lesson_course_enrollment.profile_id NOT IN (?)", courseID, unlistedProfiles()).
		Group("judge_submission.user_id, lesson_problem.lesson_id").
		Scan(&solved).Error
	solvedBy := map[uint]map[uint]int{}
	for _, r := range solved {
		if solvedBy[r.LessonID] == nil {
			solvedBy[r.LessonID] = map[uint]int{}
		}
		solvedBy[r.LessonID][r.UserID] = r.N
	}
	return solvedBy, err
}

func countEqual(m map[uint]int, want int) int {
	n := 0
	for _, v := range m {
		if v == want {
			n++
		}
	}
	return n
}

// AdminLessonDetail - GET /api/v2/admin/lesson/:id
func AdminLessonDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	var l models.Lesson
	if err := db.DB.Where("id = ?", id).Take(&l).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("lesson not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	problems := []struct {
		ProblemID  uint   `json:"problem_id"`
		Code       string `json:"code"`
		Name       string `json:"name"`
		IsRequired bool   `json:"is_required"`
	}{}
	// A problem the viewer may not see keeps its row, without code and name.
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if err := db.DB.Table("lesson_problem").
		Select("lesson_problem.problem_id, lesson_problem.is_required, "+
			"CASE WHEN "+visSQL+" THEN judge_problem.code ELSE '' END AS code, "+
			"CASE WHEN "+visSQL+" THEN judge_problem.name ELSE '' END AS name",
			append(append([]any{}, visArgs...), visArgs...)...).
		Joins("JOIN judge_problem ON judge_problem.id = lesson_problem.problem_id").
		Where("lesson_problem.lesson_id = ?", l.ID).
		Order("lesson_problem.position, lesson_problem.id").
		Scan(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	var stage models.LessonStage
	if err := db.DB.Select("course_id").Take(&stage, l.StageID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	requires := []uint{}
	if err := db.DB.Model(&models.LessonRequirement{}).Where("lesson_id = ?", l.ID).
		Order("requires_id").Pluck("requires_id", &requires).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	var author any
	if l.AuthorID != nil {
		author = lessonAuthor(l.AuthorID, loadProfileUsernames([]uint{*l.AuthorID}))
	}
	c.JSON(http.StatusOK, gin.H{
		"id": l.ID, "course_id": stage.CourseID, "stage_id": l.StageID, "slug": l.Slug, "title": l.Title, "summary": l.Summary,
		"content": l.Content, "author_id": l.AuthorID, "author": author, "problems": problems, "requires": requires,
		"is_public": l.IsPublic, "published_at": l.PublishedAt, "version": l.Version,
	})
}

// AdminLessonCreate - POST /api/v2/admin/lessons
func AdminLessonCreate(c *gin.Context) {
	req, ok := bindLesson(c)
	if !ok {
		return
	}
	if req.AuthorID == nil {
		_, profile, ok := resolveUserProfile(c)
		if !ok {
			return
		}
		req.AuthorID = &profile.ID
	}
	var lesson models.Lesson
	// Built before the transaction: it may query on its own connection.
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if !lessonTx(c, func(tx *gorm.DB) error {
		lesson = models.Lesson{StageID: req.StageID, Slug: req.Slug, Title: req.Title, Summary: req.Summary,
			Content: req.Content, AuthorID: req.AuthorID, Version: 1}
		var stage models.LessonStage
		if err := lockRow(tx, &stage, req.StageID, http.StatusBadRequest, "stage not found"); err != nil {
			return err
		}
		if err := checkLessonRefs(tx, req, 0, visSQL, visArgs); err != nil {
			return err
		}
		var err error
		if lesson.Position, err = nextPosition(tx.Model(&models.Lesson{}).Where("stage_id = ?", req.StageID)); err != nil {
			return err
		}
		if err := tx.Create(&lesson).Error; err != nil {
			return lessonWriteError(err)
		}
		if err := saveLessonRequires(tx, stage.CourseID, lesson.ID, req.Requires); err != nil || len(req.Problems) == 0 {
			return err
		}
		rows := lessonProblemRows(lesson.ID, req.Problems)
		return tx.Create(&rows).Error
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": lesson.ID})
}

// AdminLessonUpdate - PATCH /api/v2/admin/lesson/:id
func AdminLessonUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	req, ok := bindLesson(c)
	if !ok {
		return
	}
	// Read before the transaction: these may query on their own connection.
	canPublish := auth.GetAccess(c).HasPerm("judge.publish_lesson")
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if !lessonTx(c, func(tx *gorm.DB) error {
		var stage models.LessonStage
		if err := lockRow(tx, &stage, req.StageID, http.StatusBadRequest, "stage not found"); err != nil {
			return err
		}
		var l models.Lesson
		if err := lockRow(tx, &l, id, http.StatusNotFound, "lesson not found"); err != nil {
			return err
		}
		if l.IsPublic && !canPublish {
			return refuse(http.StatusForbidden, "editing a published lesson needs the publish permission")
		}
		if err := checkLessonRefs(tx, req, l.ID, visSQL, visArgs); err != nil {
			return err
		}
		position := l.Position
		if req.StageID != l.StageID {
			// What it needs and the tracks it is in belong to its course.
			var from models.LessonStage
			err := tx.Take(&from, l.StageID).Error
			if err != nil {
				return err
			}
			if from.CourseID != stage.CourseID {
				return refuse(http.StatusBadRequest, "a lesson cannot move to another course")
			}
			if position, err = nextPosition(tx.Model(&models.Lesson{}).Where("stage_id = ?", req.StageID)); err != nil {
				return err
			}
		}
		res := tx.Model(&models.Lesson{}).Where("id = ? AND version = ?", l.ID, req.Version).Updates(map[string]any{
			"stage_id": req.StageID, "position": position, "slug": req.Slug, "title": req.Title,
			"summary": req.Summary, "content": req.Content, "author_id": req.AuthorID, "version": req.Version + 1,
		})
		if res.Error != nil {
			return lessonWriteError(res.Error)
		}
		if res.RowsAffected == 0 {
			return refuse(http.StatusConflict, "this lesson was changed by someone else; reload it before saving")
		}
		if err := deleteLessonProblems(tx, l.ID); err != nil {
			return err
		}
		rows := lessonProblemRows(l.ID, req.Problems)
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		if err := saveLessonRequires(tx, stage.CourseID, l.ID, req.Requires); err != nil || !l.IsPublic {
			return err
		}
		l.Content = req.Content
		return requirePublishable(tx, l, rows, visSQL, visArgs)
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"version": req.Version + 1})
}

// AdminLessonPublish - POST /api/v2/admin/lesson/:id/publish
func AdminLessonPublish(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	if !lessonTx(c, func(tx *gorm.DB) error {
		var l models.Lesson
		if err := lockRow(tx, &l, id, http.StatusNotFound, "lesson not found"); err != nil {
			return err
		}
		var problems []models.LessonProblem
		if err := tx.Where("lesson_id = ?", l.ID).Find(&problems).Error; err != nil {
			return err
		}
		if err := requirePublishable(tx, l, problems, visSQL, visArgs); err != nil {
			return err
		}
		changes := map[string]any{"is_public": true}
		if l.PublishedAt == nil {
			changes["published_at"] = time.Now()
		}
		// UpdateColumns: updated_at marks content saves only.
		return tx.Model(&l).UpdateColumns(changes).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "lesson published"})
}

// AdminLessonUnpublish - POST /api/v2/admin/lesson/:id/unpublish
func AdminLessonUnpublish(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var l models.Lesson
		if err := lockRow(tx, &l, id, http.StatusNotFound, "lesson not found"); err != nil {
			return err
		}
		return tx.Model(&l).UpdateColumn("is_public", false).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "lesson unpublished"})
}

// AdminLessonDelete - DELETE /api/v2/admin/lesson/:id
func AdminLessonDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var l models.Lesson
		if err := lockRow(tx, &l, id, http.StatusNotFound, "lesson not found"); err != nil {
			return err
		}
		if l.IsPublic {
			return refuse(http.StatusConflict, "unpublish the lesson before deleting it")
		}
		if err := deleteLessonProblems(tx, l.ID); err != nil {
			return err
		}
		if err := removeLessonFromTracks(tx, l.ID); err != nil {
			return err
		}
		if err := tx.Where("lesson_id = ?", l.ID).Delete(&models.LessonRating{}).Error; err != nil {
			return err
		}
		if err := models.DeleteCommentPages(tx, models.LessonCommentPage(l.ID)); err != nil {
			return err
		}
		return tx.Delete(&l).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "lesson deleted"})
}

func bindLessonStage(c *gin.Context) (models.LessonStage, bool) {
	var req struct {
		CourseID uint   `json:"course_id"` // read on create only
		Title    string `json:"title"`
		Summary  string `json:"summary"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return models.LessonStage{}, false
	}
	s := models.LessonStage{CourseID: orFirstCourse(req.CourseID), Title: strings.TrimSpace(req.Title), Summary: req.Summary}
	if s.Title == "" || utf8.RuneCountInString(s.Title) > 100 {
		c.JSON(http.StatusBadRequest, apiUserError("title is required (max 100 characters)"))
		return s, false
	}
	// summary is a TEXT column, limited in bytes.
	if len(s.Summary) > 65535 {
		c.JSON(http.StatusBadRequest, apiUserError("summary is too long"))
		return s, false
	}
	return s, true
}

// AdminLessonStageCreate - POST /api/v2/admin/lesson-stages
func AdminLessonStageCreate(c *gin.Context) {
	s, ok := bindLessonStage(c)
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		s.ID = 0 // set by a rolled-back attempt
		err := lockCourse(tx, s.CourseID)
		if err != nil {
			return err
		}
		if s.Position, err = nextPosition(tx.Model(&models.LessonStage{}).Where("course_id = ?", s.CourseID)); err != nil {
			return err
		}
		return tx.Create(&s).Error
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": s.ID})
}

// AdminLessonStageUpdate - PATCH /api/v2/admin/lesson-stage/:id
func AdminLessonStageUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	s, ok := bindLessonStage(c)
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var old models.LessonStage
		if err := lockRow(tx, &old, id, http.StatusNotFound, "stage not found"); err != nil {
			return err
		}
		return tx.Model(&old).Updates(map[string]any{"title": s.Title, "summary": s.Summary}).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "stage updated"})
}

// AdminLessonStageDelete - DELETE /api/v2/admin/lesson-stage/:id
func AdminLessonStageDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var s models.LessonStage
		if err := lockRow(tx, &s, id, http.StatusNotFound, "stage not found"); err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&models.Lesson{}).Where("stage_id = ?", s.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return refuse(http.StatusConflict, "this stage still has "+strconv.FormatInt(n, 10)+" lessons")
		}
		return tx.Delete(&s).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "stage deleted"})
}

// AdminLessonOrder - PUT /api/v2/admin/lesson-order
//
// The body must name every stage and every lesson of one course exactly once; anything else
// means the page is stale. A lesson that changes stage gets a new version, so
// a form still holding the old stage cannot move it back.
func AdminLessonOrder(c *gin.Context) {
	var req struct {
		CourseID uint `json:"course_id"`
		Stages   []struct {
			ID      uint   `json:"id"`
			Lessons []uint `json:"lessons"`
		} `json:"stages"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	stale := refuse(http.StatusConflict, "the lesson list changed; reload it before reordering")
	if !lessonTx(c, func(tx *gorm.DB) error {
		var stageIDs []uint
		var rows []models.Lesson
		if err := tx.Model(&models.LessonStage{}).Clauses(forUpdate).Where("course_id = ?", orFirstCourse(req.CourseID)).Pluck("id", &stageIDs).Error; err != nil {
			return err
		}
		// version is in no secondary index, so this scans and locks by primary
		// key, as delete does; id, stage_id alone would lock the stage index first.
		if err := tx.Select("id, stage_id, version").Order("id").Clauses(forUpdate).Find(&rows).Error; err != nil {
			return err
		}
		stages, lessons := map[uint]bool{}, map[uint]uint{} // lesson id -> stage id
		for _, id := range stageIDs {
			stages[id] = true
		}
		for _, l := range rows {
			if stages[l.StageID] {
				lessons[l.ID] = l.StageID
			}
		}
		// Returning stale rolls back the positions already written.
		for i, s := range req.Stages {
			if !stages[s.ID] {
				return stale
			}
			delete(stages, s.ID)
			if err := tx.Model(&models.LessonStage{}).Where("id = ?", s.ID).UpdateColumn("position", i+1).Error; err != nil {
				return err
			}
			for j, id := range s.Lessons {
				from, ok := lessons[id]
				if !ok {
					return stale
				}
				delete(lessons, id)
				changes := map[string]any{"stage_id": s.ID, "position": j + 1}
				if from != s.ID {
					changes["version"] = gorm.Expr("version + 1")
				}
				if err := tx.Model(&models.Lesson{}).Where("id = ?", id).UpdateColumns(changes).Error; err != nil {
					return err
				}
			}
		}
		if len(stages) > 0 || len(lessons) > 0 {
			return stale
		}
		return nil
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "order saved"})
}
