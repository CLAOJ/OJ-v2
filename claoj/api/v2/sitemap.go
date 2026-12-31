package v2

import (
	"net/http"
	"net/url"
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
	for _, name := range []string{"static", "problems", "editorials", "contests", "lessons", "exams"} {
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

// sitemapPath percent-encodes one path segment (a code, key, username or
// "id-slug"). sitemapURLEntry XML-escapes the whole <loc> afterwards, so a "&"
// that PathEscape leaves alone is escaped exactly once.
func sitemapPath(segment string) string {
	return url.PathEscape(segment)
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
		{"/learn", "weekly", "0.8"},
		{"/exams", "weekly", "0.8"},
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
		xml += sitemapURLEntry(baseURL+"/problem/"+sitemapPath(p.Code), "", "weekly", "0.8")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapEditorials - GET /sitemap-editorials.xml
// Returns the sitemap of published problem editorials
func SitemapEditorials(c *gin.Context) {
	baseURL := getBaseURL(c)

	// Read the solution table alone: judge_problem also has is_public, so the
	// joined form of publicEditorialCondition would name an ambiguous column.
	var solutions []models.Solution
	if err := db.DB.Where(publicEditorialCondition, time.Now()).
		Select("problem_id, publish_on").
		Find(&solutions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	ids := make([]uint, 0, len(solutions))
	for _, s := range solutions {
		ids = append(ids, s.ProblemID)
	}
	codes := make(map[uint]string, len(ids))
	if len(ids) > 0 {
		var problems []models.Problem
		if err := db.DB.Where("id IN ? AND is_public = ? AND is_organization_private = ?", ids, true, false).
			Select("id, code").
			Find(&problems).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		for _, p := range problems {
			codes[p.ID] = p.Code
		}
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, s := range solutions {
		code, ok := codes[s.ProblemID]
		if !ok || s.PublishOn == nil {
			continue
		}
		xml += sitemapURLEntry(baseURL+"/problem/"+sitemapPath(code)+"/editorial", s.PublishOn.Format("2006-01-02"), "monthly", "0.6")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// SitemapLessons - GET /sitemap-lessons.xml
// Returns the sitemap of published lessons and of the courses that have some
func SitemapLessons(c *gin.Context) {
	baseURL := getBaseURL(c)

	var lessons []models.Lesson
	err := db.DB.Where(models.PublicLessonSQL).
		Select("lesson.slug, lesson.updated_at").
		Find(&lessons).Error
	var courses []string
	if err == nil {
		err = db.DB.Table("lesson").Where(models.PublicLessonSQL).
			Joins("JOIN lesson_stage s ON s.id = lesson.stage_id").
			Joins("JOIN lesson_course c ON c.id = s.course_id").
			Distinct("c.slug").Order("c.slug").Pluck("c.slug", &courses).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, slug := range courses {
		xml += sitemapURLEntry(baseURL+"/learn/khoa/"+sitemapPath(slug), "", "weekly", "0.8")
	}
	for _, l := range lessons {
		xml += sitemapURLEntry(baseURL+"/learn/"+sitemapPath(l.Slug), l.UpdatedAt.Format("2006-01-02"), "monthly", "0.7")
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
		Where("NOT " + models.ContestUnlistedSQL("judge_contest")).
		Select("`key`").
		Find(&contests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`
	for _, ct := range contests {
		xml += sitemapURLEntry(baseURL+"/contest/"+sitemapPath(ct.Key), "", "daily", "0.8")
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
		xml += sitemapURLEntry(baseURL+"/user/"+sitemapPath(u.Username), "", "weekly", "0.7")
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
		xml += sitemapURLEntry(baseURL+"/post/"+sitemapPath(strconv.Itoa(int(p.ID))+"-"+p.Slug), p.PublishOn.Format("2006-01-02"), "monthly", "0.6")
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
		xml += sitemapURLEntry(baseURL+"/organization/"+sitemapPath(strconv.Itoa(int(o.ID))+"-"+o.Slug), "", "weekly", "0.6")
	}
	xml += `
</urlset>`

	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, xml)
}

// getBaseURL returns the configured public origin. It never reads a request
// header: a client must not choose the links in the sitemap.
func getBaseURL(c *gin.Context) string { return siteBase() }
