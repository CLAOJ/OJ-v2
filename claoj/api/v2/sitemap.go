package v2

import (
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

const sitemapUserPageSize = 1000

// SitemapIndex - GET /sitemap.xml
// Returns the main sitemap index referencing individual sitemaps
func SitemapIndex(c *gin.Context) {
	baseURL := getBaseURL(c)

	var userCount int64
	if err := db.DB.Table("judge_profile").
		Joins("JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Where("auth_user.is_active = ? AND judge_profile.is_unlisted = ?", true, false).
		Count(&userCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	userPages := int((userCount + sitemapUserPageSize - 1) / sitemapUserPageSize)
	if userPages < 1 {
		userPages = 1
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, name := range []string{"static", "problems", "contests"} {
		xml += sitemapIndexEntry(baseURL+"/sitemap-"+name+".xml", "")
	}
	for page := 1; page <= userPages; page++ {
		xml += sitemapIndexEntry(baseURL+"/sitemap-users.xml?page="+strconv.Itoa(page), "")
	}
	for _, name := range []string{"blog-posts", "organizations"} {
		xml += sitemapIndexEntry(baseURL+"/sitemap-"+name+".xml", "")
	}
	xml += `
</sitemapindex>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

func sitemapIndexEntry(loc, lastmod string) string {
	entry := `
  <sitemap>
    <loc>` + escapeXML(loc) + `</loc>`
	if lastmod != "" {
		entry += `
    <lastmod>` + lastmod + `</lastmod>`
	}
	return entry + `
  </sitemap>`
}

func sitemapURLEntry(loc, lastmod, changefreq, priority string) string {
	entry := `
  <url>
    <loc>` + escapeXML(loc) + `</loc>`
	if lastmod != "" {
		entry += `
    <lastmod>` + lastmod + `</lastmod>`
	}
	return entry + `
    <changefreq>` + changefreq + `</changefreq>
    <priority>` + priority + `</priority>
  </url>`
}

// SitemapStatic - GET /sitemap-static.xml
// Returns static pages sitemap
func SitemapStatic(c *gin.Context) {
	baseURL := getBaseURL(c)

	type staticPage struct {
		path       string
		changefreq string
		priority   string
	}
	pages := []staticPage{
		{"/", "daily", "1.0"},
		{"/problems", "daily", "0.9"},
		{"/contests", "hourly", "0.9"},
		{"/users", "daily", "0.8"},
		{"/ratings", "daily", "0.8"},
		{"/organizations", "weekly", "0.7"},
		{"/post", "hourly", "0.8"},
		{"/about", "monthly", "0.5"},
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, p := range pages {
		xml += sitemapURLEntry(baseURL+p.path, "", p.changefreq, p.priority)
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapProblems - GET /sitemap-problems.xml
// Returns problems sitemap
func SitemapProblems(c *gin.Context) {
	baseURL := getBaseURL(c)

	var problems []models.Problem
	// Sitemaps are served to anonymous crawlers: fully public problems only.
	if err := db.DB.Where("is_public = ? AND is_organization_private = ?", true, false).
		Select("code").
		Find(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, p := range problems {
		xml += sitemapURLEntry(baseURL+"/problem/"+p.Code, "", "weekly", "0.8")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapContests - GET /sitemap-contests.xml
// Returns contests sitemap
func SitemapContests(c *gin.Context) {
	baseURL := getBaseURL(c)

	var contests []models.Contest
	// Sitemaps are served to anonymous crawlers, so only include fully public
	// contests (never organization-private or private ones).
	if err := db.DB.Where("is_visible = ? AND is_organization_private = ? AND is_private = ?", true, false, false).
		Select("`key`").
		Find(&contests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, ct := range contests {
		xml += sitemapURLEntry(baseURL+"/contest/"+ct.Key, "", "daily", "0.8")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapUsers - GET /sitemap-users.xml
// Returns users sitemap
func SitemapUsers(c *gin.Context) {
	baseURL := getBaseURL(c)
	pageStr := c.Query("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		}
	}

	pageSize := sitemapUserPageSize
	offset := (page - 1) * pageSize

	var users []struct {
		UserID   uint   `gorm:"column:user_id"`
		Username string `gorm:"column:username"`
	}
	if err := db.DB.Table("judge_profile").
		Joins("JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Where("auth_user.is_active = ? AND judge_profile.is_unlisted = ?", true, false).
		Select("judge_profile.user_id, auth_user.username").
		Offset(offset).
		Limit(pageSize).
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, u := range users {
		xml += sitemapURLEntry(baseURL+"/user/"+u.Username, "", "weekly", "0.7")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapBlogPosts - GET /sitemap-blog-posts.xml
// Returns blog posts sitemap
func SitemapBlogPosts(c *gin.Context) {
	baseURL := getBaseURL(c)

	var posts []models.BlogPost
	if err := db.DB.Where("visible = ? AND publish_on <= ? AND organization_id IS NULL", true, time.Now()).
		Select("id, slug, publish_on").
		Order("publish_on DESC").
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, p := range posts {
		xml += sitemapURLEntry(baseURL+"/post/"+strconv.Itoa(int(p.ID))+"-"+p.Slug, p.PublishOn.Format("2006-01-02"), "monthly", "0.6")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapOrganizations - GET /sitemap-organizations.xml
// Returns organizations sitemap
func SitemapOrganizations(c *gin.Context) {
	baseURL := getBaseURL(c)

	var orgs []models.Organization
	if err := db.DB.Where("is_unlisted = ?", false).
		Select("id, slug").
		Find(&orgs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, o := range orgs {
		xml += sitemapURLEntry(baseURL+"/organization/"+strconv.Itoa(int(o.ID))+"-"+o.Slug, "", "weekly", "0.6")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// getBaseURL returns the configured public origin. It never reads a request
// header: a client must not choose the links in the sitemap.
func getBaseURL(c *gin.Context) string { return siteBase() }
