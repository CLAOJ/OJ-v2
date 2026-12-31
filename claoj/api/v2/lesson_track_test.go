package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func (fx lessonFixture) saveTrack(t *testing.T, perms []string, id uint, change map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"slug": "exam", "title": "Exam", "summary": "", "note": "", "kind": "exam",
		"after_lesson_id": nil, "position": 1, "is_public": false, "version": 1, "items": []any{}}
	for k, v := range change {
		body[k] = v
	}
	if id == 0 {
		return fx.callAs(t, perms, http.MethodPost, "/t", "/t", body, AdminLessonTrackCreate)
	}
	return fx.callAs(t, perms, http.MethodPatch, "/t/:id", fmt.Sprintf("/t/%d", id), body, AdminLessonTrackUpdate)
}

func (fx lessonFixture) requires(t *testing.T, slug string, needs ...string) *httptest.ResponseRecorder {
	t.Helper()
	ids := []uint{}
	for _, s := range needs {
		ids = append(ids, fx.lesson(t, s).ID)
	}
	body := fx.body(t, slug)
	body["requires"] = ids
	return fx.save(t, publisher, slug, body)
}

func item(l models.Lesson, level int) map[string]any {
	return map[string]any{"lesson_id": l.ID, "level": level}
}

func TestLessonTracksHideDrafts(t *testing.T) {
	fx := setupLessonDB(t) // path order: a, d (draft), b
	a, b, d := fx.lesson(t, "a"), fx.lesson(t, "b"), fx.lesson(t, "d")
	require.Equal(t, http.StatusOK, fx.requires(t, "d", "a").Code)
	require.Equal(t, http.StatusOK, fx.requires(t, "b", "d").Code)
	public := map[string]any{"is_public": true, "after_lesson_id": d.ID, "items": []any{item(b, 1), item(d, 1), item(a, 2)}}
	require.Equal(t, http.StatusCreated, fx.saveTrack(t, publisher, 0, public).Code)
	require.Equal(t, http.StatusCreated, fx.saveTrack(t, editorOnly, 0, map[string]any{"slug": "hidden"}).Code)
	onlyDraft := map[string]any{"slug": "empty", "is_public": true, "items": []any{item(d, 1), item(a, 2)}}
	require.Equal(t, http.StatusCreated, fx.saveTrack(t, publisher, 0, onlyDraft).Code)

	w := doRequest(cmsRouter(0, http.MethodGet, "/t", LessonTracks), http.MethodGet, "/t", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"tracks":[{"slug":"exam","course":"main","title":"Exam","summary":"","note":"","kind":"exam","after":"a",
		"items":[{"slug":"a","level":2},{"slug":"b","level":1}]}],"requires":{"b":["a"]}}`, w.Body.String())
}

func TestLessonTracksHideThoseOfAHiddenCourse(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, false)
	var track models.LessonTrack
	require.NoError(t, db.DB.Where("course_id = ?", cpp.ID).Take(&track).Error)
	// A release from before the courses can have written this.
	require.NoError(t, db.DB.Create(&models.LessonTrackItem{TrackID: track.ID, LessonID: fx.lesson(t, "a").ID, Level: 1}).Error)

	w := doRequest(cmsRouter(0, http.MethodGet, "/t", LessonTracks), http.MethodGet, "/t", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"tracks":[]`)
}

func TestLessonTrackWrites(t *testing.T) {
	fx := setupLessonDB(t)
	a := fx.lesson(t, "a")
	for name, change := range map[string]map[string]any{
		"bad slug":       {"slug": "A b"},
		"bad kind":       {"kind": "x"},
		"bad level":      {"items": []any{item(a, 4)}},
		"same twice":     {"items": []any{item(a, 1), item(a, 2)}},
		"unknown lesson": {"items": []any{map[string]any{"lesson_id": 999, "level": 1}}},
		"unknown start":  {"after_lesson_id": 999},
		"live but empty": {"is_public": true},
		"no level 1":     {"is_public": true, "items": []any{item(a, 2)}},
	} {
		require.Equal(t, http.StatusBadRequest, fx.saveTrack(t, publisher, 0, change).Code, name)
	}
	live := map[string]any{"is_public": true, "items": []any{item(a, 1)}}
	require.Equal(t, http.StatusForbidden, fx.saveTrack(t, editorOnly, 0, live).Code)
	var n int64
	require.NoError(t, db.DB.Model(&models.LessonTrack{}).Count(&n).Error)
	require.Zero(t, n, "a refused save leaves nothing")

	require.Equal(t, http.StatusCreated, fx.saveTrack(t, editorOnly, 0, nil).Code)
	require.Equal(t, http.StatusConflict, fx.saveTrack(t, editorOnly, 0, nil).Code, "slug taken")
	require.Equal(t, http.StatusForbidden, fx.saveTrack(t, editorOnly, 1, live).Code)
	require.Equal(t, http.StatusOK, fx.saveTrack(t, publisher, 1, live).Code)
	require.Equal(t, http.StatusConflict, fx.saveTrack(t, publisher, 1, live).Code, "old version")
	require.Equal(t, http.StatusForbidden, fx.saveTrack(t, editorOnly, 1, map[string]any{"version": 2}).Code)

	del := func() int {
		return fx.callAs(t, publisher, http.MethodDelete, "/t/:id", "/t/1", nil, AdminLessonTrackDelete).Code
	}
	require.Equal(t, http.StatusConflict, del(), "live")
	require.Equal(t, http.StatusOK, fx.saveTrack(t, publisher, 1, map[string]any{"version": 2, "items": []any{item(a, 1)}}).Code)
	require.Equal(t, http.StatusOK, del())
	require.NoError(t, db.DB.Model(&models.LessonTrackItem{}).Count(&n).Error)
	require.Zero(t, n)
}

func TestLessonRequires(t *testing.T) {
	fx := setupLessonDB(t)
	require.Equal(t, http.StatusBadRequest, fx.requires(t, "a", "a").Code)
	require.Equal(t, http.StatusOK, fx.requires(t, "b", "a").Code)
	require.Equal(t, http.StatusOK, fx.requires(t, "d", "b").Code)
	require.Equal(t, http.StatusBadRequest, fx.requires(t, "a", "d").Code, "cycle through b")

	// Clients that do not know the field keep the list.
	require.Equal(t, http.StatusOK, fx.save(t, publisher, "d", fx.body(t, "d")).Code)
	var detail struct {
		Requires []uint `json:"requires"`
	}
	w := fx.act(t, http.MethodGet, "d", AdminLessonDetail)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &detail))
	require.Equal(t, []uint{fx.lesson(t, "b").ID}, detail.Requires)

	d := fx.lesson(t, "d")
	require.Equal(t, http.StatusCreated, fx.saveTrack(t, editorOnly, 0, map[string]any{"after_lesson_id": d.ID, "items": []any{item(d, 1)}}).Code)
	require.Equal(t, http.StatusOK, fx.act(t, http.MethodDelete, "d", AdminLessonDelete).Code)
	w = fx.callAs(t, editorOnly, http.MethodGet, "/t", "/t", nil, AdminLessonTrackList)
	require.JSONEq(t, fmt.Sprintf(`{"tracks":[{"id":1,"slug":"exam","title":"Exam","summary":"","note":"","kind":"exam",
		"after_lesson_id":null,"position":1,"is_public":false,"version":1,"items":[]}],
		"requires":[{"lesson_id":%d,"requires_id":%d}]}`, fx.lesson(t, "b").ID, fx.lesson(t, "a").ID), w.Body.String())
}
