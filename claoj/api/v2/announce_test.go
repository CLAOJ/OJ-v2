package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/announce"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The names start with TestExam, so that the tests run on MariaDB too.

type announceFixture struct {
	suggestionFixture
	now time.Time
}

func setupAnnounce(t *testing.T) *announceFixture {
	t.Helper()
	fx := &announceFixture{setupRoles(t), time.Now().Truncate(time.Second)}
	require.NoError(t, db.DB.AutoMigrate(append(models.NotificationTables, &models.NotificationPreference{}, &models.ContestScoreChange{})...))
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username <> ?", "noprofile").Update("is_active", true).Error)
	r := fx.router
	r.GET("/notifications", NotificationList)
	r.GET("/notifications/unread-count", NotificationUnreadCount)
	r.POST("/notifications/read-all", NotificationMarkAllRead)
	r.DELETE("/notifications/:id", NotificationDelete)
	r.GET("/notifications/preferences", NotificationPreferencesGet)
	r.PATCH("/notifications/preferences", NotificationPreferencesUpdate)
	r.GET("/updates", SiteUpdateList)
	r.GET("/updates/:id", SiteUpdateDetail)
	r.GET("/admin/updates", auth.RequirePerm("judge.edit_all_post"), AdminSiteUpdateList)
	r.POST("/admin/updates", auth.RequirePerm("judge.edit_all_post"), AdminSiteUpdateSave)
	r.PATCH("/admin/update/:id", auth.RequirePerm("judge.edit_all_post"), AdminSiteUpdateSave)
	r.DELETE("/admin/update/:id", auth.RequirePerm("judge.edit_all_post"), AdminSiteUpdateDelete)
	return fx
}

// sweep goes on by a minute first.
func (fx *announceFixture) sweep(t *testing.T) {
	t.Helper()
	fx.now = fx.now.Add(time.Minute)
	require.NoError(t, announce.Sweep(db.DB, fx.now))
}

type told struct {
	ID          uint
	Title, Link string
	Read        bool
	Values      map[string]any
}

// inbox is what a person sees; the number of unread ones has to fit.
func (fx *announceFixture) inbox(t *testing.T, as string) []told {
	t.Helper()
	out, unread := []told{}, 0
	for _, r := range fx.do(t, as, http.MethodGet, "/notifications?page_size=100", nil, http.StatusOK)["results"].([]any) {
		row := r.(obj)
		n := told{ID: uint(row["id"].(float64)), Title: row["title"].(string), Link: row["link"].(string), Read: row["read"].(bool)}
		require.NoError(t, json.Unmarshal([]byte(row["message"].(string)), &n.Values))
		out = append(out, n)
		if !n.Read {
			unread++
		}
	}
	require.EqualValues(t, unread, fx.do(t, as, http.MethodGet, "/notifications/unread-count", nil, http.StatusOK)["unread_count"])
	return out
}

func (fx *announceFixture) titles(t *testing.T, as string) []string {
	t.Helper()
	out := []string{}
	for _, n := range fx.inbox(t, as) {
		out = append(out, n.Title)
	}
	return out
}

func (fx *announceFixture) contest(t *testing.T, key string, rated, visible bool, in time.Duration) models.Contest {
	t.Helper()
	c := models.Contest{Key: key, Name: "Kỳ thi " + key, StartTime: fx.now.Add(in), EndTime: fx.now.Add(in + 2*time.Hour), FormatName: "default"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
	require.NoError(t, db.DB.Model(&c).UpdateColumns(map[string]any{"is_rated": rated, "is_visible": visible}).Error)
	return c
}

func (fx *announceFixture) register(t *testing.T, c models.Contest, who string, at time.Time) {
	t.Helper()
	require.NoError(t, db.DB.Create(&models.ContestRegistration{ContestID: c.ID, ProfileID: fx.profiles[who].ID, CreatedAt: at}).Error)
}

func (fx *announceFixture) set(t *testing.T, as, name string, on bool) {
	t.Helper()
	fx.do(t, as, http.MethodPatch, "/notifications/preferences", obj{name: on}, http.StatusOK)
}

func link(t *testing.T, table string, row map[string]any) {
	t.Helper()
	require.NoError(t, db.DB.Table(table).Create(row).Error)
}

func TestExamAnnounce_RatedContest(t *testing.T) {
	fx := setupAnnounce(t)
	fx.contest(t, "old", true, true, time.Hour*30)
	fx.sweep(t)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"), "what was there before is not announced")

	c := fx.contest(t, "new", true, false, 48*time.Hour)
	link(t, "judge_contest_authors", map[string]any{"contest_id": c.ID, "profile_id": fx.profiles["editor"].ID})
	link(t, "judge_contest_banned_users", map[string]any{"contest_id": c.ID, "profile_id": fx.profiles["staff"].ID})
	fx.set(t, "tester", "web_on_rated_contest", false)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"))
	show := func(on bool) {
		t.Helper()
		require.NoError(t, db.DB.Model(&c).UpdateColumn("is_visible", on).Error)
		fx.sweep(t)
	}
	show(true)
	fx.sweep(t)
	for _, who := range []string{"editor", "staff", "tester"} {
		require.Empty(t, fx.titles(t, who), who)
	}
	for _, who := range []string{"student", "member", "publisher"} {
		require.Equal(t, []string{"@ratedContest"}, fx.titles(t, who), who)
	}
	n := fx.inbox(t, "student")[0]
	require.Equal(t, "/contest/new", n.Link)
	require.Equal(t, "Kỳ thi new", n.Values["name"])
	require.Equal(t, false, n.Values["registered"])
	require.Equal(t, true, n.Values["open"])
	fx.register(t, c, "student", fx.now)
	require.NoError(t, db.DB.Model(&c).UpdateColumn("name", "Tên đúng").Error)
	n = fx.inbox(t, "student")[0]
	require.Equal(t, "Tên đúng", n.Values["name"])
	require.Equal(t, true, n.Values["registered"])

	require.NoError(t, db.DB.Model(&c).UpdateColumn("is_visible", false).Error)
	require.Empty(t, fx.titles(t, "member"), "it leads nowhere")
	show(true)
	require.Equal(t, []string{"@ratedContest"}, fx.titles(t, "member"), "once")

	fx.set(t, "tester", "web_on_rated_contest", true)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "tester"), "nothing later for what happened while it was off")

	require.NoError(t, db.DB.Model(&models.Notification{}).Where("title = ?", "@ratedContest").UpdateColumn("created_at", fx.now.Add(-31*24*time.Hour)).Error)
	require.NoError(t, db.DB.Model(&models.NotificationEvent{}).Where("subject_id = ?", c.ID).UpdateColumn("done_at", fx.now.Add(-31*24*time.Hour)).Error)
	require.Empty(t, fx.titles(t, "publisher"))
	fx.sweep(t)
	var left int64
	require.NoError(t, db.DB.Model(&models.NotificationSubject{}).Where("kind = ? AND user_id = ?", models.SubjectContest, fx.users["publisher"].ID).Count(&left).Error)
	require.Zero(t, left)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "member"), "not announced again")
}

func TestExamAnnounce_ContestOfOrganization(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	other := models.Organization{Name: "Khác", Slug: "khac", ShortName: "K", CreationDate: time.Now()}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	link(t, "judge_profile_organizations", map[string]any{"profile_id": fx.profiles["member"].ID, "organization_id": other.ID})
	fx.set(t, "tester", "web_on_organization_contest", false)
	c := fx.contest(t, "cua_to_chuc", false, true, 48*time.Hour)
	for _, id := range []uint{1, other.ID} {
		link(t, "judge_contest_organizations", map[string]any{"contest_id": c.ID, "organization_id": id})
	}
	require.NoError(t, db.DB.Model(&c).UpdateColumn("is_organization_private", true).Error)
	unlisted := fx.contest(t, "kin", false, true, 48*time.Hour)
	link(t, "judge_contest_organizations", map[string]any{"contest_id": unlisted.ID, "organization_id": 1})
	require.NoError(t, db.DB.Create(&models.ContestMode{ContestID: unlisted.ID, Unlisted: true}).Error)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "tester"), "switched off")
	require.Equal(t, []string{"@organizationContest"}, fx.titles(t, "member"), "in both, told once, and not of the unlisted one")
	require.Empty(t, fx.titles(t, "student"))
	require.NoError(t, db.DB.Exec("DELETE FROM judge_profile_organizations WHERE profile_id = ?", fx.profiles["member"].ID).Error)
	require.Empty(t, fx.titles(t, "member"), "no longer a member")
}

func TestExamAnnounce_MovedAndCancelled(t *testing.T) {
	fx := setupAnnounce(t)
	c := fx.contest(t, "doi_gio", false, true, 48*time.Hour)
	for _, who := range []string{"student", "member", "editor"} {
		fx.register(t, c, who, fx.now)
	}
	link(t, "judge_contest_authors", map[string]any{"contest_id": c.ID, "profile_id": fx.profiles["editor"].ID})
	fx.sweep(t)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"))
	move := func(start time.Time, visible bool) {
		t.Helper()
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", c.ID).UpdateColumns(map[string]any{"start_time": start, "end_time": start.Add(2 * time.Hour), "is_visible": visible}).Error)
		fx.sweep(t)
		fx.sweep(t)
	}
	at := func(n told, key string) time.Time {
		t.Helper()
		v, err := time.Parse(time.RFC3339Nano, n.Values[key].(string))
		require.NoError(t, err)
		return v
	}
	move(c.StartTime.Add(time.Hour), true)
	move(c.StartTime.Add(3*time.Hour), true)
	got := fx.inbox(t, "student")
	require.Len(t, got, 1, "two changes, one notification")
	require.Equal(t, "@contestMoved", got[0].Title)
	require.True(t, at(got[0], "oldStart").Equal(c.StartTime))
	require.True(t, at(got[0], "start").Equal(c.StartTime.Add(3*time.Hour)))
	require.Empty(t, fx.titles(t, "editor"), "they changed it")
	require.Empty(t, fx.titles(t, "publisher"), "not registered")
	move(c.StartTime, true)
	require.Empty(t, fx.titles(t, "student"), "back to what they knew")

	limit := func(us any) {
		t.Helper()
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", c.ID).UpdateColumn("time_limit", us).Error)
		fx.sweep(t)
	}
	limit(int64(90 * time.Minute / time.Microsecond))
	got = fx.inbox(t, "student")
	require.Len(t, got, 1, "another length is told too")
	require.EqualValues(t, 0, got[0].Values["oldLimit"])
	require.EqualValues(t, 5400000000, got[0].Values["limit"])
	limit(nil)
	require.Empty(t, fx.titles(t, "student"))

	move(c.StartTime.Add(time.Hour), true)
	fx.do(t, "student", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	move(c.StartTime.Add(time.Hour), false)
	require.Equal(t, []string{"@contestCancelled"}, fx.titles(t, "student"))
	fx.do(t, "student", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	move(c.StartTime.Add(time.Hour), true)
	require.Equal(t, []string{"@contestRestored", "@contestCancelled", "@contestMoved"}, fx.titles(t, "student"))
	require.NotContains(t, fx.titles(t, "member"), "@contestRestored", "had not read that it was cancelled")
	require.NotContains(t, fx.titles(t, "member"), "@contestCancelled")
}

func TestExamAnnounce_HiddenBefore(t *testing.T) {
	fx := setupAnnounce(t)
	c := fx.contest(t, "an_tu_truoc", false, false, 48*time.Hour)
	fx.register(t, c, "student", fx.now)
	fx.sweep(t)
	fx.sweep(t)
	require.NoError(t, db.DB.Model(&c).UpdateColumn("is_visible", true).Error)
	fx.sweep(t)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"), "nobody was told that it was cancelled")
}

func TestExamAnnounce_ContestReminder(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	c := fx.contest(t, "sap_thi", false, true, 65*time.Minute)
	fx.register(t, c, "student", fx.now.Add(-time.Hour))
	fx.register(t, c, "member", fx.now.Add(-time.Hour))
	fx.register(t, c, "staff", c.StartTime.Add(-30*time.Minute))
	fx.set(t, "member", "web_on_contest_reminder", false)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"), "more than an hour")
	fx.now = fx.now.Add(10 * time.Minute)
	fx.sweep(t)
	fx.sweep(t)
	require.Equal(t, []string{"@contestReminder"}, fx.titles(t, "student"))
	require.Empty(t, fx.titles(t, "member"))
	require.Empty(t, fx.titles(t, "staff"), "registered in the last hour")

	require.NoError(t, db.DB.Model(&c).UpdateColumns(map[string]any{"start_time": c.StartTime.Add(24 * time.Hour), "end_time": c.EndTime.Add(24 * time.Hour)}).Error)
	fx.now = fx.now.Add(24 * time.Hour)
	fx.sweep(t)
	require.ElementsMatch(t, []string{"@contestReminder", "@contestMoved", "@contestReminder"}, fx.titles(t, "student"), "again for the new time")
}

func TestExamAnnounce_ReminderAfterMovingBack(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	c := fx.contest(t, "doi_ve", false, true, 50*time.Minute)
	fx.register(t, c, "student", fx.now.Add(-time.Hour))
	reminders := func() (n int) {
		for _, title := range fx.titles(t, "student") {
			if title == "@contestReminder" {
				n++
			}
		}
		return n
	}
	move := func(by time.Duration) {
		t.Helper()
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", c.ID).UpdateColumns(map[string]any{"start_time": c.StartTime.Add(by), "end_time": c.EndTime.Add(by)}).Error)
		fx.sweep(t)
		fx.sweep(t)
	}
	move(0)
	require.Equal(t, 1, reminders())
	move(24 * time.Hour)
	require.Equal(t, 1, reminders())
	move(0)
	require.Equal(t, 2, reminders(), "again for the first time")
	fx.sweep(t)
	require.Equal(t, 2, reminders(), "once")
}

func TestExamAnnounce_Posts(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	post := func(title string, global bool, org *uint, in time.Duration) models.BlogPost {
		p := models.BlogPost{Title: title, Slug: title, Visible: true, GlobalPost: global, OrganizationID: org, PublishOn: fx.now.Add(in)}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		link(t, "judge_blogpost_authors", map[string]any{"blogpost_id": p.ID, "profile_id": fx.profiles["editor"].ID})
		return p
	}
	one := uint(1)
	official := post("chinh-thuc", true, nil, 5*time.Minute)
	post("ca-nhan", false, nil, -time.Minute)
	post("cu", true, nil, -60*24*time.Hour)
	inOrg := post("lop", false, &one, -time.Minute)
	fx.set(t, "publisher", "web_on_official_post", false)
	fx.set(t, "member", "web_on_organization_post", true)
	fx.set(t, "student", "web_on_organization_post", true)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"), "its time has not come, others are not for everyone")
	require.Equal(t, []string{"@organizationPost"}, fx.titles(t, "member"))
	require.Empty(t, fx.titles(t, "tester"), "a member who did not ask for it")
	fx.now = fx.now.Add(5 * time.Minute)
	fx.sweep(t)
	require.NoError(t, db.DB.Model(&official).UpdateColumn("title", "Sửa").Error)
	fx.sweep(t)
	// The list compares with the real time.
	require.NoError(t, db.DB.Model(&official).UpdateColumn("publish_on", time.Now().Add(-time.Minute)).Error)
	require.Equal(t, []string{"@officialPost"}, fx.titles(t, "student"))
	require.Equal(t, "Sửa", fx.inbox(t, "student")[0].Values["name"])
	require.Empty(t, fx.titles(t, "editor"), "their own")
	require.Empty(t, fx.titles(t, "publisher"), "switched off")
	require.NoError(t, db.DB.Model(&inOrg).UpdateColumn("visible", false).Error)
	require.Equal(t, []string{"@officialPost"}, fx.titles(t, "member"))
}

func TestExamAnnounce_Comments(t *testing.T) {
	fx := setupAnnounce(t)
	p := models.BlogPost{Title: "Bài viết", Slug: "bai", Visible: true, GlobalPost: true, PublishOn: time.Now().Add(-time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	link(t, "judge_blogpost_authors", map[string]any{"blogpost_id": p.ID, "profile_id": fx.profiles["editor"].ID})
	page := fmt.Sprint("b:", p.ID)
	write := func(as string, parent *models.Comment) models.Comment {
		t.Helper()
		c := models.Comment{AuthorID: fx.profiles[as].ID, Page: page, Body: "x", Time: time.Now()}
		if parent != nil {
			c.ParentID = &parent.ID
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
		require.NoError(t, announce.Comment(db.DB, c, "/post/1"))
		return c
	}
	hide := func(c models.Comment) {
		require.NoError(t, db.DB.Model(&models.Comment{}).Where("id = ?", c.ID).UpdateColumn("hidden", true).Error)
	}
	root := write("student", nil)
	got := fx.inbox(t, "editor")
	require.Len(t, got, 1)
	require.Equal(t, "@postComment", got[0].Title)
	require.Equal(t, "Bài viết", got[0].Values["name"])
	require.Equal(t, "student", got[0].Values["user"])
	require.Empty(t, fx.titles(t, "student"))

	write("student", &root)
	require.Empty(t, fx.titles(t, "student"), "a reply to oneself")
	first := write("member", &root)
	second := write("staff", &root)
	got = fx.inbox(t, "student")
	require.Len(t, got, 1)
	require.Equal(t, "@commentReply", got[0].Title)
	require.EqualValues(t, 2, got[0].Values["count"])
	require.Equal(t, "staff", got[0].Values["user"])
	require.Equal(t, "Bài viết", got[0].Values["name"])
	require.Equal(t, fmt.Sprint("/post/1#comment-", first.ID), got[0].Link)
	require.EqualValues(t, 4, fx.inbox(t, "editor")[0].Values["count"])

	hide(first)
	got = fx.inbox(t, "student")
	require.EqualValues(t, 1, got[0].Values["count"])
	require.Equal(t, fmt.Sprint("/post/1#comment-", second.ID), got[0].Link)
	hide(second)
	require.Empty(t, fx.titles(t, "student"), "none is left")

	write("member", &root)
	fx.do(t, "student", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	write("editor", &root)
	got = fx.inbox(t, "student")
	require.Len(t, got, 2, "a new one after the other was read")
	require.EqualValues(t, 1, got[0].Values["count"])
	require.Len(t, fx.inbox(t, "editor"), 1)

	own := write("editor", nil)
	write("member", &own)
	require.Equal(t, []string{"@commentReply", "@postComment"}, fx.titles(t, "editor"), "one notification for the reply, as a reply")
	require.EqualValues(t, 3, fx.inbox(t, "editor")[1].Values["count"])

	fx.set(t, "student", "web_on_comment_reply", false)
	fx.do(t, "student", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	write("staff", &root)
	require.Len(t, fx.inbox(t, "student"), 2)
	hide(root)
	require.Empty(t, fx.titles(t, "student"), "the comment is hidden")
	fx.do(t, "editor", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	before := len(fx.inbox(t, "editor"))
	fx.set(t, "editor", "web_on_post_comment", false)
	write("member", nil)
	require.Len(t, fx.inbox(t, "editor"), before)
	fx.set(t, "editor", "web_on_post_comment", true)

	// Without notifications of replies, one on their own post is a comment on it.
	fx.do(t, "editor", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)
	before = len(fx.inbox(t, "editor"))
	fx.set(t, "editor", "web_on_comment_reply", false)
	write("staff", &own)
	fx.set(t, "editor", "web_on_comment_reply", true)
	got = fx.inbox(t, "editor")
	require.Len(t, got, before+1)
	require.Equal(t, "@postComment", got[0].Title)
	require.EqualValues(t, 1, got[0].Values["count"])
	write("member", &own)
	got = fx.inbox(t, "editor")
	require.Len(t, got, before+2)
	require.Equal(t, "@commentReply", got[0].Title)
	require.EqualValues(t, 1, got[0].Values["count"])
	require.EqualValues(t, 1, got[1].Values["count"], "each is counted once")
	fx.do(t, "editor", http.MethodPost, "/notifications/read-all", nil, http.StatusOK)

	// Two at once: the later one comes first.
	early, late := models.Comment{AuthorID: fx.profiles["member"].ID, Page: page, Body: "x", Time: time.Now()}, models.Comment{AuthorID: fx.profiles["staff"].ID, Page: page, Body: "x", Time: time.Now()}
	for _, c := range []*models.Comment{&early, &late} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(c).Error)
	}
	require.NoError(t, announce.Comment(db.DB, late, "/post/1"))
	require.NoError(t, announce.Comment(db.DB, early, "/post/1"))
	got = fx.inbox(t, "editor")
	require.EqualValues(t, 2, got[0].Values["count"])
	require.Equal(t, fmt.Sprint("/post/1#comment-", early.ID), got[0].Link)

	require.NoError(t, db.DB.Model(&p).UpdateColumn("visible", false).Error)
	require.Empty(t, fx.titles(t, "editor"))
}

// A comment on a page that only looks like a post would escape its lock and moderators.
func TestExamAnnounce_CommentPageIsExact(t *testing.T) {
	fx := setupAnnounce(t)
	p := models.BlogPost{Title: "Bài", Slug: "bai", Visible: true, GlobalPost: true, PublishOn: time.Now().Add(-time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	fx.router.POST("/comment-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": commentPageAccessible(c, c.Query("page"))})
	})
	for page, want := range map[string]bool{fmt.Sprint("b:", p.ID): true, fmt.Sprint("b:", p.ID, "abc"): false, fmt.Sprint("b:0", p.ID): false} {
		require.Equal(t, want, fx.do(t, "student", http.MethodPost, "/comment-check?page="+page, nil, http.StatusOK)["ok"], page)
	}
}

func TestExamAnnounce_SiteUpdates(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	entry := obj{"title_vi": "Thông báo mới", "title_en": "", "text_vi": "Nội dung <script>alert(1)</script>", "text_en": "Text", "published": true}
	fx.do(t, "student", http.MethodPost, "/admin/updates", entry, http.StatusForbidden)
	require.Equal(t, "incomplete", fx.do(t, "admin", http.MethodPost, "/admin/updates", entry, http.StatusBadRequest)["code"])
	entry["published"] = false
	path := fmt.Sprint("/admin/update/", fx.do(t, "admin", http.MethodPost, "/admin/updates", entry, http.StatusOK)["id"])
	public := "/updates/" + path[len("/admin/update/"):]
	fx.sweep(t)
	fx.do(t, "student", http.MethodGet, public, nil, http.StatusNotFound)
	require.Empty(t, fx.do(t, "student", http.MethodGet, "/updates", nil, http.StatusOK)["data"])
	require.Len(t, fx.do(t, "admin", http.MethodGet, "/admin/updates", nil, http.StatusOK)["data"], 1)

	entry["title_en"], entry["published"] = "New notifications", true
	fx.do(t, "admin", http.MethodPatch, path, entry, http.StatusOK)
	fx.set(t, "member", "web_on_site_update", false)
	fx.sweep(t)
	require.Equal(t, []string{"@siteUpdate"}, fx.titles(t, "student"))
	require.Empty(t, fx.titles(t, "member"))
	require.Empty(t, fx.titles(t, "admin"), "wrote it")
	// Like a post it is stored as written; the web sanitizes where it renders.
	require.Equal(t, entry["text_vi"], fx.do(t, "student", http.MethodGet, public, nil, http.StatusOK)["text_vi"])

	var row models.SiteUpdate
	require.NoError(t, db.DB.First(&row).Error)
	require.Equal(t, fx.profiles["admin"].ID, row.AuthorID)
	entry["title_en"] = "Better notifications"
	fx.do(t, "admin", http.MethodPatch, path, entry, http.StatusOK)
	fx.sweep(t)
	got := fx.inbox(t, "student")
	require.Len(t, got, 1, "correcting it tells nobody")
	require.Equal(t, "Better notifications", got[0].Values["nameEn"])
	fx.do(t, "admin", http.MethodDelete, path, nil, http.StatusOK)
	var left int64
	require.NoError(t, db.DB.Model(&models.Notification{}).Where("title = ?", "@siteUpdate").Count(&left).Error)
	require.Zero(t, left)
}

func TestExamAnnounce_InvitationExpires(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	invite := func(who, state string, left time.Duration) {
		require.NoError(t, db.DB.Create(&models.OrganizationInvitation{OrganizationID: 1, ProfileID: fx.profiles[who].ID, InvitedBy: fx.profiles["tester"].ID,
			State: state, SentAt: fx.now, ExpiresAt: fx.now.Add(left)}).Error)
	}
	invite("student", models.InvitationWaiting, 50*time.Hour)
	invite("editor", models.InvitationDeclined, 50*time.Hour)
	fx.set(t, "publisher", "web_on_invitation_reminder", false)
	invite("publisher", models.InvitationWaiting, 50*time.Hour)
	invite("staff", models.InvitationWaiting, 100*time.Hour)
	fx.sweep(t)
	fx.sweep(t)
	require.Equal(t, []string{"@invitationExpires"}, fx.titles(t, "student"))
	require.Equal(t, "/organization/1", fx.inbox(t, "student")[0].Link)
	require.Empty(t, fx.titles(t, "editor"))
	require.Empty(t, fx.titles(t, "staff"))
	require.Empty(t, fx.titles(t, "publisher"), "switched off")
	fx.do(t, "student", http.MethodPost, "/organization/1/invitation", obj{"accept": false}, http.StatusOK)
	require.NotContains(t, fx.titles(t, "student"), "@invitationExpires")
}

func TestExamAnnounce_ChangedScore(t *testing.T) {
	fx := setupAnnounce(t)
	fx.sweep(t)
	c := fx.contest(t, "xong", false, true, -5*time.Hour)
	require.NoError(t, db.DB.First(&c, c.ID).Error)
	part := func(who string, score float64, virtual int) models.ContestParticipation {
		p := models.ContestParticipation{ContestID: c.ID, UserID: fx.profiles[who].ID, RealStart: c.StartTime, Score: score, Virtual: virtual}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		p.Contest = c
		return p
	}
	again := c.EndTime.Add(time.Hour)
	sub := models.Submission{UserID: fx.profiles["student"].ID, ProblemID: fx.problems["a1"].ID, Date: c.StartTime, Status: "D", RejudgedDate: &again}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)
	late := models.Submission{UserID: fx.profiles["member"].ID, ProblemID: fx.problems["a1"].ID, Date: c.StartTime, Status: "D"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&late).Error)

	student, member, virtual := part("student", 100, 0), part("member", 50, 0), part("staff", 10, 1)
	change := func(p *models.ContestParticipation, sub uint, score float64) {
		announce.NoteScore(db.DB, p, sub)
		p.Score = score
		require.NoError(t, db.DB.Model(&models.ContestParticipation{}).Where("id = ?", p.ID).UpdateColumn("score", score).Error)
	}
	change(&student, sub.ID, 30)
	change(&student, sub.ID, 70)
	change(&member, late.ID, 80)
	change(&virtual, sub.ID, 0)
	fx.sweep(t)
	require.Empty(t, fx.titles(t, "student"), "more may follow")
	fx.now = fx.now.Add(3 * time.Minute)
	fx.sweep(t)
	fx.sweep(t)
	got := fx.inbox(t, "student")
	require.Len(t, got, 1)
	require.Equal(t, "@contestScore", got[0].Title)
	require.Equal(t, "100", got[0].Values["old"])
	require.Equal(t, "70", got[0].Values["new"])
	require.Empty(t, fx.titles(t, "member"), "a first result that came late")
	require.Empty(t, fx.titles(t, "staff"))
	change(&student, 0, 90)
	change(&student, 0, 70)
	fx.now = fx.now.Add(5 * time.Minute)
	fx.sweep(t)
	require.Len(t, fx.inbox(t, "student"), 1, "the same in the end")
	require.NoError(t, announce.Sweep(db.DB, fx.now.Add(time.Hour)))
	change(&student, sub.ID, 40)
	fx.now = fx.now.Add(5 * time.Minute)
	fx.sweep(t)
	got = fx.inbox(t, "student")
	require.Len(t, got, 1, "still one when more is judged again later")
	require.Equal(t, "100", got[0].Values["old"])
	require.Equal(t, "40", got[0].Values["new"])
	fx.set(t, "student", "web_on_contest_score", false)
	change(&student, 0, 20)
	fx.now = fx.now.Add(5 * time.Minute)
	fx.sweep(t)
	require.Len(t, fx.inbox(t, "student"), 1, "switched off")
}

func TestExamAnnounce_Preferences(t *testing.T) {
	fx := setupAnnounce(t)
	prefs := func() obj {
		return fx.do(t, "student", http.MethodGet, "/notifications/preferences", nil, http.StatusOK)
	}
	first := prefs()
	require.Len(t, first, 15)
	for name, on := range first {
		require.Equal(t, name != "web_on_organization_post", on, name)
	}
	fx.set(t, "student", "web_on_rating", false)
	after := prefs()
	first["web_on_rating"] = false
	require.Equal(t, first, after, "the first save changes nothing else")
	fx.set(t, "student", "web_on_organization_post", true)
	require.Equal(t, true, prefs()["web_on_organization_post"])
}
