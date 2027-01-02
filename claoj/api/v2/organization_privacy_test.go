package v2

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/api/v2/contest"
	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// setupPrivacy has organization 1 with the public problem a1 (solved by the outsider
// "student"), the public problem a2 that it shares, the public contests "over" and
// "shared", and a post with a comment. "publisher" administers it, "tester" is deputy,
// "member" a member; "admin" is site staff.
func setupPrivacy(t *testing.T) suggestionFixture {
	t.Helper()
	fx := setupRoles(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ProfileAvatar{}, &models.UserStreak{}, &models.Achievement{}, &models.UserAchievement{}))
	// Its texts are nowhere else, so that a search in an answer proves something.
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Updates(map[string]any{
		"name": "Nhóm Kín", "slug": "nhom-kin", "short_name": "NKIN", "about": "Lớp của cô Hoa", "logo_override_image": "/media/nkin.png", "is_unlisted": false}).Error)
	other := models.Organization{Name: "Khác", Slug: "khac", ShortName: "K", CreationDate: time.Now()}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	link := func(item string, id uint, orgs ...uint) {
		for _, org := range orgs {
			require.NoError(t, db.DB.Table("judge_"+item+"_organizations").Create(map[string]any{item + "_id": id, "organization_id": org}).Error)
		}
	}
	link("problem", fx.problems["a1"].ID, 1)
	link("problem", fx.problems["a2"].ID, 1, other.ID)
	link("problem", fx.problems["hid"].ID, 1)
	link("contest", fx.contest(t, "over", -48*time.Hour, -24*time.Hour), 1)
	link("contest", fx.contest(t, "shared", -48*time.Hour, -24*time.Hour), 1, other.ID)
	fx.do(t, "publisher", http.MethodPost, "/blogs", orgPost("Bài kín"), http.StatusCreated)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Comment{AuthorID: fx.profiles["member"].ID, Page: "b:1", Body: "lời nhắn kín", Time: time.Now()}).Error)
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Update("member_count", 3).Error)

	r := fx.router
	r.GET("/organization/:id/privacy", OrganizationPrivacy)
	r.PATCH("/organization/:id/privacy", OrganizationPrivacyUpdate)
	r.GET("/organization/:id/submissions", OrganizationSubmissionList)
	r.GET("/organizations", OrganizationList)
	r.GET("/users", UserList)
	r.GET("/user/:user", UserDetail)
	r.GET("/user/:user/pp-breakdown", UserPPBreakdown)
	r.GET("/problems", ProblemList)
	r.GET("/problem/:code", ProblemDetail)
	r.GET("/contests", contest.ContestList)
	r.GET("/contest/:key", contest.ContestDetail)
	r.GET("/contest/:key/ranking", ContestRanking)
	r.GET("/submissions", SubmissionList)
	r.GET("/comments", CommentList)
	r.GET("/stats/overall", OverallStats)
	r.GET("/sitemap", SitemapOrganizations)
	r.GET("/admin/organization/:id", AdminOrganizationDetail)
	return fx
}

// contest creates a visible contest that starts and ends so long from now.
func (fx suggestionFixture) contest(t *testing.T, key string, start, end time.Duration) uint {
	t.Helper()
	now := time.Now()
	c := models.Contest{Key: key, Name: "Kỳ thi " + key, StartTime: now.Add(start), EndTime: now.Add(end), IsVisible: true, FormatName: "default", ScoreboardVisibility: "V"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
	return c.ID
}

func (fx suggestionFixture) privacy(t *testing.T, as string, change obj, status int) map[string]any {
	t.Helper()
	return fx.do(t, as, http.MethodPatch, "/organization/1/privacy", change, status)
}

// makePrivate confirms what the page shows.
func (fx suggestionFixture) makePrivate(t *testing.T) {
	t.Helper()
	state := fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)
	out := fx.privacy(t, "publisher", obj{"is_private": true, "confirm": state["closing"].(obj)["confirm"]}, http.StatusOK)
	require.Equal(t, true, out["is_private"])
}

func (fx suggestionFixture) invite(t *testing.T, name string) {
	t.Helper()
	out := fx.do(t, "publisher", http.MethodPost, "/organization/1/invitations", obj{"usernames": []string{name}}, http.StatusOK)
	require.Equal(t, []any{name}, out["invited"])
}

func get(fx suggestionFixture, as, path string) (int, string) {
	w := doRequestAs(fx, as, http.MethodGet, path, "")
	return w.Code, w.Body.String()
}

// Every place where an organization is named, for each kind of viewer (FR-002 to FR-004).
func TestExamOrganizationPrivacy_Places(t *testing.T) {
	fx := setupPrivacy(t)
	fx.submit(t, "member", "a1", "AC", 1, false)
	run := models.ContestParticipation{ContestID: contestID(t, "shared"), UserID: fx.profiles["member"].ID, RealStart: time.Now().Add(-47 * time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&run).Error)
	places := []string{"/organizations", "/organizations?search=Nh%C3%B3m", "/users", "/users?search=member", "/user/member", "/problems", "/problems?search=a1", "/problem/a1", "/problem/a2", "/problem/org",
		"/contests", "/contest/over", "/contest/shared", "/contest/shared/ranking", "/submissions?organization=1", "/comments", "/comments?page=b:1", "/blogs", "/blogs?organization=1", "/blog/1", "/sitemap",
		"/organization/1", "/organization/1/problems", "/organization/1/contests", "/organization/1/submissions", "/organization/1/requests", "/organization/1/privacy"}
	secrets := []string{"Nhóm Kín", "nhom-kin", "NKIN", "cô Hoa", "nkin.png", "Bài kín", "lời nhắn kín", "Kỳ thi over", "Problem a1"}
	tells := func(as string) (found []string) {
		for _, path := range places {
			_, body := get(fx, as, path)
			for _, s := range secrets {
				if strings.Contains(body, s) {
					found = append(found, path+" "+s)
				}
			}
		}
		return found
	}
	organizations := func() float64 {
		return fx.do(t, "", http.MethodGet, "/stats/overall", nil, http.StatusOK)["total_organizations"].(float64)
	}
	require.NotEmpty(t, tells(""), "the search finds something while it is not private")
	numbers := organizations()
	fx.makePrivate(t)
	require.Equal(t, numbers-1, organizations())

	for _, as := range []string{"", "student", "editor"} {
		require.Empty(t, tells(as), "as %q", as)
		// The same answer as for one that does not exist, whatever is asked.
		for _, path := range []string{"", "/problems", "/contests", "/submissions", "/requests", "/privacy", "/invitations", "/posting", "/dissolve", "/overview"} {
			code, body := get(fx, as, "/organization/1"+path)
			unknown, text := get(fx, as, "/organization/999"+path)
			require.Equal(t, unknown, code, "%s as %q", path, as)
			require.Equal(t, text, body, "%s as %q", path, as)
		}
		code, body := get(fx, as, "/submissions?organization=1")
		_, text := get(fx, as, "/submissions?organization=999")
		require.Equal(t, http.StatusOK, code)
		require.JSONEq(t, text, body)
	}
	for _, tc := range []struct {
		method, path string
		body         obj
	}{
		{http.MethodPost, "/join", nil}, {http.MethodPost, "/leave", nil}, {http.MethodPost, "/request", obj{"reason": "x"}}, {http.MethodDelete, "/request", nil},
		{http.MethodPost, "/invitation", obj{"accept": true}}, {http.MethodPost, "/kick", obj{"username": "member"}}, {http.MethodPost, "/invitations", obj{"usernames": []string{"staff"}}},
		{http.MethodPatch, "", obj{"about": "x"}}, {http.MethodPut, "/role", obj{"username": "member", "role": "admin"}}, {http.MethodPatch, "/posting", obj{"members_post": true}},
		{http.MethodPatch, "/privacy", obj{"is_private": false}}, {http.MethodPost, "/dissolve", obj{"name": "Nhóm Kín"}}, {http.MethodPost, "/problems", obj{"code": "x", "name": "x"}},
		{http.MethodPost, "/contests", orgContest("x")}, {http.MethodPost, "/blog-posts", orgPost("x")},
	} {
		raw := ""
		if tc.body != nil {
			raw = toJSON(t, tc.body)
		}
		known, unknown := doRequestAs(fx, "student", tc.method, "/organization/1"+tc.path, raw), doRequestAs(fx, "student", tc.method, "/organization/999"+tc.path, raw)
		require.GreaterOrEqual(t, known.Code, 400, tc.path)
		require.Equal(t, unknown.Code, known.Code, "%s %s", tc.method, tc.path)
		require.Equal(t, unknown.Body.String(), known.Body.String(), "%s %s", tc.method, tc.path)
	}
	fx.do(t, "student", http.MethodPost, "/blogs", orgPost("x"), http.StatusBadRequest)
	right := obj{"kind": "org_problems", "content": obj{"right": obj{"organization_id": 1, "reason": strings.Repeat("Cần tạo bài. ", 5)}}, "contacts": []obj{{"type": "email", "value": "a@example.com"}}}
	fx.do(t, "student", http.MethodPost, "/suggestions", right, http.StatusNotFound)

	for _, as := range []string{"member", "tester", "publisher"} {
		found := strings.Join(tells(as), "\n")
		for _, want := range []string{"/organization/1 Nhóm Kín", "/organization/1/problems Problem a1", "/organization/1/contests Kỳ thi over", "/blog/1 Nhóm Kín", "/comments?page=b:1 lời nhắn kín", "/problem/a1 Problem a1", "/contest/over Kỳ thi over"} {
			require.Contains(t, found, want, as)
		}
	}
	require.Contains(t, tells("admin"), "/organization/1 Nhóm Kín", "site staff")
	require.Equal(t, true, fx.do(t, "member", http.MethodGet, "/organization/1", nil, http.StatusOK)["is_private"])
}

// The comments on a post are for who can open the post, private or not.
func TestExamOrganizationPrivacy_CommentsOnPosts(t *testing.T) {
	fx := setupPrivacy(t)
	// v1 can have administrators who are not members.
	require.NoError(t, db.DB.Exec("DELETE FROM judge_profile_organizations WHERE profile_id = ?", fx.profiles["publisher"].ID).Error)
	for as, sees := range map[string]bool{"publisher": true, "tester": true, "member": true, "admin": true, "student": false, "": false} {
		_, post := get(fx, as, "/blog/1")
		_, comments := get(fx, as, "/comments?page=b:1")
		require.Equal(t, sees, strings.Contains(post, "Bài kín"), "post as %q", as)
		require.Equal(t, sees, strings.Contains(comments, "lời nhắn kín"), "comments as %q", as)
	}
}

func contestID(t *testing.T, key string) (id uint) {
	t.Helper()
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("`key` = ?", key).Pluck("id", &id).Error)
	return id
}

func TestExamOrganizationPrivacy_Invited(t *testing.T) {
	fx := setupPrivacy(t)
	asked := fx.ask(t, "editor")
	fx.makePrivate(t)
	fx.invite(t, "student")
	out := fx.do(t, "student", http.MethodGet, "/organization/1", nil, http.StatusOK)
	require.Equal(t, "Nhóm Kín", out["name"])
	require.Equal(t, "Lớp của cô Hoa", out["about"])
	require.EqualValues(t, 3, out["member_count"])
	require.Equal(t, true, out["viewer_introduction"])
	require.Equal(t, "waiting", out["viewer_invitation"].(obj)["state"])
	require.Empty(t, out["members"])
	require.Empty(t, out["admins"])
	for _, path := range []string{"/organization/1/problems", "/organization/1/contests", "/organization/1/submissions", "/organization/1/privacy", "/blog/1", "/problem/a1"} {
		code, _ := get(fx, "student", path)
		require.Equal(t, http.StatusNotFound, code, path)
	}
	fx.do(t, "student", http.MethodPost, "/organization/1/invitation", obj{"accept": false}, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/organization/1", nil, http.StatusNotFound)

	// An invitation that has run out.
	fx.invite(t, "staff")
	fx.do(t, "staff", http.MethodGet, "/organization/1", nil, http.StatusOK)
	require.NoError(t, db.DB.Model(&models.OrganizationInvitation{}).Where("profile_id = ?", fx.profiles["staff"].ID).Update("expires_at", time.Now().Add(-time.Minute)).Error)
	fx.do(t, "staff", http.MethodGet, "/organization/1", nil, http.StatusNotFound)
	fx.do(t, "staff", http.MethodPost, "/organization/1/invitation", obj{"accept": true}, http.StatusNotFound)

	// A request from before: named, but leading nowhere, and still the sender's to withdraw.
	mine := fx.pending(t, "editor")["join_requests"]
	require.Len(t, mine, 1)
	require.Equal(t, false, mine[0].(obj)["organization"].(obj)["reachable"])
	require.Equal(t, "Nhóm Kín", mine[0].(obj)["organization"].(obj)["name"])
	handle := func(id uint, as string) string {
		w := doRequestAs(fx, as, http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", id), `{"action":"approve"}`)
		return fmt.Sprint(w.Code, w.Body.String())
	}
	require.Equal(t, handle(999, "student"), handle(asked, "student"))
	fx.do(t, "editor", http.MethodDelete, "/organization/1/request", nil, http.StatusOK)
	fx.do(t, "editor", http.MethodDelete, "/organization/1/request", nil, http.StatusNotFound)

	// Accepting, and losing it again, count at once.
	fx.invite(t, "editor")
	fx.do(t, "editor", http.MethodPost, "/organization/1/invitation", obj{"accept": true}, http.StatusOK)
	fx.do(t, "editor", http.MethodGet, "/problem/a1", nil, http.StatusOK)
	fx.do(t, "publisher", http.MethodPost, "/organization/1/kick", obj{"username": "editor"}, http.StatusOK)
	for _, path := range []string{"/organization/1", "/problem/a1", "/contest/over", "/blog/1"} {
		fx.do(t, "editor", http.MethodGet, path, nil, http.StatusNotFound)
	}
}

func TestExamOrganizationPrivacy_Rights(t *testing.T) {
	fx := setupPrivacy(t)
	for _, as := range []string{"tester", "member", "student"} {
		require.Equal(t, "not_admin", fx.do(t, as, http.MethodGet, "/organization/1/privacy", nil, http.StatusForbidden)["code"])
		require.Equal(t, "not_admin", fx.privacy(t, as, obj{"is_private": true}, http.StatusForbidden)["code"])
		fx.privacy(t, as, obj{"requests_paused": true}, http.StatusForbidden)
	}
	fx.makePrivate(t)
	require.Equal(t, true, fx.do(t, "admin", http.MethodGet, "/admin/organization/1", nil, http.StatusOK)["is_private"])
	fx.privacy(t, "admin", obj{"is_private": false}, http.StatusOK)
	fx.privacy(t, "publisher", obj{"requests_paused": true}, http.StatusOK)
	fx.privacy(t, "publisher", obj{"requests_paused": true}, http.StatusOK) // no change, no entry
	entries, _, err := auditlog.Default.List(auditlog.Filters{Resource: "Organization"}, 1, 50)
	require.NoError(t, err)
	log := []string{}
	for _, e := range entries {
		log = append(log, e.Username+" "+e.Action+" "+e.Details)
	}
	require.Equal(t, []string{`publisher SETTINGS {"requests_paused":true}`, `admin SETTINGS {"is_private":false}`, `publisher SETTINGS {"is_private":true}`}, log)
}

// Turning it on needs the list as it is; turning it off leaves everything as it was.
func TestExamOrganizationPrivacy_CloseAndOpen(t *testing.T) {
	fx := setupPrivacy(t)
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Updates(map[string]any{"is_open": true, "is_unlisted": false}).Error)
	fx.do(t, "publisher", http.MethodPatch, "/organization/1/posting", obj{"members_post": true}, http.StatusOK)
	public := func() (codes, keys []string) {
		t.Helper()
		require.NoError(t, db.DB.Model(&models.Problem{}).Where("is_public = ? AND is_organization_private = ?", true, false).Order("code").Pluck("code", &codes).Error)
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("is_visible = ? AND is_organization_private = ?", true, false).Order("`key`").Pluck("key", &keys).Error)
		return codes, keys
	}
	codes, keys := public()
	state := fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)
	require.Equal(t, []any{obj{"code": "a1", "name": "Problem a1"}}, state["closing"].(obj)["problems"])
	require.Equal(t, []any{obj{"key": "over", "name": "Kỳ thi over"}}, state["closing"].(obj)["contests"])

	// Without the confirmation, or with that of another list, nothing changes.
	refused := fx.privacy(t, "publisher", obj{"is_private": true, "requests_paused": true}, http.StatusConflict)
	require.Equal(t, "confirm", refused["code"])
	require.Equal(t, state["closing"], refused["state"].(obj)["closing"])
	require.NoError(t, db.DB.Table("judge_problem_organizations").Create(map[string]any{"problem_id": fx.problems["a3"].ID, "organization_id": 1}).Error)
	refused = fx.privacy(t, "publisher", obj{"is_private": true, "confirm": state["closing"].(obj)["confirm"]}, http.StatusConflict)
	require.Len(t, refused["state"].(obj)["closing"].(obj)["problems"], 2)
	require.Equal(t, false, fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)["requests_paused"])
	after, _ := public()
	require.Equal(t, codes, after)

	// A virtual run of somebody outside does not hold it up, but ends.
	run := models.ContestParticipation{ContestID: contestID(t, "over"), UserID: fx.profiles["student"].ID, RealStart: time.Now(), Virtual: 1}
	theirs := models.ContestParticipation{ContestID: contestID(t, "over"), UserID: fx.profiles["member"].ID, RealStart: time.Now(), Virtual: 1}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&run).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&theirs).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", run.UserID).Update("current_contest_id", run.ID).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", theirs.UserID).Update("current_contest_id", theirs.ID).Error)
	require.EqualValues(t, 1, fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)["closing"].(obj)["virtual_runs"])
	fx.makePrivate(t)
	var inside []uint
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("current_contest_id IS NOT NULL").Pluck("id", &inside).Error)
	require.Equal(t, []uint{theirs.UserID}, inside)
	closedCodes, closedKeys := public()
	require.NotContains(t, closedCodes, "a1")
	require.Contains(t, closedCodes, "a2", "another organization has it too")
	require.Equal(t, []string{"shared"}, closedKeys)

	// What follows from it is locked, its own values are remembered.
	state = fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)
	require.Equal(t, []any{true, false, false}, []any{state["is_open"], state["is_unlisted"], state["requests_paused"]})
	require.Equal(t, obj{"problems": 2.0, "contests": 1.0}, state["reopening"])
	require.Equal(t, "organization_private", fx.privacy(t, "publisher", obj{"requests_paused": true}, http.StatusConflict)["code"])
	for _, change := range []obj{{"is_open": true}, {"is_unlisted": false}} {
		require.Equal(t, "organization_private", fx.do(t, "publisher", http.MethodPatch, "/organization/1", change, http.StatusConflict)["code"])
		require.Equal(t, "organization_private", fx.do(t, "admin", http.MethodPatch, "/admin/organization/1", change, http.StatusConflict)["code"])
	}
	fx.do(t, "publisher", http.MethodPatch, "/organization/1", obj{"about": "mới", "is_open": false, "is_unlisted": true}, http.StatusOK)

	fx.privacy(t, "publisher", obj{"is_private": false}, http.StatusOK)
	codesNow, keysNow := public()
	require.Equal(t, codes, codesNow)
	require.Equal(t, keys, keysNow)
	var org models.Organization
	require.NoError(t, db.DB.First(&org, 1).Error)
	require.True(t, org.IsOpen)
	require.False(t, org.IsUnlisted)
	s, err := models.OrganizationSettingOf(db.DB, 1)
	require.NoError(t, err)
	require.Equal(t, models.OrganizationSetting{OrganizationID: 1, MembersPost: true}, s, "who may post stays as it was")
	var notes int64
	require.NoError(t, db.DB.Model(&models.OrganizationClosed{}).Count(&notes).Error)
	require.Zero(t, notes)
}

// FR-018: nothing becomes public meanwhile, and what somebody decided anew stays so.
func TestExamOrganizationPrivacy_StaysPrivate(t *testing.T) {
	fx := setupPrivacy(t)
	require.NoError(t, db.DB.Table("judge_contest_authors").Create(map[string]any{"contest_id": contestID(t, "over"), "profile_id": fx.profiles["publisher"].ID}).Error)
	fx.makePrivate(t)
	for _, tc := range []struct {
		path string
		body obj
	}{
		{"/admin/problem/a1", obj{"is_organization_private": false}},
		{"/admin/problem/a1", obj{"is_organization_private": false, "organization_ids": []uint{}}},
		{"/admin/problem/hid", obj{"is_public": true}},
		{"/admin/contest/over", obj{"is_organization_private": false}},
	} {
		require.Equal(t, "organization_private", fx.do(t, "admin", http.MethodPatch, tc.path, tc.body, http.StatusConflict)["code"], "%s %v", tc.path, tc.body)
	}
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/a1", obj{"name": "Tên mới"}, http.StatusOK)
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/a2", obj{"is_public": false}, http.StatusOK)
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/a2", obj{"is_public": true, "description": "x", "allowed_lang_ids": []uint{1}}, http.StatusOK) // not its alone
	fx.do(t, "admin", http.MethodPatch, "/admin/contest/over", obj{"is_visible": false}, http.StatusOK)
	fx.do(t, "admin", http.MethodPatch, "/admin/contest/over", obj{"is_visible": true}, http.StatusOK)
	require.Equal(t, obj{"problems": 1.0, "contests": 0.0}, fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)["reopening"])

	fx.privacy(t, "publisher", obj{"is_private": false}, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/problem/a1", nil, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/contest/over", nil, http.StatusNotFound)
	fx.do(t, "admin", http.MethodPatch, "/admin/contest/over", obj{"is_organization_private": false}, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/contest/over", nil, http.StatusOK)
	var notes int64
	require.NoError(t, db.DB.Model(&models.OrganizationClosed{}).Count(&notes).Error)
	require.Zero(t, notes, "both are public again")
}

// FR-019.
func TestExamOrganizationPrivacy_ContestsHoldItUp(t *testing.T) {
	fx := setupPrivacy(t)
	add := func(key string, start, end time.Duration, register ...string) uint {
		id := fx.contest(t, key, start, end)
		require.NoError(t, db.DB.Table("judge_contest_organizations").Create(map[string]any{"contest_id": id, "organization_id": 1}).Error)
		for _, name := range register {
			require.NoError(t, db.DB.Create(&models.ContestRegistration{ContestID: id, ProfileID: fx.profiles[name].ID, CreatedAt: time.Now()}).Error)
		}
		return id
	}
	running := add("running", -time.Hour, time.Hour)
	coming := add("coming", time.Hour, 2*time.Hour, "member", "student")
	add("quiet", time.Hour, 2*time.Hour, "member")
	private := add("private", -time.Hour, time.Hour)
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", private).Update("is_organization_private", true).Error)
	try := func() []string {
		t.Helper()
		state := fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)
		w := doRequestAs(fx, "publisher", http.MethodPatch, "/organization/1/privacy", toJSON(t, obj{"is_private": true, "confirm": state["closing"].(obj)["confirm"]}))
		if w.Code == http.StatusOK {
			return nil
		}
		require.Contains(t, w.Body.String(), `"code":"contest_running"`)
		names := []string{}
		for _, b := range state["blocked"].([]any) {
			names = append(names, fmt.Sprint(b.(obj)["key"], " ", b.(obj)["running"]))
		}
		return names
	}
	require.Equal(t, []string{"running true", "coming false"}, try())
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", running).Update("end_time", time.Now().Add(-time.Second)).Error)
	require.Equal(t, []string{"coming false"}, try())
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", coming).Update("is_visible", false).Error) // cancelled
	require.Nil(t, try())
	fx.do(t, "student", http.MethodGet, "/contest/quiet", nil, http.StatusNotFound)
	fx.do(t, "member", http.MethodGet, "/contest/quiet", nil, http.StatusOK)
}

func TestExamOrganizationPrivacy_PointsStay(t *testing.T) {
	fx := setupPrivacy(t)
	solve := func(as string, at time.Time) {
		t.Helper()
		fx.submit(t, as, "a1", "AC", 100, false)
		require.NoError(t, db.DB.Model(&models.Submission{}).Where("user_id = ?", fx.profiles[as].ID).Updates(map[string]any{"points": 1.0, "date": at}).Error)
	}
	solve("student", time.Now().Add(-time.Hour))
	points := func(name string) *scoring.PPResult {
		t.Helper()
		res, err := scoring.CalculatePP(db.DB, fx.profiles[name].ID)
		require.NoError(t, err)
		return res
	}
	before := points("student")
	require.NotZero(t, before.TotalPoints)
	fx.makePrivate(t)
	require.Equal(t, before, points("student"))
	for as, name := range map[string]string{"": "", "student": "", "member": "Problem a1"} {
		problems := fx.do(t, as, http.MethodGet, "/user/student/pp-breakdown", nil, http.StatusOK)["problems"].([]any)
		require.Len(t, problems, 1)
		require.Equal(t, name, problems[0].(obj)["name"], "as %q", as)
	}
	// Later submissions count as little as for any problem of an organization.
	solve("member", time.Now().Add(time.Minute))
	require.Zero(t, points("member").TotalPoints)

	// Hidden for a while, to correct its tests: the setting does not open it any more, the points stay.
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/a1", obj{"is_public": false}, http.StatusOK)
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/a1", obj{"is_public": true, "description": "x", "allowed_lang_ids": []uint{1}}, http.StatusOK)
	require.Equal(t, before, points("student"))
	fx.privacy(t, "publisher", obj{"is_private": false}, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/problem/a1", nil, http.StatusNotFound)
	require.Equal(t, before, points("student"))
	fx.makePrivate(t)

	// Dissolved and erased: the problem stays with the points that rest on it.
	fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "Nhóm Kín"}, http.StatusOK)
	require.Equal(t, before, points("student"))
	fx.do(t, "admin", http.MethodPost, "/admin/organization/1/restore", nil, http.StatusOK)
	require.Equal(t, true, fx.do(t, "publisher", http.MethodGet, "/organization/1", nil, http.StatusOK)["is_private"])
	fx.do(t, "student", http.MethodGet, "/organization/1", nil, http.StatusNotFound)
	fx.do(t, "publisher", http.MethodPost, "/organization/1/dissolve", obj{"name": "Nhóm Kín"}, http.StatusOK)
	require.NoError(t, organization.EraseDue(db.DB, time.Now().Add(31*24*time.Hour)))
	require.Equal(t, before, points("student"))
	fx.do(t, "student", http.MethodGet, "/problem/a1", nil, http.StatusNotFound)
}

// FR-007 to FR-012.
func TestExamOrganizationPrivacy_RequestsPaused(t *testing.T) {
	fx := setupPrivacy(t)
	for _, name := range []string{"student", "editor", "staff"} {
		fx.ask(t, name)
	}
	list := func(state string) (names []string, paused bool) {
		t.Helper()
		out := fx.do(t, "publisher", http.MethodGet, "/organization/1/requests?state="+state, nil, http.StatusOK)
		for _, r := range out["data"].([]any) {
			names = append(names, r.(obj)["username"].(string))
		}
		return names, out["paused"].(bool)
	}
	var ignored uint
	require.NoError(t, db.DB.Model(&models.OrganizationRequest{}).Where("user_id = ?", fx.profiles["staff"].ID).Pluck("id", &ignored).Error)
	fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", ignored), obj{"action": "ignore"}, http.StatusOK)
	waiting := func(as string) (badge, overview float64, unread int64) {
		t.Helper()
		badge = fx.do(t, as, http.MethodGet, "/me/badges", nil, http.StatusOK)["organizations"].([]any)[0].(obj)["requests"].(float64)
		overview = fx.do(t, as, http.MethodGet, "/organization/1/overview", nil, http.StatusOK)["waiting"].([]any)[0].(obj)["count"].(float64)
		require.NoError(t, db.DB.Model(&models.Notification{}).Where("user_id = ? AND title = ? AND `read` = ?", fx.users[as].ID, "@organizationJoinRequest", false).Count(&unread).Error)
		return
	}
	for _, setting := range []string{"requests_paused", "is_private"} {
		for _, as := range []string{"publisher", "tester"} {
			badge, overview, _ := waiting(as)
			require.Equal(t, []float64{2, 2}, []float64{badge, overview}, "%s as %s", setting, as)
		}
		state := fx.do(t, "publisher", http.MethodGet, "/organization/1/privacy", nil, http.StatusOK)
		require.EqualValues(t, 2, state["waiting"])
		fx.privacy(t, "publisher", obj{setting: true, "confirm": state["closing"].(obj)["confirm"]}, http.StatusOK)
		for _, as := range []string{"publisher", "tester"} {
			badge, overview, unread := waiting(as)
			require.Equal(t, []float64{0, 0, 0}, []float64{badge, overview, float64(unread)}, "%s as %s", setting, as)
		}
		names, paused := list("P")
		require.ElementsMatch(t, []string{"student", "editor"}, names)
		require.True(t, paused)
		names, _ = list("ignored")
		require.Equal(t, []string{"staff"}, names)
		require.Len(t, fx.pending(t, "student")["join_requests"], 1, "the sender sees it waiting")
		told := len(fx.notified(t, "publisher"))
		fx.privacy(t, "publisher", obj{setting: false}, http.StatusOK)
		require.Len(t, fx.notified(t, "publisher"), told, "nobody is told again")
		require.NotContains(t, fx.notified(t, "student"), "@organizationRejected")
	}

	fx.privacy(t, "publisher", obj{"requests_paused": true}, http.StatusOK)
	require.Equal(t, true, fx.do(t, "", http.MethodGet, "/organization/1", nil, http.StatusOK)["requests_paused"])
	// Withdrawing works, asking again does not, and joining an open one neither.
	fx.do(t, "student", http.MethodDelete, "/organization/1/request", nil, http.StatusOK)
	require.Equal(t, "requests_paused", fx.do(t, "student", http.MethodPost, "/organization/1/request", obj{"reason": "x"}, http.StatusConflict)["code"])
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Update("is_open", true).Error)
	require.Equal(t, "requests_paused", fx.do(t, "student", http.MethodPost, "/organization/1/join", nil, http.StatusConflict)["code"])
	require.Equal(t, "", fx.roleOf(t, "student"))
	names, _ := list("P")
	require.Equal(t, []string{"editor"}, names, "nothing was stored")
	// Invitations go on, also for who asks instead of accepting.
	require.NoError(t, db.DB.Model(&models.Organization{}).Where("id = 1").Update("is_open", false).Error)
	fx.invite(t, "student")
	require.Equal(t, true, fx.do(t, "student", http.MethodPost, "/organization/1/request", obj{"reason": "x"}, http.StatusOK)["joined"])
	// So do decisions.
	var left uint
	require.NoError(t, db.DB.Model(&models.OrganizationRequest{}).Where("user_id = ? AND state = 'P'", fx.profiles["editor"].ID).Pluck("id", &left).Error)
	fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", left), obj{"action": "approve"}, http.StatusOK)
	require.Equal(t, models.OrgRoleMember, fx.roleOf(t, "editor"))
}
