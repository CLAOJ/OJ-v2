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

func (fx lessonFixture) saveCourse(t *testing.T, id uint, change map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"slug": "python", "title": "Python", "summary": "", "position": 3, "is_public": false}
	for k, v := range change {
		body[k] = v
	}
	if id == 0 {
		return fx.callAs(t, publisher, http.MethodPost, "/c", "/c", body, AdminCourseCreate)
	}
	return fx.callAs(t, publisher, http.MethodPatch, "/c/:id", fmt.Sprintf("/c/%d", id), body, AdminCourseUpdate)
}

func TestAdminCourseWrites(t *testing.T) {
	fx := setupLessonDB(t)
	remove := func(id uint) int {
		return fx.callAs(t, publisher, http.MethodDelete, "/c/:id", fmt.Sprintf("/c/%d", id), nil, AdminCourseDelete).Code
	}
	list := func() (slugs []string) {
		w := fx.callAs(t, editorOnly, http.MethodGet, "/c", "/c", nil, AdminCourseList)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct {
			Courses []struct {
				Slug     string
				IsPublic bool `json:"is_public"`
			}
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		for _, c := range body.Courses {
			slugs = append(slugs, fmt.Sprintf("%s:%t", c.Slug, c.IsPublic))
		}
		return slugs
	}

	w := fx.saveCourse(t, 0, nil)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var course models.LessonCourse
	require.NoError(t, db.DB.Where("slug = ?", "python").Take(&course).Error)
	require.Equal(t, fmt.Sprintf(`{"id":%d}`, course.ID), w.Body.String())
	require.Equal(t, []string{"main:true", "python:false"}, list())

	require.Equal(t, http.StatusConflict, fx.saveCourse(t, 0, nil).Code, "the slug is taken")
	require.Equal(t, http.StatusConflict, fx.saveCourse(t, course.ID, map[string]any{"slug": "main"}).Code)
	for _, bad := range []map[string]any{{"slug": "C++"}, {"slug": ""}, {"title": "  "}} {
		bad["position"] = 1
		require.Equal(t, http.StatusBadRequest, fx.saveCourse(t, 0, bad).Code, bad)
	}
	require.Equal(t, http.StatusNotFound, fx.saveCourse(t, 99, nil).Code)
	require.Equal(t, http.StatusOK, fx.saveCourse(t, course.ID, map[string]any{"title": "Python 3", "position": 0, "is_public": true}).Code)
	require.Equal(t, []string{"python:true", "main:true"}, list(), "by position")

	require.Equal(t, http.StatusConflict, remove(course.ID), "public")
	require.Equal(t, http.StatusOK, enroll(t, fx.user.ID, "python"))
	require.Equal(t, http.StatusOK, enroll(t, fx.user.ID, "main"))
	require.Equal(t, http.StatusOK, fx.saveCourse(t, course.ID, nil).Code)
	stage := models.LessonStage{CourseID: course.ID, Title: "S"}
	require.NoError(t, db.DB.Create(&stage).Error)
	require.Equal(t, http.StatusConflict, remove(course.ID), "it has a stage")
	require.NoError(t, db.DB.Delete(&stage).Error)
	track := models.LessonTrack{CourseID: course.ID, Slug: "t", Title: "T", Kind: "exam"}
	require.NoError(t, db.DB.Create(&track).Error)
	require.Equal(t, http.StatusConflict, remove(course.ID), "it has a track")
	require.NoError(t, db.DB.Delete(&track).Error)
	require.Equal(t, http.StatusOK, remove(course.ID))
	require.Equal(t, http.StatusNotFound, remove(course.ID))
	var left []models.LessonCourseEnrollment
	require.NoError(t, db.DB.Find(&left).Error)
	require.Len(t, left, 1, "only the enrollments of the deleted course go")
	require.Equal(t, models.FirstCourseID, left[0].CourseID)

	require.Equal(t, http.StatusOK, fx.saveCourse(t, models.FirstCourseID, map[string]any{"slug": "main"}).Code)
	require.NoError(t, db.DB.Where("course_id = ?", models.FirstCourseID).Delete(&models.LessonStage{}).Error)
	require.Equal(t, http.StatusConflict, remove(models.FirstCourseID), "the next start would seed it again")
}

func TestAdminCourse_Lists(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, false)
	require.Equal(t, http.StatusOK, fx.requires(t, "b", "a").Code)
	require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{ProfileID: fx.profile.ID, CourseID: cpp.ID}).Error)
	fx.solve(t, "p1")
	get := func(query string, out any) (lessons, tracks, stats string) {
		for i, h := range []struct {
			path string
			dst  *string
		}{{"/lessons", &lessons}, {"/lesson-tracks", &tracks}, {"/lesson-stats", &stats}} {
			handler := AdminLessonList
			if i == 1 {
				handler = AdminLessonTrackList
			} else if i == 2 {
				handler = AdminLessonStats
			}
			w := fx.callAs(t, editorOnly, http.MethodGet, h.path, h.path+query, nil, handler)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			*h.dst = w.Body.String()
		}
		return
	}
	lessons, tracks, stats := get(fmt.Sprintf("?course=%d", cpp.ID), nil)
	require.Contains(t, lessons, `"cpp-a"`)
	require.NotContains(t, lessons, `"slug":"a"`)
	require.Contains(t, tracks, `"cpp-track"`)
	require.Contains(t, tracks, `"requires":[]`, "the prerequisites of the other course are not listed")
	require.Contains(t, stats, `"completed":1,"enrolled":1`)
	lessons, tracks, stats = get("", nil)
	require.NotContains(t, lessons, `"cpp-a"`)
	require.Contains(t, lessons, `"slug":"a"`)
	require.Contains(t, tracks, `"tracks":[]`)
	require.Contains(t, stats, `"completed":0,"enrolled":0`)

	w := fx.callAs(t, editorOnly, http.MethodGet, "/lessons", "/lessons?course=x", nil, AdminLessonList)
	require.Equal(t, http.StatusBadRequest, w.Code)
	w = fx.callAs(t, editorOnly, http.MethodGet, "/l/:id", fmt.Sprintf("/l/%d", fx.lesson(t, "cpp-a").ID), nil, AdminLessonDetail)
	require.Contains(t, w.Body.String(), fmt.Sprintf(`"course_id":%d`, cpp.ID))
}

func TestAdminLesson_StaysInCourse(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, true)
	a, cppA := fx.lesson(t, "a"), fx.lesson(t, "cpp-a")

	body := fx.body(t, "a")
	body["stage_id"] = cppA.StageID
	require.Equal(t, http.StatusBadRequest, fx.save(t, publisher, "a", body).Code)
	require.Equal(t, a, fx.lesson(t, "a"))

	require.Equal(t, http.StatusBadRequest, fx.requires(t, "a", "cpp-a").Code)
	require.Equal(t, http.StatusBadRequest, fx.saveTrack(t, publisher, 0, map[string]any{"items": []any{item(cppA, 1)}}).Code)
	require.Equal(t, http.StatusBadRequest, fx.saveTrack(t, publisher, 0, map[string]any{"after_lesson_id": cppA.ID}).Code)
	w := fx.saveTrack(t, publisher, 0, map[string]any{"course_id": cpp.ID, "items": []any{item(cppA, 1)}})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var track models.LessonTrack
	require.NoError(t, db.DB.Where("slug = ?", "exam").Take(&track).Error)
	require.Equal(t, cpp.ID, track.CourseID)
	// A later save does not move the track, whatever the body says.
	w = fx.saveTrack(t, publisher, track.ID, map[string]any{"course_id": 1, "items": []any{item(cppA, 2)}})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.NoError(t, db.DB.Take(&track, track.ID).Error)
	require.Equal(t, cpp.ID, track.CourseID)
	require.Equal(t, http.StatusBadRequest, fx.saveTrack(t, publisher, 0, map[string]any{"slug": "x", "course_id": 99}).Code)

	stage := func(course any) *httptest.ResponseRecorder {
		return fx.callAs(t, publisher, http.MethodPost, "/s", "/s", map[string]any{"title": "New", "course_id": course}, AdminLessonStageCreate)
	}
	require.Equal(t, http.StatusBadRequest, stage(99).Code)
	require.Equal(t, http.StatusCreated, stage(cpp.ID).Code)
	var added models.LessonStage
	require.NoError(t, db.DB.Where("title = ?", "New").Take(&added).Error)
	require.Equal(t, []any{cpp.ID, 2}, []any{added.CourseID, added.Position}, "last in its own course")
}

func TestAdminLessonOrder_OtherCourseUntouched(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, true)
	a, b, d, cppA := fx.lesson(t, "a"), fx.lesson(t, "b"), fx.lesson(t, "d"), fx.lesson(t, "cpp-a")
	var stages []models.LessonStage
	require.NoError(t, db.DB.Where("course_id = 1").Order("position").Find(&stages).Error)
	order := func(first ...uint) int {
		return fx.callAs(t, publisher, http.MethodPut, "/o", "/o", map[string]any{"course_id": 1, "stages": []any{
			map[string]any{"id": stages[1].ID, "lessons": []uint{b.ID}},
			map[string]any{"id": stages[0].ID, "lessons": first},
			map[string]any{"id": stages[2].ID, "lessons": []uint{}},
		}}, AdminLessonOrder).Code
	}
	require.NoError(t, db.DB.Create(&models.LessonStage{CourseID: cpp.ID, Title: "C++ two", Position: 2}).Error)
	require.Equal(t, http.StatusConflict, order(d.ID, a.ID, cppA.ID), "a lesson of another course")
	require.Equal(t, http.StatusOK, order(d.ID, a.ID))
	require.Equal(t, 2, fx.lesson(t, "a").Position)
	require.Equal(t, cppA, fx.lesson(t, "cpp-a"))
	var other []int
	require.NoError(t, db.DB.Model(&models.LessonStage{}).Where("course_id = ?", cpp.ID).Order("id").Pluck("position", &other).Error)
	require.Equal(t, []int{1, 2}, other)
}
