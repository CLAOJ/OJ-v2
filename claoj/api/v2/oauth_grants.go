package v2

import (
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/oidcprovider"
	"github.com/gin-gonic/gin"
)

// OAuthGrantList - GET /api/oauth/grants
// The apps the user gave access, last used first.
func OAuthGrantList(c *gin.Context) {
	var rows []struct {
		ID        uint
		Name      string
		Website   string
		Scopes    []string `gorm:"serializer:json"`
		CreatedAt time.Time
		LastUsed  time.Time
	}
	if err := db.DB.Table("oauth_grant g").
		Select("g.id, c.name, c.website, g.scopes, g.created_at, g.last_used").
		Joins("JOIN oauth_client c ON c.id = g.client_id").
		Where("g.user_id = ?", c.GetUint("user_id")).
		Order("g.last_used DESC, g.id DESC").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id": r.ID, "app": gin.H{"name": r.Name, "website": r.Website},
			"scopes": r.Scopes, "created_at": r.CreatedAt, "last_used": r.LastUsed,
		})
	}
	c.JSON(http.StatusOK, apiList(out))
}

// OAuthGrantDelete - DELETE /api/oauth/grants/:id
func OAuthGrantDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	own := "id = ? AND user_id = ?"
	var found int64
	if err := db.DB.Model(&models.OAuthGrant{}).Where(own, id, c.GetUint("user_id")).Count(&found).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if found == 0 {
		c.JSON(http.StatusNotFound, apiUserError("app not found"))
		return
	}
	if err := oidcprovider.DeleteGrants(db.DB, own, id, c.GetUint("user_id")); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "access removed"})
}
