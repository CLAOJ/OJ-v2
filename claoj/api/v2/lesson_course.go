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
)

// publicCourse is the course ?course=<slug> names, the first one without it.
// An unknown or hidden course is answered with 404.
func publicCourse(c *gin.Context) (models.LessonCourse, bool) {
	var course models.LessonCourse
	q := db.DB.Where("is_public = ?", true)
	if slug := c.Query("course"); slug != "" {
		q = q.Where("slug = ?", slug)
	} else {
		q = q.Where("id = ?", models.FirstCourseID)
	}
	err := q.Take(&course).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("course not found"))
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	}
	return course, err == nil
}

// enrolledIn picks a course's enrollments, without unlisted profiles.
func enrolledIn(courseID uint) *gorm.DB {
	return db.DB.Model(&models.LessonCourseEnrollment{}).
		Where("course_id = ? AND profile_id NOT IN (?)", courseID, unlistedProfiles())
}

type courseItem struct {
	Slug    string      `json:"slug"`
	Title   string      `json:"title"`
	Summary string      `json:"summary"`
	Lessons int         `json:"lessons"`
	First   *lessonNext `json:"first"`
	// The viewer's own: null and zero for a guest.
	EnrolledAt *time.Time  `json:"enrolled_at"`
	Following  bool        `json:"following"` // a public track of the course
	Total      int         `json:"total"`
	Completed  int         `json:"completed"`
	Next       *lessonNext `json:"next"`
}

// Courses - GET /api/courses. The published courses with the viewer's progress.
func Courses(c *gin.Context) {
	profileID, signedIn := auth.CurrentProfileID(c)
	var courses []models.LessonCourse
	err := db.DB.Where("is_public = ?", true).Order("position, id").Find(&courses).Error
	var solved map[uint]bool
	if err == nil {
		solved, err = solvedProblems(profileID)
	}
	var enrolled []struct {
		CourseID  uint
		CreatedAt time.Time
		TrackID   *uint // null unless the track is public
	}
	if err == nil && signedIn {
		err = db.DB.Table("lesson_course_enrollment").
			Select("lesson_course_enrollment.course_id, lesson_course_enrollment.created_at, lesson_track.id AS track_id").
			Joins("LEFT JOIN lesson_track ON lesson_track.id = lesson_course_enrollment.track_id AND lesson_track.is_public = ?", true).
			Where("lesson_course_enrollment.profile_id = ?", profileID).Scan(&enrolled).Error
	}
	out := make([]courseItem, len(courses))
	for i, course := range courses {
		// shortcut: three queries per course, load all paths at once if there are ever dozens.
		var stages []lessonStageItem
		if err == nil {
			stages, err = lessonPath(course.ID, solved)
		}
		out[i] = courseItem{Slug: course.Slug, Title: course.Title, Summary: course.Summary}
		for _, s := range stages {
			if out[i].First == nil && len(s.Lessons) > 0 {
				l := s.Lessons[0]
				out[i].First = &lessonNext{lessonLink{l.Slug, l.Title}, l.Number}
			}
			out[i].Lessons += len(s.Lessons)
		}
		out[i].Total, out[i].Completed, out[i].Next = pathTotals(stages)
		for _, e := range enrolled {
			if e.CourseID == course.ID {
				out[i].EnrolledAt, out[i].Following = &e.CreatedAt, e.TrackID != nil
			}
		}
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"signed_in": signedIn, "courses": out})
}
