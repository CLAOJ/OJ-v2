package auth

import (
	"log"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// CurrentAttempt is the viewer's running mock exam, nil without one. It is read
// once per request.
func CurrentAttempt(c *gin.Context) *models.ExamAttempt {
	if v, ok := c.Get("current_exam_attempt"); ok {
		return v.(*models.ExamAttempt)
	}
	var attempt *models.ExamAttempt
	if profileID, ok := CurrentProfileID(c); ok {
		var err error
		if attempt, err = exam.Running(db.DB, profileID, time.Now()); err != nil {
			log.Printf("auth: running exam attempt of profile %d: %v", profileID, err)
			attempt = nil
		}
	}
	c.Set("current_exam_attempt", attempt)
	return attempt
}

// AttemptProblemIDs are the problems of the viewer's running mock exam. Until it
// ends, their topics, editorials, comments, exams and other people's
// submissions are closed to the viewer.
func AttemptProblemIDs(c *gin.Context) []uint {
	attempt := CurrentAttempt(c)
	if attempt == nil {
		return nil
	}
	ids := make([]uint, len(attempt.Problems))
	for i, p := range attempt.Problems {
		ids[i] = p.ProblemID
	}
	return ids
}

// InAttempt reports whether the problem is in the viewer's running mock exam.
func InAttempt(c *gin.Context, problemID uint) bool {
	return slices.Contains(AttemptProblemIDs(c), problemID)
}
