package v2

import (
	"net/http"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// userSolvedSQL lists the problems a profile solved under the problem_count
// rule (scoring.CalculatePP): fully accepted and unarchived. Callers add the
// problem's visibility (public, not organization-private).
const userSolvedSQL = `SELECT DISTINCT s.problem_id FROM judge_submission s
	WHERE s.user_id = ? AND s.result = 'AC' AND s.case_points >= s.case_total AND s.is_archived = 0`

type userTopicStat struct {
	ID     uint   `json:"id"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Solved int64  `json:"solved"`
	Total  int64  `json:"total"`
}

type userDifficultyStat struct {
	Points float64 `json:"points"`
	Solved int64   `json:"solved"`
}

// UserSolvedStats godoc
// @Summary Topics and difficulty of a user's solved problems
// @Description For each problem type: how many visible problems have it and how many of them the user solved ("uncategorized" is left out). Also the user's solved count per problem point value. Counts follow problem_count: fully accepted, unarchived, public, not organization-private.
// @Tags Users
// @Produce json
// @Param user path string true "Username"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /user/{user}/solved-stats [get]
func UserSolvedStats(c *gin.Context) {
	var profile models.Profile
	if err := db.DB.Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("au.username = ?", c.Param("user")).First(&profile).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return
	}

	topics := []userTopicStat{}
	if err := db.DB.Raw(`
		SELECT t.id, t.name AS slug, t.full_name AS name,
		       COUNT(DISTINCT sv.problem_id) AS solved, COUNT(DISTINCT p.id) AS total
		FROM judge_problemtype t
		JOIN judge_problem_types pt ON pt.problemtype_id = t.id
		JOIN judge_problem p ON p.id = pt.problem_id AND p.is_public = 1 AND p.is_organization_private = 0
		LEFT JOIN (`+userSolvedSQL+`) sv ON sv.problem_id = p.id
		WHERE t.name <> 'uncategorized'
		GROUP BY t.id, t.name, t.full_name
		ORDER BY solved DESC, total DESC, t.full_name ASC
	`, profile.ID).Scan(&topics).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	difficulty := []userDifficultyStat{}
	if err := db.DB.Raw(`
		SELECT p.points, COUNT(*) AS solved
		FROM judge_problem p
		JOIN (`+userSolvedSQL+`) sv ON sv.problem_id = p.id
		WHERE p.is_public = 1 AND p.is_organization_private = 0
		GROUP BY p.points
		ORDER BY p.points ASC
	`, profile.ID).Scan(&difficulty).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"topics": topics, "difficulty": difficulty})
}
