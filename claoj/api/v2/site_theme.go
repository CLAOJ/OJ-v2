package v2

import (
	"net/http"
	"strings"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// The seasonal look of the whole site, set by admins on the Misc Configs page.
const siteThemeKey = "site_theme"

// SiteTheme - GET /api/site-theme (public): "noel", "tet" or "default". A
// missing row or a value the web app has no look for reads as "default".
func SiteTheme(c *gin.Context) {
	theme := "default"
	var cfg models.MiscConfig
	if db.DB.Where("`key` = ?", siteThemeKey).Limit(1).Find(&cfg).Error == nil {
		if v := strings.ToLower(strings.TrimSpace(cfg.Value)); v == "noel" || v == "tet" {
			theme = v
		}
	}
	c.JSON(http.StatusOK, gin.H{"theme": theme})
}
