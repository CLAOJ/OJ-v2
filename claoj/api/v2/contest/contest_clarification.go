package contest

import (
	"log"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ContestClarificationList – GET /api/v2/contest/:key/clarifications
func ContestClarificationList(c *gin.Context) {
	contestKey := c.Param("key")

	var contest models.Contest
	if err := db.DB.Preload("Authors").Preload("Curators").
		Where("`key` = ?", contestKey).First(&contest).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}
	// Do not expose clarifications of contests the user may not see
	// (organization-private / hidden contests).
	if !auth.CanViewContest(c, &contest) {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}
	// v1 shows clarifications in the same block as the problem list: to
	// viewers in the contest, everyone after it ends, and contest staff.
	if !auth.CanSeeContestProblems(c, &contest) {
		c.JSON(http.StatusOK, apiList([]any{}))
		return
	}

	// Contest staff see every question. Everyone else sees publicly answered
	// questions and their own: an unanswered question, or one answered
	// privately (is_inlined), stays between its author and the staff.
	staff := auth.CanEditContest(c, &contest) || auth.HasPerm(c, "judge.see_private_contest")
	viewerID, _ := auth.CurrentProfileID(c)
	q := db.DB.Preload("Author.User").Where("contest_id = ?", contest.ID)
	if !staff {
		q = q.Where("(is_answered = ? AND is_inlined = ?) OR author_id = ?", true, false, viewerID)
	}
	var clarifications []models.ContestClarification
	if err := q.
		Order("is_answered ASC, `time` DESC").
		Find(&clarifications).Error; err != nil {
		log.Printf("contest: list clarifications for %s: %v", contestKey, err)
		c.JSON(http.StatusInternalServerError, apiError("failed to load clarifications"))
		return
	}

	type Item struct {
		ID         uint      `json:"id"`
		Question   string    `json:"question"`
		Answer     *string   `json:"answer"`
		CreateTime time.Time `json:"create_time"`
		IsAnswered bool      `json:"is_answered"`
		Author     string    `json:"author"`
	}

	items := make([]Item, len(clarifications))
	for i, cl := range clarifications {
		items[i] = Item{
			ID:         cl.ID,
			Question:   cl.Question,
			Answer:     cl.Answer,
			CreateTime: cl.CreateTime,
			IsAnswered: cl.IsAnswered,
			Author:     clarificationAuthor(staff, viewerID, &cl),
		}
	}
	c.JSON(http.StatusOK, apiList(items))
}

// ContestClarificationCreateRequest
type ContestClarificationCreateRequest struct {
	Question string `json:"question" binding:"required"`
}

// ContestClarificationCreate – POST /api/v2/contest/:key/clarifications
func ContestClarificationCreate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	contestKey := c.Param("key")

	var contest models.Contest
	if err := db.DB.Where("`key` = ?", contestKey).First(&contest).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}
	if !auth.CanViewContest(c, &contest) {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}

	// Only a viewer taking part in this contest right now may ask.
	if live, ok := auth.CurrentLiveContest(c); !ok || live.ID != contest.ID {
		c.JSON(http.StatusForbidden, apiError("you are not taking part in this contest"))
		return
	}
	now := time.Now()

	var req ContestClarificationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	clarification := models.ContestClarification{
		ContestID:  contest.ID,
		Question:   req.Question,
		Answer:     nil,
		CreateTime: now,
		IsAnswered: false,
		IsInlined:  false,
		AuthorID:   profile.ID,
	}

	if err := db.DB.Create(&clarification).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create clarification"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "clarification submitted",
		"clarification": clarification.ID,
	})
}

// ContestClarificationAnswerRequest
type ContestClarificationAnswerRequest struct {
	Answer   string `json:"answer" binding:"required"`
	IsPublic bool   `json:"is_public"`
}

// ContestClarificationAnswer – POST /api/v2/contest/:key/clarification/:id/answer
// Admin-only endpoint to answer a clarification
func ContestClarificationAnswer(c *gin.Context) {
	// Must be authenticated
	if _, exists := c.Get("user_id"); !exists {
		c.JSON(http.StatusUnauthorized, apiError("unauthorized"))
		return
	}

	contestKey := c.Param("key")
	clarID, err := parseInt(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, apiError("invalid clarification id"))
		return
	}

	var contest models.Contest
	if err := db.DB.Preload("Authors").Preload("Curators").Where("`key` = ?", contestKey).First(&contest).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}

	// Django parity: only contest editors may answer clarifications.
	if !auth.CanEditContest(c, &contest) {
		c.JSON(http.StatusForbidden, apiError("admin access required"))
		return
	}

	var clarification models.ContestClarification
	if err := db.DB.Where("id = ? AND contest_id = ?", clarID, contest.ID).First(&clarification).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("clarification not found"))
		return
	}

	var req ContestClarificationAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	answer := req.Answer
	db.DB.Model(&clarification).Updates(map[string]interface{}{
		"answer":      &answer,
		"is_answered": true,
		"is_inlined":  !req.IsPublic,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "clarification answered",
	})
}

// ContestClarificationDelete – DELETE /api/v2/contest/:key/clarification/:id
// Contest editors may delete a clarification of their contest.
func ContestClarificationDelete(c *gin.Context) {
	if _, exists := c.Get("user_id"); !exists {
		c.JSON(http.StatusUnauthorized, apiError("unauthorized"))
		return
	}

	clarID, err := parseInt(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, apiError("invalid clarification id"))
		return
	}

	var contest models.Contest
	if err := db.DB.Preload("Authors").Preload("Curators").Where("`key` = ?", c.Param("key")).First(&contest).Error; err != nil {
		c.JSON(http.StatusNotFound, apiError("contest not found"))
		return
	}

	// Django parity: only contest editors may manage clarifications.
	if !auth.CanEditContest(c, &contest) {
		c.JSON(http.StatusForbidden, apiError("admin access required"))
		return
	}

	res := db.DB.Where("id = ? AND contest_id = ?", clarID, contest.ID).Delete(&models.ContestClarification{})
	if res.Error != nil {
		log.Printf("contest clarification delete %d: %v", clarID, res.Error)
		c.JSON(http.StatusInternalServerError, apiError("failed to delete clarification"))
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, apiError("clarification not found"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "clarification deleted",
	})
}

// resolveUserProfile gets the user ID and profile from context
func resolveUserProfile(c *gin.Context) (uint, *models.Profile, bool) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, apiError("unauthorized"))
		return 0, nil, false
	}

	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, apiError("profile not found"))
		} else {
			c.JSON(http.StatusInternalServerError, apiError("database error"))
		}
		return 0, nil, false
	}

	return userID, &profile, true
}

// clarificationAuthor names a question's author to contest staff and to the
// author themselves only, so other participants cannot see who asked what.
func clarificationAuthor(staff bool, viewerID uint, cl *models.ContestClarification) string {
	if staff || (viewerID != 0 && cl.AuthorID == viewerID) {
		return cl.Author.User.Username
	}
	return ""
}
