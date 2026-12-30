package v2

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/CLAOJ/claoj/service/user"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The names of these tests start with TestExam, so that they run on MariaDB too, but
// for the table, whose many cases would each make a database there.

// setupRoles puts four roles in organization 1: publisher administers it, tester is
// a deputy, member a member, student an outsider. None has a permission of the site
// but publisher, whose permissions have nothing to do with it.
func setupRoles(t *testing.T) suggestionFixture {
	t.Helper()
	fx := setupSuggestionDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.BlogVote{}, &models.RatingDecay{}, &models.Class{}, &models.ContestAnnouncement{}))
	for _, table := range []string{"rate_exclude", "banned_users", "classes", "join_organizations", "private_contestants", "tags", "view_contest_scoreboard", "view_contest_submissions"} {
		if !db.DB.Migrator().HasTable("judge_contest_" + table) {
			require.NoError(t, db.DB.Exec("CREATE TABLE judge_contest_"+table+" (contest_id INT, class_id INT)").Error)
		}
	}
	for _, table := range []string{"admins", "members"} {
		if !db.DB.Migrator().HasTable("judge_class_" + table) {
			require.NoError(t, db.DB.Exec("CREATE TABLE judge_class_"+table+" (class_id INT)").Error)
		}
	}
	old := auditlog.Default
	auditlog.Default = auditlog.NewMemoryStore()
	t.Cleanup(func() { auditlog.Default = old })
	fx.role(t, "publisher", models.OrgRoleAdmin)
	fx.role(t, "tester", models.OrgRoleDeputy)

	r := fx.router
	r.POST("/organization/:id/join", JoinOrganization)
	r.POST("/organization/:id/leave", LeaveOrganization)
	r.POST("/organization/:id/request", RequestJoinOrganization)
	r.DELETE("/organization/:id/request", WithdrawOrganizationRequest)
	r.GET("/organization/:id/requests", OrganizationRequestList)
	r.POST("/organization/request/:rid/handle", HandleOrganizationRequest)
	r.POST("/organization/:id/kick", KickUser)
	r.PATCH("/organization/:id", UpdateOrganization)
	r.PUT("/organization/:id/role", OrganizationSetRole)
	r.GET("/organization/:id/invitations", OrganizationInvitationList)
	r.POST("/organization/:id/invitations", OrganizationInvite)
	r.DELETE("/organization/:id/invitation/:iid", OrganizationInvitationWithdraw)
	r.POST("/organization/:id/invitation", OrganizationInvitationAnswer)
	r.GET("/organization/:id/posting", OrganizationPosting)
	r.PATCH("/organization/:id/posting", OrganizationPostingUpdate)
	r.GET("/organization/:id/dissolve", OrganizationLoss)
	r.POST("/organization/:id/dissolve", OrganizationDissolve)
	r.POST("/organization/:id/blog-posts", OrganizationBlogPostCreate)
	r.POST("/blogs", PublicBlogPostCreate)
	r.GET("/blog/:id", BlogDetail)
	r.GET("/blogs", BlogList)
	r.PATCH("/blog/:id", PublicBlogPostUpdate)
	r.DELETE("/blog/:id", OrganizationPostDelete)
	r.GET("/me/badges", Badges)
	r.GET("/me/organizations/pending", OrganizationsPending)
	r.GET("/admin/organizations/dissolved", auth.RequirePerm("judge.edit_all_organization"), AdminDissolvedOrganizations)
	r.POST("/admin/organization/:id/restore", auth.RequirePerm("judge.edit_all_organization"), AdminOrganizationRestore)
	r.GET("/organization/:id/contests", OrganizationContestList)
	return fx
}

func (fx suggestionFixture) role(t *testing.T, name, role string) {
	t.Helper()
	require.NoError(t, organization.AddMember(db.DB, 1, fx.profiles[name].ID))
	require.NoError(t, organization.SetRole(db.DB, 1, fx.profiles[name].ID, 0, role))
}

func (fx suggestionFixture) roleOf(t *testing.T, name string) string {
	t.Helper()
	role, err := models.OrganizationRoleOf(db.DB, 1, fx.profiles[name].ID)
	require.NoError(t, err)
	return role
}

// ask makes the person ask to join organization 1 and returns the request's id.
func (fx suggestionFixture) ask(t *testing.T, name string) uint {
	t.Helper()
	fx.do(t, name, http.MethodPost, "/organization/1/request", obj{"reason": "xin vào"}, http.StatusOK)
	var ids []uint
	require.NoError(t, db.DB.Model(&models.OrganizationRequest{}).Where("user_id = ? AND state = ?", fx.profiles[name].ID, "P").Pluck("id", &ids).Error)
	require.Len(t, ids, 1)
	return ids[0]
}

func (fx suggestionFixture) notified(t *testing.T, name string) []string {
	t.Helper()
	titles := []string{}
	require.NoError(t, db.DB.Model(&models.Notification{}).Where("user_id = ?", fx.users[name].ID).Order("id").Pluck("title", &titles).Error)
	return titles
}

func orgContest(key string) obj {
	return obj{"key": key, "name": key, "description": "x", "start_time": "2030-01-01T00:00:00Z", "end_time": "2030-01-02T00:00:00Z",
		"format_name": "default", "is_rated": true, "rate_all": true, "organization_ids": []uint{1}, "is_organization_private": true, "is_visible": true}
}

func orgPost(title string) obj {
	return obj{"title": title, "content": "nội dung", "visible": true, "publish_on": "2020-01-01T00:00:00Z", "global_post": true, "organization_id": 1}
}

// The rights of an administrator, a deputy, a member and an outsider, by direct
// requests, one row of FR-020 after the other.
func TestOrganizationRoles_Table(t *testing.T) {
	names := []string{"publisher", "tester", "member", "student"}
	ok, no := http.StatusOK, http.StatusForbidden
	for _, tc := range []struct {
		name, method, path string
		body               func(as string) any
		want               [4]int
	}{
		{"see requests", http.MethodGet, "/organization/1/requests", nil, [4]int{ok, ok, no, no}},
		{"see ignored requests", http.MethodGet, "/organization/1/requests?state=ignored", nil, [4]int{ok, ok, no, no}},
		{"accept", http.MethodPost, "/organization/request/%d/handle", func(string) any { return obj{"action": "approve"} }, [4]int{ok, ok, no, no}},
		{"reject", http.MethodPost, "/organization/request/%d/handle", func(string) any { return obj{"action": "reject"} }, [4]int{ok, ok, no, no}},
		{"ignore", http.MethodPost, "/organization/request/%d/handle", func(string) any { return obj{"action": "ignore"} }, [4]int{ok, ok, no, no}},
		{"invite", http.MethodPost, "/organization/1/invitations", func(string) any { return obj{"usernames": []string{"staff"}} }, [4]int{ok, ok, no, no}},
		{"see invitations", http.MethodGet, "/organization/1/invitations", nil, [4]int{ok, ok, no, no}},
		{"remove a member", http.MethodPost, "/organization/1/kick", func(string) any { return obj{"username": "staff"} }, [4]int{ok, ok, no, no}},
		{"remove a deputy", http.MethodPost, "/organization/1/kick", func(string) any { return obj{"username": "admin"} }, [4]int{ok, no, no, no}},
		{"create a contest", http.MethodPost, "/organization/1/contests", func(string) any { return orgContest("org_c") }, [4]int{ok, ok, no, no}},
		{"see who may post", http.MethodGet, "/organization/1/posting", nil, [4]int{ok, ok, no, no}},
		{"change who may post", http.MethodPatch, "/organization/1/posting", func(string) any { return obj{"members_post": true} }, [4]int{ok, ok, no, no}},
		{"edit a post of another", http.MethodPatch, "/blog/1", func(string) any { return obj{"title": "khác"} }, [4]int{ok, ok, no, no}},
		{"remove a post of another", http.MethodDelete, "/blog/1", nil, [4]int{ok, ok, http.StatusNotFound, http.StatusNotFound}},
		{"appoint a deputy", http.MethodPut, "/organization/1/role", func(string) any { return obj{"username": "staff", "role": "deputy"} }, [4]int{ok, no, no, no}},
		{"appoint an administrator", http.MethodPut, "/organization/1/role", func(string) any { return obj{"username": "staff", "role": "admin"} }, [4]int{ok, no, no, no}},
		{"appoint oneself", http.MethodPut, "/organization/1/role", func(as string) any { return obj{"username": as, "role": "admin"} }, [4]int{ok, no, no, no}},
		{"demote a deputy", http.MethodPut, "/organization/1/role", func(string) any { return obj{"username": "admin", "role": "member"} }, [4]int{ok, no, no, no}},
		{"edit the settings", http.MethodPatch, "/organization/1", func(string) any { return obj{"about": "Giới thiệu mới"} }, [4]int{ok, no, no, no}},
		{"create a problem", http.MethodPost, "/organization/1/problems", func(string) any {
			return obj{"code": "org_p", "name": "P", "description": "x", "points": 1, "time_limit": 1, "memory_limit": 65536, "group_id": 1}
		}, [4]int{ok, no, no, no}},
		{"what dissolving means", http.MethodGet, "/organization/1/dissolve", nil, [4]int{ok, no, no, no}},
		{"dissolve", http.MethodPost, "/organization/1/dissolve", func(string) any { return obj{"name": "Org"} }, [4]int{ok, no, no, no}},
		{"overview", http.MethodGet, "/organization/1/overview", nil, [4]int{ok, ok, no, no}},
		{"write a post", http.MethodPost, "/blogs", func(string) any { return orgPost("Bài") }, [4]int{ok, ok, no, no}},
		{"write a post by the other route", http.MethodPost, "/organization/1/blog-posts", func(string) any { return orgPost("Bài") }, [4]int{ok, ok, no, no}},
		{"read a post", http.MethodGet, "/blog/1", nil, [4]int{ok, ok, ok, http.StatusNotFound}},
		{"see private problems", http.MethodGet, "/organization/1/problems", nil, [4]int{ok, ok, ok, no}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := setupRoles(t)
			require.NoError(t, models.SetOrganizationRight(db.DB, 1, fx.profiles["admin"].ID, true))
			fx.role(t, "staff", models.OrgRoleMember)
			// "admin" is a deputy here; that they are staff of the site does not matter to who acts on them.
			fx.role(t, "admin", models.OrgRoleDeputy)
			require.NoError(t, getBlogPost(t, fx.profiles["admin"].ID))
			for i, as := range names {
				path := tc.path
				if tc.path == "/organization/request/%d/handle" {
					require.NoError(t, db.DB.Exec("DELETE FROM judge_profile_organizations WHERE profile_id = ?", fx.profiles["editor"].ID).Error)
					require.NoError(t, db.DB.Exec("DELETE FROM judge_organizationrequest").Error)
					path = fmt.Sprintf(path, fx.ask(t, "editor"))
				}
				if i == 0 && (tc.want[1] == no || tc.want[1] == http.StatusNotFound) {
					continue // may change what the refused ones would act on, so goes last
				}
				var body any
				if tc.body != nil {
					body = tc.body(as)
				}
				if i == 1 { // the administrator did it already, or it was put off
					fx.again(t)
				}
				fx.allowed(t, tc.want[i], as, tc.method, path, body)
			}
			if tc.want[1] == no {
				var body any
				if tc.body != nil {
					body = tc.body(names[0])
				}
				fx.allowed(t, tc.want[0], names[0], tc.method, tc.path, body)
			}
		})
	}
}

// again undoes what the administrator did, for the deputy.
func (fx suggestionFixture) again(t *testing.T) {
	t.Helper()
	require.NoError(t, organization.AddMember(db.DB, 1, fx.profiles["staff"].ID))
	require.NoError(t, db.DB.Exec("UPDATE judge_contest SET `key` = 'org_old'").Error)
	require.NoError(t, db.DB.Exec("DELETE FROM organization_setting").Error)
	require.NoError(t, db.DB.Exec("UPDATE judge_blogpost SET slug = 'cu' WHERE id > 1").Error)
}

func (fx suggestionFixture) allowed(t *testing.T, want int, as, method, path string, body any) {
	t.Helper()
	raw := ""
	if body != nil {
		raw = toJSON(t, body)
	}
	w := doRequestAs(fx, as, method, path, raw)
	if want == http.StatusOK {
		require.Less(t, w.Code, 300, "%s as %s: %s", path, as, w.Body.String())
		return
	}
	require.Equal(t, want, w.Code, "%s as %s: %s", path, as, w.Body.String())
}

func getBlogPost(t *testing.T, authorID uint) error {
	t.Helper()
	orgID := uint(1)
	post := models.BlogPost{Title: "Bài đầu", Slug: "bai-dau", Content: "x", Visible: true, PublishOn: time.Now().Add(-time.Hour), OrganizationID: &orgID}
	if err := db.DB.Omit(clause.Associations).Create(&post).Error; err != nil {
		return err
	}
	return db.DB.Table("judge_blogpost_authors").Create(obj{"blogpost_id": post.ID, "profile_id": authorID}).Error
}

func TestExamOrganizationRoles_IgnoredRequest(t *testing.T) {
	fx := setupRoles(t)
	own := func() any {
		return fx.do(t, "student", http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_request"]
	}
	waiting := func(state string) int {
		return len(fx.do(t, "tester", http.MethodGet, "/organization/1/requests?state="+state, nil, http.StatusOK)["data"].([]any))
	}
	badge := func() float64 {
		return fx.do(t, "publisher", http.MethodGet, "/me/badges", nil, http.StatusOK)["total"].(float64)
	}
	id := fx.ask(t, "student")
	handle := func(action string) {
		t.Helper()
		fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", id), obj{"action": action}, http.StatusOK)
	}
	require.Equal(t, []string{"@organizationJoinRequest"}, fx.notified(t, "publisher"))
	require.Equal(t, []string{"@organizationJoinRequest"}, fx.notified(t, "tester"))
	require.EqualValues(t, 1, badge())
	before := own()

	handle("ignore")
	require.Equal(t, before, own(), "the sender sees the same as before")
	require.Empty(t, fx.notified(t, "student"))
	require.EqualValues(t, 0, badge())
	require.Equal(t, 0, waiting("P"))
	row := fx.do(t, "publisher", http.MethodGet, "/organization/1/requests?state=ignored", nil, http.StatusOK)["data"].([]any)[0].(obj)
	require.Equal(t, "tester", row["ignored_by"])
	require.Equal(t, "student", row["username"])
	again := fx.do(t, "student", http.MethodPost, "/organization/1/request", obj{"reason": "x"}, http.StatusBadRequest)
	require.NotContains(t, again["error"], "ignore")

	// Withdrawn and sent again, it is ignored without a word.
	fx.do(t, "student", http.MethodDelete, "/organization/1/request", nil, http.StatusOK)
	require.Nil(t, own())
	id = fx.ask(t, "student")
	require.Len(t, fx.notified(t, "publisher"), 1)
	require.EqualValues(t, 0, badge())
	require.Equal(t, 1, waiting("ignored"))

	handle("restore")
	require.Equal(t, 1, waiting("P"))
	require.Equal(t, 0, waiting("ignored"))
	handle("ignore")
	handle("reject")
	require.Equal(t, []string{"@organizationRejected"}, fx.notified(t, "student"))
	require.Equal(t, 0, waiting("ignored"))

	// A rejection locks nobody out, and is remembered.
	id = fx.ask(t, "student")
	require.Equal(t, 1, waiting("P"))
	row = fx.do(t, "tester", http.MethodGet, "/organization/1/requests", nil, http.StatusOK)["data"].([]any)[0].(obj)
	require.Equal(t, true, row["rejected_before"])
	handle("approve")
	require.Equal(t, models.OrgRoleMember, fx.roleOf(t, "student"))
	require.Equal(t, "handled", fx.do(t, "publisher", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", id), obj{"action": "reject"}, http.StatusConflict)["code"])
}

func TestExamOrganizationRoles_LastAdministrator(t *testing.T) {
	fx := setupRoles(t)
	require.Equal(t, "last_admin", fx.do(t, "publisher", http.MethodPost, "/organization/1/leave", nil, http.StatusConflict)["code"])
	require.Equal(t, "last_admin", fx.do(t, "publisher", http.MethodPut, "/organization/1/role", obj{"username": "publisher", "role": "deputy"}, http.StatusConflict)["code"])
	require.Equal(t, models.OrgRoleAdmin, fx.roleOf(t, "publisher"), "nothing changed")
	require.Equal(t, "not_member", fx.do(t, "publisher", http.MethodPut, "/organization/1/role", obj{"username": "student", "role": "admin"}, http.StatusBadRequest)["code"])

	fx.do(t, "publisher", http.MethodPut, "/organization/1/role", obj{"username": "tester", "role": "admin"}, http.StatusOK)
	require.Contains(t, fx.notified(t, "tester"), "@organizationRole")
	var deputies int64
	require.NoError(t, db.DB.Model(&models.OrganizationDeputy{}).Count(&deputies).Error)
	require.Zero(t, deputies, "an administrator is no deputy")

	// A closed account does not count.
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username = ?", "tester").Update("is_active", false).Error)
	fx.do(t, "publisher", http.MethodPost, "/organization/1/leave", nil, http.StatusConflict)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username = ?", "tester").Update("is_active", true).Error)
	require.Equal(t, "not_last_admin", fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "Org"}, http.StatusConflict)["code"])
	fx.do(t, "publisher", http.MethodPost, "/organization/1/leave", nil, http.StatusOK)
	require.Equal(t, "", fx.roleOf(t, "publisher"))
	fx.do(t, "tester", http.MethodPost, "/organization/1/leave", nil, http.StatusConflict)
}

func TestExamOrganizationRoles_AdminsBecomeMembers(t *testing.T) {
	fx := setupRoles(t)
	fx.administers(t, "student", 1) // as v1 allowed
	fx.administers(t, "editor", 1)
	n, err := organization.AdminsAreMembers(db.DB)
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, models.OrgRoleAdmin, fx.roleOf(t, "student"))
	var org models.Organization
	require.NoError(t, db.DB.First(&org, 1).Error)
	require.Equal(t, 5, org.MemberCount)
	n, err = organization.AdminsAreMembers(db.DB)
	require.NoError(t, err)
	require.Zero(t, n, "the second time finds nothing")
}

func TestExamOrganizationRoles_Invitations(t *testing.T) {
	fx := setupRoles(t)
	invite := func(names ...string) obj {
		t.Helper()
		return fx.do(t, "tester", http.MethodPost, "/organization/1/invitations", obj{"usernames": names}, http.StatusOK)
	}
	answer := func(as string, accept bool, status int) any {
		t.Helper()
		return fx.do(t, as, http.MethodPost, "/organization/1/invitation", obj{"accept": accept}, status)["code"]
	}
	seen := func(as string) any {
		return fx.do(t, as, http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_invitation"]
	}
	out := invite("student", "editor", "staff", "member", "nobody", "student")
	require.Equal(t, []any{"student", "editor", "staff"}, out["invited"])
	require.Equal(t, []any{obj{"username": "member", "code": "member"}, obj{"username": "nobody", "code": "unknown"}}, out["refused"])
	require.Equal(t, "waiting", invite("student")["refused"].([]any)[0].(obj)["code"])
	require.Equal(t, []string{"@organizationInvited"}, fx.notified(t, "student"))
	require.Equal(t, "waiting", seen("student").(obj)["state"])
	require.Nil(t, seen("admin"))
	require.Equal(t, "no_invitation", answer("admin", true, http.StatusConflict), "of another person")

	answer("student", true, http.StatusOK)
	require.Equal(t, models.OrgRoleMember, fx.roleOf(t, "student"))
	answer("editor", false, http.StatusOK)
	require.Equal(t, "", fx.roleOf(t, "editor"))
	require.Equal(t, "no_invitation", answer("editor", true, http.StatusConflict))
	require.Equal(t, "declined", invite("editor")["refused"].([]any)[0].(obj)["code"])
	require.NoError(t, db.DB.Model(&models.OrganizationInvitation{}).Where("state = ?", "declined").Update("answered_at", time.Now().Add(-31*24*time.Hour)).Error)
	require.Equal(t, []any{"editor"}, invite("editor")["invited"])

	require.NoError(t, db.DB.Model(&models.OrganizationInvitation{}).Where("profile_id = ?", fx.profiles["staff"].ID).Update("expires_at", time.Now().Add(-time.Minute)).Error)
	require.Equal(t, "expired", seen("staff").(obj)["state"])
	require.Equal(t, "expired", answer("staff", true, http.StatusConflict))
	require.Equal(t, []any{"staff"}, invite("staff")["invited"], "an expired one does not stand in the way")

	// A full organization keeps the invitation.
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Update("slots", 1).Error)
	require.Equal(t, "organization_full", answer("staff", true, http.StatusConflict))
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Update("slots", nil).Error)
	var last models.OrganizationInvitation
	require.NoError(t, db.DB.Order("id DESC").First(&last).Error)
	path := fmt.Sprintf("/organization/1/invitation/%d", last.ID)
	fx.do(t, "member", http.MethodDelete, path, nil, http.StatusForbidden)
	fx.do(t, "tester", http.MethodDelete, path, nil, http.StatusOK)
	require.Equal(t, "no_invitation", answer("staff", true, http.StatusConflict))

	// Asking and being invited at once is a yes on both sides.
	id := fx.ask(t, "staff")
	fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", id), obj{"action": "ignore"}, http.StatusOK)
	require.Equal(t, []any{"staff"}, invite("staff")["joined"])
	require.Equal(t, models.OrgRoleMember, fx.roleOf(t, "staff"))
	require.Equal(t, true, fx.do(t, "editor", http.MethodPost, "/organization/1/request", obj{"reason": "x"}, http.StatusOK)["joined"])

	sent := make([]models.OrganizationInvitation, maxInvitedPerDay)
	for i := range sent {
		sent[i] = models.OrganizationInvitation{OrganizationID: 1, ProfileID: uint(1000 + i), InvitedBy: 1, State: "withdrawn", SentAt: time.Now(), ExpiresAt: time.Now()}
	}
	require.NoError(t, db.DB.Create(&sent).Error)
	require.Equal(t, "limit", invite("admin")["refused"].([]any)[0].(obj)["code"])
}

func TestExamOrganizationRoles_Posting(t *testing.T) {
	fx := setupRoles(t)
	posting := func(body obj, status int) obj {
		t.Helper()
		return fx.do(t, "tester", http.MethodPatch, "/organization/1/posting", body, status)
	}
	write := func(as string, status int) obj {
		t.Helper()
		return fx.do(t, as, http.MethodPost, "/blogs", orgPost("Bài "+as+strconv.Itoa(status)), status)
	}
	require.Equal(t, "off", write("member", http.StatusForbidden)["code"])
	posting(obj{"members_post": true}, http.StatusOK)
	id := write("member", http.StatusCreated)["blog_post"].(obj)["id"].(float64)
	path := fmt.Sprintf("/blog/%.0f", id)
	write("student", http.StatusForbidden)

	// Members read it, nobody else, and it is not in the news of the site.
	fx.do(t, "tester", http.MethodGet, path, nil, http.StatusOK)
	fx.do(t, "student", http.MethodGet, path, nil, http.StatusNotFound)
	require.Empty(t, fx.do(t, "member", http.MethodGet, "/blogs", nil, http.StatusOK)["data"])
	byRoute := fx.do(t, "member", http.MethodPost, "/organization/1/blog-posts", obj{"title": "Hai", "content": "x", "visible": true, "publish_on": "2020-01-01T00:00:00Z",
		"global_post": true, "sticky": true, "author_ids": []uint{fx.profiles["student"].ID}}, http.StatusCreated)["blog_post"].(obj)["id"].(float64)
	var post models.BlogPost
	require.NoError(t, db.DB.Preload("Authors").First(&post, uint(byRoute)).Error)
	require.False(t, post.GlobalPost)
	require.False(t, post.Sticky)
	require.Len(t, post.Authors, 1)
	require.Equal(t, fx.profiles["member"].ID, post.Authors[0].ID, "nobody writes in the name of another")

	require.Equal(t, []any{"member"}, posting(obj{"ban": []string{"member"}}, http.StatusOK)["banned"])
	require.Equal(t, "banned", write("member", http.StatusForbidden)["code"])
	fx.do(t, "member", http.MethodPatch, path, obj{"title": "sửa"}, http.StatusForbidden)
	require.Equal(t, "not_ordinary_member", posting(obj{"ban": []string{"publisher"}}, http.StatusBadRequest)["code"])
	require.Equal(t, "banned", fx.do(t, "member", http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_post_reason"])

	// The ban ends with a role.
	fx.do(t, "publisher", http.MethodPut, "/organization/1/role", obj{"username": "member", "role": "deputy"}, http.StatusOK)
	write("member", http.StatusCreated)
	fx.do(t, "publisher", http.MethodPut, "/organization/1/role", obj{"username": "member", "role": "member"}, http.StatusOK)
	fx.do(t, "member", http.MethodPatch, path, obj{"title": "sửa"}, http.StatusOK)
	fx.do(t, "member", http.MethodPatch, path, obj{"organization_id": nil}, http.StatusForbidden)
	fx.do(t, "tester", http.MethodDelete, path, nil, http.StatusOK)
	fx.do(t, "publisher", http.MethodGet, path, nil, http.StatusOK)
	fx.do(t, "student", http.MethodDelete, path, nil, http.StatusNotFound)
}

func TestExamOrganizationRoles_NeverRated(t *testing.T) {
	fx := setupRoles(t)
	for _, as := range []string{"publisher", "tester", "admin"} { // admin may rate contests elsewhere
		body := orgContest("org_" + as)
		fx.do(t, as, http.MethodPost, "/organization/1/contests", body, http.StatusOK)
		var ct models.Contest
		require.NoError(t, db.DB.Where(&models.Contest{Key: "org_" + as}).First(&ct).Error)
		require.False(t, ct.IsRated || ct.RateAll, as)
		if as == "admin" {
			continue
		}
		fx.do(t, as, http.MethodPatch, "/admin/contest/org_"+as, obj{"name": "Đổi tên", "is_rated": true}, http.StatusOK)
		require.NoError(t, db.DB.First(&ct, ct.ID).Error)
		require.Equal(t, "Đổi tên", ct.Name)
		require.False(t, ct.IsRated)
	}
	fx.do(t, "tester", http.MethodPatch, "/admin/contest/org_publisher", obj{"name": "x"}, http.StatusForbidden)
}

func TestExamOrganizationRoles_Badges(t *testing.T) {
	fx := setupRoles(t)
	badges := func(as string) obj { return fx.do(t, as, http.MethodGet, "/me/badges", nil, http.StatusOK) }
	ofOrg := func(as string) obj { return badges(as)["organizations"].([]any)[0].(obj) }
	fx.ask(t, "student")
	now := time.Now()
	contest := func(key string, private bool, end time.Time, author string) {
		ct := models.Contest{Key: key, Name: key, StartTime: now.Add(-time.Hour), EndTime: end, IsVisible: true, IsOrganizationPrivate: private, FormatConfig: models.JSONField{}}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
		if private {
			require.NoError(t, db.DB.Table("judge_contest_organizations").Create(obj{"contest_id": ct.ID, "organization_id": 1}).Error)
		}
		require.NoError(t, db.DB.Table("judge_contest_authors").Create(obj{"contest_id": ct.ID, "profile_id": fx.profiles[author].ID}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestClarification{ContestID: ct.ID, Question: "?", CreateTime: now, AuthorID: fx.profiles["student"].ID}).Error)
	}
	contest("of_admin", true, now.Add(time.Hour), "publisher")
	contest("of_deputy", true, now.Add(time.Hour), "tester")
	contest("over", true, now.Add(-time.Minute), "publisher")
	contest("elsewhere", false, now.Add(time.Hour), "publisher") // who may not edit it there

	b := ofOrg("publisher")
	require.EqualValues(t, 1, b["requests"])
	require.EqualValues(t, 2, b["questions"])
	require.EqualValues(t, 3, badges("publisher")["total"], "each question once, also for its author")
	require.Empty(t, badges("publisher")["contests"])
	b = ofOrg("tester")
	require.EqualValues(t, 1, b["requests"])
	require.EqualValues(t, 0, b["questions"])
	require.Equal(t, []any{obj{"key": "of_deputy", "name": "of_deputy", "questions": 1.0}}, badges("tester")["contests"])
	for _, as := range []string{"member", "student"} {
		require.EqualValues(t, 0, badges(as)["total"], as)
		require.Empty(t, badges(as)["organizations"])
	}
	waiting := func(as string) int {
		n := 0
		for _, g := range fx.do(t, as, http.MethodGet, "/organization/1/overview", nil, http.StatusOK)["waiting"].([]any) {
			n += int(g.(obj)["count"].(float64))
		}
		return n
	}
	require.Equal(t, 3, waiting("publisher"), "the list behind the badge")
	require.Equal(t, 2, waiting("tester"))

	// Answers to a suggestion are for its author, until they look at it.
	id := fx.suggest(t, "student", problemSuggestion("A", nil))
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"action": "changes", "version": 1, "comment": "Thêm ví dụ"}, http.StatusOK)
	require.EqualValues(t, 1, badges("student")["suggestions"])
	require.EqualValues(t, 3, badges("publisher")["total"])
	unseen := func() any {
		return fx.do(t, "student", http.MethodGet, "/suggestions", nil, http.StatusOK)["data"].([]any)[0].(obj)["unseen"]
	}
	require.Equal(t, true, unseen(), "the list marks what the badge counts")
	fx.do(t, "staff", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)
	require.EqualValues(t, 1, badges("student")["suggestions"], "a reviewer looking at it changes nothing")
	fx.do(t, "student", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)
	require.EqualValues(t, 0, badges("student")["total"])
	require.Nil(t, unseen())
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "moi", "name": "A", "points": 1, "group_id": 1}, http.StatusOK)
	require.EqualValues(t, 1, badges("student")["suggestions"])
	require.Equal(t, true, unseen())
	require.NoError(t, db.DB.Create(&models.Notification{UserID: fx.users["student"].ID, Type: "suggestion", Title: "@suggestedProblem", Link: "/admin/suggestions/1"}).Error)
	require.EqualValues(t, 1, badges("student")["suggestions"], "not what staff should review")
	fx.do(t, "student", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)
	require.EqualValues(t, 0, badges("student")["suggestions"], "also when its notification leads to the problem")

	// The decision on the right to create problems is for all administrators.
	fx.role(t, "member", models.OrgRoleAdmin)
	id = fx.suggest(t, "publisher", rightRequest(1))
	fx.do(t, "admin", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"action": "decline", "version": 1, "comment": "chưa đủ"}, http.StatusOK)
	for _, as := range []string{"publisher", "member"} {
		require.EqualValues(t, 1, ofOrg(as)["decisions"], as)
		require.EqualValues(t, 0, badges(as)["suggestions"], as)
	}
	require.EqualValues(t, 0, ofOrg("tester")["decisions"])
	fx.do(t, "publisher", http.MethodGet, "/organization/1/overview", nil, http.StatusOK)
	require.EqualValues(t, 0, ofOrg("publisher")["decisions"])
	require.EqualValues(t, 1, ofOrg("member")["decisions"], "each administrator sees it for themselves")
}

// Dissolving puts everything out of reach, restoring brings back exactly that, and
// erasing leaves alone what is not the organization's.
func TestExamOrganizationRoles_Dissolve(t *testing.T) {
	fx := setupRoles(t)
	other := models.Organization{Name: "Khác", Slug: "khac", ShortName: "khac"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	require.NoError(t, getBlogPost(t, fx.profiles["member"].ID))
	now := time.Now()
	require.NoError(t, db.DB.Exec("DELETE FROM judge_rating").Error) // the fixture has one for the contest with id 1
	contests := map[string]uint{}
	for _, key := range []string{"mine", "rated", "shared", "public"} {
		ct := models.Contest{Key: key, Name: key, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour), IsVisible: true, IsRated: key == "rated",
			IsOrganizationPrivate: key != "public", FormatConfig: models.JSONField{}}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
		contests[key] = ct.ID
		require.NoError(t, db.DB.Table("judge_contest_organizations").Create(obj{"contest_id": ct.ID, "organization_id": 1}).Error)
		require.NoError(t, db.DB.Table("judge_contest_authors").Create(obj{"contest_id": ct.ID, "profile_id": fx.profiles["member"].ID}).Error)
	}
	require.NoError(t, db.DB.Table("judge_contest_organizations").Create(obj{"contest_id": contests["shared"], "organization_id": other.ID}).Error)
	// The contest has a problem of the organization and a public one, both with an
	// accepted submission.
	run := models.ContestParticipation{ContestID: contests["mine"], UserID: fx.profiles["member"].ID, RealStart: now, FormatData: models.JSONField{}}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&run).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["member"].ID).Update("current_contest_id", run.ID).Error)
	for _, code := range []string{"org", "a1"} {
		cp := models.ContestProblem{ContestID: contests["mine"], ProblemID: fx.problems[code].ID, Points: 1}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&cp).Error)
		fx.submit(t, "member", code, "AC", 100, false)
		var sub models.Submission
		require.NoError(t, db.DB.Order("id DESC").First(&sub).Error)
		require.NoError(t, db.DB.Model(&sub).Update("contest_object_id", contests["mine"]).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: sub.ID, ProblemID: cp.ID, ParticipationID: run.ID}).Error)
	}
	// A result that the contest still holds back is erased with it.
	fx.submit(t, "member", "a1", "AC", 100, false)
	var held models.Submission
	require.NoError(t, db.DB.Order("id DESC").First(&held).Error)
	require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: held.ID, ParticipationID: run.ID, Judged: true}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.SubmissionTestCase{SubmissionID: held.ID, Case: 1}).Error)
	count := func(model any, where string, args ...any) int64 {
		t.Helper()
		var n int64
		require.NoError(t, db.DB.Model(model).Where(where, args...).Count(&n).Error)
		return n
	}
	open := func() []int64 {
		return []int64{count(&models.Problem{}, "code = 'org' AND is_public = ?", true), count(&models.Contest{}, "is_visible = ?", true), count(&models.BlogPost{}, "visible = ?", true)}
	}

	loss := fx.do(t, "publisher", http.MethodGet, "/organization/1/dissolve", nil, http.StatusOK)
	require.EqualValues(t, 1, loss["problems"])
	require.EqualValues(t, 2, loss["contests"], "not the shared one, nor the public one")
	require.EqualValues(t, 3, loss["members"])
	require.EqualValues(t, 2, loss["running"])
	require.Equal(t, true, loss["last_admin"])
	require.Equal(t, "wrong_name", fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "org"}, http.StatusBadRequest)["code"])
	require.Equal(t, []int64{1, 4, 1}, open())
	fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "Org"}, http.StatusOK)

	require.Equal(t, []int64{0, 2, 0}, open())
	for _, as := range []string{"publisher", "tester", "member", "student"} {
		fx.do(t, as, http.MethodGet, "/organization/1", nil, http.StatusNotFound)
		require.Equal(t, "", fx.roleOf(t, as))
	}
	require.Zero(t, count(&models.Profile{}, "current_contest_id IS NOT NULL"), "the contest ended for everyone")
	fx.do(t, "student", http.MethodPost, "/organization/1/request", obj{"reason": "x"}, http.StatusNotFound)
	fx.do(t, "member", http.MethodPost, "/blogs", orgPost("x"), http.StatusBadRequest)
	require.Contains(t, fx.notified(t, "member"), "@organizationDissolved")
	fx.do(t, "publisher", http.MethodGet, "/admin/organizations/dissolved", nil, http.StatusForbidden)
	fx.do(t, "publisher", http.MethodPost, "/admin/organization/1/restore", nil, http.StatusForbidden)
	require.Len(t, fx.do(t, "admin", http.MethodGet, "/admin/organizations/dissolved", nil, http.StatusOK)["data"], 1)
	require.NoError(t, organization.EraseDue(db.DB, now.Add(29*24*time.Hour)))
	require.EqualValues(t, 1, count(&models.OrganizationDissolution{}, "1 = 1"), "not before its time")

	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("id = ?", fx.users["member"].ID).Updates(map[string]any{"is_active": false, "username": auth.DeletedUsername(fx.users["member"].ID)}).Error)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("id = ?", fx.users["tester"].ID).Update("is_active", false).Error)
	require.Equal(t, false, fx.do(t, "admin", http.MethodPost, "/admin/organization/1/restore", nil, http.StatusOK)["without_admin"])
	require.Equal(t, []int64{1, 4, 1}, open())
	require.Equal(t, []string{"admin", "deputy", ""}, []string{fx.roleOf(t, "publisher"), fx.roleOf(t, "tester"), fx.roleOf(t, "member")}, "a banned person comes back, a closed account does not")
	var authors int64
	require.NoError(t, db.DB.Table("judge_contest_authors").Count(&authors).Error)
	require.EqualValues(t, 4, authors)
	fx.do(t, "admin", http.MethodPost, "/admin/organization/1/restore", nil, http.StatusNotFound)

	fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "Org"}, http.StatusOK)
	require.NoError(t, organization.EraseDue(db.DB, now.Add(31*24*time.Hour)))
	require.Zero(t, count(&models.Organization{}, "id = 1"))
	require.Zero(t, count(&models.OrganizationDissolution{}, "1 = 1"))
	require.Zero(t, count(&models.Problem{}, "code = 'org'"))
	require.EqualValues(t, 1, count(&models.Problem{}, "code = 'a1'"))
	var left []string
	require.NoError(t, db.DB.Model(&models.Contest{}).Order("`key`").Pluck("key", &left).Error)
	require.Equal(t, []string{"public", "rated", "shared"}, left)
	var subs []models.Submission
	require.NoError(t, db.DB.Find(&subs).Error)
	require.Len(t, subs, 1, "the one to the public problem stays")
	require.NotEqual(t, held.ID, subs[0].ID)
	require.Zero(t, count(&models.ExamHeldSubmission{}, "1 = 1"))
	require.Zero(t, count(&models.SubmissionTestCase{}, "submission_id = ?", held.ID))
	require.Nil(t, subs[0].ContestObjectID)
	require.NoError(t, organization.EraseDue(db.DB, now.Add(32*24*time.Hour)))
	entries, _, err := auditlog.Default.List(auditlog.Filters{Resource: "Organization"}, 1, 50)
	require.NoError(t, err)
	actions := []string{}
	for _, e := range entries {
		actions = append(actions, e.Action)
	}
	require.Equal(t, []string{"ERASE", "DISSOLVE", "RESTORE", "DISSOLVE"}, actions)
}

// Two last administrators who go at the same moment: the second is refused, also when
// its transaction began before the first had left. It needs two connections.
func TestExamOrganizationRoles_LastAdminsAtOnce(t *testing.T) {
	if os.Getenv("EXAM_TEST_DSN") == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	fx := setupRoles(t)
	fx.role(t, "member", models.OrgRoleAdmin)
	require.NoError(t, db.DB.Transaction(func(tx *gorm.DB) error {
		var p models.Profile
		require.NoError(t, tx.First(&p, fx.profiles["member"].ID).Error) // the transaction sees the state of now
		fx.do(t, "publisher", http.MethodPost, "/organization/1/leave", nil, http.StatusOK)
		stuck, err := organization.DropRoles(tx, p.ID)
		require.NoError(t, err)
		require.Len(t, stuck, 1)
		return nil
	}))
}

// Staff may not take the last administrator away either, and then nothing else changes.
func TestExamOrganizationRoles_StaffKeepOneAdmin(t *testing.T) {
	fx := setupRoles(t)
	id, first := fx.profiles["publisher"].ID, "Neu"
	err := user.NewUserService().UpdateUser(user.UpdateUserRequest{UserID: id, FirstName: &first, RemoveOrganizationAdmin: []uint{1}})
	require.ErrorIs(t, err, models.ErrLastAdmin)
	require.Equal(t, models.OrgRoleAdmin, fx.roleOf(t, "publisher"))
	var u models.AuthUser
	require.NoError(t, db.DB.First(&u, fx.users["publisher"].ID).Error)
	require.NotEqual(t, first, u.FirstName)
}
