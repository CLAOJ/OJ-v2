package v2

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NotificationResponse represents a notification in API responses
type NotificationResponse struct {
	ID        uint      `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Link      string    `json:"link"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

// NotificationList - GET /api/v2/notifications
// Lists user notifications with pagination
func NotificationList(c *gin.Context) {
	userID := c.GetUint("user_id")

	// Parse pagination params
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Parse read filter
	readFilter := c.Query("read")

	offset := (page - 1) * pageSize

	var notifications []models.Notification
	var total int64

	query, err := shownNotifications(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if readFilter == "true" {
		query = query.Where("`read` = ?", true)
	} else if readFilter == "false" {
		query = query.Where("`read` = ?", false)
	}
	if t := c.Query("type"); t != "" {
		query = query.Where("type = ?", t)
	}

	if err := errors.Join(query.Session(&gorm.Session{}).Count(&total).Error,
		query.Session(&gorm.Session{}).Order("created_at DESC, id DESC").Offset(offset).Limit(pageSize).Find(&notifications).Error,
		nameSubjects(c, notifications)); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	response := make([]NotificationResponse, len(notifications))
	for i, n := range notifications {
		response[i] = NotificationResponse{
			ID:        n.ID,
			Type:      n.Type,
			Title:     n.Title,
			Message:   n.Message,
			Link:      n.Link,
			Read:      n.Read,
			CreatedAt: n.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"results":     response,
		"count":       len(response),
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// NotificationUnreadCount - GET /api/v2/notifications/unread-count
// Returns the count of unread notifications
func NotificationUnreadCount(c *gin.Context) {
	userID := c.GetUint("user_id")

	var count int64
	// Mostly nothing is unread, and then nothing else has to be looked up.
	err := db.DB.Model(&models.Notification{}).Where("user_id = ? AND `read` = ?", userID, false).Count(&count).Error
	if err == nil && count == 0 {
		c.JSON(http.StatusOK, gin.H{"unread_count": 0})
		return
	}
	var query *gorm.DB
	if err == nil {
		query, err = shownNotifications(c, userID)
	}
	if err == nil {
		err = query.Where("`read` = ?", false).Count(&count).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"unread_count": count,
	})
}

// NotificationMarkRead - POST /api/v2/notifications/:id/read
// Marks a single notification as read
func NotificationMarkRead(c *gin.Context) {
	userID := c.GetUint("user_id")
	notificationID := c.Param("id")

	result := db.DB.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("read", true)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to mark notification as read"))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, apiUserError("notification not found"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// NotificationMarkAllRead - POST /api/v2/notifications/read-all
// Marks all notifications as read
func NotificationMarkAllRead(c *gin.Context) {
	userID := c.GetUint("user_id")

	result := db.DB.Model(&models.Notification{}).
		Where("user_id = ? AND `read` = ?", userID, false).
		Update("read", true)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to mark notifications as read"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "All notifications marked as read",
		"marked_count": result.RowsAffected,
	})
}

// NotificationDelete - DELETE /api/v2/notifications/:id
// Deletes a notification
func NotificationDelete(c *gin.Context) {
	userID := c.GetUint("user_id")
	notificationID := c.Param("id")

	result := db.DB.Where("id = ? AND user_id = ?", notificationID, userID).Delete(&models.Notification{})
	if result.Error == nil && result.RowsAffected > 0 {
		result.Error = db.DB.Where("notification_id = ?", notificationID).Delete(&models.NotificationSubject{}).Error
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to delete notification"))
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, apiUserError("notification not found"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification deleted"})
}

// NotificationPreferencesGet - GET /api/v2/notifications/preferences
// Gets user's notification preferences
func NotificationPreferencesGet(c *gin.Context) {
	userID := c.GetUint("user_id")

	prefs := models.DefaultNotificationPreference(userID)
	if err := db.DB.Where("user_id = ?", userID).Limit(1).Find(&prefs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to get preferences"))
		return
	}
	c.JSON(http.StatusOK, prefs.Switches())
}

// NotificationPreferencesUpdate - PATCH /api/v2/notifications/preferences
// Updates user's notification preferences
func NotificationPreferencesUpdate(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req map[string]*bool
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	var prefs models.NotificationPreference
	err := db.DB.Where("user_id = ?", userID).First(&prefs).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// GORM omits zero-value bools that have a DB default, so creating the
			// row with the requested values would silently keep a first-save false
			// on. Insert the defaults, then apply the request over the stored row.
			if err := db.DB.Create(&models.NotificationPreference{UserID: userID}).Error; err != nil {
				c.JSON(http.StatusInternalServerError, apiUserError("failed to update preferences"))
				return
			}
			if err := db.DB.Where("user_id = ?", userID).First(&prefs).Error; err != nil {
				c.JSON(http.StatusInternalServerError, apiUserError("failed to get preferences"))
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, apiUserError("failed to get preferences"))
			return
		}
	}

	switches := prefs.Switches()
	for name, on := range req {
		if at := switches[name]; at != nil && on != nil {
			*at = *on
		}
	}

	if err := db.DB.Save(&prefs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiUserError("failed to update preferences"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preferences updated successfully"})
}

// CreateNotification creates a new notification for a user
func CreateNotification(userID uint, notifType, title, message, link string) (*models.Notification, error) {
	notification := models.Notification{
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Message:   message,
		Link:      link,
		Read:      false,
		CreatedAt: time.Now(),
	}

	if err := db.DB.Create(&notification).Error; err != nil {
		return nil, err
	}

	return &notification, nil
}

// CreateSubmissionResultNotification creates a notification for submission result
func CreateSubmissionResultNotification(userID uint, submissionID int, problemCode, problemName, verdict string) (*models.Notification, error) {
	title := "Submission Result"
	message := "Your submission for " + problemName + " (" + problemCode + ") received verdict: " + verdict
	link := "/submissions/" + strconv.Itoa(submissionID)

	return CreateNotification(userID, "submission", title, message, link)
}

// CreateContestStartNotification creates a notification for contest start
func CreateContestStartNotification(userID uint, contestKey, contestName string) (*models.Notification, error) {
	title := "Contest Starting"
	message := "The contest \"" + contestName + "\" is starting soon!"
	link := "/contests/" + contestKey

	return CreateNotification(userID, "contest", title, message, link)
}

// CreateTicketReplyNotification creates a notification for ticket reply
// userID is an auth_user id. Skipped when the user turned web_on_ticket_reply off.
func CreateTicketReplyNotification(userID uint, ticketID int, ticketTitle string) (*models.Notification, error) {
	var prefs models.NotificationPreference
	if db.DB.Where("user_id = ?", userID).First(&prefs).Error == nil && !prefs.WebOnTicketReply {
		return nil, nil
	}
	title := "Ticket Reply"
	message := "Your ticket \"" + ticketTitle + "\" has received a reply"
	link := "/ticket/" + strconv.Itoa(ticketID)

	return CreateNotification(userID, "ticket", title, message, link)
}
