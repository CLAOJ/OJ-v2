package v2

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// COURSES (each owns its stages and tracks; hidden ones are for editors)
// ============================================================

// adminCourseID is the course ?course=<id> names, the first one without it.
func adminCourseID(c *gin.Context) (uint, bool) {
	raw := c.Query("course")
	if raw == "" {
		return models.FirstCourseID, true
	}
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid course"))
		return 0, false
	}
	return uint(id), true
}

// orFirstCourse reads a course_id left out of a body.
func orFirstCourse(id uint) uint {
	if id == 0 {
		return models.FirstCourseID
	}
	return id
}

// lockCourse keeps a course from being deleted while something is added to it.
func lockCourse(tx *gorm.DB, id uint) error {
	return lockRow(tx, &models.LessonCourse{}, id, http.StatusBadRequest, "course not found")
}

func bindCourse(c *gin.Context) (models.LessonCourse, bool) {
	var req struct {
		Slug     string `json:"slug"`
		Title    string `json:"title"`
		Summary  string `json:"summary"`
		Position int    `json:"position"`
		IsPublic bool   `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return models.LessonCourse{}, false
	}
	course := models.LessonCourse{Slug: req.Slug, Title: strings.TrimSpace(req.Title), Summary: req.Summary,
		Position: req.Position, IsPublic: req.IsPublic}
	msg := ""
	switch {
	case len(course.Slug) > 100 || !lessonSlugRe.MatchString(course.Slug):
		msg = "slug must be at most 100 characters of a-z, 0-9 and single hyphens between them"
	case course.Title == "" || utf8.RuneCountInString(course.Title) > 150:
		msg = "title is required (max 150 characters)"
	case utf8.RuneCountInString(course.Summary) > 300:
		msg = "summary must be at most 300 characters"
	}
	if msg != "" {
		c.JSON(http.StatusBadRequest, apiUserError(msg))
		return course, false
	}
	return course, true
}

// AdminCourseList - GET /api/admin/courses
func AdminCourseList(c *gin.Context) {
	var courses []models.LessonCourse
	if err := db.DB.Order("position, id").Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	out := make([]gin.H, len(courses))
	for i, course := range courses {
		out[i] = gin.H{"id": course.ID, "slug": course.Slug, "title": course.Title, "summary": course.Summary,
			"position": course.Position, "is_public": course.IsPublic}
	}
	c.JSON(http.StatusOK, gin.H{"courses": out})
}

// AdminCourseCreate - POST /api/admin/courses
func AdminCourseCreate(c *gin.Context) {
	course, ok := bindCourse(c)
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		course.ID = 0 // set by a rolled-back attempt
		return lessonWriteError(tx.Create(&course).Error)
	}) {
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": course.ID})
}

// AdminCourseUpdate - PATCH /api/admin/course/:id. The body is the whole course.
func AdminCourseUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	course, ok := bindCourse(c)
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var old models.LessonCourse
		if err := lockRow(tx, &old, id, http.StatusNotFound, "course not found"); err != nil {
			return err
		}
		return lessonWriteError(tx.Model(&old).Updates(map[string]any{"slug": course.Slug, "title": course.Title,
			"summary": course.Summary, "position": course.Position, "is_public": course.IsPublic}).Error)
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "course updated"})
}

// AdminCourseDelete - DELETE /api/admin/course/:id. Only a hidden, empty one,
// and never the first: it is the default everywhere, and SeedCourses would bring
// it back.
func AdminCourseDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	if !lessonTx(c, func(tx *gorm.DB) error {
		var course models.LessonCourse
		if err := lockRow(tx, &course, id, http.StatusNotFound, "course not found"); err != nil {
			return err
		}
		if course.IsPublic {
			return refuse(http.StatusConflict, "hide the course before deleting it")
		}
		if course.ID == models.FirstCourseID {
			return refuse(http.StatusConflict, "the first course cannot be deleted")
		}
		for _, of := range []any{&models.LessonStage{}, &models.LessonTrack{}} {
			var n int64
			if err := tx.Model(of).Where("course_id = ?", course.ID).Count(&n).Error; err != nil {
				return err
			}
			if n > 0 {
				return refuse(http.StatusConflict, "this course still has stages or tracks")
			}
		}
		if err := tx.Where("course_id = ?", course.ID).Delete(&models.LessonCourseEnrollment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&course).Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "course deleted"})
}
