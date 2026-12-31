package v2

import (
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type lessonStageItem struct {
	ID      uint         `json:"id"`
	Title   string       `json:"title"`
	Summary string       `json:"summary"`
	Lessons []lessonItem `json:"lessons"`
}

type lessonItem struct {
	id             uint
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	Number         int    `json:"number"`
	RequiredTotal  int    `json:"required_total"`
	RequiredSolved int    `json:"required_solved"`
	IsComplete     bool   `json:"is_complete"`
}

// lessonLink is a neighbour in prev/next.
type lessonLink struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type lessonNext struct {
	lessonLink
	Number int `json:"number"`
}

// solvedProblems is what the viewer solved. Guests (profileID 0) solved nothing.
func solvedProblems(profileID uint) (map[uint]bool, error) {
	solved := map[uint]bool{}
	if profileID == 0 {
		return solved, nil
	}
	var ids []uint
	err := db.DB.Table("judge_submission").
		Where(solvedSubmissionSQL, profileID).
		Distinct("problem_id").
		Pluck("problem_id", &ids).Error
	for _, id := range ids {
		solved[id] = true
	}
	return solved, err
}

// lessonPath loads the published lessons of a course with the progress that
// solved gives, in a fixed number of queries.
func lessonPath(courseID uint, solved map[uint]bool) ([]lessonStageItem, error) {
	var stages []models.LessonStage
	if err := db.DB.Where("course_id = ?", courseID).Order("position, id").Find(&stages).Error; err != nil {
		return nil, err
	}
	inCourse := "lesson.is_public = ? AND lesson.stage_id IN (SELECT id FROM lesson_stage WHERE course_id = ?)"
	var lessons []models.Lesson
	if err := db.DB.Select("id, stage_id, slug, title, summary").
		Where(inCourse, true, courseID).
		Order("position, id").
		Find(&lessons).Error; err != nil {
		return nil, err
	}
	var required []struct {
		LessonID  uint
		ProblemID uint
	}
	if err := db.DB.Table("lesson_problem").
		Select("lesson_problem.lesson_id, lesson_problem.problem_id").
		Joins("JOIN lesson ON lesson.id = lesson_problem.lesson_id").
		Joins("JOIN judge_problem ON judge_problem.id = lesson_problem.problem_id").
		Where(inCourse+" AND lesson_problem.is_required = ? AND "+models.PublicProblemSQL, true, courseID, true).
		Scan(&required).Error; err != nil {
		return nil, err
	}

	total, done := map[uint]int{}, map[uint]int{}
	for _, r := range required {
		total[r.LessonID]++
		if solved[r.ProblemID] {
			done[r.LessonID]++
		}
	}
	byStage := map[uint][]models.Lesson{}
	for _, l := range lessons {
		byStage[l.StageID] = append(byStage[l.StageID], l)
	}
	number := 0
	out := make([]lessonStageItem, len(stages))
	for i, s := range stages {
		out[i] = lessonStageItem{ID: s.ID, Title: s.Title, Summary: s.Summary, Lessons: []lessonItem{}}
		for _, l := range byStage[s.ID] {
			number++
			out[i].Lessons = append(out[i].Lessons, lessonItem{
				id: l.ID, Slug: l.Slug, Title: l.Title, Summary: l.Summary, Number: number,
				RequiredTotal: total[l.ID], RequiredSolved: done[l.ID],
				IsComplete: total[l.ID] > 0 && done[l.ID] == total[l.ID],
			})
		}
	}
	return out, nil
}

// pathTotals counts the lessons to complete and finds the next one. A lesson
// with nothing to solve cannot be completed, so it is not counted.
func pathTotals(stages []lessonStageItem) (total, completed int, next *lessonNext) {
	for _, s := range stages {
		for _, l := range s.Lessons {
			if l.RequiredTotal == 0 {
				continue
			}
			total++
			if l.IsComplete {
				completed++
			} else if next == nil {
				next = &lessonNext{lessonLink{l.Slug, l.Title}, l.Number}
			}
		}
	}
	return total, completed, next
}

// LessonPath - GET /api/lessons?course=<slug>
func LessonPath(c *gin.Context) {
	// signed_in tells the client whose progress this is: an expired token is
	// served as a guest, with 200.
	profileID, signedIn := auth.CurrentProfileID(c)
	course, ok := publicCourse(c)
	if !ok {
		return
	}
	solved, err := solvedProblems(profileID)
	var stages []lessonStageItem
	if err == nil {
		stages, err = lessonPath(course.ID, solved)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	var enrolled []struct { // no row or one
		Slug  *string
		Title string
	}
	if signedIn {
		// A track that was unpublished is not shown, but still followed if it comes back.
		if err := db.DB.Table("lesson_course_enrollment").
			Select("lesson_track.slug, COALESCE(lesson_track.title, '') AS title").
			Joins("LEFT JOIN lesson_track ON lesson_track.id = lesson_course_enrollment.track_id AND lesson_track.is_public = ?", true).
			Where("lesson_course_enrollment.profile_id = ? AND lesson_course_enrollment.course_id = ?", profileID, course.ID).Scan(&enrolled).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}
	var following gin.H
	if len(enrolled) > 0 && enrolled[0].Slug != nil {
		following = gin.H{"slug": *enrolled[0].Slug, "title": enrolled[0].Title}
	}

	total, completed, next := pathTotals(stages)
	c.JSON(http.StatusOK, gin.H{
		"course":    gin.H{"slug": course.Slug, "title": course.Title, "summary": course.Summary},
		"signed_in": signedIn,
		"enrolled":  len(enrolled) > 0,
		"following": following,
		"stages":    stages,
		"total":     total,
		"completed": completed,
		"next":      next,
	})
}

// LessonEnroll - POST /api/me/learn?course=<slug>. Joining twice is not an error.
func LessonEnroll(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	course, ok := publicCourse(c)
	if !ok {
		return
	}
	if err := db.DB.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.LessonCourseEnrollment{ProfileID: profileID, CourseID: course.ID}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonUnenroll - DELETE /api/me/learn?course=<slug>
func LessonUnenroll(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	course, ok := publicCourse(c)
	if !ok {
		return
	}
	if err := db.DB.Where("profile_id = ? AND course_id = ?", profileID, course.ID).Delete(&models.LessonCourseEnrollment{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonTrackFollow - PUT /api/me/learn/track. Joins the track's course too; one
// track at a time in each course, so following another replaces it.
func LessonTrackFollow(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	var req struct {
		Slug string `json:"slug" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("slug is required"))
		return
	}
	var tracks []models.LessonTrack // none or one
	if err := db.DB.Where("slug = ? AND is_public = ? AND course_id IN (SELECT id FROM lesson_course WHERE is_public = ?)", req.Slug, true, true).
		Find(&tracks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(tracks) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("track not found"))
		return
	}
	if err := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}, {Name: "course_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"track_id"}),
	}).Create(&models.LessonCourseEnrollment{ProfileID: profileID, CourseID: tracks[0].CourseID, TrackID: &tracks[0].ID}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonTrackUnfollow - DELETE /api/me/learn/track?course=<slug>. The caller stays in the course.
func LessonTrackUnfollow(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	course, ok := publicCourse(c)
	if !ok {
		return
	}
	if err := db.DB.Model(&models.LessonCourseEnrollment{}).Where("profile_id = ? AND course_id = ?", profileID, course.ID).Update("track_id", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonDetail - GET /api/lesson/:slug
func LessonDetail(c *gin.Context) {
	profileID, signedIn := auth.CurrentProfileID(c)
	var course models.LessonCourse
	err := db.DB.Where("id = (SELECT lesson_stage.course_id FROM lesson JOIN lesson_stage ON lesson_stage.id = lesson.stage_id "+
		"WHERE lesson.slug = ? AND "+models.PublicLessonSQL+")", c.Param("slug")).Take(&course).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("lesson not found"))
		return
	}
	var solved map[uint]bool
	if err == nil {
		solved, err = solvedProblems(profileID)
	}
	var stages []lessonStageItem
	if err == nil {
		stages, err = lessonPath(course.ID, solved)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Only published lessons are in the path, so a draft is simply not found.
	var item *lessonItem
	var stage lessonStageItem
	var prev, next *lessonLink
find:
	for _, s := range stages {
		for _, l := range s.Lessons {
			link := lessonLink{l.Slug, l.Title}
			if item != nil {
				next = &link
				break find
			}
			if l.Slug == c.Param("slug") {
				item, stage = &l, s
			} else {
				prev = &link
			}
		}
	}
	if item == nil {
		c.JSON(http.StatusNotFound, apiUserError("lesson not found"))
		return
	}

	var lesson struct {
		Content   string
		UpdatedAt time.Time
		Author    *string
	}
	// Take, not Scan: a lesson unpublished or deleted since the path was read is
	// a 404 rather than an empty page.
	err = db.DB.Table("lesson").
		Select("lesson.content, lesson.updated_at, auth_user.username AS author").
		Joins("LEFT JOIN judge_profile ON judge_profile.id = lesson.author_id").
		Joins("LEFT JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Where("lesson.id = ? AND lesson.is_public = ?", item.id, true).
		Take(&lesson).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("lesson not found"))
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type problem struct {
		ID           uint    `json:"-"`
		Code         string  `json:"code"`
		Name         string  `json:"name"`
		Points       float64 `json:"points"`
		IsRequired   bool    `json:"is_required"`
		IsSolved     bool    `json:"is_solved"`
		HasEditorial bool    `json:"has_editorial"`
	}
	problems := []problem{}
	if err := db.DB.Table("lesson_problem").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problem.points, "+
			"lesson_problem.is_required, "+hasPublicEditorialSQL+" AS has_editorial", time.Now()).
		Joins("JOIN judge_problem ON judge_problem.id = lesson_problem.problem_id").
		Where("lesson_problem.lesson_id = ? AND "+models.PublicProblemSQL, item.id).
		Order("lesson_problem.position, lesson_problem.id").
		Scan(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	for i := range problems {
		problems[i].IsSolved = solved[problems[i].ID]
	}
	rating, err := lessonRating(db.DB.Where("lesson_id = ?", item.id))
	var mine []int // empty or one
	if err == nil && signedIn {
		err = db.DB.Model(&models.LessonRating{}).Where("lesson_id = ? AND profile_id = ?", item.id, profileID).Pluck("stars", &mine).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(mine) > 0 {
		rating.Mine = &mine[0]
	}

	var comments int64
	if err := db.DB.Model(&models.Comment{}).Where("page = ? AND hidden = ?", models.LessonCommentPage(item.id), false).
		Count(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"signed_in":   signedIn,
		"id":          item.id,
		"slug":        item.Slug,
		"title":       item.Title,
		"summary":     item.Summary,
		"content":     lesson.Content,
		"number":      item.Number,
		"is_complete": item.IsComplete,
		"updated_at":  lesson.UpdatedAt,
		"author":      lesson.Author,
		"course":      gin.H{"slug": course.Slug, "title": course.Title},
		"stage":       gin.H{"id": stage.ID, "title": stage.Title},
		"problems":    problems,
		"rating":      rating,
		"comments":    comments,
		"prev":        prev,
		"next":        next,
	})
}
