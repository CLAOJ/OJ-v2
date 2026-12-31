package v2

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const sitemapTestBase = "https://claoj.edu.vn"

func setupSitemapDB(t *testing.T) {
	t.Helper()
	oldCfg := config.C.App.SiteFullURL
	config.C.App.SiteFullURL = sitemapTestBase
	t.Cleanup(func() { config.C.App.SiteFullURL = oldCfg })

	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{},
		&models.BlogPost{}, &models.Solution{}, &models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{}, &models.ContestMode{},
	))
	db.DB = database
}

func createListedUser(t *testing.T, username string) {
	t.Helper()
	u := models.AuthUser{Username: username, Email: username + "@example.com", IsActive: true}
	require.NoError(t, db.DB.Create(&u).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: u.ID, Timezone: "UTC"}).Error)
}

func TestSitemapProblemsUsesProblemPath(t *testing.T) {
	setupSitemapDB(t)
	require.NoError(t, db.DB.Create(&models.Problem{Code: "aplusb", Name: "A+B", IsPublic: true}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{Code: "secret", Name: "Secret", IsPublic: false}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{Code: "orgonly", Name: "Org", IsPublic: true, IsOrganizationPrivate: true}).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-problems.xml", SitemapProblems), http.MethodGet, "/sitemap-problems.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	require.Contains(t, body, "<loc>"+sitemapTestBase+"/problem/aplusb</loc>")
	require.NotContains(t, body, "secret")
	require.NotContains(t, body, "orgonly")
	require.NotContains(t, body, "/problems/aplusb")
	require.NotContains(t, body, "<lastmod>")
}

func TestSitemapContestsUsesContestPath(t *testing.T) {
	setupSitemapDB(t)
	require.NoError(t, db.DB.Create(&models.Contest{Key: "c1", Name: "C1", IsVisible: true}).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-contests.xml", SitemapContests), http.MethodGet, "/sitemap-contests.xml", "")
	require.Equal(t, http.StatusOK, w.Code)

	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/contest/c1</loc>")
}

func TestSitemapBlogPostsUseIdSlug(t *testing.T) {
	setupSitemapDB(t)
	require.NoError(t, db.DB.Create(&models.BlogPost{
		ID: 7, Title: "Nguồn", Slug: "mot-so-nguon", Visible: true,
		PublishOn: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}).Error)
	require.NoError(t, db.DB.Create(&models.BlogPost{
		ID: 8, Title: "Future", Slug: "future", Visible: true,
		PublishOn: time.Now().AddDate(0, 1, 0),
	}).Error)
	orgID := uint(3)
	require.NoError(t, db.DB.Create(&models.BlogPost{
		ID: 9, Title: "Org", Slug: "org-post", Visible: true, OrganizationID: &orgID,
		PublishOn: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
	}).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-blog-posts.xml", SitemapBlogPosts), http.MethodGet, "/sitemap-blog-posts.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	require.Contains(t, body, "<loc>"+sitemapTestBase+"/post/7-mot-so-nguon</loc>")
	require.Contains(t, body, "<lastmod>2026-01-02</lastmod>")
	require.NotContains(t, body, "future")
	// Organization posts are invisible to an anonymous crawler (BlogDetail
	// hides them), so listing one would submit a URL that now 404s.
	require.NotContains(t, body, "org-post")
}

func TestSitemapOrganizationsUseIdSlug(t *testing.T) {
	setupSitemapDB(t)
	require.NoError(t, db.DB.Create(&models.Organization{ID: 6, Name: "THPT ĐH", Slug: "thpt_dh"}).Error)
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = ?", 6).Update("is_unlisted", false).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-organizations.xml", SitemapOrganizations), http.MethodGet, "/sitemap-organizations.xml", "")
	require.Equal(t, http.StatusOK, w.Code)

	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/organization/6-thpt_dh</loc>")
}

func TestSitemapUsersEscapesXML(t *testing.T) {
	setupSitemapDB(t)
	createListedUser(t, "a&b")

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-users.xml", SitemapUsers), http.MethodGet, "/sitemap-users.xml", "")
	require.Equal(t, http.StatusOK, w.Code)

	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/user/a&amp;b</loc>")
}

func TestSitemapEditorialsListsPublicOnly(t *testing.T) {
	setupSitemapDB(t)

	yesterday := time.Now().AddDate(0, 0, -1)
	farm := models.Problem{Code: "farm", Name: "Farm", IsPublic: true}
	draft := models.Problem{Code: "draft", Name: "Draft", IsPublic: true}
	secret := models.Problem{Code: "secret", Name: "Secret", IsPublic: true, IsOrganizationPrivate: true}
	for _, p := range []*models.Problem{&farm, &draft, &secret} {
		require.NoError(t, db.DB.Create(p).Error)
	}
	tomorrow := time.Now().AddDate(0, 0, 1)
	for _, s := range []models.Solution{
		{ProblemID: farm.ID, Content: "x", IsPublic: true, PublishOn: &yesterday},
		{ProblemID: draft.ID, Content: "x", IsPublic: true, PublishOn: &tomorrow},
		{ProblemID: secret.ID, Content: "x", IsPublic: true, PublishOn: &yesterday},
	} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	}

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-editorials.xml", SitemapEditorials), http.MethodGet, "/sitemap-editorials.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	require.Contains(t, body, "<loc>"+sitemapTestBase+"/problem/farm/editorial</loc>")
	require.Contains(t, body, "<lastmod>"+yesterday.Format("2006-01-02")+"</lastmod>")
	require.NotContains(t, body, "draft")
	require.NotContains(t, body, "secret")
}

func TestSitemapIndexListsEditorials(t *testing.T) {
	setupSitemapDB(t)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap.xml", SitemapIndex), http.MethodGet, "/sitemap.xml", "")
	require.Equal(t, http.StatusOK, w.Code)

	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/sitemap-editorials.xml</loc>")
}

func TestSitemapEncodesNonASCII(t *testing.T) {
	setupSitemapDB(t)
	require.NoError(t, db.DB.Create(&models.BlogPost{
		ID: 96, Title: "Khởi nghiệp", Slug: "khởinghiệp", Visible: true,
		PublishOn: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}).Error)
	createListedUser(t, "a b&c")

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap-blog-posts.xml", SitemapBlogPosts), http.MethodGet, "/sitemap-blog-posts.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/post/96-kh%E1%BB%9Finghi%E1%BB%87p</loc>")

	w = doRequest(cmsRouter(0, http.MethodGet, "/sitemap-users.xml", SitemapUsers), http.MethodGet, "/sitemap-users.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "<loc>"+sitemapTestBase+"/user/a%20b&amp;c</loc>")
}

func TestSitemapIndexAndStatic(t *testing.T) {
	setupSitemapDB(t)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap.xml", SitemapIndex), http.MethodGet, "/sitemap.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	index := w.Body.String()

	for _, name := range []string{"static", "problems", "contests", "blog-posts", "organizations"} {
		require.Contains(t, index, "<loc>"+sitemapTestBase+"/sitemap-"+name+".xml</loc>")
	}
	require.Contains(t, index, "<loc>"+sitemapTestBase+"/sitemap-users.xml?page=1</loc>")
	require.NotContains(t, index, "problem-groups")

	w = doRequest(cmsRouter(0, http.MethodGet, "/sitemap-static.xml", SitemapStatic), http.MethodGet, "/sitemap-static.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	static := w.Body.String()

	require.Contains(t, static, "<loc>"+sitemapTestBase+"/ratings</loc>")
	require.Contains(t, static, "<loc>"+sitemapTestBase+"/post</loc>")
	require.NotContains(t, static, "/blog")
	require.NotContains(t, static, "/submissions")
}

func TestSitemapUsersPaginatedFromIndex(t *testing.T) {
	setupSitemapDB(t)
	users := make([]models.AuthUser, 0, 1001)
	for i := 0; i < 1001; i++ {
		users = append(users, models.AuthUser{Username: fmt.Sprintf("u%04d", i), Email: fmt.Sprintf("u%04d@example.com", i), IsActive: true})
	}
	require.NoError(t, db.DB.CreateInBatches(users, 200).Error)
	profiles := make([]models.Profile, 0, len(users))
	for i := range users {
		profiles = append(profiles, models.Profile{UserID: users[i].ID, Timezone: "UTC"})
	}
	require.NoError(t, db.DB.Omit(clause.Associations).CreateInBatches(profiles, 200).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/sitemap.xml", SitemapIndex), http.MethodGet, "/sitemap.xml", "")
	require.Equal(t, http.StatusOK, w.Code)
	index := w.Body.String()

	require.Contains(t, index, "<loc>"+sitemapTestBase+"/sitemap-users.xml?page=1</loc>")
	require.Contains(t, index, "<loc>"+sitemapTestBase+"/sitemap-users.xml?page=2</loc>")
	require.NotContains(t, index, "?page=3")

	w = doRequest(cmsRouter(0, http.MethodGet, "/sitemap-users.xml", SitemapUsers), http.MethodGet, "/sitemap-users.xml?page=2", "")
	require.Equal(t, http.StatusOK, w.Code)
	page2 := w.Body.String()

	require.Equal(t, 1, strings.Count(page2, "<url>"))
	require.NotContains(t, page2, "sitemap-users.xml")
}

func TestSitemapLessons(t *testing.T) {
	setupSitemapDB(t)
	// Course 2 is hidden with a published lesson, course 3 has no lesson yet.
	for i, slug := range []string{"main", "hidden", "soon"} {
		id := uint(i + 1)
		require.NoError(t, db.DB.Create(&models.LessonCourse{ID: id, Slug: slug, Title: slug, IsPublic: slug != "hidden"}).Error)
		require.NoError(t, db.DB.Create(&models.LessonStage{ID: id, CourseID: id, Title: slug}).Error)
	}
	require.NoError(t, db.DB.Create(&models.Lesson{StageID: 2, Slug: "h", Title: "H", IsPublic: true}).Error)
	require.NoError(t, db.DB.Create(&models.Lesson{StageID: 1, Slug: "a", Title: "A", IsPublic: true,
		UpdatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}).Error)
	require.NoError(t, db.DB.Create(&models.Lesson{StageID: 1, Slug: "d", Title: "D"}).Error)

	get := func(path string, handler gin.HandlerFunc) string {
		w := doRequest(cmsRouter(0, http.MethodGet, path, handler), http.MethodGet, path, "")
		require.Equal(t, http.StatusOK, w.Code)
		return w.Body.String()
	}
	body := get("/sitemap-lessons.xml", SitemapLessons)
	require.Contains(t, body, "<loc>"+sitemapTestBase+"/learn/a</loc>")
	require.Contains(t, body, "<lastmod>2026-01-02</lastmod>")
	require.NotContains(t, body, "/learn/d")
	require.NotContains(t, body, "/learn/h")
	require.Contains(t, body, "<loc>"+sitemapTestBase+"/learn/khoa/main</loc>")
	require.Equal(t, 1, strings.Count(body, "/learn/khoa/"))
	require.Contains(t, get("/sitemap.xml", SitemapIndex), "<loc>"+sitemapTestBase+"/sitemap-lessons.xml</loc>")
	require.Contains(t, get("/sitemap-static.xml", SitemapStatic), "<loc>"+sitemapTestBase+"/learn</loc>")
}
