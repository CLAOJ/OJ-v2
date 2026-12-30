package v2

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notice"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// WHAT WAITS FOR AN ADMINISTRATOR
// ============================================================

const (
	overviewItems = 5 // of each kind, the oldest
	trendTTL      = time.Minute
	// uncheckedDays is how long after a rated contest a missing plagiarism check is mentioned.
	uncheckedDays = 30
)

type overviewItem struct {
	Title  string    `json:"title"`
	Sender string    `json:"sender"`
	Since  time.Time `json:"since"`
	Link   string    `json:"link"`
}

type overviewGroup struct {
	Kind  string         `json:"kind"`
	Count int64          `json:"count"`
	Items []overviewItem `json:"items"`
	Link  string         `json:"link"`
}

// overviewRow is an item as the database gives it; Ref goes into its link.
type overviewRow struct {
	Title  string
	Sender string
	Since  time.Time
	Ref    string
}

// waiting counts q and lists its oldest rows. columns selects an overviewRow.
func waiting(kind, link, itemLink string, q *gorm.DB, columns, order string) (overviewGroup, error) {
	g := overviewGroup{Kind: kind, Link: link, Items: []overviewItem{}}
	if err := q.Session(&gorm.Session{}).Count(&g.Count).Error; err != nil || g.Count == 0 {
		return g, err
	}
	var rows []overviewRow
	err := q.Session(&gorm.Session{}).Select(columns).Order(order).Limit(overviewItems).Scan(&rows).Error
	for _, r := range rows {
		g.Items = append(g.Items, overviewItem{r.Title, r.Sender, r.Since, fmt.Sprintf(itemLink, r.Ref)})
	}
	return g, err
}

// openQuestions are the unanswered clarifications of contests that have not ended.
func openQuestions(now time.Time) *gorm.DB {
	return db.DB.Table("judge_contestclarification q").Joins("JOIN judge_contest c ON c.id = q.contest_id").
		Joins("JOIN judge_profile p ON p.id = q.author_id").Joins("JOIN auth_user u ON u.id = p.user_id").
		Where("q.is_answered = ? AND c.end_time > ?", false, now)
}

func waitingQuestions(q *gorm.DB, link string) (overviewGroup, error) {
	return waiting("clarification", "", link, q,
		"c.name AS title, u.username AS sender, q.time AS since, c.key AS ref", "q.time, q.id")
}

// AdminOverview - GET /api/admin/overview?days=7|30
// Holds only the kinds the viewer may handle.
func AdminOverview(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	now := time.Now()
	groups := []overviewGroup{}
	var errs []error
	add := func(g overviewGroup, err error) {
		groups, errs = append(groups, g), append(errs, err)
	}

	if auth.HasPerm(c, "judge.change_ticket") {
		add(waiting("ticket", "/admin/tickets", "/admin/tickets/%s",
			db.DB.Table("judge_ticket t").Joins("JOIN judge_profile p ON p.id = t.user_id").Joins("JOIN auth_user u ON u.id = p.user_id").
				Where("t.is_open = ?", true),
			"t.title, u.username AS sender, t.time AS since, t.id AS ref", "t.time, t.id"))
	}
	if auth.HasPerm(c, "judge.restrict_user") {
		add(waiting("cheating", "/admin/burst-flags", "/admin/burst-flags/%s",
			db.DB.Table("burst_flag f").Joins("JOIN judge_profile p ON p.id = f.user_id").Joins("JOIN auth_user u ON u.id = p.user_id").
				Where("f.status = ?", "open"),
			"u.username AS title, '' AS sender, f.created_at AS since, f.id AS ref", "f.created_at, f.id"))
	}
	if auth.HasPerm(c, "judge.edit_own_contest") || auth.HasPerm(c, "judge.edit_all_contest") {
		add(waitingQuestions(auth.ScopeEditableContests(c, openQuestions(now).
			Where("c.is_rated = ? AND c.is_organization_private = ?", true, false), "c.id"), "/admin/contests/%s/clarifications"))
	}
	for _, kind := range reviewKinds(c) {
		add(waiting(kind, "/admin/suggestions?kind="+kind, "/admin/suggestions/%s",
			db.DB.Table("suggestion s").Joins("JOIN judge_profile p ON p.id = s.author_id").Joins("JOIN auth_user u ON u.id = p.user_id").
				Where("s.kind = ? AND s.state IN ?", kind, []string{models.SuggestionWaiting, models.SuggestionAccepting}),
			"s.title, u.username AS sender, s.sent_at AS since, s.id AS ref", "s.sent_at, s.id"))
	}

	out := gin.H{}
	if auth.HasPerm(c, "judge.moss_contest") {
		reminder, err := waiting("unchecked_contest", "", "/admin/contests/%s/edit",
			auth.ScopeEditableContests(c, db.DB.Table("judge_contest c").
				Where("c.is_rated = ? AND c.end_time <= ? AND c.end_time > ?", true, now, now.AddDate(0, 0, -uncheckedDays)).
				Where("NOT EXISTS (SELECT 1 FROM plagiarism_result r WHERE r.contest_id = c.id)").
				Where("NOT EXISTS (SELECT 1 FROM judge_contestmoss m WHERE m.contest_id = c.id)"), "c.id"),
			"c.name AS title, '' AS sender, c.end_time AS since, c.key AS ref", "c.end_time, c.id")
		errs = append(errs, err)
		out["reminders"] = []overviewGroup{reminder}
	}
	if auth.GetAccess(c).IsSuperuser {
		trends, err := trends(overviewDays(c), 0)
		errs = append(errs, err)
		out["trends"] = trends
		failed, err := notice.Failed(db.DB)
		errs = append(errs, err)
		notices := make([]gin.H, len(failed))
		for i, n := range failed {
			notices[i] = gin.H{"kind": n.Kind, "title": n.Title, "link": n.Link, "error": n.Error, "created_at": n.CreatedAt}
		}
		out["failed_notices"] = notices
	}
	if err := errors.Join(errs...); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	out["waiting"] = groups
	c.JSON(http.StatusOK, out)
}

func overviewDays(c *gin.Context) int {
	if c.Query("days") == "30" {
		return 30
	}
	return 7
}

type trend struct {
	Now    int64 `json:"now"`
	Before int64 `json:"before"`
}

type overviewTrends struct {
	Days        int   `json:"days"`
	Submissions trend `json:"submissions"`
	Active      trend `json:"active"` // people who submitted
}

// trends compares the last days with as many days before, for the members of an
// organization or, with 0, for the site.
func trends(days int, orgID uint) (json.RawMessage, error) {
	return cache.Shared("overview", fmt.Sprintf("%d:%d", orgID, days), trendTTL, func() ([]byte, error) {
		now := time.Now()
		count := func(from, to time.Time) (submissions, active int64, err error) {
			q := db.DB.Model(&models.Submission{}).Select("COUNT(*) AS submissions, COUNT(DISTINCT user_id) AS active").
				Where("date > ? AND date <= ? AND user_id NOT IN (?)", from, to, unlistedProfiles())
			if orgID != 0 {
				// "+ 0" keeps MariaDB from reading all that each member ever sent, by the
				// index on user_id; it reads the period by the index on date instead.
				q = q.Where("user_id + 0 IN (SELECT profile_id FROM judge_profile_organizations WHERE organization_id = ?)", orgID)
			}
			var n struct{ Submissions, Active int64 }
			err = q.Scan(&n).Error
			return n.Submissions, n.Active, err
		}
		t := overviewTrends{Days: days}
		middle := now.AddDate(0, 0, -days)
		var err, errBefore error
		t.Submissions.Now, t.Active.Now, err = count(middle, now)
		t.Submissions.Before, t.Active.Before, errBefore = count(now.AddDate(0, 0, -2*days), middle)
		if err := errors.Join(err, errBefore); err != nil {
			return nil, err
		}
		return json.Marshal(t)
	})
}

// OrganizationOverview - GET /api/organization/:id/overview?days=7|30
// (behind RequireOrgStaff).
func OrganizationOverview(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	trends, err := trends(overviewDays(c), org.ID)
	profileID, _ := auth.CurrentProfileID(c)
	role, errRole := models.OrganizationRoleOf(db.DB, org.ID, profileID)
	open := administratorQuestions(openQuestions(time.Now())).Where("co.organization_id = ?", org.ID)
	if role == models.OrgRoleDeputy { // a deputy answers in their own contests only
		open = open.Where("c.id IN (SELECT contest_id FROM judge_contest_authors WHERE profile_id = ? UNION SELECT contest_id FROM judge_contest_curators WHERE profile_id = ?)", profileID, profileID)
	}
	questions, errQuestions := waitingQuestions(open, "/contest/%s?tab=clarifications")
	manage := organizationManageLink(org.ID)
	joins, errJoins := waiting("join_request", manage, manage+"?request=%s",
		db.DB.Table("judge_organizationrequest r").Joins("JOIN judge_profile p ON p.id = r.user_id").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("r.organization_id = ? AND r.state = ?", org.ID, "P").
			Where("r.organization_id NOT IN ("+models.PausedOrganizationsSQL+")").
			Where("NOT EXISTS (SELECT 1 FROM organization_ignored i WHERE i.organization_id = r.organization_id AND i.profile_id = r.user_id)"),
		"u.username AS title, '' AS sender, r.time AS since, r.id AS ref", "r.time, r.id")
	rights, errRights := viewerOrganizationRights(c, org.ID, role)
	if err := errors.Join(err, errRole, errQuestions, errJoins, errRights); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// Decisions on the right to create problems are shown on this page.
	if role == models.OrgRoleAdmin {
		readNotifications(c.GetUint("user_id"), "title IN ? AND link = ?", organizationRightTitles, manage)
	}
	c.JSON(http.StatusOK, gin.H{"name": org.Name, "trends": trends, "waiting": []overviewGroup{joins, questions}, "rights": rights})
}
