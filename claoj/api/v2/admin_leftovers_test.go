package v2

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// setupAdminLeftoversDB adds the Phase 6 leftover tables to the shared admin
// test schema (judge_class comes in with Contest, the rest are new here).
func setupAdminLeftoversDB(t *testing.T) {
	t.Helper()
	setupAdminDetailDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.Class{}, &models.Comment{}, &models.CommentLock{}, &models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{},
		&models.OrganizationRequest{},
		&models.Judge{}, &models.RuntimeVersion{},
	))
}

// grantLeftoverPerm seeds a Django permission row and attaches it to the user.
func grantLeftoverPerm(t *testing.T, userID uint, codename string) {
	t.Helper()
	ct := models.DjangoContentType{AppLabel: "judge", Model: "leftover"}
	require.NoError(t, db.DB.FirstOrCreate(&ct, models.DjangoContentType{AppLabel: "judge", Model: "leftover"}).Error)
	perm := models.AuthPermission{Name: codename, Codename: codename, ContentTypeID: ct.ID}
	require.NoError(t, db.DB.Create(&perm).Error)
	require.NoError(t, db.DB.Create(&models.AuthUserPermission{UserID: userID, PermissionID: perm.ID}).Error)
}

func staffUser(t *testing.T, username string) models.AuthUser {
	t.Helper()
	u := models.AuthUser{Username: username, IsActive: true, IsStaff: true}
	require.NoError(t, db.DB.Create(&u).Error)
	return u
}

// leftoversRouter wires the real admin gate plus optional permission guards,
// mirroring api/router.go.
func leftoversRouter(userID uint, method, path string, guards []gin.HandlerFunc, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	})
	r.Use(auth.AdminRequiredMiddleware())
	for _, g := range guards {
		r.Use(g)
	}
	r.Handle(method, path, handler)
	return r
}

func TestAdminLeftoverLists_RequireStaff(t *testing.T) {
	setupAdminLeftoversDB(t)
	plain := models.AuthUser{Username: "plain", IsActive: true}
	require.NoError(t, db.DB.Create(&plain).Error)

	lists := []struct {
		path    string
		handler gin.HandlerFunc
	}{
		{"/admin/organization-requests", AdminOrganizationRequestList},
		{"/admin/comment-locks", AdminCommentLockList},
	}
	for _, list := range lists {
		w := doRequest(leftoversRouter(plain.ID, http.MethodGet, list.path, nil, list.handler),
			http.MethodGet, list.path, "")
		require.Equal(t, http.StatusForbidden, w.Code, list.path+": "+w.Body.String())
	}
}

func TestAdminOrganizationRequestList_Filters(t *testing.T) {
	setupAdminLeftoversDB(t)
	member := createContestTestUser(t, "member")
	org := createContestTestOrg(t, "org-one")
	other := createContestTestOrg(t, "org-two")
	now := time.Now()
	requests := []models.OrganizationRequest{
		{UserID: member.ID, OrganizationID: org.ID, Time: now, State: "P", Reason: "let me in"},
		{UserID: member.ID, OrganizationID: other.ID, Time: now, State: "A", Reason: "ok"},
	}
	for i := range requests {
		require.NoError(t, db.DB.Omit("User", "Organization").Create(&requests[i]).Error)
	}

	var body struct {
		Data  []map[string]any `json:"data"`
		Total int64            `json:"total"`
	}
	call := func(query string) {
		w := doRequest(authedRouter(1, http.MethodGet, "/admin/organization-requests", AdminOrganizationRequestList),
			http.MethodGet, "/admin/organization-requests"+query, "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}

	call("")
	require.EqualValues(t, 2, body.Total)

	call("?state=A")
	require.EqualValues(t, 1, body.Total)
	require.Equal(t, "org-two", body.Data[0]["organization"])
	require.Equal(t, "A", body.Data[0]["state"])
	require.Equal(t, "member", body.Data[0]["username"])
	require.Equal(t, "ok", body.Data[0]["reason"])

	call("?search=org-one")
	require.EqualValues(t, 1, body.Total)
	require.Equal(t, "org-one", body.Data[0]["organization"])

	// v1 stores P/A/R; anything else is rejected rather than ignored.
	w := doRequest(authedRouter(1, http.MethodGet, "/admin/organization-requests", AdminOrganizationRequestList),
		http.MethodGet, "/admin/organization-requests?state=X", "")
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

func TestAdminClassCRUD_MapsRemainingColumns(t *testing.T) {
	setupAdminLeftoversDB(t)
	org := createContestTestOrg(t, "class-org")
	teacher := createContestTestUser(t, "teacher")
	student := createContestTestUser(t, "student")
	code := "ABC123"

	createBody := `{"name":"Class A","organization_id":` + itoa(uint(org.ID)) +
		`,"description":"desc","access_code":"` + code + `","is_active":true,"admin_ids":[` +
		itoa(uint(teacher.ID)) + `],"member_ids":[` + itoa(uint(student.ID)) + `]}`
	w := doRequest(superRouter(1, http.MethodPost, "/admin/classes", AdminClassCreate),
		http.MethodPost, "/admin/classes", createBody)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var created struct {
		Class map[string]any `json:"class"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	classID := uint(created.Class["id"].(float64))
	require.Equal(t, "class-a", created.Class["slug"])
	require.Equal(t, "desc", created.Class["description"])
	require.Equal(t, code, created.Class["access_code"])
	require.Len(t, created.Class["admins"], 1)
	require.Equal(t, "teacher", created.Class["admins"].([]any)[0].(map[string]any)["username"])
	require.Len(t, created.Class["members"], 1)

	w = doRequest(superRouter(1, http.MethodGet, "/admin/class/:id", AdminClassDetail),
		http.MethodGet, "/admin/class/"+itoa(classID), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	updateBody := `{"name":"Class B","description":"desc2","access_code":"ZZZ","member_ids":[]}`
	w = doRequest(superRouter(1, http.MethodPatch, "/admin/class/:id", AdminClassUpdate),
		http.MethodPatch, "/admin/class/"+itoa(classID), updateBody)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var updated struct {
		Class map[string]any `json:"class"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &updated))
	require.Equal(t, "Class B", updated.Class["name"])
	require.Equal(t, "desc2", updated.Class["description"])
	require.Equal(t, "ZZZ", updated.Class["access_code"])
	require.Empty(t, updated.Class["members"])
	require.Len(t, updated.Class["admins"], 1)

	w = doRequest(superRouter(1, http.MethodDelete, "/admin/class/:id", AdminClassDelete),
		http.MethodDelete, "/admin/class/"+itoa(classID), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var count int64
	db.DB.Model(&models.Class{}).Count(&count)
	require.Zero(t, count)
}

func TestAdminClassCRUD_Gates(t *testing.T) {
	setupAdminLeftoversDB(t)
	staff := staffUser(t, "staffer")
	grantLeftoverPerm(t, staff.ID, "view_class")
	org := createContestTestOrg(t, "gate-org")
	body := `{"name":"Gated","organization_id":` + itoa(uint(org.ID)) + `}`

	// Staff without judge.add_class cannot create (v1 ClassAdmin.has_add_permission).
	r := leftoversRouter(staff.ID, http.MethodPost, "/admin/classes", []gin.HandlerFunc{auth.RequirePerm("judge.add_class")}, AdminClassCreate)
	w := doRequest(r, http.MethodPost, "/admin/classes", body)
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())

	grantLeftoverPerm(t, staff.ID, "add_class")
	r = leftoversRouter(staff.ID, http.MethodPost, "/admin/classes", []gin.HandlerFunc{auth.RequirePerm("judge.add_class")}, AdminClassCreate)
	w = doRequest(r, http.MethodPost, "/admin/classes", body)
	require.Equal(t, http.StatusForbidden, w.Code, "add_class alone: not an admin of the organization: %s", w.Body.String())

	// v1 also requires administering the class's organization.
	profile := models.Profile{UserID: staff.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&profile).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_organization_admins (organization_id, profile_id) VALUES (?, ?)", org.ID, profile.ID).Error)
	r = leftoversRouter(staff.ID, http.MethodPost, "/admin/classes", []gin.HandlerFunc{auth.RequirePerm("judge.add_class")}, AdminClassCreate)
	w = doRequest(r, http.MethodPost, "/admin/classes", body)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
}

func TestAdminCommentLockCRUD(t *testing.T) {
	setupAdminLeftoversDB(t)

	w := doRequest(authedRouter(1, http.MethodPost, "/admin/comment-locks", AdminCommentLockCreate),
		http.MethodPost, "/admin/comment-locks", `{"page":"p/aplusb"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	// v1's unique page: a second lock on the same page is rejected.
	w = doRequest(authedRouter(1, http.MethodPost, "/admin/comment-locks", AdminCommentLockCreate),
		http.MethodPost, "/admin/comment-locks", `{"page":"p/aplusb"}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	w = doRequest(authedRouter(1, http.MethodGet, "/admin/comment-locks", AdminCommentLockList),
		http.MethodGet, "/admin/comment-locks", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var list struct {
		Data  []map[string]any `json:"data"`
		Total int64            `json:"total"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.EqualValues(t, 1, list.Total)
	lockID := uint(list.Data[0]["id"].(float64))

	w = doRequest(authedRouter(1, http.MethodPatch, "/admin/comment-lock/:id", AdminCommentLockUpdate),
		http.MethodPatch, "/admin/comment-lock/"+itoa(lockID), `{"page":"p/ccc"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = doRequest(authedRouter(1, http.MethodDelete, "/admin/comment-lock/:id", AdminCommentLockDelete),
		http.MethodDelete, "/admin/comment-lock/"+itoa(lockID), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = doRequest(authedRouter(1, http.MethodDelete, "/admin/comment-lock/:id", AdminCommentLockDelete),
		http.MethodDelete, "/admin/comment-lock/"+itoa(lockID), "")
	require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
}

func TestCommentCreate_RespectsCommentLockAndOverride(t *testing.T) {
	setupAdminLeftoversDB(t)
	seedCommentPage(t, "aplusb")
	seedCommentPage(t, "ccc")
	author := createContestTestUser(t, "poster")
	seedSolve(t, author.ID)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.CommentLock{Page: "p:aplusb"}).Error)

	body := `{"page":"p:aplusb","body":"hello"}`
	w := doRequest(authedRouter(author.UserID, http.MethodPost, "/comments", CommentCreate),
		http.MethodPost, "/comments", body)
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())

	// A different page is still writable.
	w = doRequest(authedRouter(author.UserID, http.MethodPost, "/comments", CommentCreate),
		http.MethodPost, "/comments", `{"page":"p:ccc","body":"hello"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	// judge.override_comment_lock bypasses the lock (v1 comments.py:62).
	grantLeftoverPerm(t, author.UserID, "override_comment_lock")
	w = doRequest(authedRouter(author.UserID, http.MethodPost, "/comments", CommentCreate),
		http.MethodPost, "/comments", body)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
}

// v1: a contest with "No comments" closes its page to everyone while it runs,
// and its problems to whoever is in it.
func TestComments_ClosedDuringContest(t *testing.T) {
	setupAdminLeftoversDB(t)
	seedCommentPage(t, "aplusb")
	seedCommentPage(t, "ccc")
	require.NoError(t, db.DB.AutoMigrate(&models.ContestProblem{}, &models.ContestParticipation{}, &models.CommentRevision{}))
	author := createContestTestUser(t, "poster")
	seedSolve(t, author.ID)
	now := time.Now()
	ct := models.Contest{Key: "run", Name: "Run", IsVisible: true, UseClarifications: true, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
	var problem models.Problem
	require.NoError(t, db.DB.Where("code = ?", "aplusb").First(&problem).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ContestID: ct.ID, ProblemID: problem.ID, Points: 100}).Error)
	post := func(page string) int {
		return doRequest(authedRouter(author.UserID, http.MethodPost, "/comments", CommentCreate),
			http.MethodPost, "/comments", `{"page":"`+page+`","body":"hello"}`).Code
	}
	set := func(column string, value any) {
		t.Helper()
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", ct.ID).Update(column, value).Error)
	}

	set("start_time", now.Add(time.Minute))
	require.Equal(t, http.StatusCreated, post("c:run"), "before the start")
	set("start_time", now.Add(-time.Hour))
	require.Equal(t, http.StatusForbidden, post("c:run"))
	require.Equal(t, http.StatusCreated, post("p:aplusb"), "outside the contest")
	var old models.Comment
	require.NoError(t, db.DB.Where("page = ?", "c:run").First(&old).Error)
	edit := func() int {
		return doRequest(authedRouter(author.UserID, http.MethodPatch, "/comment/:id", CommentUpdate),
			http.MethodPatch, "/comment/"+itoa(old.ID), `{"body":"the answer"}`).Code
	}
	require.Equal(t, http.StatusForbidden, edit())
	set("use_clarifications", false)
	require.Equal(t, http.StatusCreated, post("c:run"), "comments instead of clarifications")
	set("use_clarifications", true)

	part := models.ContestParticipation{ContestID: ct.ID, UserID: author.ID, RealStart: now.Add(-time.Minute), Virtual: 1}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&part).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", author.ID).Update("current_contest_id", part.ID).Error)
	set("end_time", now.Add(-time.Second))
	require.Equal(t, http.StatusForbidden, post("c:run"), "a virtual run after the end")
	require.Equal(t, http.StatusForbidden, post("p:aplusb"))
	require.Equal(t, http.StatusCreated, post("p:ccc"), "a problem of no contest")

	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", author.ID).Update("current_contest_id", nil).Error)
	require.Equal(t, http.StatusCreated, post("c:run"), "after the end")
	require.Equal(t, http.StatusOK, edit())
}
