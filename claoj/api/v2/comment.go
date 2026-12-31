package v2

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/announce"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CommentRevision mirrors judge_commentrevision for tracking edits
type CommentRevision struct {
	ID        uint           `gorm:"primaryKey;column:id"`
	CommentID uint           `gorm:"column:comment_id;not null;index"`
	EditorID  uint           `gorm:"column:editor_id;not null;index"`
	Time      time.Time      `gorm:"column:time;not null"`
	Body      string         `gorm:"column:body;type:longtext;not null"`
	Reason    string         `gorm:"column:reason;size:200"`
	Comment   models.Comment `gorm:"foreignKey:CommentID"`
	Editor    models.Profile `gorm:"foreignKey:EditorID"`
}

func (CommentRevision) TableName() string { return "judge_commentrevision" }

// commentPageLink maps a comment page key to its v2 URL and a title. Keys use
// v1's format (judge_comment is shared with v1): p:<problem>, s:<problem>
// (editorial), c:<contest>, b:<blog id>; and v2's own l:<lesson id>.
func commentPageLink(page string) (link, title string) {
	kind, key, _ := strings.Cut(page, ":")
	switch kind {
	case "p":
		return "/problem/" + key, "Problem: " + key
	case "s":
		return "/problem/" + key + "/editorial", "Editorial: " + key
	case "c":
		return "/contest/" + key, "Contest: " + key
	case "b":
		return "/post/" + key, "Blog: " + key
	case "l":
		// shortcut: one query per comment, batch it if a feed ever lists thousands.
		var lesson struct{ Slug, Title string }
		if db.DB.Table("lesson").Select("slug, title").Where("id = ?", key).Take(&lesson).Error == nil {
			return "/learn/" + lesson.Slug, "Lesson: " + lesson.Title
		}
	}
	return "/", page
}

// commentPageVisible returns a SQL predicate on judge_comment.page that keeps
// only comments whose owning page the caller may view, using the same rules as
// the page endpoints: the problem visibility filter, a published editorial
// (or judge.see_private_solution), the contest visibility filter, a visible,
// already published blog post, and a public lesson of a
// public course. Unknown page kinds are dropped.
// With listed, contests that a list may not show are left out too.
func commentPageVisible(c *gin.Context, listed bool) (string, []any) {
	probSQL, probArgs := auth.VisibleProblemFilterFor(c, "vp")
	contSQL, contArgs := auth.VisibleContestFilterFor(c, "vc")
	if listed {
		contSQL, contArgs = auth.ListedContestFilterFor(c, "vc")
	}
	now := time.Now()
	key := "SUBSTR(judge_comment.page, 3)"
	solution := "vs.is_public = ? AND vs.publish_on <= ?"
	solArgs := []any{true, now}
	if auth.HasPerm(c, "judge.see_private_solution") {
		solution, solArgs = "1 = 1", nil
	}
	// Editorials (and so their comments) are hidden while the viewer is in a
	// contest (v1 ProblemSolution).
	if _, inContest := auth.CurrentLiveContest(c); inContest {
		solution, solArgs = "1 = 0", nil
	}
	// So are the comments on the problems of the running mock exam.
	if ids := auth.ClosedProblemIDs(c); len(ids) > 0 {
		probSQL = "(" + probSQL + " AND vp.id NOT IN ?)"
		probArgs = append(append([]any{}, probArgs...), ids)
	}
	// The posts of an organization are for its members and who runs it (BlogDetail).
	post, postArgs := "1 = 1", []any(nil)
	if !auth.HasPerm(c, "judge.edit_all_post") {
		viewer, _ := auth.CurrentProfileID(c)
		post = "(vb.organization_id IS NULL OR EXISTS (SELECT 1 FROM judge_profile_organizations vm WHERE vm.organization_id = vb.organization_id AND vm.profile_id = ?) OR vb.organization_id IN (" + models.OrganizationStaffSQL + "))"
		postArgs = []any{viewer, viewer, viewer}
	}
	// Ids are compared as numbers for the index, and as text because "12abc" is 12 too.
	sql := "((judge_comment.page LIKE 'p:%' AND EXISTS (SELECT 1 FROM judge_problem vp WHERE vp.code = " + key + " AND " + probSQL + "))" +
		" OR (judge_comment.page LIKE 's:%' AND EXISTS (SELECT 1 FROM judge_problem vp JOIN judge_solution vs ON vs.problem_id = vp.id WHERE vp.code = " + key + " AND " + probSQL + " AND " + solution + "))" +
		" OR (judge_comment.page LIKE 'c:%' AND EXISTS (SELECT 1 FROM judge_contest vc WHERE vc.`key` = " + key + " AND " + contSQL + "))" +
		" OR (judge_comment.page LIKE 'b:%' AND EXISTS (SELECT 1 FROM judge_blogpost vb WHERE vb.id = CAST(" + key + " AS UNSIGNED) AND CAST(vb.id AS CHAR) = " + key + " AND vb.visible = ? AND vb.publish_on <= ? AND " + post + "))" +
		" OR (judge_comment.page LIKE 'l:%' AND EXISTS (SELECT 1 FROM lesson WHERE lesson.id = CAST(" + key + " AS UNSIGNED) AND CAST(lesson.id AS CHAR) = " + key + " AND " + models.PublicLessonSQL + ")))"
	args := append(append(append(append(append([]any{}, probArgs...), probArgs...), solArgs...), contArgs...), true, now)
	args = append(args, postArgs...)
	return sql, args
}

// commentPageAccessible reports whether the caller may view the comment page
// key (p:/s:/c:/b:/l:), using commentPageVisible over a one-row derived table so
// posting follows exactly the rule the comment list reads with.
func commentPageAccessible(c *gin.Context, page string) bool {
	visSQL, visArgs := commentPageVisible(c, false)
	var n int64
	db.DB.Raw("SELECT COUNT(*) FROM (SELECT ? AS page) judge_comment WHERE "+visSQL,
		append([]any{page}, visArgs...)...).Scan(&n)
	return n > 0
}

// loadVisibleComment loads a comment the caller may see: its page must be
// viewable, and hidden comments are for comment moderators only. It writes a
// 404 (or 500) and returns false otherwise, so hidden ids cannot be probed.
func loadVisibleComment(c *gin.Context, id uint) (models.Comment, bool) {
	var comment models.Comment
	if err := db.DB.First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		}
		return comment, false
	}
	if (comment.Hidden && !auth.HasPerm(c, "judge.change_comment")) || !commentPageAccessible(c, comment.Page) {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return comment, false
	}
	return comment, true
}

// commentVoiceDenied is v1 CommentForm.clean / vote_comment: muted users may
// not post or vote, nor may non-staff users without a fully solved problem
// (Profile.has_any_solves). It returns the refusal message, or "".
func commentVoiceDenied(c *gin.Context, profile *models.Profile) string {
	if profile.Mute {
		return "your account is muted"
	}
	if access := auth.GetAccess(c); access != nil && access.IsStaff {
		return ""
	}
	if !hasAnySolves(profile.ID) {
		return "you must solve at least one problem first"
	}
	return ""
}

// hasAnySolves is v1 Profile.has_any_solves: a fully solved, unarchived AC.
func hasAnySolves(profileID uint) bool {
	var n int64
	db.DB.Model(&models.Submission{}).
		Where("user_id = ? AND is_archived = ? AND result = ? AND case_points >= case_total", profileID, false, "AC").
		Limit(1).Count(&n)
	return n > 0
}

// commentReplyTimeframe is v1 DMOJ_COMMENT_REPLY_TIMEFRAME.
const commentReplyTimeframe = 365 * 24 * time.Hour

// CommentList - GET /api/v2/comments
// Fetches comments for a specific page (e.g. ?page=p/aplusb)
// Supports optional page_type filter: ?page_type=editorial,problem,blog
func CommentList(c *gin.Context) {
	pageFilter := c.Query("page")
	pageType := c.Query("page_type")

	if pageFilter == "" && pageType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page or page_type query parameter is required"})
		return
	}

	page, pageSize := parsePagination(c)
	var comments []models.Comment

	query := db.DB.Preload("Author.User") // Preload Author profile and their AuthUser for username

	// Apply page_type filter if provided
	if pageType != "" {
		switch pageType {
		case "problem":
			query = query.Where("page LIKE ?", "p:%")
		case "editorial":
			query = query.Where("page LIKE ?", "s:%")
		case "blog":
			query = query.Where("page LIKE ?", "b:%")
		}
	}

	// Apply specific page filter if provided (takes precedence)
	if pageFilter != "" {
		query = query.Where("page = ?", pageFilter)
	}

	// Filter out hidden comments and comments on pages the caller can't view.
	visSQL, visArgs := commentPageVisible(c, pageFilter == "")
	query = query.Where("hidden = ?", false).Where(visSQL, visArgs...)

	if err := query.
		Order("time DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID         uint      `json:"id"`
		Body       string    `json:"body"`
		Score      int       `json:"score"`
		Time       time.Time `json:"time"`
		ParentID   *uint     `json:"parent_id,omitempty"`
		Author     string    `json:"author"`
		AuthorName string    `json:"author_name"`
		Page       string    `json:"page"`
		PageTitle  string    `json:"page_title"`
		Link       string    `json:"link"`
	}

	items := make([]Item, len(comments))
	for i, cm := range comments {
		link, pageTitle := commentPageLink(cm.Page)

		items[i] = Item{
			ID:         cm.ID,
			Body:       cm.Body,
			Score:      cm.Score,
			Time:       cm.Time,
			ParentID:   cm.ParentID,
			Author:     cm.Author.User.Username,
			AuthorName: cm.Author.User.Username,
			Page:       cm.Page,
			PageTitle:  pageTitle,
			Link:       link,
		}
	}

	c.JSON(http.StatusOK, apiList(items))
}

type CommentCreateRequest struct {
	Page     string `json:"page" binding:"required"`
	Body     string `json:"body" binding:"required"`
	ParentID *uint  `json:"parent_id"`
}

// CommentCreate - POST /api/v2/comments
// Creates a new comment on a page. Needs Auth middleware.
func CommentCreate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var req CommentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// v1 CommentedDetailView.post: the page object must be accessible.
	if !commentPageAccessible(c, req.Page) {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
		return
	}
	if msg := commentVoiceDenied(c, profile); msg != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}

	// v1 judge/comments.py:71 - a locked page refuses new comments unless the
	// caller holds judge.override_comment_lock.
	if commentPageLocked(c, req.Page) {
		c.JSON(http.StatusForbidden, gin.H{"error": "comments are locked on this page"})
		return
	}

	// Basic MPTT compatibility logic.
	// DMOJ uses django-mptt for nested trees. We calculate proper Lft/Rght values
	// to maintain compatibility with Django's MPTT structure.
	var parent models.Comment
	level := 0
	treeID := 0
	lft := 1
	rght := 2

	if req.ParentID != nil {
		// v1: the parent must be a visible comment on the same page, and
		// younger than the reply timeframe unless the caller moderates comments.
		if err := db.DB.Where("hidden = ? AND page = ?", false, req.Page).First(&parent, *req.ParentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "parent comment not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if !auth.HasPerm(c, "judge.change_comment") && parent.Time.Before(time.Now().Add(-commentReplyTimeframe)) {
			c.JSON(http.StatusForbidden, gin.H{"error": "this comment is too old to reply to"})
			return
		}
		level = parent.Level + 1
		treeID = parent.TreeID
		// Insert as rightmost child of parent
		// Find the maximum rght in this tree that is <= parent's rght
		var maxRght models.Comment
		db.DB.Where("tree_id = ? AND rght <= ?", parent.TreeID, parent.Rght).
			Order("rght DESC").First(&maxRght)
		if maxRght.ID != 0 {
			lft = maxRght.Rght
		} else {
			lft = parent.Lft + 1
		}
		rght = lft + 1
		// Shift existing nodes to make room
		db.DB.Model(&models.Comment{}).
			Where("tree_id = ? AND lft >= ?", parent.TreeID, lft+1).
			UpdateColumn("lft", gorm.Expr("lft + 2"))
		db.DB.Model(&models.Comment{}).
			Where("tree_id = ? AND rght >= ?", parent.TreeID, lft+1).
			UpdateColumn("rght", gorm.Expr("rght + 2"))
	} else {
		// New root comment - get new tree_id and set lft=1, rght=2
		db.DB.Model(&models.Comment{}).Select("IFNULL(MAX(tree_id), 0) + 1").Scan(&treeID)
		// For new tree, check if there are any existing comments on this page
		var existingComment models.Comment
		if err := db.DB.Where("page = ?", req.Page).Order("rght DESC").First(&existingComment).Error; err == nil {
			// Continue the tree from existing max rght
			lft = existingComment.Rght + 1
			rght = lft + 1
		} else {
			lft = 1
			rght = 2
		}
	}

	comment := models.Comment{
		AuthorID: profile.ID,
		Time:     time.Now(),
		Page:     req.Page,
		Score:    0,
		Body:     sanitization.SanitizeComment(req.Body),
		Hidden:   false,
		ParentID: req.ParentID,
		Level:    level,
		TreeID:   treeID,
		Lft:      lft,
		Rght:     rght,
	}

	if err := db.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create comment"})
		return
	}

	// Best effort: the comment is there.
	if err := announce.Comment(db.DB, comment, commentLink(comment.Page)); err != nil {
		log.Printf("comment %d: notify: %v", comment.ID, err)
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "comment posted",
		"comment_id": comment.ID,
	})
}

// CommentVoteRequest - POST /api/v2/comment/:id/vote
type CommentVoteRequest struct {
	Score int `json:"score" binding:"required,oneof=-1 1"`
}

// CommentVote - POST /api/v2/comment/:id/vote
// Vote on a comment (1 for upvote, -1 for downvote)
func CommentVote(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	commentIDStr := c.Param("id")
	var commentID uint
	if err := parseUint(commentIDStr, &commentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	var req CommentVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// v1 vote_comment: muted / no-solve voters are refused, only visible
	// comments can be voted on, and never your own.
	if msg := commentVoiceDenied(c, profile); msg != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}
	comment, ok := loadVisibleComment(c, commentID)
	if !ok {
		return
	}
	if comment.Hidden {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}
	if comment.AuthorID == profile.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot vote on your own comments"})
		return
	}

	// Check if already voted
	var existingVote models.CommentVote
	err := db.DB.Where("comment_id = ? AND voter_id = ?", commentID, profile.ID).First(&existingVote).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// No existing vote, create new one
		vote := models.CommentVote{
			CommentID: commentID,
			VoterID:   profile.ID,
			Score:     req.Score,
		}
		if err := db.DB.Create(&vote).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record vote"})
			return
		}
		// Update comment score
		db.DB.Model(&comment).UpdateColumn("score", gorm.Expr("score + ?", req.Score))
		// Update author\'s contribution points
		contribution.Refresh(db.DB, comment.AuthorID)
	} else if err == nil {
		// Existing vote found - update or remove
		if existingVote.Score == req.Score {
			// Same vote - remove it (toggle off)
			db.DB.Delete(&existingVote)
			db.DB.Model(&comment).UpdateColumn("score", gorm.Expr("score - ?", req.Score))
			contribution.Refresh(db.DB, comment.AuthorID)
		} else {
			// Different vote - update it (score changes by 2: -1 to 1 or 1 to -1)
			db.DB.Model(&existingVote).Update("score", req.Score)
			db.DB.Model(&comment).UpdateColumn("score", gorm.Expr("score + ?", req.Score*2))
			contribution.Refresh(db.DB, comment.AuthorID)
		}
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Get updated comment score
	var updatedComment models.Comment
	db.DB.First(&updatedComment, commentID)

	c.JSON(http.StatusOK, gin.H{
		"message": "vote recorded",
		"score":   updatedComment.Score,
	})
}

// CommentUpdateRequest - PATCH /api/v2/comment/:id
type CommentUpdateRequest struct {
	Body   string `json:"body" binding:"required"`
	Reason string `json:"reason"` // Optional edit reason
}

// CommentUpdateRequest - PATCH /api/v2/comment/:id

// CommentUpdate - PATCH /api/v2/comment/:id
// Update a comment (author or admin only). Creates revision history entry.
func CommentUpdate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	commentIDStr := c.Param("id")
	var commentID uint
	if err := parseUint(commentIDStr, &commentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	// v1 CommentEditAjax: hidden comments and comments on pages the caller
	// cannot view are 404.
	comment, ok := loadVisibleComment(c, commentID)
	if !ok {
		return
	}

	// Check permission: author or comment moderator (Django: judge.change_comment)
	isAuthor := comment.AuthorID == profile.ID
	isAdmin := auth.HasPerm(c, "judge.change_comment")

	if !isAuthor && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}
	// Else an old comment could carry a message during the contest.
	if !auth.HasPerm(c, "judge.override_comment_lock") && contestCommentsLocked(c, comment.Page) {
		c.JSON(http.StatusForbidden, gin.H{"error": "comments are locked on this page"})
		return
	}

	var req CommentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create revision entry before updating
	revision := models.CommentRevision{
		CommentID: comment.ID,
		EditorID:  profile.ID,
		Time:      time.Now(),
		Body:      comment.Body, // Save old body
		Reason:    req.Reason,
	}
	db.DB.Create(&revision)

	// Update comment. v1 increments judge_comment.revisions on author edits
	// (judge/views/comment.py:159); the counter is bumped in the same statement
	// so concurrent edits don't lose a revision.
	if err := db.DB.Model(&comment).Updates(map[string]any{
		"body":      sanitization.SanitizeComment(req.Body),
		"revisions": gorm.Expr("revisions + 1"),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update comment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "comment updated",
		"revision_id": revision.ID,
	})
}

// CommentRevisionList - GET /api/v2/comment/:id/revisions
// Get revision history for a comment
func CommentRevisionList(c *gin.Context) {
	commentIDStr := c.Param("id")
	var commentID uint
	if err := parseUint(commentIDStr, &commentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	// v1 CommentMixin.get_object: the comment's page must be viewable, and
	// hidden comments are moderator-only.
	if _, ok := loadVisibleComment(c, commentID); !ok {
		return
	}

	// Get revisions
	var revisions []models.CommentRevision
	if err := db.DB.Where("comment_id = ?", commentID).
		Preload("Editor.User").
		Order("time DESC").
		Find(&revisions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	type RevisionItem struct {
		ID     uint      `json:"id"`
		Editor string    `json:"editor"`
		Time   time.Time `json:"time"`
		Body   string    `json:"body"`
		Reason string    `json:"reason,omitempty"`
	}

	items := make([]RevisionItem, len(revisions))
	for i, rev := range revisions {
		items[i] = RevisionItem{
			ID:     rev.ID,
			Editor: rev.Editor.User.Username,
			Time:   rev.Time,
			Body:   rev.Body,
			Reason: rev.Reason,
		}
	}

	c.JSON(http.StatusOK, apiList(items))
}

// CommentHideRequest - POST /api/v2/admin/comment/:id/hide
type CommentHideRequest struct {
	Hidden bool `json:"hidden"`
}

// CommentHide - POST /api/v2/admin/comment/:id/hide
// Admin-only: Hide or unhide a comment
func CommentHide(c *gin.Context) {
	_, _, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	// Django parity: hiding a comment requires judge.change_comment.
	if !auth.HasPerm(c, "judge.change_comment") {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
		return
	}

	commentIDStr := c.Param("id")
	var commentID uint
	if err := parseUint(commentIDStr, &commentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	var req CommentHideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var comment models.Comment
	if err := db.DB.First(&comment, commentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	comment.Hidden = req.Hidden
	if err := db.DB.Save(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update comment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "comment updated",
		"hidden":  comment.Hidden,
	})
}

// CommentDelete - DELETE /api/v2/comment/:id
// Soft delete a comment (author or admin only)
func CommentDelete(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	commentIDStr := c.Param("id")
	var commentID uint
	if err := parseUint(commentIDStr, &commentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	var comment models.Comment
	if err := db.DB.First(&comment, commentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Check permission: author or comment moderator (Django: judge.change_comment)
	isAuthor := comment.AuthorID == profile.ID
	isAdmin := auth.HasPerm(c, "judge.change_comment")

	if !isAuthor && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
		return
	}

	// Soft delete: clear body and mark hidden
	comment.Body = "[deleted]"
	comment.Hidden = true
	if err := db.DB.Save(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete comment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "comment deleted",
	})
}

func commentLink(page string) string {
	link, _ := commentPageLink(page)
	return link
}
