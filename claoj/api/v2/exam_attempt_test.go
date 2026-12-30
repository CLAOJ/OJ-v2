package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func (fx examFixture) start(t *testing.T, as, slug string, body gin.H) *httptest.ResponseRecorder {
	t.Helper()
	return fx.call(t, as, http.MethodPost, "/exam/:slug/attempts", "/exam/"+slug+"/attempts", body, ExamAttemptStart)
}

// started starts an attempt that must be allowed and returns its id.
func (fx examFixture) started(t *testing.T, as, slug string, body gin.H) uint {
	t.Helper()
	w := fx.start(t, as, slug, body)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	return decode[struct{ ID uint }](t, w).ID
}

func (fx examFixture) finish(t *testing.T, as string, id uint) int {
	t.Helper()
	return fx.call(t, as, http.MethodPost, "/me/exam-attempt/:id/finish", fmt.Sprintf("/me/exam-attempt/%d/finish", id), nil, ExamAttemptFinish).Code
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), w.Body.String())
	return out
}

type attemptBody struct {
	attemptOut
	Running    bool
	Standing   *exam.Standing
	Comparison *struct {
		Comparable  bool
		Score       *float64
		MissingDays []int `json:"missing_days"`
		Reached     *string
	}
	Problems []attemptProblemOut
}

func (fx examFixture) attempt(t *testing.T, as string, id uint) (attemptBody, int) {
	t.Helper()
	w := fx.call(t, as, http.MethodGet, "/exam-attempt/:id", fmt.Sprint("/exam-attempt/", id), nil, ExamAttemptDetail)
	if w.Code != http.StatusOK {
		return attemptBody{}, w.Code
	}
	return decode[attemptBody](t, w), w.Code
}

// addSub stores a judged submission made now, or one held back in the attempt.
func (fx examFixture) addSub(t *testing.T, as, code, result string, points float64, heldBy uint) uint {
	t.Helper()
	time.Sleep(2 * time.Millisecond) // after the start, which is stored to the microsecond
	s := models.Submission{UserID: fx.profiles[as].ID, ProblemID: fx.problems[code].ID, Date: time.Now(), Status: "D", Result: &result, CasePoints: points, CaseTotal: 10}
	if heldBy != 0 {
		s.Status, s.Result, s.CasePoints, s.CaseTotal = models.StatusSubmitted, nil, 0, 0
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	require.NoError(t, db.DB.Create(&models.SubmissionTestCase{SubmissionID: s.ID, Case: 1, Status: result}).Error)
	if heldBy != 0 {
		require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: s.ID, AttemptID: heldBy, Judged: true}).Error)
	}
	return s.ID
}

func TestExamAttemptStart(t *testing.T) {
	fx := setupExamDB(t)
	require.NoError(t, db.DB.Model(&models.Exam{}).Where("slug = ?", "tn").Update("duration", 150).Error)
	for name, c := range map[string]struct {
		as, slug string
		body     gin.H
		want     int
	}{
		"guest":          {"", "tn", gin.H{"mode": "exam"}, http.StatusUnauthorized},
		"draft":          {"student", "draft", gin.H{"mode": "exam", "minutes": 60}, http.StatusNotFound},
		"hidden":         {"student", "secret", gin.H{"mode": "exam", "minutes": 60}, http.StatusNotFound},
		"mode":           {"student", "tn", gin.H{"mode": "x"}, http.StatusBadRequest},
		"own minutes":    {"student", "tn", gin.H{"mode": "exam", "minutes": 60}, http.StatusBadRequest},
		"no minutes":     {"student", "ts10", gin.H{"mode": "exam"}, http.StatusBadRequest},
		"too short":      {"student", "ts10", gin.H{"mode": "exam", "minutes": 14}, http.StatusBadRequest},
		"too long":       {"student", "ts10", gin.H{"mode": "exam", "minutes": 301}, http.StatusBadRequest},
		"which day":      {"student", "la", gin.H{"mode": "exam", "minutes": 60}, http.StatusBadRequest},
		"no such day":    {"student", "la", gin.H{"mode": "exam", "minutes": 60, "day": 3}, http.StatusBadRequest},
		"day of no days": {"student", "ts10", gin.H{"mode": "exam", "minutes": 60, "day": 1}, http.StatusBadRequest},
	} {
		w := fx.start(t, c.as, c.slug, c.body)
		require.Equal(t, c.want, w.Code, "%s: %s", name, w.Body.String())
	}
	var n int64
	require.NoError(t, db.DB.Model(&models.ExamAttempt{}).Count(&n).Error)
	require.Zero(t, n)

	id := fx.started(t, "student", "la", gin.H{"mode": "practice", "minutes": 60, "day": 2})
	got, _ := fx.attempt(t, "student", id)
	require.True(t, got.Running)
	require.True(t, got.OwnMinutes)
	require.Len(t, got.Problems, 1, "only that day")
	require.Equal(t, "a4", *got.Problems[0].Code)
	require.Equal(t, 100.0, got.MaxScore)

	w := fx.start(t, "student", "tn", gin.H{"mode": "exam"})
	require.Equal(t, http.StatusConflict, w.Code)
	conflict := decode[struct {
		Code string
		ID   uint
	}](t, w)
	require.Equal(t, "attempt_running", conflict.Code)
	require.Equal(t, id, conflict.ID)

	require.Equal(t, http.StatusNotFound, fx.finish(t, "member", id))
	require.Equal(t, http.StatusOK, fx.finish(t, "student", id))
	var ended models.ExamAttempt
	require.NoError(t, db.DB.First(&ended, id).Error)
	require.Equal(t, http.StatusOK, fx.finish(t, "student", id), "twice")
	var again models.ExamAttempt
	require.NoError(t, db.DB.First(&again, id).Error)
	require.True(t, ended.EndsAt.Equal(again.EndsAt), "an ended attempt keeps its end")

	id = fx.started(t, "student", "tn", gin.H{"mode": "exam"})
	got, _ = fx.attempt(t, "student", id)
	require.False(t, got.OwnMinutes)
	require.Equal(t, 150*60, got.Seconds)

	// The exam changes and disappears; the attempt keeps what it began with.
	require.NoError(t, db.DB.Where("exam_id = ?", fx.exams["tn"]).Delete(&models.ExamProblem{}).Error)
	require.NoError(t, db.DB.Delete(&models.Exam{}, fx.exams["tn"]).Error)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "a5").Update("is_public", false).Error)
	got, status := fx.attempt(t, "student", id)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "HSG9 Tây Ninh 2025", got.Exam.Name)
	require.Nil(t, got.Exam.Slug)
	require.Len(t, got.Problems, 1)
	require.Nil(t, got.Problems[0].Code)
	require.Nil(t, got.Problems[0].Name)
}

func TestExamAttemptAndContests(t *testing.T) {
	fx := setupExamDB(t)
	join := func() int {
		var contest models.Contest
		require.NoError(t, db.DB.Last(&contest).Error)
		return fx.call(t, "student", http.MethodPost, "/contest/:key/join", "/contest/"+contest.Key+"/join", nil, ContestJoin).Code
	}
	body := gin.H{"mode": "practice", "minutes": 60}
	fx.enterContest(t, time.Now().Add(-time.Minute), 0, "a5")
	w := fx.start(t, "student", "olp", body)
	require.Equal(t, http.StatusConflict, w.Code)
	require.Equal(t, "in_contest", decode[struct{ Code string }](t, w).Code)

	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["student"].ID).Update("current_contest_id", nil).Error)
	id := fx.started(t, "student", "olp", body)
	require.Equal(t, http.StatusConflict, join())
	fx.finish(t, "student", id)
	require.Equal(t, http.StatusOK, join())
}

func TestExamAttemptResults(t *testing.T) {
	fx := setupExamDB(t)
	fx.submit(t, "student", "a2", "AC", 100, false) // before the attempt
	time.Sleep(2 * time.Millisecond)
	require.NoError(t, db.DB.Exec("UPDATE exam_problem SET max_score = 7 WHERE exam_id = ?", fx.exams["ts10"]).Error)
	id := fx.started(t, "student", "ts10", gin.H{"mode": "practice", "minutes": 60})
	right := fx.addSub(t, "student", "a1", "AC", 10, 0)
	broken := fx.addSub(t, "student", "a1", "CE", 0, 0)
	fx.addSub(t, "student", "a5", "AC", 10, 0) // not in the exam
	fx.addSub(t, "member", "a2", "AC", 10, 0)

	got, _ := fx.attempt(t, "student", id)
	require.Equal(t, 7.0, *got.Score)
	require.Equal(t, 14.0, got.MaxScore)
	require.Equal(t, right, *got.Problems[0].SubmissionID)
	require.False(t, got.Problems[0].SolvedBefore)
	require.True(t, got.Problems[1].SolvedBefore)
	require.Equal(t, 1, got.Problems[0].Submissions) // the compile error does not count, but is listed
	require.Equal(t, []uint{right, broken}, got.Problems[0].SubmissionIDs)
	require.Nil(t, got.Problems[1].SubmissionID)
	require.NotNil(t, got.Problems[1].SubmissionIDs)
	require.Empty(t, got.Problems[1].SubmissionIDs)
	require.Equal(t, 0.0, *got.Problems[1].Score)

	for as, want := range map[string]int{"member": 404, "editor": 404, "staff": 200} {
		_, status := fx.attempt(t, as, id)
		require.Equal(t, want, status, as)
	}
	fx.finish(t, "student", id)
	fx.addSub(t, "student", "a2", "AC", 10, 0) // too late
	got, _ = fx.attempt(t, "student", id)
	require.Equal(t, 7.0, *got.Score)
	require.Less(t, got.Seconds, 60)
}

func TestMyExamAttempts(t *testing.T) {
	fx := setupExamDB(t)
	type listBody struct {
		Data       []attemptOut
		Total      int
		Best       []struct{ Score float64 }
		Comparison *struct{ Reached *string }
	}
	list := func(as, query string) listBody {
		w := fx.call(t, as, http.MethodGet, "/me/exam-attempts", "/me/exam-attempts"+query, nil, MyExamAttempts)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		return decode[listBody](t, w)
	}
	body := gin.H{"mode": "practice", "minutes": 60}
	first := fx.started(t, "student", "olp", body)
	fx.addSub(t, "student", "a1", "AC", 10, 0)
	require.Zero(t, list("student", "").Total, "a running one is not listed")
	fx.finish(t, "student", first)
	time.Sleep(2 * time.Millisecond)
	second := fx.started(t, "student", "olp", body)
	fx.finish(t, "student", second)
	time.Sleep(2 * time.Millisecond)
	other := fx.started(t, "student", "tn", body)
	fx.finish(t, "student", other)

	all := list("student", "")
	require.Equal(t, 3, all.Total)
	require.Equal(t, []uint{other, second, first}, []uint{all.Data[0].ID, all.Data[1].ID, all.Data[2].ID})
	one := list("student", "?exam=olp")
	require.Equal(t, 2, one.Total)
	require.False(t, one.Data[0].Best)
	require.True(t, one.Data[1].Best)
	require.Equal(t, 100.0, one.Best[0].Score)
	require.Nil(t, one.Comparison)
	require.Empty(t, list("student", "?exam=olp&page=9223372036854775807").Data)
	require.Empty(t, list("member", "?exam=olp").Data)

	require.NoError(t, db.DB.Model(&models.Exam{ID: fx.exams["olp"]}).Select("cutoffs", "original_count").
		Updates(models.Exam{Cutoffs: []models.ExamCutoff{{Name: "Vàng", Score: 90}}, OriginalCount: ptr(1)}).Error)
	require.NoError(t, db.DB.Exec("UPDATE exam_problem SET max_score = 100 WHERE exam_id = ?", fx.exams["olp"]).Error)
	require.Equal(t, "Vàng", *list("student", "?exam=olp").Comparison.Reached, "with the best attempt")
	got, _ := fx.attempt(t, "student", second)
	require.Equal(t, 0.0, *got.Comparison.Score, "about this attempt")
	require.Nil(t, got.Comparison.Reached)
}

func ptr[T any](x T) *T { return &x }

// What a running attempt closes, and that it opens again.
func TestExamAttemptClosesHelp(t *testing.T) {
	fx := setupExamDB(t)
	yesterday := time.Now().Add(-24 * time.Hour)
	topic := models.ProblemType{Name: "dp", FullName: "Quy hoạch động"}
	require.NoError(t, db.DB.Create(&topic).Error)
	language := models.Language{Key: "CPP17", Name: "C++17"}
	require.NoError(t, db.DB.Create(&language).Error)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("1 = 1").Update("is_active", true).Error)
	for _, code := range []string{"a1", "a5"} {
		p := fx.problems[code]
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Solution{ProblemID: p.ID, IsPublic: true, PublishOn: &yesterday, Content: "x"}).Error)
		require.NoError(t, db.DB.Table("judge_problem_types").Create(map[string]any{"problem_id": p.ID, "problemtype_id": topic.ID}).Error)
		for _, page := range []string{"p:", "s:"} {
			require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Comment{AuthorID: fx.profiles["member"].ID, Page: page + code, Body: "hint", Time: yesterday}).Error)
		}
	}
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("1 = 1").Update("submission_source_visibility_mode", "A").Error)
	theirs := map[string]uint{"a1": fx.addSub(t, "member", "a1", "AC", 10, 0), "a5": fx.addSub(t, "member", "a5", "AC", 10, 0)}
	mine := fx.addSub(t, "student", "a1", "WA", 5, 0)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("1 = 1").Update("language_id", language.ID).Error)

	get := func(route, target string, h gin.HandlerFunc) (int, string) {
		w := fx.call(t, "student", http.MethodGet, route, target, nil, h)
		return w.Code, w.Body.String()
	}
	check := func(code string, open bool) {
		t.Helper()
		contains := func(what, body, part string) {
			t.Helper()
			if open {
				require.Contains(t, body, part, what)
			} else {
				require.NotContains(t, body, part, what)
			}
		}
		_, body := get("/problem/:code", "/problem/"+code, ProblemDetail)
		require.Contains(t, body, `"code":"`+code+`"`)
		contains("topics on the problem", body, "Quy hoạch động")
		_, body = get("/problems", "/problems?search="+code, ProblemList)
		require.Contains(t, body, `"code":"`+code+`"`)
		contains("topics in the list", body, "Quy hoạch động")
		_, body = get("/problems", fmt.Sprintf("/problems?type=%d", topic.ID), ProblemList)
		contains("the topic filter", body, `"code":"`+code+`"`)
		_, body = get("/problem/:code/solution/exists", "/problem/"+code+"/solution/exists", ProblemSolutionExists)
		contains("the editorial's link", body, `"exists":true`)
		status, _ := get("/problem/:code/solution", "/problem/"+code+"/solution", ProblemSolution)
		require.Equal(t, open, status == http.StatusOK, "the editorial")
		_, body = get("/problem/:code/exams", "/problem/"+code+"/exams", ProblemExams)
		contains("its exams", body, `"slug"`)
		for _, page := range []string{"p:", "s:"} {
			_, body = get("/comments", "/comments?page_filter="+page+code+"&page="+page+code, CommentList)
			contains("comments", body, "hint")
		}
		_, body = get("/submissions", "/submissions?problem="+code, SubmissionList)
		contains("their submissions", body, `"user":"member"`)
		status, _ = get("/submission/:id", fmt.Sprint("/submission/", theirs[code]), SubmissionDetail)
		require.Equal(t, open, status == http.StatusOK, "their source")
	}
	check("a1", true)
	id := fx.started(t, "student", "olp", gin.H{"mode": "practice", "minutes": 60})
	check("a1", false)
	check("a5", true)
	status, _ := get("/submission/:id", fmt.Sprint("/submission/", mine), SubmissionDetail)
	require.Equal(t, http.StatusOK, status, "their own stay open")
	_, body := get("/exam/:slug", "/exam/olp", ExamDetail)
	require.Contains(t, body, `"has_editorial":false`)
	_, body = get("/exam/:slug/topics", "/exam/olp/topics", ExamTopics)
	require.JSONEq(t, `{"data":{"a1":[]}}`, body)
	fx.finish(t, "student", id)
	check("a1", true)
}

// Whatever is asked, a right and a wrong submission give the same answer.
func TestHeldSubmissionsAreAlike(t *testing.T) {
	answers := func(result string, points float64) (out []string) {
		fx := setupExamDB(t)
		language := models.Language{Key: "CPP17", Name: "C++17"}
		require.NoError(t, db.DB.Create(&language).Error)
		require.NoError(t, db.DB.Model(&models.Problem{}).Where("1 = 1").Update("submission_source_visibility_mode", "A").Error)
		id := fx.started(t, "student", "olp", gin.H{"mode": "exam", "minutes": 60})
		sub := fx.addSub(t, "student", "a1", result, points, id)
		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = ?", sub).Updates(map[string]any{"language_id": language.ID}).Error)
		attempt, _ := fx.attempt(t, "student", id)
		require.True(t, attempt.Pending)
		require.Nil(t, attempt.Score)
		require.Nil(t, attempt.Problems[0].Score)
		require.Equal(t, 1, attempt.Problems[0].Submissions)
		require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = ?", sub).Update("date", at).Error)

		for _, as := range []string{"student", "member", "staff", "admin", ""} {
			for _, r := range []struct {
				route, target string
				h             gin.HandlerFunc
			}{
				{"/submission/:id", fmt.Sprint("/submission/", sub), SubmissionDetail},
				{"/submissions", "/submissions?problem=a1", SubmissionList},
				{"/submissions", "/submissions?problem=a1&result=AC", SubmissionList},
				{"/submissions", "/submissions?problem=a1&best=1", SubmissionList},
				{"/submissions/stats", "/submissions/stats?problem=a1", SubmissionResultStats},
				{"/problems", "/problems?status=solved", ProblemList},
				{"/problems", "/problems", ProblemList},
				{"/problem/:code", "/problem/a1", ProblemDetail},
				{"/exam/:slug", "/exam/olp", ExamDetail},
				{"/exams", "/exams", ExamList},
				{"/user/:user/solved", "/user/student/solved", UserSolvedProblems},
				{"/admin/submission/:id", fmt.Sprint("/admin/submission/", sub), AdminSubmissionDetail},
				{"/admin/problem/:code/diff", "/admin/problem/a1/diff", AdminProblemSubmissionDiff},
			} {
				w := fx.call(t, as, http.MethodGet, r.route, r.target, nil, r.h)
				if as == "admin" || (as == "student" && !strings.HasPrefix(r.target, "/admin")) {
					require.Equal(t, http.StatusOK, w.Code, "%s as %s: %s", r.target, as, w.Body.String())
				}
				out = append(out, fmt.Sprintf("%s as %q: %d %s", r.target, as, w.Code, w.Body.String()))
			}
		}
		require.Contains(t, out[0], `"held":true`)
		require.Contains(t, out[0], `"test_cases":[]`)
		return out
	}
	right, wrong := answers("AC", 10), answers("WA", 0)
	require.Equal(t, len(right), len(wrong))
	for i := range right {
		require.Equal(t, right[i], wrong[i])
	}
}

func TestSubmitHoldsBackInExamMode(t *testing.T) {
	for mode, want := range map[string]bool{"exam": true, "practice": false} {
		fx := setupSubmitDB(t)
		require.NoError(t, db.DB.AutoMigrate(&models.ExamAttempt{}))
		var profile models.Profile
		require.NoError(t, db.DB.Where("user_id = ?", fx.userID).First(&profile).Error)
		a := models.ExamAttempt{UserID: profile.ID, ExamID: 1, ExamName: "E", Mode: mode, Minutes: 60, StartedAt: time.Now().Add(-time.Minute), EndsAt: time.Now().Add(time.Hour)}
		require.NoError(t, db.DB.Create(&a).Error)
		submit := func() bool {
			w := doRequest(authedRouter(fx.userID, http.MethodPost, "/problem/:code/submit", Submit), http.MethodPost,
				"/problem/"+fx.problem.Code+"/submit", `{"language":"C","source":"int main(){}"}`)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			require.NoError(t, db.DB.Model(&models.Submission{}).Where("1 = 1").Update("status", "D").Error)
			return decode[struct{ Held bool }](t, w).Held
		}
		require.False(t, submit(), "a problem outside the exam")
		require.NoError(t, db.DB.Create(&models.ExamAttemptProblem{AttemptID: a.ID, ProblemID: fx.problem.ID, MaxScore: 100}).Error)
		require.Equal(t, want, submit())
		var n int64
		require.NoError(t, db.DB.Model(&models.ExamHeldSubmission{}).Count(&n).Error)
		require.Equal(t, want, n == 1)
		require.NoError(t, db.DB.Model(&a).Update("ends_at", time.Now()).Error)
		require.False(t, submit(), "after the end")
	}
}

func TestExamAttemptStanding(t *testing.T) {
	fx := setupExamDB(t)
	sit := func(as, mode string, points ...float64) uint {
		id := fx.started(t, as, "la", gin.H{"mode": mode, "minutes": 60, "day": 2})
		for _, p := range points {
			fx.addSub(t, as, "a4", "WA", p, 0)
		}
		time.Sleep(2 * time.Millisecond)
		require.Equal(t, http.StatusOK, fx.finish(t, as, id))
		return id
	}
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "a4").Update("partial", true).Error)
	first := sit("member", "practice", 3, 1) // the best: 3
	got, _ := fx.attempt(t, "member", first)
	require.Nil(t, got.Standing, "nobody to compare with")

	sit("member", "exam", 9, 5) // the last: 5
	sit("editor", "exam", 5)
	sit("editor", "exam") // nothing submitted
	waiting := fx.started(t, "staff", "la", gin.H{"mode": "exam", "minutes": 60, "day": 2})
	fx.addSub(t, "staff", "a4", "AC", 10, waiting)
	fx.finish(t, "staff", waiting)
	other := fx.started(t, "staff", "la", gin.H{"mode": "practice", "minutes": 60, "day": 1})
	fx.finish(t, "staff", other)

	mine := sit("student", "exam", 5)
	got, _ = fx.attempt(t, "student", mine)
	require.Equal(t, &exam.Standing{HigherThan: 33, Attempts: 3}, got.Standing, "an equal score is not lower")
	got, _ = fx.attempt(t, "staff", waiting)
	require.Nil(t, got.Standing, "no result yet")
	running := fx.started(t, "student", "la", gin.H{"mode": "practice", "minutes": 60, "day": 2})
	fx.addSub(t, "student", "a4", "AC", 10, 0)
	got, _ = fx.attempt(t, "student", running)
	require.Nil(t, got.Standing, "not over")
}

func TestExamFinishAchievements(t *testing.T) {
	fx := setupExamDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Achievement{}, &models.UserAchievement{}, &models.Notification{}))
	for _, key := range []string{achievement.ExamTakerKey, achievement.ExamStrictKey} {
		require.NoError(t, db.DB.Create(&models.Achievement{Key: key, Builtin: true, Kind: "builtin", Active: true, Levels: "[1,5]", CreatedAt: time.Now()}).Error)
	}
	unlocked := func(as string) (keys []string) {
		require.NoError(t, db.DB.Table("user_achievement ua").Joins("JOIN achievement a ON a.id = ua.achievement_id").
			Where("ua.user_id = ?", fx.profiles[as].ID).Order("a.id").Pluck("a.key", &keys).Error)
		return keys
	}
	sit := func(as, mode string, held bool, minutes int) {
		id := fx.started(t, as, "tn", gin.H{"mode": mode, "minutes": 60})
		heldBy := uint(0)
		if held {
			heldBy = id
		}
		fx.addSub(t, as, "a5", "AC", 10, heldBy)
		require.Empty(t, unlocked(as), "not before the end")
		require.NoError(t, db.DB.Model(&models.ExamAttempt{}).Where("id = ?", id).
			UpdateColumn("started_at", time.Now().Add(-time.Duration(minutes)*time.Minute)).Error)
		require.Equal(t, http.StatusOK, fx.finish(t, as, id))
	}
	sit("student", "practice", false, 29)
	require.Empty(t, unlocked("student"), "too short")
	sit("student", "practice", false, 31)
	require.Equal(t, []string{achievement.ExamTakerKey}, unlocked("student"))
	sit("member", "exam", true, 31)
	require.Empty(t, unlocked("member"), "its result is still held back")
	sit("editor", "exam", false, 31)
	require.Equal(t, []string{achievement.ExamTakerKey, achievement.ExamStrictKey}, unlocked("editor"))
}
