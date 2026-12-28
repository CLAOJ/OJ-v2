package v2

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// Below these a figure says little, and can point at one person.
	minCourseHistogram = 20
	minLessonRatings   = 5

	lessonStatsTTL = 5 * time.Minute
)

type lessonRatingSummary struct {
	Average *float64 `json:"average"` // null below minLessonRatings
	Count   int64    `json:"count"`
	Mine    *int     `json:"mine,omitempty"`
}

// lessonRating sums up the ratings of listed profiles that scope selects.
func lessonRating(scope *gorm.DB) (lessonRatingSummary, error) {
	var r lessonRatingSummary
	err := scope.Model(&models.LessonRating{}).Select("AVG(stars) AS average, COUNT(*) AS count").
		Where("profile_id NOT IN (?)", unlistedProfiles()).Scan(&r).Error
	if r.Count < minLessonRatings {
		r.Average = nil
	}
	return r, err
}

// LessonStats - GET /api/lesson-stats. Public figures about the course; unlisted
// profiles are left out. histogram counts the people who completed none, under
// 25%, under 50%, under 75%, under 100% and all of the lessons.
func LessonStats(c *gin.Context) {
	// Same for everyone, and it reads every submission of everyone enrolled.
	body, err := cache.Shared("lesson-stats", "", lessonStatsTTL, buildLessonStats)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func buildLessonStats() ([]byte, error) {
	var enrolled int64
	err := db.DB.Model(&models.LessonEnrollment{}).Where("profile_id NOT IN (?)", unlistedProfiles()).Count(&enrolled).Error
	var histogram []int64
	if err == nil && enrolled >= minCourseHistogram {
		histogram, err = courseHistogram(enrolled)
	}
	var rating lessonRatingSummary
	if err == nil {
		rating, err = lessonRating(db.DB.Where("lesson_id IN (?)", db.DB.Model(&models.Lesson{}).Select("id").Where("is_public = ?", true)))
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(gin.H{"enrolled": enrolled, "histogram": histogram, "rating": rating})
}

func courseHistogram(enrolled int64) ([]int64, error) {
	stages, _, err := lessonPath(0)
	if err != nil {
		return nil, err
	}
	solvedBy, err := lessonSolves()
	if err != nil {
		return nil, err
	}
	total := 0
	done := map[uint]int{} // profile -> lessons completed
	for _, s := range stages {
		for _, l := range s.Lessons {
			if l.RequiredTotal == 0 {
				continue
			}
			total++
			for user, n := range solvedBy[l.id] {
				if n == l.RequiredTotal {
					done[user]++
				}
			}
		}
	}
	out := make([]int64, 6)
	out[0] = max(enrolled-int64(len(done)), 0) // a join between the two reads must not make it negative
	for _, n := range done {
		out[1+n*4/total]++
	}
	return out, nil
}

// LessonRate - PUT /api/me/lesson/:slug/rating. Rating again replaces the stars.
func LessonRate(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}
	var req struct {
		Stars int `json:"stars" binding:"required,min=1,max=5"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("stars must be 1 to 5"))
		return
	}
	var ids []uint
	if err := db.DB.Model(&models.Lesson{}).Where("slug = ? AND is_public = ?", c.Param("slug"), true).Pluck("id", &ids).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(ids) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("lesson not found"))
		return
	}
	if err := db.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "lesson_id"}, {Name: "profile_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"stars", "updated_at"}),
	}).Create(&models.LessonRating{LessonID: ids[0], ProfileID: profileID, Stars: req.Stars}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
