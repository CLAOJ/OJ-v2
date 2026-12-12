package v2

import (
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notify"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TicketMessageRequest struct {
	Body string `json:"body" binding:"required"`
}

// TicketReply - POST /api/v2/ticket/:id/message
// Adds a message to an existing ticket
func TicketReply(c *gin.Context) {
	ticketID, ok := numericParam(c, "id")
	if !ok {
		return
	}
	user, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var ticket models.Ticket
	query := db.DB.Model(&models.Ticket{}).Preload("User").Preload("Assignees")

	var req TicketMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := query.First(&ticket, ticketID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// v1 TicketMixin: creator, assignees, linked-problem editors and
	// change_ticket holders; v1 also accepts replies on closed tickets.
	if !canAccessTicket(c, &ticket, profile.ID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	message := models.TicketMessage{
		TicketID: ticket.ID,
		UserID:   profile.ID,
		Body:     sanitization.SanitizeTicketBody(req.Body),
		Time:     time.Now(),
	}

	if err := db.DB.Create(&message).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to post message"})
		return
	}

	// Discord only hears about the creator replying to their own ticket, not
	// about staff/assignee answers (those would be noise for the team channel).
	if ticket.UserID == profile.ID {
		notify.NotifyTicket(notify.TicketEvent{
			Kind:     "reply",
			TicketID: ticket.ID,
			Title:    ticket.Title,
			Author:   user.Username,
			Body:     message.Body,
		})
	}

	notifyTicketReply(&ticket, profile.ID)

	c.JSON(http.StatusCreated, gin.H{"message": "reply posted"})
}

// notifyTicketReply tells the creator and assignees about a new reply, except
// whoever wrote it. Notifications are keyed by auth_user id, not profile id.
func notifyTicketReply(ticket *models.Ticket, replierProfileID uint) {
	seen := map[uint]bool{replierProfileID: true}
	for _, p := range append([]models.Profile{ticket.User}, ticket.Assignees...) {
		if p.ID == 0 || seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		_, _ = CreateTicketReplyNotification(p.UserID, int(ticket.ID), ticket.Title)
	}
}
