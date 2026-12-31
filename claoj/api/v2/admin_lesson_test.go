package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// callAs runs one authoring request as a non-superuser holding perms.
func (fx lessonFixture) callAs(t *testing.T, perms []string, method, route, target string, body any, h gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	raw := ""
	if body != nil {
		raw = toJSON(t, body)
	}
	access := &auth.UserAccess{UserID: fx.user.ID, IsActive: true, Perms: auth.PermSet{}}
	for _, p := range perms {
		access.Perms[p] = struct{}{}
	}
	return doRequest(authedRouter(fx.user.ID, method, route, func(c *gin.Context) {
		c.Set("django_access", access)
		h(c)
	}), method, target, raw)
}

var (
	editorOnly = []string{"judge.edit_lesson"}
	publisher  = []string{"judge.publish_lesson"}
)

func (fx lessonFixture) lesson(t *testing.T, slug string) models.Lesson {
	t.Helper()
	var l models.Lesson
	require.NoError(t, db.DB.Where("slug = ?", slug).First(&l).Error)
	return l
}

// body is a full save body matching what is stored for the lesson.
func (fx lessonFixture) body(t *testing.T, slug string) map[string]any {
	t.Helper()
	l := fx.lesson(t, slug)
	var rows []models.LessonProblem
	require.NoError(t, db.DB.Where("lesson_id = ?", l.ID).Order("position, id").Find(&rows).Error)
	problems := []map[string]any{}
	for _, r := range rows {
		problems = append(problems, map[string]any{"problem_id": r.ProblemID, "is_required": r.IsRequired})
	}
	return map[string]any{"stage_id": l.StageID, "slug": l.Slug, "title": l.Title, "summary": l.Summary,
		"content": l.Content, "author_id": l.AuthorID, "version": l.Version, "problems": problems}
}

func (fx lessonFixture) create(t *testing.T, change map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"stage_id": fx.lesson(t, "a").StageID, "slug": "new", "title": "New",
		"summary": "", "content": "", "author_id": nil, "problems": []any{}}
	for k, v := range change {
		body[k] = v
	}
	return fx.callAs(t, editorOnly, http.MethodPost, "/l", "/l", body, AdminLessonCreate)
}

func (fx lessonFixture) save(t *testing.T, perms []string, slug string, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return fx.callAs(t, perms, http.MethodPatch, "/l/:id", fmt.Sprintf("/l/%d", fx.lesson(t, slug).ID), body, AdminLessonUpdate)
}

func (fx lessonFixture) act(t *testing.T, method, slug string, h gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	return fx.callAs(t, publisher, method, "/l/:id", fmt.Sprintf("/l/%d", fx.lesson(t, slug).ID), nil, h)
}

func TestAdminLessonCreate(t *testing.T) {
	fx := setupLessonDB(t)
	for _, slug := range []string{"Đồ thị", "a b", "-a", "a-", "A", ""} {
		require.Equal(t, http.StatusBadRequest, fx.create(t, map[string]any{"slug": slug}).Code, "slug %q", slug)
	}
	require.Equal(t, http.StatusConflict, fx.create(t, map[string]any{"slug": "a"}).Code)
	p1 := map[string]any{"problem_id": fx.problems["p1"].ID, "is_required": true}
	for name, change := range map[string]map[string]any{
		"unknown stage":   {"stage_id": 999},
		"unknown problem": {"problems": []any{map[string]any{"problem_id": 999}}},
		"same twice":      {"problems": []any{p1, p1}},
		"unknown author":  {"author_id": 999},
		"blank title":     {"title": "  "},
	} {
		require.Equal(t, http.StatusBadRequest, fx.create(t, change).Code, name)
	}

	w := fx.create(t, map[string]any{"title": "  New  ", "problems": []any{p1}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	l := fx.lesson(t, "new")
	require.JSONEq(t, fmt.Sprintf(`{"id":%d}`, l.ID), w.Body.String())
	require.False(t, l.IsPublic)
	require.Equal(t, "New", l.Title)
	require.Equal(t, 3, l.Position, "last in its stage")
	require.Equal(t, fx.profile.ID, *l.AuthorID, "a null author is the caller")

	w = fx.callAs(t, editorOnly, http.MethodGet, "/l/:id", fmt.Sprintf("/l/%d", l.ID), nil, AdminLessonDetail)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"code":"p1","name":"Problem p1"`)
	require.Contains(t, w.Body.String(), `"username":"student"`)
	require.Contains(t, w.Body.String(), `"version":1`)

	w = fx.callAs(t, editorOnly, http.MethodGet, "/l", "/l", nil, AdminLessonList)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"slug":"d"`)
	require.Contains(t, w.Body.String(), `"problem_count":3`)
}

func TestAdminLessonUpdate(t *testing.T) {
	fx := setupLessonDB(t)

	body := fx.body(t, "d")
	body["content"], body["slug"] = "new text", "d2"
	w := fx.save(t, editorOnly, "d", body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.JSONEq(t, `{"version":2}`, w.Body.String())

	// body still carries version 1.
	body["content"], body["slug"] = "stale text", "d2"
	body["problems"] = []any{map[string]any{"problem_id": fx.problems["p1"].ID}}
	require.Equal(t, http.StatusConflict, fx.save(t, editorOnly, "d2", body).Code)
	require.Equal(t, "new text", fx.lesson(t, "d2").Content)
	require.Empty(t, fx.body(t, "d2")["problems"])

	body = fx.body(t, "d2")
	body["slug"] = "a"
	require.Equal(t, http.StatusConflict, fx.save(t, editorOnly, "d2", body).Code)

	// Moving puts the lesson last in the new stage.
	body = fx.body(t, "d2")
	body["stage_id"] = fx.lesson(t, "b").StageID
	require.Equal(t, http.StatusOK, fx.save(t, editorOnly, "d2", body).Code)
	require.Equal(t, 2, fx.lesson(t, "d2").Position)
	body = fx.body(t, "d2")
	body["stage_id"] = 999
	require.Equal(t, http.StatusBadRequest, fx.save(t, editorOnly, "d2", body).Code)

	// A live lesson can change its slug too.
	body = fx.body(t, "d2")
	body["problems"] = []any{map[string]any{"problem_id": fx.problems["p1"].ID, "is_required": true}}
	require.Equal(t, http.StatusOK, fx.save(t, editorOnly, "d2", body).Code)
	require.Equal(t, http.StatusOK, fx.act(t, http.MethodPost, "d2", AdminLessonPublish).Code)
	body = fx.body(t, "d2")
	body["slug"] = "d3"
	require.Equal(t, http.StatusOK, fx.save(t, publisher, "d2", body).Code)
	require.True(t, fx.lesson(t, "d3").IsPublic)
}

func TestAdminLessonUpdate_Live(t *testing.T) {
	fx := setupLessonDB(t)
	body := fx.body(t, "a")
	body["content"] = "edited"
	require.Equal(t, http.StatusForbidden, fx.save(t, editorOnly, "a", body).Code)
	require.Equal(t, "body a", fx.lesson(t, "a").Content)
	w := fx.save(t, publisher, "a", body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	body = fx.body(t, "a")
	body["content"], body["problems"] = " ", []any{}
	require.Equal(t, http.StatusBadRequest, fx.save(t, publisher, "a", body).Code)
	l := fx.lesson(t, "a")
	require.Equal(t, "edited", l.Content)
	require.Equal(t, 2, l.Version)
	require.Len(t, fx.body(t, "a")["problems"], 3)

	// A live save is refused for a hidden or organization-private problem, and
	// names it by code only to someone who may see it.
	for _, column := range []string{"is_public", "is_organization_private"} {
		bad := column == "is_organization_private"
		fx.hide(t, column, bad, "p1")
		body = fx.body(t, "a")
		body["content"] = "refused"
		w = fx.save(t, publisher, "a", body)
		require.Equal(t, http.StatusBadRequest, w.Code, column)
		require.Contains(t, w.Body.String(), fmt.Sprintf("problem #%d (hidden from you)", fx.problems["p1"].ID))
		require.NotContains(t, w.Body.String(), "p1")
		w = doRequest(superRouter(fx.admin.ID, http.MethodPatch, "/l/:id", AdminLessonUpdate),
			http.MethodPatch, fmt.Sprintf("/l/%d", fx.lesson(t, "a").ID), toJSON(t, body))
		require.Equal(t, http.StatusBadRequest, w.Code, column)
		require.Contains(t, w.Body.String(), "p1")
		require.Equal(t, "edited", fx.lesson(t, "a").Content)
		fx.hide(t, column, !bad, "p1")
	}
}

func TestAdminLessonPublish(t *testing.T) {
	fx := setupLessonDB(t)
	publish := func() *httptest.ResponseRecorder { return fx.act(t, http.MethodPost, "d", AdminLessonPublish) }
	set := func(column string, value any) {
		require.NoError(t, db.DB.Model(&models.Lesson{}).Where("slug = ?", "d").Update(column, value).Error)
	}
	attach := func(code string, required bool) {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.LessonProblem{
			LessonID: fx.lesson(t, "d").ID, ProblemID: fx.problems[code].ID, IsRequired: required,
		}).Error)
	}

	set("content", "  \n")
	require.Equal(t, http.StatusBadRequest, publish().Code, "empty content")
	set("content", "text")
	require.Equal(t, http.StatusOK, publish().Code, "a reading-only lesson needs no problem")
	set("is_public", false)
	set("published_at", nil)
	attach("p2", false)
	attach("p1", true)
	for _, c := range []struct {
		column string
		bad    bool
		code   string
	}{
		{"is_public", false, "p1"},
		{"is_public", false, "p2"},
		{"is_organization_private", true, "p1"},
		{"is_organization_private", true, "p2"},
	} {
		fx.hide(t, c.column, c.bad, c.code)
		w := publish()
		require.Equal(t, http.StatusBadRequest, w.Code, "%s %s", c.column, c.code)
		require.Contains(t, w.Body.String(), fmt.Sprintf("problem #%d (hidden from you)", fx.problems[c.code].ID))
		require.NotContains(t, w.Body.String(), c.code)
		w = doRequest(superRouter(fx.admin.ID, http.MethodPost, "/l/:id", AdminLessonPublish),
			http.MethodPost, fmt.Sprintf("/l/%d", fx.lesson(t, "d").ID), "")
		require.Equal(t, http.StatusBadRequest, w.Code, "%s %s", c.column, c.code)
		require.Contains(t, w.Body.String(), c.code)
		fx.hide(t, c.column, !c.bad, c.code)
	}
	require.False(t, fx.lesson(t, "d").IsPublic)

	require.Equal(t, http.StatusOK, publish().Code)
	first := fx.lesson(t, "d")
	require.True(t, first.IsPublic)
	require.NotNil(t, first.PublishedAt)
	require.Equal(t, http.StatusOK, fx.act(t, http.MethodPost, "d", AdminLessonUnpublish).Code)
	require.False(t, fx.lesson(t, "d").IsPublic)
	require.Equal(t, http.StatusOK, publish().Code)
	require.True(t, first.PublishedAt.Equal(*fx.lesson(t, "d").PublishedAt))
}

// deadlockOnce makes the next insert fail after writing, as MariaDB does to the
// loser of a deadlock.
func deadlockOnce(t *testing.T) {
	t.Helper()
	fired := false
	require.NoError(t, db.DB.Callback().Create().After("gorm:create").Register("test:deadlock", func(tx *gorm.DB) {
		if !fired {
			fired = true
			_ = tx.AddError(&mysql.MySQLError{Number: 1213, Message: "Deadlock found"})
		}
	}))
	t.Cleanup(func() { _ = db.DB.Callback().Create().Remove("test:deadlock") })
}

func TestAdminLessonCreate_RetriesDeadlock(t *testing.T) {
	fx := setupLessonDB(t)
	deadlockOnce(t)
	w := fx.create(t, map[string]any{"problems": []any{map[string]any{"problem_id": fx.problems["p1"].ID}}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	l := fx.lesson(t, "new")
	require.NotZero(t, l.ID)
	require.JSONEq(t, fmt.Sprintf(`{"id":%d}`, l.ID), w.Body.String())
	require.Equal(t, int64(1), countRows(t, "lesson", "slug = ?", "new"))
	require.Equal(t, int64(1), countRows(t, "lesson_problem", "lesson_id = ?", l.ID))

	require.NoError(t, db.DB.Callback().Create().Remove("test:deadlock"))
	deadlockOnce(t)
	w = fx.callAs(t, publisher, http.MethodPost, "/s", "/s", map[string]any{"title": "Four"}, AdminLessonStageCreate)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	require.Equal(t, int64(1), countRows(t, "lesson_stage", "title = ? AND position = 4", "Four"))
}

func TestAdminLessonDelete(t *testing.T) {
	fx := setupLessonDB(t)
	require.Equal(t, http.StatusConflict, fx.act(t, http.MethodDelete, "a", AdminLessonDelete).Code)
	id := fx.lesson(t, "a").ID
	require.Equal(t, http.StatusOK, fx.act(t, http.MethodPost, "a", AdminLessonUnpublish).Code)
	require.Equal(t, http.StatusOK, fx.act(t, http.MethodDelete, "a", AdminLessonDelete).Code)
	require.Zero(t, countRows(t, "lesson", "id = ?", id))
	require.Zero(t, countRows(t, "lesson_problem", "lesson_id = ?", id))
}

func TestAdminLessonStages(t *testing.T) {
	fx := setupLessonDB(t)
	create := func(body any) *httptest.ResponseRecorder {
		return fx.callAs(t, publisher, http.MethodPost, "/s", "/s", body, AdminLessonStageCreate)
	}
	require.Equal(t, http.StatusBadRequest, create(map[string]any{"title": " "}).Code)
	w := create(map[string]any{"title": " Four ", "summary": "s"})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var s models.LessonStage
	require.NoError(t, db.DB.Where("title = ?", "Four").First(&s).Error)
	require.Equal(t, 4, s.Position)

	one := func(method string, id uint, body any, h gin.HandlerFunc) int {
		return fx.callAs(t, publisher, method, "/s/:id", fmt.Sprintf("/s/%d", id), body, h).Code
	}
	require.Equal(t, http.StatusOK, one(http.MethodPatch, s.ID, map[string]any{"title": "Last"}, AdminLessonStageUpdate))
	require.Equal(t, http.StatusNotFound, one(http.MethodPatch, 999, map[string]any{"title": "x"}, AdminLessonStageUpdate))
	require.Equal(t, http.StatusConflict, one(http.MethodDelete, fx.lesson(t, "a").StageID, nil, AdminLessonStageDelete))
	require.Equal(t, http.StatusOK, one(http.MethodDelete, s.ID, nil, AdminLessonStageDelete))
	require.Equal(t, http.StatusNotFound, one(http.MethodDelete, s.ID, nil, AdminLessonStageDelete))
}

func TestAdminLessonOrder(t *testing.T) {
	fx := setupLessonDB(t)
	a, b, d := fx.lesson(t, "a"), fx.lesson(t, "b"), fx.lesson(t, "d")
	var stages []models.LessonStage
	require.NoError(t, db.DB.Order("position").Find(&stages).Error)
	one, two, three := stages[0].ID, stages[1].ID, stages[2].ID
	st := func(id uint, lessons ...uint) map[string]any {
		return map[string]any{"id": id, "lessons": lessons}
	}
	order := func(s ...map[string]any) int {
		return fx.callAs(t, publisher, http.MethodPut, "/o", "/o", map[string]any{"stages": s}, AdminLessonOrder).Code
	}

	require.Equal(t, http.StatusConflict, order(st(one, d.ID), st(two, b.ID), st(three)), "missing")
	require.Equal(t, http.StatusConflict, order(st(one, d.ID, a.ID), st(two, b.ID, a.ID), st(three)), "twice")
	require.Equal(t, http.StatusConflict, order(st(one, d.ID, a.ID), st(two, b.ID)), "stage missing")
	require.Equal(t, 1, fx.lesson(t, "a").Position)
	require.Equal(t, 2, fx.lesson(t, "d").Position)

	require.Equal(t, http.StatusOK, order(st(three, a.ID), st(one, d.ID), st(two, b.ID)))
	moved := fx.lesson(t, "a")
	require.Equal(t, three, moved.StageID)
	require.Equal(t, 1, moved.Position)
	require.Equal(t, a.UpdatedAt.Unix(), moved.UpdatedAt.Unix())
	var first models.LessonStage
	require.NoError(t, db.DB.Order("position").First(&first).Error)
	require.Equal(t, three, first.ID)
}

func TestAdminLessonPrivateProblem(t *testing.T) {
	fx := setupLessonDB(t)
	fx.hide(t, "is_public", false, "p1")
	var teacher models.AuthUser
	require.NoError(t, db.DB.Where("username = ?", "teacher").First(&teacher).Error)
	var teacherProfile models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", teacher.ID).First(&teacherProfile).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_authors (problem_id, profile_id) VALUES (?, ?)",
		fx.problems["p1"].ID, teacherProfile.ID).Error)

	list := func(id uint) []any { return []any{map[string]any{"problem_id": id, "is_required": true}} }
	private := list(fx.problems["p1"].ID)

	// A hidden problem answers exactly like one that does not exist.
	unknown := fx.create(t, map[string]any{"problems": list(999)})
	hidden := fx.create(t, map[string]any{"problems": private})
	require.Equal(t, http.StatusBadRequest, hidden.Code)
	require.Equal(t, unknown.Body.String(), hidden.Body.String())
	body := fx.body(t, "d")
	body["problems"] = private
	w := fx.save(t, editorOnly, "d", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, unknown.Body.String(), w.Body.String())

	// The problem's author may attach it, and so may a superuser.
	author := fx
	author.user = teacher
	w = author.create(t, map[string]any{"slug": "by-author", "problems": private})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	w = doRequest(superRouter(fx.admin.ID, http.MethodPatch, "/l/:id", AdminLessonUpdate),
		http.MethodPatch, fmt.Sprintf("/l/%d", fx.lesson(t, "d").ID), toJSON(t, body))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// Another editor reads the draft without the title, and can still save it.
	w = fx.callAs(t, editorOnly, http.MethodGet, "/l/:id", fmt.Sprintf("/l/%d", fx.lesson(t, "d").ID), nil, AdminLessonDetail)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), fmt.Sprintf(
		`{"problem_id":%d,"code":"","name":"","is_required":true}`, fx.problems["p1"].ID))
	w = fx.save(t, editorOnly, "d", fx.body(t, "d"))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestAdminLessonOrder_MoveBumpsVersion(t *testing.T) {
	fx := setupLessonDB(t)
	a, b, d := fx.lesson(t, "a"), fx.lesson(t, "b"), fx.lesson(t, "d")
	var stages []models.LessonStage
	require.NoError(t, db.DB.Order("position").Find(&stages).Error)
	stale := fx.body(t, "d")

	// d moves to stage two; a and b stay, and b only changes position.
	w := fx.callAs(t, publisher, http.MethodPut, "/o", "/o", map[string]any{"stages": []any{
		map[string]any{"id": stages[0].ID, "lessons": []uint{a.ID}},
		map[string]any{"id": stages[1].ID, "lessons": []uint{d.ID, b.ID}},
		map[string]any{"id": stages[2].ID, "lessons": []uint{}},
	}}, AdminLessonOrder)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, d.Version+1, fx.lesson(t, "d").Version)
	require.Equal(t, a.Version, fx.lesson(t, "a").Version)
	require.Equal(t, 2, fx.lesson(t, "b").Position)
	require.Equal(t, b.Version, fx.lesson(t, "b").Version)

	require.Equal(t, http.StatusConflict, fx.save(t, editorOnly, "d", stale).Code)
	require.Equal(t, stages[1].ID, fx.lesson(t, "d").StageID)
}

func TestAdminLessonStats(t *testing.T) {
	fx := setupLessonDB(t)
	type row struct {
		Slug      string `json:"slug"`
		Completed int    `json:"completed"`
	}
	var body struct {
		Enrolled  int `json:"enrolled"`
		Started   int `json:"started"`
		Completed int `json:"completed"`
		Total     int `json:"total"`
		Stages    []struct {
			Total     int   `json:"total"`
			Completed int   `json:"completed"`
			Lessons   []row `json:"lessons"`
		} `json:"stages"`
	}
	stats := func() {
		t.Helper()
		body.Stages = nil
		w := fx.callAs(t, editorOnly, http.MethodGet, "/admin/lesson-stats", "/admin/lesson-stats", nil, AdminLessonStats)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}

	fx.solve(t, "p1", "p2")
	stats()
	require.Zero(t, body.Enrolled)
	require.Zero(t, body.Started, "people who did not join are not counted")
	require.Equal(t, 2, body.Total)

	_, other := seedAccount(t, "other", false, false)
	require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: fx.profile.ID}).Error)
	require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: other.ID}).Error)
	_, hidden := seedAccount(t, "hidden", false, false)
	require.NoError(t, db.DB.Model(&hidden).Update("is_unlisted", true).Error)
	require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: hidden.ID}).Error)
	lessonFixture{profile: hidden, problems: fx.problems}.solve(t, "p1", "p2")
	fx.solve(t, "p1", "p3") // a repeated solve and an optional problem change nothing
	fx.submit(t, "p4", 50, false)
	stats()
	require.Equal(t, 2, body.Enrolled)
	require.Equal(t, 1, body.Started)
	require.Zero(t, body.Completed)
	require.Equal(t, []row{{"a", 1}}, body.Stages[0].Lessons, "drafts are absent")
	require.Equal(t, 1, body.Stages[0].Completed)
	require.Equal(t, []row{{"b", 0}}, body.Stages[1].Lessons, "a partial score is not a solve")
	require.Zero(t, body.Stages[1].Completed)
	require.Zero(t, body.Stages[2].Total)
	require.Zero(t, body.Stages[2].Completed, "nobody completes an empty stage")

	fx.solve(t, "p4")
	stats()
	require.Equal(t, 1, body.Completed)

	// Hiding a required problem lowers the bar for everyone, as on the reader's page.
	fx.hide(t, "is_public", false, "p4")
	stats()
	require.Equal(t, 1, body.Total)
	require.Equal(t, 1, body.Completed)
	require.Zero(t, body.Stages[1].Completed)
}
