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

// publicProblemCondition is what a lesson may show, to every viewer: editors and
// superusers get no wider view of the public path.
const publicProblemCondition = "judge_problem.is_public = 1 AND judge_problem.is_organization_private = 0"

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

// lessonPath loads the published path with the viewer's progress in a fixed
// number of queries. Guests (profileID 0) have solved nothing.
func lessonPath(profileID uint) ([]lessonStageItem, map[uint]bool, error) {
	var stages []models.LessonStage
	if err := db.DB.Order("position, id").Find(&stages).Error; err != nil {
		return nil, nil, err
	}
	var lessons []models.Lesson
	if err := db.DB.Select("id, stage_id, slug, title, summary").
		Where("is_public = ?", true).
		Order("position, id").
		Find(&lessons).Error; err != nil {
		return nil, nil, err
	}
	var required []struct {
		LessonID  uint
		ProblemID uint
	}
	if err := db.DB.Table("lesson_problem").
		Select("lesson_problem.lesson_id, lesson_problem.problem_id").
		Joins("JOIN lesson ON lesson.id = lesson_problem.lesson_id").
		Joins("JOIN judge_problem ON judge_problem.id = lesson_problem.problem_id").
		Where("lesson.is_public = ? AND lesson_problem.is_required = ? AND "+publicProblemCondition, true, true).
		Scan(&required).Error; err != nil {
		return nil, nil, err
	}
	solved := map[uint]bool{}
	if profileID > 0 {
		var ids []uint
		if err := db.DB.Table("judge_submission").
			Where(solvedSubmissionSQL, profileID).
			Distinct("problem_id").
			Pluck("problem_id", &ids).Error; err != nil {
			return nil, nil, err
		}
		for _, id := range ids {
			solved[id] = true
		}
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
	return out, solved, nil
}

// LessonPath - GET /api/lessons
func LessonPath(c *gin.Context) {
	// signed_in tells the client whose progress this is: an expired token is
	// served as a guest, with 200.
	profileID, signedIn := auth.CurrentProfileID(c)
	stages, _, err := lessonPath(profileID)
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
		if err := db.DB.Table("lesson_enrollment").
			Select("lesson_track.slug, COALESCE(lesson_track.title, '') AS title").
			Joins("LEFT JOIN lesson_track ON lesson_track.id = lesson_enrollment.track_id AND lesson_track.is_public = ?", true).
			Where("lesson_enrollment.profile_id = ?", profileID).Scan(&enrolled).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}
	var following gin.H
	if len(enrolled) > 0 && enrolled[0].Slug != nil {
		following = gin.H{"slug": *enrolled[0].Slug, "title": enrolled[0].Title}
	}

	// A lesson with nothing to solve cannot be completed, so it is not counted.
	total, completed := 0, 0
	var next *lessonNext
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
	c.JSON(http.StatusOK, gin.H{
		"signed_in": signedIn,
		"enrolled":  len(enrolled) > 0,
		"following": following,
		"stages":    stages,
		"total":     total,
		"completed": completed,
		"next":      next,
	})
}

// LessonEnroll - POST /api/me/learn. Joining twice is not an error.
func LessonEnroll(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	if err := db.DB.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.LessonEnrollment{ProfileID: profileID}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonUnenroll - DELETE /api/me/learn
func LessonUnenroll(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	if err := db.DB.Where("profile_id = ?", profileID).Delete(&models.LessonEnrollment{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonTrackFollow - PUT /api/me/learn/track. Joins the path too; one track at
// a time, so following another replaces it.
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
	var ids []uint
	if err := db.DB.Model(&models.LessonTrack{}).Where("slug = ? AND is_public = ?", req.Slug, true).Pluck("id", &ids).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(ids) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("track not found"))
		return
	}
	if err := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"track_id"}),
	}).Create(&models.LessonEnrollment{ProfileID: profileID, TrackID: &ids[0]}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonTrackUnfollow - DELETE /api/me/learn/track. The caller stays on the path.
func LessonTrackUnfollow(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	if err := db.DB.Model(&models.LessonEnrollment{}).Where("profile_id = ?", profileID).Update("track_id", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// LessonDetail - GET /api/lesson/:slug
func LessonDetail(c *gin.Context) {
	profileID, signedIn := auth.CurrentProfileID(c)
	stages, solved, err := lessonPath(profileID)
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
		Where("lesson_problem.lesson_id = ? AND "+publicProblemCondition, item.id).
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
		"stage":       gin.H{"id": stage.ID, "title": stage.Title},
		"problems":    problems,
		"rating":      rating,
		"comments":    comments,
		"prev":        prev,
		"next":        next,
	})
}
