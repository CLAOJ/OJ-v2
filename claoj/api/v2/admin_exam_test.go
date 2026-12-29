package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// body is a full save body matching what is stored for the exam.
func (fx examFixture) body(t *testing.T, slug string, change map[string]any) map[string]any {
	t.Helper()
	w := fx.call(t, "publisher", http.MethodGet, "/e/:id", fmt.Sprintf("/e/%d", fx.exams[slug]), nil, AdminExamDetail)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	for k, v := range change {
		body[k] = v
	}
	return body
}

func (fx examFixture) save(t *testing.T, as, slug string, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return fx.call(t, as, http.MethodPatch, "/e/:id", fmt.Sprintf("/e/%d", fx.exams[slug]), body, AdminExamUpdate)
}

func (fx examFixture) create(t *testing.T, as string, change map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"name": "New", "slug": "new", "category_id": fx.cats["ts10"], "year": 2020}
	for k, v := range change {
		body[k] = v
	}
	return fx.call(t, as, http.MethodPost, "/e", "/e", body, AdminExamCreate)
}

func (fx examFixture) in(codes ...string) []any {
	out := []any{}
	for _, code := range codes {
		out = append(out, map[string]any{"problem_id": fx.problems[code].ID})
	}
	return out
}

func TestAdminExamValidation(t *testing.T) {
	fx := setupExamDB(t)
	a1, a2 := fx.problems["a1"].ID, fx.problems["a2"].ID
	days := func(first, second int) []any {
		return []any{map[string]any{"problem_id": a1, "day": first}, map[string]any{"problem_id": a2, "day": second}}
	}
	scored := func(first, second any) []any {
		return []any{map[string]any{"problem_id": a1, "max_score": first}, map[string]any{"problem_id": a2, "max_score": second}}
	}
	cutoffs := func(scores ...float64) []any {
		out := []any{}
		for i, s := range scores {
			out = append(out, map[string]any{"name": fmt.Sprint("Giải ", i+1), "score": s})
		}
		return out
	}
	for _, tc := range []struct {
		field  string
		change map[string]any
	}{
		{"name", map[string]any{"name": "  "}},
		{"name", map[string]any{"name": strings.Repeat("ă", 151)}},
		{"slug", map[string]any{"slug": "Đề thi"}},
		{"category_id", map[string]any{"category_id": 999}},
		{"year", map[string]any{"year": 0}},
		{"date", map[string]any{"date": "05/03/2026"}},
		{"scope", map[string]any{"scope": "city"}},
		{"place", map[string]any{"scope": "province"}},
		{"place", map[string]any{"scope": "province", "place": "da-lat"}},
		{"place", map[string]any{"scope": "national", "place": "hue"}},
		{"duration", map[string]any{"duration": 0}},
		{"source", map[string]any{"source": strings.Repeat("x", 201)}},
		{"original_count", map[string]any{"original_count": 1, "problems": fx.in("a1", "a2")}},
		{"problems", map[string]any{"problems": fx.in("a1", "a1")}},
		{"problems", map[string]any{"problems": []any{map[string]any{"problem_id": 999}}}},
		{"problems", map[string]any{"problems": fx.in("hid")}}, // the same answer as an unknown one
		{"problems", map[string]any{"problems": days(2, 1)}},
		{"problems", map[string]any{"problems": days(1, 0)}},
		{"problems", map[string]any{"problems": days(0, 1)}},
		{"problems", map[string]any{"is_public": true}},
		{"max_score", map[string]any{"problems": scored(7, nil)}},
		{"max_score", map[string]any{"problems": scored(7, 0)}},
		{"max_score", map[string]any{"problems": scored(7, 1000.5)}},
		{"max_score", map[string]any{"problems": scored(7, 1.005)}},
		{"cutoffs", map[string]any{"problems": fx.in("a1", "a2"), "cutoffs": cutoffs(5)}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "cutoffs": cutoffs(5, 5)}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "cutoffs": cutoffs(5, -1)}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "cutoffs": []any{map[string]any{"name": "A", "score": 5}, map[string]any{"name": "a ", "score": 4}}}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "cutoffs": []any{map[string]any{"name": " ", "score": 5}}}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "cutoffs": cutoffs(11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1)}},
		{"cutoffs", map[string]any{"problems": scored(7, 6), "original_count": 2, "cutoffs": cutoffs(13.5)}},
	} {
		w := fx.create(t, "publisher", tc.change)
		require.Equal(t, http.StatusBadRequest, w.Code, "%v", tc.change)
		require.Contains(t, w.Body.String(), `"field":"`+tc.field+`"`, "%v", tc.change)
	}
	var n int64
	require.NoError(t, db.DB.Model(&models.Exam{}).Where("slug = ?", "new").Count(&n).Error)
	require.Zero(t, n, "a refused save leaves nothing")

	w := fx.create(t, "editor", map[string]any{"name": " New ", "date": "2020-03-05", "scope": "province", "place": "hue",
		"duration": 150, "original_count": 2, "problems": scored(7, 6.25), "cutoffs": cutoffs(13.25, 0)})
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var e models.Exam
	require.NoError(t, db.DB.Where("slug = ?", "new").Take(&e).Error)
	require.Equal(t, "New", e.Name)
	require.False(t, e.IsPublic)
	require.Nil(t, e.PublishedAt)
	fx.exams["new"] = e.ID
	got := fx.body(t, "new", nil)
	require.Equal(t, "2020-03-05", got["date"])
	require.Len(t, got["problems"], 2)
	require.Equal(t, 6.25, got["problems"].([]any)[1].(map[string]any)["max_score"])
	require.Equal(t, cutoffs(13.25, 0), got["cutoffs"])
}

func TestAdminExamPermissions(t *testing.T) {
	fx := setupExamDB(t)
	require.Equal(t, http.StatusForbidden, fx.create(t, "editor", map[string]any{"is_public": true, "problems": fx.in("a1")}).Code)
	require.Equal(t, http.StatusForbidden, fx.save(t, "editor", "ts10", fx.body(t, "ts10", nil)).Code, "a published exam")
	require.Equal(t, http.StatusForbidden, fx.save(t, "editor", "ts10", fx.body(t, "ts10", map[string]any{"is_public": false})).Code)
	require.Equal(t, http.StatusForbidden, fx.save(t, "editor", "draft", fx.body(t, "draft", map[string]any{"is_public": true})).Code)
	require.Equal(t, http.StatusOK, fx.save(t, "editor", "draft", fx.body(t, "draft", map[string]any{"year": 2026})).Code)

	require.Equal(t, http.StatusOK, fx.save(t, "publisher", "draft", fx.body(t, "draft", map[string]any{"is_public": true})).Code)
	_, code := fx.detail(t, "", "draft")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, http.StatusOK, fx.save(t, "publisher", "draft", fx.body(t, "draft", map[string]any{"is_public": false})).Code)
	_, code = fx.detail(t, "", "draft")
	require.Equal(t, http.StatusNotFound, code)
}

func TestAdminExamUpdate(t *testing.T) {
	fx := setupExamDB(t)
	first := fx.body(t, "ts10", nil)
	require.Equal(t, "", first["problems"].([]any)[2].(map[string]any)["code"], "the publisher may not see hid")
	require.Equal(t, false, first["problems"].([]any)[2].(map[string]any)["is_public"])

	// Reordering keeps the problem the publisher cannot see.
	ps := first["problems"].([]any)
	ps[0], ps[3] = ps[3], ps[0]
	require.Equal(t, http.StatusOK, fx.save(t, "publisher", "ts10", first).Code)
	got, _ := fx.detail(t, "tester", "ts10")
	require.Equal(t, "a2 hid a1", got.codes())
	w := fx.save(t, "publisher", "ts10", first)
	require.Equal(t, http.StatusConflict, w.Code, "an old version")
	require.Contains(t, w.Body.String(), `"field":"version"`)
	w = fx.call(t, "publisher", http.MethodPatch, "/e/:id", "/e/999", first, AdminExamUpdate)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestAdminExamAddresses(t *testing.T) {
	fx := setupExamDB(t)
	taken := func(w *httptest.ResponseRecorder) {
		t.Helper()
		require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
		require.Contains(t, w.Body.String(), `"field":"slug"`)
	}
	taken(fx.create(t, "editor", map[string]any{"slug": "la"}))
	rename := func(exam, to string) *httptest.ResponseRecorder {
		return fx.save(t, "publisher", exam, fx.body(t, exam, map[string]any{"slug": to}))
	}
	taken(rename("tn", "la"))
	require.Equal(t, http.StatusOK, rename("la", "la2").Code)
	got, _ := fx.detail(t, "", "la")
	require.Equal(t, "la2", got.Slug)
	taken(fx.create(t, "editor", map[string]any{"slug": "la"}))
	taken(rename("tn", "la"))
	require.Equal(t, http.StatusOK, rename("la", "la").Code, "an exam may take its own former address back")
	got, _ = fx.detail(t, "", "la2")
	require.Equal(t, "la", got.Slug)

	// A draft that was never published leaves no address behind.
	require.Equal(t, http.StatusOK, rename("draft", "draft2").Code)
	require.Equal(t, http.StatusCreated, fx.create(t, "editor", map[string]any{"slug": "draft"}).Code)

	w := fx.call(t, "publisher", http.MethodDelete, "/e/:id", fmt.Sprintf("/e/%d", fx.exams["la"]), nil, AdminExamDelete)
	require.Equal(t, http.StatusOK, w.Code)
	_, code := fx.detail(t, "", "la")
	require.Equal(t, http.StatusNotFound, code)
	for table, where := range map[string]string{"exam_problem": "exam_id", "exam_slug": "exam_id"} {
		var n int64
		require.NoError(t, db.DB.Table(table).Where(where+" = ?", fx.exams["la"]).Count(&n).Error)
		require.Zero(t, n, table)
	}
	var problems int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Count(&problems).Error)
	require.EqualValues(t, 7, problems, "deleting an exam keeps its problems")
}

func TestAdminExamCategories(t *testing.T) {
	fx := setupExamDB(t)
	w := fx.call(t, "publisher", http.MethodDelete, "/c/:id", fmt.Sprintf("/c/%d", fx.cats["ts10"]), nil, AdminExamCategoryDelete)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Contains(t, w.Body.String(), "3")

	post := func(name, slug string) *httptest.ResponseRecorder {
		return fx.call(t, "publisher", http.MethodPost, "/c", "/c", map[string]any{"name": name, "slug": slug}, AdminExamCategoryCreate)
	}
	require.Equal(t, http.StatusBadRequest, post("", "x").Code)
	require.Equal(t, http.StatusConflict, post("X", "ts10").Code)
	require.Equal(t, http.StatusCreated, post("X", "x").Code)
	var x models.ExamCategory
	require.NoError(t, db.DB.Where("slug = ?", "x").Take(&x).Error)
	require.Equal(t, 4, x.Position)

	patch := fx.call(t, "publisher", http.MethodPatch, "/c/:id", fmt.Sprintf("/c/%d", x.ID), map[string]any{"name": "Y", "slug": "y"}, AdminExamCategoryUpdate)
	require.Equal(t, http.StatusOK, patch.Code)
	order := func(ids ...uint) int {
		return fx.call(t, "publisher", http.MethodPut, "/o", "/o", map[string]any{"ids": ids}, AdminExamCategoryOrder).Code
	}
	require.Equal(t, http.StatusConflict, order(x.ID, fx.cats["ts10"]))
	require.Equal(t, http.StatusOK, order(fx.cats["olympic"], x.ID, fx.cats["ts10"], fx.cats["hsg9"]))
	require.Equal(t, "olympic", fx.list(t, "", "").Categories[0].Slug)
	del := fx.call(t, "publisher", http.MethodDelete, "/c/:id", fmt.Sprintf("/c/%d", x.ID), nil, AdminExamCategoryDelete)
	require.Equal(t, http.StatusOK, del.Code)

	list := fx.call(t, "editor", http.MethodGet, "/e", "/e", nil, AdminExamList).Body.String()
	require.Contains(t, list, `"slug":"draft"`)
	require.Contains(t, list, `"merged_into":"Tây Ninh"`)
}

type suggestionBody struct {
	Data, Dismissed []examSuggestionOut
	Unmatched       []struct{ Code string }
}

func (fx examFixture) suggestions(t *testing.T, as string) suggestionBody {
	t.Helper()
	w := fx.call(t, as, http.MethodGet, "/s", "/s", nil, AdminExamSuggestions)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body suggestionBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func (fx examFixture) rename(t *testing.T, names map[string]string) {
	t.Helper()
	for code, name := range names {
		require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", code).Update("name", name).Error)
	}
}

func TestExamSuggestions(t *testing.T) {
	fx := setupExamDB(t)
	require.NoError(t, db.DB.Exec("DELETE FROM exam_problem WHERE exam_id <> ?", fx.exams["tn"]).Error)
	require.NoError(t, db.DB.Model(&models.ExamCategory{}).Where("slug = ?", "ts10").Update("slug", "tuyen-sinh-10").Error)
	fx.rename(t, map[string]string{
		"a1": "TS10 Huế 2020 - Bài 1", "a2": "TS10 Huế 2020 - Bài 2", "hid": "TS10 Huế 2020 - Bài 3",
		"a3": "HSG9 Tây Ninh 2025 - Bài 2", "a4": "Di cư", "a5": "HSG9 Tây Ninh 2025 - Bài 1",
	})

	got := fx.suggestions(t, "editor")
	require.Len(t, got.Data, 2)
	add, fresh := got.Data[0], got.Data[1]
	require.Equal(t, fx.exams["tn"], add.Exam.ID)
	require.True(t, add.Exam.IsPublic)
	require.Len(t, add.Problems, 1)
	require.Nil(t, add.CategoryID, "the category hsg-thcs does not exist here")
	require.Nil(t, fresh.Exam)
	require.Equal(t, fx.cats["ts10"], *fresh.CategoryID)
	require.Equal(t, 2020, *fresh.Year)
	require.Equal(t, "province hue", fresh.Scope+" "+fresh.Place)
	require.Len(t, fresh.Problems, 2, "without the hidden problem")
	require.Equal(t, "a4", got.Unmatched[0].Code)

	act := func(h string, key string) int {
		handler := AdminExamSuggestionDismiss
		if h == "restore" {
			handler = AdminExamSuggestionRestore
		}
		return fx.call(t, "editor", http.MethodPost, "/s/x", "/s/x", map[string]any{"key": key}, handler).Code
	}
	require.Equal(t, http.StatusNotFound, act("dismiss", "nope"))
	require.Equal(t, http.StatusOK, act("dismiss", fresh.Key))
	got = fx.suggestions(t, "editor")
	require.Len(t, got.Data, 1)
	require.Equal(t, fresh.Key, got.Dismissed[0].Key)
	require.Equal(t, http.StatusOK, act("restore", fresh.Key))
	require.Len(t, fx.suggestions(t, "editor").Data, 2)

	require.Equal(t, http.StatusOK, act("dismiss", fresh.Key))
	require.Equal(t, http.StatusOK, act("dismiss", fresh.Key), "twice")
	fx.rename(t, map[string]string{"a4": "TS10 Huế 2020 - Bài 4"})
	require.Len(t, fx.suggestions(t, "editor").Data, 2, "a new problem opens it again")
}

// TestExamNothingLeaks is SC-006: no answer names a draft, a hidden problem or
// an exam made only of hidden problems to someone who may not see them.
func TestExamNothingLeaks(t *testing.T) {
	fx := setupExamDB(t)
	fx.rename(t, map[string]string{"hid": "HIDDENNAME", "org": "ORGNAME"})
	for _, as := range []string{"", "student", "member", "editor", "publisher"} {
		public := []string{}
		add := func(w *httptest.ResponseRecorder) { public = append(public, w.Body.String()) }
		for _, q := range []string{"", "?search=hiddenname", "?search=hue", "?place=ca-mau", "?year=2027"} {
			add(fx.call(t, as, http.MethodGet, "/exams", "/exams"+q, nil, ExamList))
		}
		for _, slug := range []string{"ts10", "secret", "draft"} {
			add(fx.call(t, as, http.MethodGet, "/exam/:slug", "/exam/"+slug, nil, ExamDetail))
			add(fx.call(t, as, http.MethodGet, "/exam/:slug/topics", "/exam/"+slug+"/topics", nil, ExamTopics))
		}
		for _, code := range []string{"a1", "a2", "hid", "org"} {
			add(fx.call(t, as, http.MethodGet, "/problem/:code/exams", "/problem/"+code+"/exams", nil, ProblemExams))
		}
		add(fx.call(t, as, http.MethodGet, "/sitemap", "/sitemap", nil, SitemapExams))
		all := strings.Join(public, "\n")
		for _, secret := range []string{"HIDDENNAME", `"hid"`, "TS10 Huế", "TS10 Cà Mau", "/exams/secret", "/exams/draft"} {
			require.NotContains(t, all, secret, as)
		}
		if as != "member" {
			require.NotContains(t, all, "ORGNAME", as)
		}
		if len(examPerms[as]) > 0 {
			admin := fx.call(t, as, http.MethodGet, "/s", "/s", nil, AdminExamSuggestions).Body.String() +
				fx.call(t, as, http.MethodGet, "/e/:id", fmt.Sprintf("/e/%d", fx.exams["ts10"]), nil, AdminExamDetail).Body.String()
			require.NotContains(t, admin, "HIDDENNAME", as)
			require.NotContains(t, admin, "ORGNAME", as)
		}
	}
}

// TestExamConcurrentSaves needs row locks, so it only runs on MariaDB.
func TestExamConcurrentSaves(t *testing.T) {
	if os.Getenv("EXAM_TEST_DSN") == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	fx := setupExamDB(t)
	race := func(n int, run func(i int) int) map[int]int {
		codes := make([]int, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() { defer wg.Done(); codes[i] = run(i) }()
		}
		wg.Wait()
		out := map[int]int{}
		for _, code := range codes {
			out[code]++
		}
		return out
	}
	stale := fx.body(t, "ts10", nil)
	require.Equal(t, map[int]int{200: 1, 409: 7}, race(8, func(int) int { return fx.save(t, "publisher", "ts10", stale).Code }))
	require.Equal(t, map[int]int{201: 1, 409: 7}, race(8, func(int) int {
		return fx.create(t, "editor", map[string]any{"slug": "same", "problems": fx.in("a1", "a2")}).Code
	}))

	// One exam leaves an address while others want it: nobody else gets it.
	away := fx.body(t, "la", map[string]any{"slug": "la-new"})
	require.Equal(t, map[int]int{200: 1, 409: 7}, race(8, func(i int) int {
		if i == 0 {
			return fx.save(t, "publisher", "la", away).Code
		}
		return fx.create(t, "editor", map[string]any{"slug": "la"}).Code
	}))

	// A category is not deleted under an exam that is being saved into it.
	empty := models.ExamCategory{Slug: "empty", Name: "Empty"}
	require.NoError(t, db.DB.Create(&empty).Error)
	got := race(2, func(i int) int {
		if i == 0 {
			return fx.create(t, "editor", map[string]any{"slug": "in-empty", "category_id": empty.ID}).Code
		}
		return fx.call(t, "publisher", http.MethodDelete, "/c/:id", fmt.Sprintf("/c/%d", empty.ID), nil, AdminExamCategoryDelete).Code
	})
	require.True(t, (got[201] == 1 && got[409] == 1) || (got[400] == 1 && got[200] == 1), "%v", got)
}
