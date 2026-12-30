package v2

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NameStyles - GET /api/v2/name-styles (public): the styles plus the users
// that have a styled rank, and every rated user's rating, so every page can
// decorate their names (rating colour unless the rank sets its own).
func NameStyles(c *gin.Context) {
	// Same for everyone. An admin edit forgets it; new ratings and ranks take up to the TTL.
	body, err := cache.Shared(namestyle.ConfigKey, "", 30*time.Second, buildNameStyles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.Header("Cache-Control", "no-cache") // admin edits must show up at once; React Query caches per tab
	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func buildNameStyles() ([]byte, error) {
	rules, err := namestyle.LoadRules(db.DB)
	if err != nil {
		return nil, err
	}
	users, err := rules.ShownAll(db.DB)
	if err != nil {
		return nil, err
	}
	ratings := map[string]int{}
	var rated []struct {
		Username string
		Rating   int
	}
	if err := db.DB.Table("judge_profile p").Select("au.username, p.rating").
		Joins("JOIN auth_user au ON au.id = p.user_id").
		Where("p.rating IS NOT NULL").Scan(&rated).Error; err != nil {
		return nil, err
	}
	for _, r := range rated {
		ratings[r.Username] = r.Rating
	}
	return json.Marshal(gin.H{"styles": rules.Styles, "users": users, "ratings": ratings})
}

// AdminNameStylesUpdate - PUT /api/v2/admin/name-styles
func AdminNameStylesUpdate(c *gin.Context) {
	var styles map[string]namestyle.Style
	if err := c.ShouldBindJSON(&styles); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid request body"))
		return
	}
	if msg := namestyle.Validate(styles); msg != "" {
		c.JSON(http.StatusBadRequest, apiUserError(msg))
		return
	}
	if err := db.InTx(db.DB, func(tx *gorm.DB) error { return namestyle.Save(tx, styles) }); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{"styles": styles})
}

// AdminNameStyleGroups - PUT /api/v2/admin/name-style/:key/groups
// Makes group_ids the permission groups that an optional style belongs to.
func AdminNameStyleGroups(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}
	var input struct {
		GroupIDs *[]uint `json:"group_ids"`
		Confirm  bool    `json:"confirm"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.GroupIDs == nil {
		c.JSON(http.StatusBadRequest, apiUserError("group_ids is required"))
		return
	}
	if err := getGroupService().SetStyleGroups(c.Param("key"), dedupeIDs(*input.GroupIDs), input.Confirm); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{"success": true})
}
