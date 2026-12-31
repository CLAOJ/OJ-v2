package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// What each page of the admin menu loads: it opens when one line answers in
// full. A line can need several routes.
var pageRoutes = map[string][]string{
	"suggestions": {"/admin/suggestions"}, "problems": {"/admin/problems"}, "contests": {"/admin/contests"},
	"contests/tags": {"/admin/contest-tags"}, "taxonomy": {"/admin/problem-groups", "/admin/problem-types"},
	"blog-posts": {"/admin/blog-posts"}, "updates": {"/admin/updates"}, "lessons": {"/admin/lessons"}, "exams": {"/admin/exams"},
	"licenses": {"/admin/licenses"}, "users": {"/admin/users"}, "burst-flags": {"/admin/burst-flags"},
	"registrations": {"/admin/registrations"}, "groups": {"/admin/groups"}, "organizations": {"/admin/organizations"},
	"classes": {"/admin/classes"}, "organization-requests": {"/admin/organization-requests"}, "tickets": {"/admin/tickets"},
	"comments": {"/admin/comments"}, "comment-locks": {"/admin/comment-locks"}, "achievements": {"/admin/achievements"},
	"streak-freezes": {"/admin/streak-freezes"}, "submissions": {"/admin/submissions"}, "judges": {"/admin/judges"},
	"languages": {"/admin/languages"}, "language-limits": {"/admin/language-limits"},
	"plagiarism": {"/admin/contests /admin/contest/mine/plagiarism"},
	"stats":      {"/admin/stats/judges"}, "navigation-bars": {"/admin/navigation-bars"}, "flat-pages": {"/admin/flat-pages"},
	"redirects": {"/admin/redirects"}, "site-theme": {"/admin/site-theme"}, "oauth-apps": {"/admin/oauth-apps"},
	"contribution-values": {"/admin/contribution-values"}, "misc-configs": {"/admin/misc-configs"}, "audit-logs": {"/audit-logs"},
	// Its looks are public, so it goes by the settings page.
	"name-styles": {"/admin/misc-configs"},
}

// Every permission, level and object alone, with admin area access: the menu
// has exactly the pages that the server opens.
func TestAdminPagesMatchTheRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg, oldAudit := db.DB, config.C, auditlog.Default
	t.Cleanup(func() { db.DB, config.C, auditlog.Default = oldDB, oldCfg, oldAudit })
	auditlog.Default = auditlog.NewMemoryStore()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	db.DB = database
	// Other tables are missing: a page that opens may answer 500 here, but never 403.
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Contest{}, &models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthGroup{},
		&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{}, &models.UserRestriction{},
	))
	config.C.App.JwtSecretKey, config.C.App.SiteFullURL = "admin-pages-secret", "http://localhost:3000"

	staff := models.AuthUser{Username: "staff", IsActive: true} // not is_staff: the permissions decide
	require.NoError(t, database.Create(&staff).Error)
	profile := models.Profile{ID: staff.ID + 100, UserID: staff.ID}
	require.NoError(t, database.Omit(clause.Associations).Create(&profile).Error)
	contest := models.Contest{Key: "mine", Name: "Mine", StartTime: time.Now(), EndTime: time.Now()}
	require.NoError(t, database.Omit(clause.Associations).Create(&contest).Error)
	require.NoError(t, database.Exec("INSERT INTO judge_contest_authors (contest_id, profile_id) VALUES (?, ?)", contest.ID, profile.ID).Error)
	ids := map[string]uint{}
	for name := range auth.PermCatalogue {
		app, codename, _ := strings.Cut(name, ".")
		ct := models.DjangoContentType{AppLabel: app, Model: "x"}
		require.NoError(t, database.Where(ct).FirstOrCreate(&ct).Error)
		p := models.AuthPermission{Codename: codename, Name: codename, ContentTypeID: ct.ID}
		require.NoError(t, database.Create(&p).Error)
		ids[name] = p.ID
	}
	router := NewRouter()
	token, _, _, err := auth.GenerateTokens(staff.ID, staff.Username, false, "", false)
	require.NoError(t, err)
	refused := func(path string) bool {
		req := httptest.NewRequest(http.MethodGet, "/api"+path, nil)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.NotContains(t, []int{http.StatusUnauthorized, http.StatusNotFound}, w.Code, "%s: %s", path, w.Body.String())
		return w.Code == http.StatusForbidden
	}

	sets := map[string][]string{"nothing": {}, "everything": {}}
	for name, info := range auth.PermCatalogue {
		sets[name] = []string{name}
		sets["everything"] = append(sets["everything"], name)
		sets[info.Object] = append(sets[info.Object], name)
		for level := info.Level; level > 0 && level <= 2; level++ {
			key := info.Object + " " + string(rune('0'+level))
			sets[key] = append(sets[key], name)
		}
	}
	for label, names := range sets {
		require.NoError(t, database.Where("user_id = ?", staff.ID).Delete(&models.AuthUserPermission{}).Error)
		for _, name := range names {
			require.NoError(t, database.Create(&models.AuthUserPermission{UserID: staff.ID, PermissionID: ids[name]}).Error)
		}
		access, err := auth.LoadUserAccess(staff.ID)
		require.NoError(t, err)
		open := []string{}
		for page, lines := range pageRoutes {
			if slices.ContainsFunc(lines, func(line string) bool { return !slices.ContainsFunc(strings.Fields(line), refused) }) {
				open = append(open, page)
			}
		}
		slices.Sort(open)
		require.Equal(t, open, auth.AdminPagesOf(access), label)
		ids, err := auth.AdminUserIDs()
		require.NoError(t, err)
		var listed []uint
		require.NoError(t, ids.Scan(&listed).Error)
		require.Equal(t, access.EntersAdmin(), slices.Contains(listed, staff.ID), "in the list: %s", label)
	}

	require.Len(t, auth.AdminPagesOf(&auth.UserAccess{IsActive: true, IsSuperuser: true}), len(pageRoutes))
	require.False(t, (&auth.UserAccess{IsActive: true, IsStaff: true}).EntersAdmin(), "is_staff alone opens nothing")
	require.Empty(t, auth.AdminPagesOf(&auth.UserAccess{IsStaff: true, IsSuperuser: true}), "not active")
}

// A page that is new in the menu has to say who may open it, and the other way round.
func TestAdminPagesMatchTheMenu(t *testing.T) {
	src, err := os.ReadFile("../../claoj-web/src/app/[locale]/admin/AdminShell.tsx")
	require.NoError(t, err)
	menu := []string{}
	for _, m := range regexp.MustCompile(`\{ href: '/admin/([a-z/-]+)', key:`).FindAllStringSubmatch(string(src), -1) {
		menu = append(menu, m[1])
	}
	slices.Sort(menu)
	require.Equal(t, menu, auth.AdminPagesOf(&auth.UserAccess{IsActive: true, IsSuperuser: true}))
}
