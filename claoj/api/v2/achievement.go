package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// requestLocale picks the catalogue language. vi is the default, as on the
// rest of the site.
func requestLocale(c *gin.Context) string {
	if strings.HasPrefix(strings.ToLower(c.GetHeader("Accept-Language")), "en") {
		return "en"
	}
	return "vi"
}

func achievementName(a *models.Achievement, locale string) string {
	if locale == "en" {
		return a.NameEn
	}
	return a.NameVi
}

func achievementDescription(a *models.Achievement, locale string) string {
	if locale == "en" {
		return a.DescEn
	}
	return a.DescVi
}

func parseHolders(raw string) []int {
	if raw == "" {
		return nil
	}
	var out []int
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

// percent renders holders/denominator as a one-decimal percentage.
func percent(holders, denominator int) float64 {
	if denominator <= 0 {
		return 0
	}
	// Unrounded: the web rounds for display, and rounding here turned one
	// holder among thousands into 0.
	return float64(holders) * 100 / float64(denominator)
}

type achievementItem struct {
	Key            string     `json:"key"`
	Name           string     `json:"name"`
	Description    string     `json:"description"`
	Icon           string     `json:"icon"`
	Colour         string     `json:"colour"`
	Levels         []int      `json:"levels"`
	Level          int        `json:"level"`
	UnlockedAt     *time.Time `json:"unlocked_at"`
	Value          int        `json:"value"`
	NextThreshold  *int       `json:"next_threshold"`
	Rarity         float64    `json:"rarity"`
	RarityByLevel  []float64  `json:"rarity_by_level"`
	Holders        int        `json:"holders"`
	HoldersByLevel []int      `json:"holders_by_level"`
	Hidden         bool       `json:"hidden"`
}

func achievementRow(profileID, achievementID uint) (*models.UserAchievement, error) {
	var row models.UserAchievement
	err := db.DB.Where("user_id = ? AND achievement_id = ?", profileID, achievementID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func buildAchievementItem(a *models.Achievement, row *models.UserAchievement, profileID uint, locale string, denominator int) (achievementItem, error) {
	levels := a.Thresholds()
	if levels == nil {
		levels = []int{}
	}
	level := 0
	var unlockedAt *time.Time
	if row != nil {
		level = row.Level
		unlockedAt = &row.UnlockedAt
	}

	value, err := achievement.Value(db.DB, profileID, *a)
	if err != nil {
		return achievementItem{}, err
	}
	if a.Kind == "manual" {
		value = level
	}

	var next *int
	if len(levels) == 0 {
		if level == 0 {
			one := 1
			next = &one
		}
	} else if level < len(levels) {
		next = &levels[level]
	}

	holders := parseHolders(a.Holders)
	byLevel := make([]float64, len(levels))
	countByLevel := make([]int, len(levels))
	if len(byLevel) == 0 {
		byLevel = []float64{}
	}
	for i := range byLevel {
		if i < len(holders) {
			byLevel[i] = percent(holders[i], denominator)
			countByLevel[i] = holders[i]
		}
	}
	// The share and count for the level the user holds (level I while locked),
	// so a card never says 0 users have the badge its owner has.
	rarityIndex := 0
	if len(levels) > 0 && level > 1 {
		rarityIndex = min(level, len(levels)) - 1
	}
	rarity := 0.0
	count := 0
	if len(byLevel) == 0 {
		if len(holders) > 0 {
			rarity = percent(holders[0], denominator)
			count = holders[0]
		}
	} else {
		rarity = byLevel[rarityIndex]
		count = countByLevel[rarityIndex]
	}

	return achievementItem{
		Key:            a.Key,
		Name:           achievementName(a, locale),
		Description:    achievementDescription(a, locale),
		Icon:           a.Icon,
		Colour:         a.Colour,
		Levels:         levels,
		Level:          level,
		UnlockedAt:     unlockedAt,
		Value:          value,
		NextThreshold:  next,
		Rarity:         rarity,
		RarityByLevel:  byLevel,
		Holders:        count,
		HoldersByLevel: countByLevel,
		Hidden:         a.Hidden,
	}, nil
}

// UserAchievements - GET /api/user/:user/achievements
// Locked hidden achievements never appear: only a count is returned.
func UserAchievements(c *gin.Context) {
	var profile models.Profile
	if err := db.DB.
		Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("au.username = ?", c.Param("user")).
		First(&profile).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return
	}

	var achievements []models.Achievement
	if err := db.DB.Where("active = ?", true).Order("id ASC").Find(&achievements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	var rows []models.UserAchievement
	if err := db.DB.Where("user_id = ?", profile.ID).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	owned := map[uint]models.UserAchievement{}
	for _, r := range rows {
		owned[r.AchievementID] = r
	}

	denominator, err := achievement.Denominator(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	started, err := achievement.StartedTypeIDs(db.DB, profile.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	locale := requestLocale(c)
	items := make([]achievementItem, 0, len(achievements))
	hiddenRemaining := 0
	// Bậc thầy is Chuyên gia's last step: once held, the category's
	// Chuyên gia card goes away.
	mastered := map[uint]bool{}
	for _, a := range achievements {
		if _, ok := owned[a.ID]; ok && strings.HasPrefix(a.Key, "tag_master:") {
			if typeID, typed := achievement.TypedKeyID(a.Key); typed {
				mastered[typeID] = true
			}
		}
	}
	for i := range achievements {
		a := &achievements[i]
		row, ownedRow := owned[a.ID]
		if typeID, typed := achievement.TypedKeyID(a.Key); typed && mastered[typeID] && strings.HasPrefix(a.Key, "specialist:") {
			continue
		}
		if a.Key == achievement.LegacyKey && !ownedRow {
			continue // can't be earned any more: not even a hidden slot
		}
		if typeID, typed := achievement.TypedKeyID(a.Key); typed && !ownedRow && !started[typeID] {
			continue // category not started yet: out of view, not a hidden slot
		}
		if a.Hidden && !ownedRow {
			// Bậc thầy is Chuyên gia's known last step, not a secret: counting
			// it would make the hidden total track categories started.
			if !strings.HasPrefix(a.Key, "tag_master:") {
				hiddenRemaining++
			}
			continue
		}
		var pointer *models.UserAchievement
		if ownedRow {
			pointer = &row
		}
		item, err := buildAchievementItem(a, pointer, profile.ID, locale, denominator)
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		items = append(items, item)
	}

	featured := []string{}
	var featuredRows []models.FeaturedAchievement
	if err := db.DB.Where("user_id = ?", profile.ID).Order("position ASC").Find(&featuredRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(featuredRows) > 0 {
		ids := make([]uint, len(featuredRows))
		for i, r := range featuredRows {
			ids[i] = r.AchievementID
		}
		var list []models.Achievement
		if err := db.DB.Where("id IN ?", ids).Find(&list).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		byID := map[uint]string{}
		for _, a := range list {
			byID[a.ID] = a.Key
		}
		for _, r := range featuredRows {
			if key, ok := byID[r.AchievementID]; ok {
				featured = append(featured, key)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"items":            items,
		"hidden_remaining": hiddenRemaining,
		"featured":         featured,
	})
}

// FeaturedAchievementsUpdate - PUT /api/me/featured-achievements
// Body {"keys": [...]}: at most three keys, all unlocked by the caller.
func FeaturedAchievementsUpdate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	var body struct {
		Keys []string `json:"keys"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid request body"))
		return
	}
	if len(body.Keys) > 3 {
		c.JSON(http.StatusBadRequest, apiUserError("pick at most 3 featured achievements"))
		return
	}

	featured := make([]models.FeaturedAchievement, 0, len(body.Keys))
	seen := map[uint]bool{}
	for i, key := range body.Keys {
		var a models.Achievement
		if err := db.DB.Where("`key` = ? AND active = ?", key, true).First(&a).Error; err != nil {
			c.JSON(http.StatusBadRequest, apiUserError("unknown achievement: "+key))
			return
		}
		if seen[a.ID] {
			c.JSON(http.StatusBadRequest, apiUserError("duplicate achievement: "+key))
			return
		}
		seen[a.ID] = true
		row, err := achievementRow(profile.ID, a.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if row == nil {
			c.JSON(http.StatusBadRequest, apiUserError("achievement not unlocked: "+key))
			return
		}
		featured = append(featured, models.FeaturedAchievement{
			UserID: profile.ID, AchievementID: a.ID, Position: i + 1,
		})
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", profile.ID).Delete(&models.FeaturedAchievement{}).Error; err != nil {
			return err
		}
		if len(featured) == 0 {
			return nil
		}
		return tx.Create(&featured).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": body.Keys})
}

func achievementIDParam(c *gin.Context) (uint, bool) {
	s, ok := numericParam(c, "id")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		BadRequestError(c, "invalid id")
		return 0, false
	}
	return uint(id), true
}

func profileByUsername(username string) (*models.Profile, error) {
	var profile models.Profile
	err := db.DB.Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("au.username = ?", username).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// MyNewAchievements - GET /api/me/achievements/new: the caller's unlocks and
// level-ups not seen yet (active achievements only).
func MyNewAchievements(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	keys := []string{}
	if err := db.DB.Table("user_achievement ua").
		Joins("JOIN achievement a ON a.id = ua.achievement_id").
		Where("ua.user_id = ? AND ua.seen_at IS NULL AND a.active = ?", profile.ID, true).
		Order("a.id ASC").Pluck("a.`key`", &keys).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": len(keys), "keys": keys})
}

// MarkAchievementsSeen - POST /api/me/achievements/seen: opening one's own
// Achievements tab claims everything new.
func MarkAchievementsSeen(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	if err := db.DB.Model(&models.UserAchievement{}).
		Where("user_id = ? AND seen_at IS NULL", profile.ID).
		Update("seen_at", time.Now()).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": 0})
}
