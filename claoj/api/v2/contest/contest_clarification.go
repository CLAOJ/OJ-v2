package contest

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/email"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
		IsPublic   bool      `json:"is_public"`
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
			IsPublic:   cl.IsAnswered && !cl.IsInlined,
			Author:     clarificationAuthor(staff, viewerID, &cl),
		}
	}
	c.JSON(http.StatusOK, apiList(items))
}

const maxQuestionRunes = 2000

// maxWaitingQuestions is how many unanswered questions one person may have in a
// contest. Each sends a mail, from the account that also sends sign-up mails.
const maxWaitingQuestions = 10

var errTooManyQuestions = errors.New("too many of your questions are waiting for an answer")

// sendQuestionMail is replaced in tests.
var sendQuestionMail = email.SendContestQuestion

// ContestClarificationCreateRequest
type ContestClarificationCreateRequest struct {
	Question string `json:"question" binding:"required"`
}

// ContestClarificationCreate – POST /api/v2/contest/:key/clarifications
func ContestClarificationCreate(c *gin.Context) {
	userID, profile, ok := resolveUserProfile(c)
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
	// A virtual run has no organizers at hand, and a contest with comments
	// instead of clarifications takes no questions.
	if !contest.UseClarifications || !now.Before(contest.EndTime) {
		c.JSON(http.StatusForbidden, apiError("this contest takes no questions now"))
		return
	}

	var req ContestClarificationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if req.Question == "" || utf8.RuneCountInString(req.Question) > maxQuestionRunes {
		c.JSON(http.StatusBadRequest, apiError("the question must have 1 to 2000 characters"))
		return
	}
	clarification := models.ContestClarification{
		ContestID:  contest.ID,
		Question:   req.Question,
		CreateTime: now,
		AuthorID:   profile.ID,
	}
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		// Under a lock, so that questions sent at once count each other.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&models.Profile{}, profile.ID).Error; err != nil {
			return err
		}
		var waiting int64
		if err := tx.Model(&models.ContestClarification{}).
			Where("contest_id = ? AND author_id = ? AND is_answered = ?", contest.ID, profile.ID, false).Count(&waiting).Error; err != nil {
			return err
		}
		if waiting >= maxWaitingQuestions {
			return errTooManyQuestions
		}
		return tx.Create(&clarification).Error
	})
	if errors.Is(err, errTooManyQuestions) {
		c.JSON(http.StatusTooManyRequests, apiError(err.Error()))
		return
	}
	if err != nil {
		log.Printf("contest %s: save question: %v", contest.Key, err)
		c.JSON(http.StatusInternalServerError, apiError("failed to create clarification"))
		return
	}

	notifyQuestion(&contest, &clarification)
	mailQuestion(&contest, userID, req.Question)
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
	if err := db.DB.Model(&clarification).Updates(map[string]interface{}{
		"answer":      &answer,
		"is_answered": true,
		"is_inlined":  !req.IsPublic,
	}).Error; err != nil {
		log.Printf("contest %s: answer clarification %d: %v", contest.Key, clarID, err)
		c.JSON(http.StatusInternalServerError, apiError("failed to answer clarification"))
		return
	}
	notifyAnswer(&contest, &clarification, answer, req.IsPublic)

	c.JSON(http.StatusOK, gin.H{
		"message": "clarification answered",
	})
}

// notifyQuestion tells the contest's authors and curators of a new question,
// unless they still have an unread notification of an earlier one: a row of
// questions rings once. Best effort, like notifyAnswer: the text itself is saved.
func notifyQuestion(ct *models.Contest, cl *models.ContestClarification) {
	n := models.TemplatedNotification(0, "contest", "contestQuestion",
		map[string]any{"contest": ct.Name, "question": cl.Question}, "/admin/contests/"+ct.Key+"/clarifications", cl.CreateTime)
	if err := db.DB.Exec("INSERT INTO notification (user_id, type, title, message, link, `read`, created_at) "+
		"SELECT p.user_id, ?, ?, ?, ?, 0, ? FROM judge_profile p WHERE p.id <> ? AND "+
		"(p.id IN (SELECT profile_id FROM judge_contest_authors WHERE contest_id = ?) OR "+
		"p.id IN (SELECT profile_id FROM judge_contest_curators WHERE contest_id = ?)) AND "+
		"NOT EXISTS (SELECT 1 FROM notification o WHERE o.user_id = p.user_id AND o.`read` = 0 AND o.title = ? AND o.link = ?)",
		n.Type, n.Title, n.Message, n.Link, n.CreatedAt, cl.AuthorID, ct.ID, ct.ID, n.Title, n.Link).Error; err != nil {
		log.Printf("contest %s: notify of question: %v", ct.Key, err)
	}
}

// mailQuestion sends the question to the organizers' mailbox, in the background:
// the contestant does not wait for the mail server.
func mailQuestion(ct *models.Contest, userID uint, question string) {
	to := strings.TrimSpace(config.C.Notify.ContestQuestionEmail)
	if !strings.Contains(to, "@") {
		return
	}
	var username string
	if err := db.DB.Model(&models.AuthUser{}).Where("id = ?", userID).Pluck("username", &username).Error; err != nil {
		log.Printf("contest %s: mail of question: %v", ct.Key, err)
	}
	send, name, key := sendQuestionMail, ct.Name, ct.Key
	link := strings.TrimRight(config.C.App.SiteFullURL, "/") + "/admin/contests/" + key + "/clarifications"
	go func() {
		if err := send(to, name, username, question, link); err != nil {
			log.Printf("contest %s: mail of question: %v", key, err)
		}
	}()
}

// notifyAnswer tells the one who asked, and with a public answer everyone who
// takes part while the contest runs.
func notifyAnswer(ct *models.Contest, cl *models.ContestClarification, answer string, public bool) {
	now := time.Now()
	n := models.TemplatedNotification(0, "contest", "contestAnswer",
		map[string]any{"contest": ct.Name, "question": cl.Question, "answer": answer}, "/contest/"+ct.Key+"?tab=clarifications", now)
	var err error
	if public && now.Before(ct.EndTime) {
		err = models.NotifyParticipants(db.DB, ct.ID, n)
	} else if err = db.DB.Model(&models.Profile{}).Where("id = ?", cl.AuthorID).Pluck("user_id", &n.UserID).Error; err == nil && n.UserID != 0 {
		err = db.DB.Create(&n).Error
	}
	if err != nil {
		log.Printf("contest %s: notify of answer: %v", ct.Key, err)
	}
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
