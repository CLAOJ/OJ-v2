package v2

import (
	"github.com/CLAOJ/claoj/cookie"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// vietnameseOccasions reports whether the user asked to see the themes of
// Vietnamese occasions on the site in English.
func vietnameseOccasions(profileID uint) (bool, error) {
	var pref models.UserPreference
	err := db.DB.Where("profile_id = ?", profileID).Limit(1).Find(&pref).Error
	return pref.VietnameseOccasions, err
}

func saveVietnameseOccasions(tx *gorm.DB, profileID uint, on bool) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"vietnamese_occasions"}),
	}).Create(&models.UserPreference{ProfileID: profileID, VietnameseOccasions: on}).Error
}

// syncOccasionsCookie tells the web server the user's choice: the HTML must carry
// the right theme, and page HTML is cached without asking the API who is looking.
func syncOccasionsCookie(c *gin.Context, on bool) {
	if h := cookie.Helper(); (h.GetCookie(c, cookie.OccasionsName) == "1") != on {
		h.SetOccasions(c, on)
	}
}
