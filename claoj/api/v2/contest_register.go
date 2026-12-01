package v2

import (
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// registerTarget loads the upcoming contest and the caller's profile for
// register/unregister; it writes the error response and returns ok=false.
func registerTarget(c *gin.Context) (ct models.Contest, profileID uint, ok bool) {
	err := db.DB.Preload("Authors").Preload("Curators").Where("`key` = ?", c.Param("key")).First(&ct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !auth.CanViewContest(c, &ct)) {
		c.JSON(http.StatusNotFound, apiUserError("contest not found"))
		return ct, 0, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return ct, 0, false
	}
	profileID, found := auth.CurrentProfileID(c)
	if !found {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return ct, 0, false
	}
	if !time.Now().Before(ct.StartTime) {
		c.JSON(http.StatusBadRequest, apiUserError("contest has already started"))
		return ct, 0, false
	}
	return ct, profileID, true
}

func registrationCount(contestID uint) int64 {
	var n int64
	db.DB.Model(&models.ContestRegistration{}).Where("contest_id = ?", contestID).Count(&n)
	return n
}

// ContestRegister - POST /api/v2/contest/:key/register
// Signs the caller up for the start reminder. Same ban/organization gates as
// joining; the access code is still asked at join time.
func ContestRegister(c *gin.Context) {
	ct, profileID, ok := registerTarget(c)
	if !ok {
		return
	}
	if row, err := restriction.Active(db.DB, profileID, restriction.KindContest, time.Now()); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	} else if row != nil {
		auth.RestrictedJSON(c, row)
		return
	}
	// Passing the contest's own code skips the access-code gate only.
	if msg := contestJoinDenied(c, &ct, profileID, ct.AccessCode, true, true); msg != "" {
		c.JSON(http.StatusForbidden, apiUserError(msg))
		return
	}
	reg := models.ContestRegistration{ContestID: ct.ID, ProfileID: profileID}
	if err := db.DB.Where(&reg, "ContestID", "ProfileID").
		Attrs(models.ContestRegistration{CreatedAt: time.Now()}).FirstOrCreate(&reg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"registered": true, "registered_count": registrationCount(ct.ID)})
}

// ContestUnregister - DELETE /api/v2/contest/:key/register
func ContestUnregister(c *gin.Context) {
	ct, profileID, ok := registerTarget(c)
	if !ok {
		return
	}
	if err := db.DB.Where("contest_id = ? AND profile_id = ?", ct.ID, profileID).
		Delete(&models.ContestRegistration{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"registered": false, "registered_count": registrationCount(ct.ID)})
}
