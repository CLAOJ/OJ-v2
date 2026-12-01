package v2

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RestrictionAppeal - POST /me/restrictions/:id/appeal
// Opens one ticket per restricted row and returns its id; a second appeal
// returns the ticket that already exists.
func RestrictionAppeal(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid restriction ID"))
		return
	}

	var row models.UserRestriction
	if err := db.DB.First(&row, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("restriction not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if row.UserID != profile.ID {
		c.JSON(http.StatusNotFound, apiUserError("restriction not found"))
		return
	}
	if row.AppealTicketID != nil {
		c.JSON(http.StatusOK, gin.H{"ticket_id": *row.AppealTicketID})
		return
	}
	now := time.Now()
	if row.LiftedAt != nil || row.StartsAt.After(now) || (row.EndsAt != nil && !row.EndsAt.After(now)) {
		c.JSON(http.StatusBadRequest, apiUserError("this restriction is not active"))
		return
	}

	var input struct {
		Body string `json:"body"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if strings.TrimSpace(input.Body) == "" {
		c.JSON(http.StatusBadRequest, apiUserError("an appeal message is required"))
		return
	}

	var ticketID uint
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		ct := models.DjangoContentType{AppLabel: "judge", Model: "profile"}
		if err := tx.Where("app_label = ? AND model = ?", "judge", "profile").
			FirstOrCreate(&ct).Error; err != nil {
			return err
		}
		ticket := models.Ticket{
			Title:          sanitization.SanitizeTitle("Appeal: " + row.Kind + " restriction #" + strconv.Itoa(int(row.ID))),
			UserID:         profile.ID,
			Time:           now,
			ContentTypeID:  ct.ID,
			ObjectID:       profile.ID,
			IsContributive: false,
			IsOpen:         true,
		}
		if err := tx.Create(&ticket).Error; err != nil {
			return err
		}
		ticketID = ticket.ID
		message := models.TicketMessage{
			TicketID: ticket.ID, UserID: profile.ID,
			Body: sanitization.SanitizeTicketBody(input.Body), Time: now,
		}
		if err := tx.Create(&message).Error; err != nil {
			return err
		}
		return tx.Model(&models.UserRestriction{}).Where("id = ?", row.ID).
			Update("appeal_ticket_id", ticket.ID).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"ticket_id": ticketID})
}