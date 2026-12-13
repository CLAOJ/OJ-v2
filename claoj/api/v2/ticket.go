package v2

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notify"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TicketList – GET /api/v2/tickets
// Returns a list of tickets created by the authenticated user
func TicketList(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	page, pageSize := parsePagination(c)
	search := c.Query("search")
	status := c.Query("status")     // "open", "closed", or ""
	assigned := c.Query("assigned") // "true", "false", or ""

	var tickets []models.Ticket

	query := db.DB.Model(&models.Ticket{}).Preload("Assignees")

	// Ticket staff see every ticket; everyone else sees their own. The
	// ?problem= view below has its own v1 gate (ProblemTicketListView), which
	// can widen a plain user to the tickets they opened *or* are assigned to.
	scopeAll := auth.HasPerm(c, "judge.change_ticket")
	problemScope := false
	if problemCode := strings.TrimSpace(c.Query("problem")); problemCode != "" {
		var problem models.Problem
		if err := db.DB.Preload("Authors").Preload("Curators").
			Where("code = ?", problemCode).First(&problem).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
			return
		}
		if auth.CanEditProblem(c, &problem) {
			scopeAll = true
		} else if !auth.CanViewProblem(c, &problem) {
			c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
			return
		}
		problemScope = true
		contentTypeID, ok := ticketContentTypeID("problem")
		if !ok {
			c.JSON(http.StatusOK, gin.H{"items": []any{}, "total": 0})
			return
		}
		query = query.Where("content_type_id = ? AND object_id = ?", contentTypeID, problem.ID)
	}

	if !scopeAll {
		// v1 own_ticket_filter: the ticket's creator, or one of its assignees.
		if problemScope {
			query = query.Where(
				"(user_id = ? OR EXISTS (SELECT 1 FROM judge_ticket_assignees a "+
					"WHERE a.ticket_id = judge_ticket.id AND a.profile_id = ?))",
				profile.ID, profile.ID)
		} else {
			query = query.Where("user_id = ?", profile.ID)
		}
	}

	// Apply filters
	if search != "" {
		query = query.Where("title LIKE ? OR notes LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if status == "open" {
		query = query.Where("is_open = ?", true)
	} else if status == "closed" {
		query = query.Where("is_open = ?", false)
	}
	if assigned == "true" {
		query = query.Joins("JOIN judge_ticket_assignees ON judge_ticket_assignees.ticket_id = judge_ticket.id").
			Where("judge_ticket_assignees.profile_id IS NOT NULL").
			Group("judge_ticket.id")
	} else if assigned == "false" {
		query = query.Where("NOT EXISTS (SELECT 1 FROM judge_ticket_assignees WHERE judge_ticket_assignees.ticket_id = judge_ticket.id)")
	}

	// Count from the same filtered statement rather than a hand-rebuilt copy,
	// which previously drifted: it never applied the `assigned` filter, so the
	// pager over-reported pages whenever that filter was active.
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	if err := query.Session(&gorm.Session{}).
		Order("time DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID             uint      `json:"id"`
		Title          string    `json:"title"`
		IsOpen         bool      `json:"is_open"`
		IsContributive bool      `json:"is_contributive"`
		Created        time.Time `json:"created"`
		Assignees      []string  `json:"assignees"`
	}
	items := make([]Item, len(tickets))
	for i, t := range tickets {
		assigneeNames := make([]string, len(t.Assignees))
		for j, a := range t.Assignees {
			assigneeNames[j] = a.User.Username
		}
		items[i] = Item{t.ID, t.Title, t.IsOpen, t.IsContributive, t.Time, assigneeNames}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
	})
}

type TicketCreateRequest struct {
	Title         string `json:"title" binding:"required"`
	Body          string `json:"body" binding:"required"`
	ContentTypeID uint   `json:"content_type_id"` // Generic foreign key references
	ObjectID      uint   `json:"object_id"`
	// ProblemCode links the ticket to a problem by code. The web form only
	// knows the code, and content-type ids depend on migration order, so the
	// server resolves both. Supersedes content_type_id/object_id when set.
	ProblemCode string `json:"problem_code"`
}

// TicketCreate - POST /api/v2/tickets
// Creates a new ticket
func TicketCreate(c *gin.Context) {
	user, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var req TicketCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// v1 TicketForm.clean: muted users may not open tickets. A timed full is the
	// exception: /tickets is on its allowlist, so the user can appeal it.
	liveContest, inLive := auth.CurrentLiveContest(c)
	if profile.Mute && !mutedOnlyByTimedFull(profile.ID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "your account is muted"})
		return
	}

	// v1 NewProblemTicketView.get_assignees: the problem's authors, or the
	// contest's authors when the problem belongs to the viewer's live contest.
	var assigneeIDs []uint
	contentTypeID, objectID := req.ContentTypeID, req.ObjectID
	if req.ProblemCode != "" {
		var problem models.Problem
		if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").
			Where("code = ?", req.ProblemCode).First(&problem).Error; err != nil || !auth.CanViewProblem(c, &problem) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "problem not found"})
			return
		}
		ctID, known := ticketContentTypeID("problem")
		if !known {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "problem tickets are unavailable"})
			return
		}
		contentTypeID, objectID = ctID, problem.ID
		var inThisContest int64
		if inLive {
			db.DB.Table("judge_contestproblem").Where("contest_id = ? AND problem_id = ?", liveContest.ID, problem.ID).Count(&inThisContest)
		}
		if inThisContest > 0 {
			for _, a := range liveContest.Authors {
				assigneeIDs = append(assigneeIDs, a.ID)
			}
		} else {
			for _, a := range problem.Authors {
				assigneeIDs = append(assigneeIDs, a.ID)
			}
		}
	}

	// A raw generic reference must name an object the creator can view.
	if req.ProblemCode == "" && (contentTypeID != 0 || objectID != 0) &&
		resolveTicketLinkedItem(c, contentTypeID, objectID).Type == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "linked item not found"})
		return
	}

	var ticketID uint
	var createdTitle, createdBody string
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		ticket := models.Ticket{
			Title:          sanitization.SanitizeTitle(req.Title),
			UserID:         profile.ID,
			Time:           now,
			ContentTypeID:  contentTypeID,
			ObjectID:       objectID,
			IsContributive: false,
			IsOpen:         true,
		}

		if err := tx.Create(&ticket).Error; err != nil {
			return err
		}
		ticketID = ticket.ID
		createdTitle = ticket.Title

		createdBody = sanitization.SanitizeTicketBody(req.Body)
		message := models.TicketMessage{
			TicketID: ticket.ID,
			UserID:   profile.ID,
			Body:     createdBody,
			Time:     now,
		}

		if err := tx.Create(&message).Error; err != nil {
			return err
		}
		for _, id := range assigneeIDs {
			if err := tx.Exec("INSERT INTO judge_ticket_assignees (ticket_id, profile_id) VALUES (?, ?)", ticket.ID, id).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Printf("ticket: create for profile %d: %v", profile.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create ticket"})
		return
	}

	// The web form redirects straight to the created ticket, so return its id.
	// The Discord ping is best-effort and must not delay the response.
	notify.NotifyTicket(notify.TicketEvent{
		Kind:     "new",
		TicketID: ticketID,
		Title:    createdTitle,
		Author:   user.Username,
		Body:     createdBody,
	})

	c.JSON(http.StatusCreated, gin.H{"message": "ticket created successfully", "id": ticketID})
}

// mutedOnlyByTimedFull reports a profile muted by an active timed full and no
// active comment restriction: the ticket route stays open to them because it is
// on the timed-full allowlist (they need it to appeal).
func mutedOnlyByTimedFull(profileID uint) bool {
	now := time.Now()
	full, err := restriction.Active(db.DB, profileID, restriction.KindFull, now)
	if err != nil || full == nil || full.EndsAt == nil {
		return false
	}
	comment, err := restriction.Active(db.DB, profileID, restriction.KindComment, now)
	return err == nil && comment == nil
}

// TicketDetail - GET /api/v2/ticket/:id
// Gets the contents of a ticket and its messages
func TicketDetail(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var ticket models.Ticket
	query := db.DB.Preload("Messages.User.User").Preload("User.User")

	if err := query.First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if !canAccessTicket(c, &ticket, profile.ID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	// Preload assignees for ticket moderators
	if auth.HasPerm(c, "judge.change_ticket") {
		db.DB.Preload("Assignees.User").First(&ticket, ticketID)
	}

	type MsgItem struct {
		ID        uint      `json:"id"`
		Body      string    `json:"body"`
		Time      time.Time `json:"time"`
		Username  string    `json:"username"`
		AvatarURL string    `json:"avatar_url"`
	}

	avatars := ticketMessageAvatars(ticket.Messages)
	messages := make([]MsgItem, len(ticket.Messages))
	for i, m := range ticket.Messages {
		messages[i] = MsgItem{
			ID:        m.ID,
			Body:      m.Body,
			Time:      m.Time,
			Username:  m.User.User.Username,
			AvatarURL: avatarURLFrom(&m.User, avatars),
		}
	}

	// Build linked item info (problem or contest)
	linked := resolveTicketLinkedItem(c, ticket.ContentTypeID, ticket.ObjectID)
	var linkedItem map[string]interface{}
	if linked.Type != "" {
		linkedItem = map[string]interface{}{
			"type": linked.Type,
			"name": linked.Name,
		}
		if linked.Type == "problem" {
			linkedItem["code"] = linked.Code
		} else {
			linkedItem["key"] = linked.Code
		}
	}

	assigneeUsernames := make([]string, len(ticket.Assignees))
	for i, a := range ticket.Assignees {
		assigneeUsernames[i] = a.User.Username
	}

	response := gin.H{
		"id":              ticket.ID,
		"title":           ticket.Title,
		"creator":         ticket.User.User.Username,
		"is_open":         ticket.IsOpen,
		"is_contributive": ticket.IsContributive,
		"notes":           ticket.Notes,
		"created":         ticket.Time,
		"messages":        messages,
		"assignees":       assigneeUsernames,
	}
	if linkedItem != nil {
		response["linked_item"] = linkedItem
	}

	c.JSON(http.StatusOK, response)
}

// ============================================================
// ADMIN TICKET MANAGEMENT ENDPOINTS
// ============================================================

// ticketLinkedItem is a ticket's generic reference to a problem or contest.
// Type is "" when the ticket is unlinked or the reference is orphaned.
type ticketLinkedItem struct {
	Type string // "problem" | "contest" | ""
	ID   uint
	Code string // problem code or contest key
	Name string
}

// LinkedLabel renders the v1 admin list_display label (code + name).
func (l ticketLinkedItem) LinkedLabel() string {
	if l.Type == "" {
		return ""
	}
	return l.Code + " – " + l.Name
}

// LinkedPath is the public site path of the linked item.
func (l ticketLinkedItem) LinkedPath() string {
	switch l.Type {
	case "problem":
		return "/problem/" + l.Code
	case "contest":
		return "/contest/" + l.Code
	}
	return ""
}

// resolveTicketLinkedItem loads the object referenced by a ticket's
// content_type/object_id pair. The type comes from django_content_type's
// app_label/model: ids depend on migration order, so they must never be
// hardcoded.
// It returns the empty item when the request user cannot view the object, so
// the same rule governs attaching a link and revealing one.
func resolveTicketLinkedItem(c *gin.Context, contentTypeID, objectID uint) ticketLinkedItem {
	if contentTypeID == 0 || objectID == 0 {
		return ticketLinkedItem{}
	}
	var ct models.DjangoContentType
	if err := db.DB.First(&ct, contentTypeID).Error; err != nil || ct.AppLabel != "judge" {
		return ticketLinkedItem{}
	}
	switch ct.Model {
	case "problem":
		var problem models.Problem
		if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").
			First(&problem, objectID).Error; err != nil || !auth.CanViewProblem(c, &problem) {
			return ticketLinkedItem{}
		}
		return ticketLinkedItem{Type: "problem", ID: problem.ID, Code: problem.Code, Name: problem.Name}
	case "contest":
		var contest models.Contest
		if err := db.DB.First(&contest, objectID).Error; err != nil || !auth.CanViewContest(c, &contest) {
			return ticketLinkedItem{}
		}
		return ticketLinkedItem{Type: "contest", ID: contest.ID, Code: contest.Key, Name: contest.Name}
	}
	return ticketLinkedItem{}
}

// ticketContentTypeID maps a public linked type name to its
// django_content_type row.
func ticketContentTypeID(linkedType string) (uint, bool) {
	if linkedType != "problem" && linkedType != "contest" {
		return 0, false
	}
	var ct models.DjangoContentType
	if err := db.DB.Where("app_label = ? AND model = ?", "judge", linkedType).First(&ct).Error; err != nil {
		return 0, false
	}
	return ct.ID, true
}

// AdminTicketList - GET /admin/tickets
// Lists all tickets with filtering (admin only)
func AdminTicketList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	search := c.Query("search")
	status := c.Query("status")
	assigned := c.Query("assigned")
	isContributive := c.Query("is_contributive")

	var tickets []models.Ticket
	query := db.DB.Model(&models.Ticket{}).Preload("User.User").Preload("Assignees.User")

	if search != "" {
		query = query.Where("title LIKE ? OR notes LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if status == "open" {
		query = query.Where("is_open = ?", true)
	} else if status == "closed" {
		query = query.Where("is_open = ?", false)
	}
	if assigned == "true" {
		query = query.Where("EXISTS (SELECT 1 FROM judge_ticket_assignees WHERE judge_ticket_assignees.ticket_id = judge_ticket.id)")
	} else if assigned == "false" {
		query = query.Where("NOT EXISTS (SELECT 1 FROM judge_ticket_assignees WHERE judge_ticket_assignees.ticket_id = judge_ticket.id)")
	}
	if isContributive == "true" {
		query = query.Where("is_contributive = ?", true)
	} else if isContributive == "false" {
		query = query.Where("is_contributive = ?", false)
	}

	// Count with the same filters as the rows (it previously ignored them).
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := query.Order("time DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type Item struct {
		ID             uint      `json:"id"`
		Title          string    `json:"title"`
		IsOpen         bool      `json:"is_open"`
		IsContributive bool      `json:"is_contributive"`
		Created        time.Time `json:"created"`
		User           string    `json:"user"`
		Assignees      []string  `json:"assignees"`
		Notes          string    `json:"notes"`
	}
	items := make([]Item, len(tickets))
	for i, t := range tickets {
		assigneeNames := make([]string, len(t.Assignees))
		for j, a := range t.Assignees {
			assigneeNames[j] = a.User.Username
		}
		items[i] = Item{
			ID:             t.ID,
			Title:          t.Title,
			IsOpen:         t.IsOpen,
			IsContributive: t.IsContributive,
			Created:        t.Time,
			User:           t.User.User.Username,
			Assignees:      assigneeNames,
			Notes:          t.Notes,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
	})
}

// AdminTicketDetail - GET /admin/ticket/:id
// Gets full ticket details including notes and assignees (admin only)
func AdminTicketDetail(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}

	var ticket models.Ticket
	if err := db.DB.Preload("User.User").Preload("Assignees.User").Preload("Messages.User.User").First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	type MsgItem struct {
		ID        uint      `json:"id"`
		UserID    uint      `json:"user_id"`
		Body      string    `json:"body"`
		Time      time.Time `json:"time"`
		Username  string    `json:"username"`
		AvatarURL string    `json:"avatar_url"`
	}

	avatars := ticketMessageAvatars(ticket.Messages)
	messages := make([]MsgItem, len(ticket.Messages))
	for i, m := range ticket.Messages {
		messages[i] = MsgItem{
			ID:        m.ID,
			UserID:    m.UserID,
			Body:      m.Body,
			Time:      m.Time,
			Username:  m.User.User.Username,
			AvatarURL: avatarURLFrom(&m.User, avatars),
		}
	}

	assigneeUsernames := make([]string, len(ticket.Assignees))
	assigneeIDs := make([]uint, len(ticket.Assignees))
	for i, a := range ticket.Assignees {
		assigneeUsernames[i] = a.User.Username
		assigneeIDs[i] = a.ID
	}

	linked := resolveTicketLinkedItem(c, ticket.ContentTypeID, ticket.ObjectID)

	c.JSON(http.StatusOK, gin.H{
		"id":              ticket.ID,
		"title":           ticket.Title,
		"creator":         ticket.User.User.Username,
		"creator_id":      ticket.User.ID,
		"is_open":         ticket.IsOpen,
		"is_contributive": ticket.IsContributive,
		"notes":           ticket.Notes,
		"created":         ticket.Time,
		"assignees":       assigneeUsernames,
		"assignee_ids":    assigneeIDs,
		"messages":        messages,
		"linked_type":     linked.Type,
		"linked_id":       linked.ID,
		"linked_label":    linked.LinkedLabel(),
		"linked_path":     linked.LinkedPath(),
	})
}

type AdminTicketAssignRequest struct {
	ProfileIDs []uint `json:"profile_ids"`
}

// AdminTicketAssign - POST /admin/ticket/:id/assign
// Assigns staff members to a ticket (admin only)
func AdminTicketAssign(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	var req AdminTicketAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Replace existing assignees with new ones
	if err := db.DB.Model(&ticket).Association("Assignees").Replace(req.ProfileIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ticket assigned successfully"})
}

// applyTicketState writes a ticket's open/contributive state in one
// transaction, moving the creator's contribution points when is_contributive
// flips, then re-runs the ticket achievement rules (a resolved ticket counts
// towards bug_hunter). An achievement failure is logged, never returned: the
// state change is already committed.
func applyTicketState(ticket *models.Ticket, isOpen, isContributive bool) error {
	delta := 0
	if isContributive != ticket.IsContributive {
		delta = ticketContributionPoints
		if !isContributive {
			delta = -delta
		}
	}
	ticket.IsOpen = isOpen
	ticket.IsContributive = isContributive
	if err := db.DB.Transaction(func(tx *gorm.DB) error {
		if delta != 0 {
			if err := tx.Model(&models.Profile{}).Where("id = ?", ticket.UserID).
				Update("contribution_points", gorm.Expr("contribution_points + ?", delta)).Error; err != nil {
				return err
			}
		}
		return tx.Save(ticket).Error
	}); err != nil {
		return err
	}

	if err := achievement.Check(db.DB, ticket.UserID,
		achievement.EventTicket{ProfileID: ticket.UserID}, true); err != nil {
		log.Printf("ticket: achievements for profile %d after state change: %v", ticket.UserID, err)
	}
	return nil
}

// AdminTicketToggleOpen - POST /admin/ticket/:id/toggle
// Toggles the open/closed status of a ticket (admin only)
func AdminTicketToggleOpen(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	if err := applyTicketState(&ticket, !ticket.IsOpen, ticket.IsContributive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ticket status updated", "is_open": ticket.IsOpen})
}

// AdminTicketSetStatus - POST /admin/ticket/:id/status
// Sets the ticket to open, closed or resolved. Resolved means closed and
// contributive, i.e. a confirmed bug report (v1 TicketStatusChange).
func AdminTicketSetStatus(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var isOpen, isContributive bool
	switch req.Status {
	case "open":
		isOpen = true
	case "closed":
		// closed, not resolved: no flags beyond is_open
	case "resolved":
		isContributive = true
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	// v1 TicketStatusChange: the creator cannot vote on their own ticket.
	if profileID, _ := auth.CurrentProfileID(c); ticket.UserID == profileID && !auth.HasPerm(c, "judge.change_ticket") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot vote your own ticket"})
		return
	}

	if err := applyTicketState(&ticket, isOpen, isContributive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "ticket status updated",
		"status":          req.Status,
		"is_open":         ticket.IsOpen,
		"is_contributive": ticket.IsContributive,
	})
}

// AdminTicketSetContributive - POST /admin/ticket/:id/set-contributive
// Sets the contributive flag on a ticket (admin only)
func AdminTicketSetContributive(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var req struct {
		IsContributive bool `json:"is_contributive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	// v1 TicketStatusChange: the creator cannot vote on their own ticket.
	if profileID, _ := auth.CurrentProfileID(c); ticket.UserID == profileID && !auth.HasPerm(c, "judge.change_ticket") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot vote your own ticket"})
		return
	}
	// v1 TicketStatusChange: a contributive ticket is worth CLAOJ_CP_TICKET
	// contribution points to its creator, taken back when unmarked; the
	// transition itself lives in applyTicketState.
	if err := applyTicketState(&ticket, ticket.IsOpen, req.IsContributive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ticket contributive status updated", "is_contributive": ticket.IsContributive})
}

// AdminTicketUpdateNotes - PATCH /admin/ticket/:id/notes
// Updates internal notes on a ticket (admin only)
func AdminTicketUpdateNotes(c *gin.Context) {
	ticketIDStr := c.Param("id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	ticket.Notes = req.Notes
	if err := db.DB.Save(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update notes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "notes updated"})
}

type AdminTicketUpdateRequest struct {
	Title      *string `json:"title"`
	UserID     *uint   `json:"user_id"`     // judge_profile id
	LinkedType *string `json:"linked_type"` // "problem" | "contest" | ""
	LinkedID   *uint   `json:"linked_id"`
}

// AdminTicketUpdate - PATCH /admin/ticket/:id
// Edits the v1-editable ticket fields (title, creator, linked item). `time`
// stays read-only, so the request struct has no such field.
func AdminTicketUpdate(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}

	var req AdminTicketUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Only the columns a request actually changes are written: a full-row Save
	// would also rewrite unrelated columns (and any concurrent edit) from a
	// stale read.
	updates := map[string]any{}

	if req.Title != nil {
		title := sanitization.SanitizeTitle(*req.Title)
		if title == "" {
			c.JSON(http.StatusBadRequest, apiUserError("title is required"))
			return
		}
		updates["title"] = title
	}

	if req.UserID != nil {
		var profile models.Profile
		if err := db.DB.Select("id").First(&profile, *req.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusBadRequest, apiUserError("user not found"))
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		// judge_ticket.user_id is a judge_profile id, not an auth_user id.
		updates["user_id"] = profile.ID
	}

	if req.LinkedType != nil || req.LinkedID != nil {
		if req.LinkedType == nil || req.LinkedID == nil {
			c.JSON(http.StatusBadRequest, apiUserError("linked_type and linked_id must be sent together"))
			return
		}
		linkedType, linkedID := *req.LinkedType, *req.LinkedID
		if linkedType == "" {
			if linkedID != 0 {
				c.JSON(http.StatusBadRequest, apiUserError("linked_id must be 0 when linked_type is empty"))
				return
			}
			updates["content_type_id"], updates["object_id"] = 0, 0
		} else {
			if linkedID == 0 {
				c.JSON(http.StatusBadRequest, apiUserError("linked_id is required with linked_type"))
				return
			}
			contentTypeID, known := ticketContentTypeID(linkedType)
			if !known {
				c.JSON(http.StatusBadRequest, apiUserError("unknown linked_type"))
				return
			}
			if resolveTicketLinkedItem(c, contentTypeID, linkedID).Type == "" {
				c.JSON(http.StatusBadRequest, apiUserError("linked item not found"))
				return
			}
			updates["content_type_id"], updates["object_id"] = contentTypeID, linkedID
		}
	}

	if len(updates) > 0 {
		if err := db.DB.Model(&models.Ticket{}).Where("id = ?", ticket.ID).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ticket"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "ticket updated"})
}

type AdminTicketMessageUpdateRequest struct {
	Body   *string `json:"body"`
	UserID *uint   `json:"user_id"` // judge_profile id, same space as the ticket creator
}

// ticketMessageAvatars loads every message author's uploaded avatar in one query.
func ticketMessageAvatars(msgs []models.TicketMessage) map[uint]string {
	ids := make([]uint, len(msgs))
	for i, m := range msgs {
		ids[i] = m.UserID
	}
	return avatarOverrides(ids)
}

// loadTicketMessage resolves the :id/:messageId pair, writing 404 when the
// ticket or a message that does not belong to it is missing.
func loadTicketMessage(c *gin.Context, ticketID, messageID string) (*models.TicketMessage, bool) {
	var message models.TicketMessage
	if err := db.DB.Where("ticket_id = ?", ticketID).First(&message, messageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "message not found"})
			return nil, false
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return nil, false
	}
	return &message, true
}

// AdminTicketMessageUpdate - PATCH /admin/ticket/:id/message/:messageId
func AdminTicketMessageUpdate(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}
	messageID, ok := numericParam(c, "messageId")
	if !ok {
		return
	}

	var ticket models.Ticket
	if err := db.DB.Select("id").First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var req AdminTicketMessageUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, ok := loadTicketMessage(c, ticketID, messageID)
	if !ok {
		return
	}

	updates := map[string]any{}

	if req.Body != nil {
		body := sanitization.SanitizeTicketBody(*req.Body)
		if body == "" {
			c.JSON(http.StatusBadRequest, apiUserError("body is required"))
			return
		}
		updates["body"] = body
	}

	if req.UserID != nil {
		var profile models.Profile
		if err := db.DB.Select("id").First(&profile, *req.UserID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusBadRequest, apiUserError("user not found"))
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		// judge_ticketmessage.user_id is a judge_profile id, like the ticket's.
		updates["user_id"] = profile.ID
	}

	if len(updates) > 0 {
		if err := db.DB.Model(&models.TicketMessage{}).Where("id = ?", message.ID).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update message"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "message updated"})
}

// AdminTicketMessageDelete - DELETE /admin/ticket/:id/message/:messageId
func AdminTicketMessageDelete(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}
	messageID, ok := numericParam(c, "messageId")
	if !ok {
		return
	}

	var ticket models.Ticket
	if err := db.DB.Select("id").First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	message, ok := loadTicketMessage(c, ticketID, messageID)
	if !ok {
		return
	}

	if err := db.DB.Delete(message).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "message deleted"})
}

// AdminTicketDelete - DELETE /admin/ticket/:id
// Permanently deletes a ticket with its messages and assignee links (admin only)
func AdminTicketDelete(c *gin.Context) {
	ticketID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket ID"})
		return
	}

	var ticket models.Ticket
	if err := db.DB.First(&ticket, ticketID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ticket_id = ?", ticket.ID).Delete(&models.TicketMessage{}).Error; err != nil {
			return err
		}
		if err := tx.Model(&ticket).Association("Assignees").Clear(); err != nil {
			return err
		}
		return tx.Delete(&ticket).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete ticket"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ticket deleted"})
}

// canAccessTicket mirrors v1 TicketMixin.get_object: change_ticket holders,
// the ticket's creator and assignees, and editors of the linked problem.
// RequireTicketAccess is v1 TicketMixin as a route guard: the :id ticket must
// be accessible (change_ticket, creator, assignee or linked-problem editor);
// 404 otherwise, so the ticket's existence does not leak.
func RequireTicketAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ticket models.Ticket
		profileID, _ := auth.CurrentProfileID(c)
		// Parse first: GORM runs a non-numeric string argument as raw SQL.
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || db.DB.First(&ticket, uint(id)).Error != nil || !canAccessTicket(c, &ticket, profileID) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.Next()
	}
}

// ticketContributionPoints is v1 CLAOJ_CP_TICKET.
const ticketContributionPoints = 10

func canAccessTicket(c *gin.Context, ticket *models.Ticket, profileID uint) bool {
	if auth.HasPerm(c, "judge.change_ticket") || ticket.UserID == profileID {
		return true
	}
	var assigned int64
	db.DB.Table("judge_ticket_assignees").Where("ticket_id = ? AND profile_id = ?", ticket.ID, profileID).Count(&assigned)
	if assigned > 0 {
		return true
	}
	if problemCT, ok := ticketContentTypeID("problem"); ok && ticket.ContentTypeID == problemCT {
		var problem models.Problem
		if db.DB.Preload("Authors").Preload("Curators").First(&problem, ticket.ObjectID).Error == nil {
			return auth.CanEditProblem(c, &problem)
		}
	}
	return false
}
