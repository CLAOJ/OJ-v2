package v2

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The list counts tests like the submission page: accepted out of all run, and
// nothing while a submission is still being graded.
func TestSubmissionList_CountsTests(t *testing.T) {
	setupAdminSubmissionDB(t)
	_, p := seedAccount(t, "alice", false, false)
	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)

	for i, status := range []string{"D", "G"} { // the grading one is newer, so listed first
		s := models.Submission{UserID: p.ID, ProblemID: problem.ID, LanguageID: lang.ID, Status: status,
			Date: time.Now().Add(time.Duration(i) * time.Minute)}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
		for n, verdict := range []string{"AC", "AC", "WA", "SC"} {
			require.NoError(t, db.DB.Omit(clause.Associations).Create(
				&models.SubmissionTestCase{SubmissionID: s.ID, Case: n + 1, Status: verdict}).Error)
		}
	}

	code, rows, _ := listSubmissions(t, "?problem=p1")
	require.Equal(t, http.StatusOK, code)
	require.Len(t, rows, 2)
	require.Equal(t, []any{0.0, 0.0}, []any{rows[0]["tests_passed"], rows[0]["tests_total"]})
	require.Equal(t, []any{2.0, 4.0}, []any{rows[1]["tests_passed"], rows[1]["tests_total"]})
}

// best=1&sort=size: Kattis-style shortest solutions on the submissions list.
func TestSubmissionList_BestBySize(t *testing.T) {
	setupAdminSubmissionDB(t)

	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)

	cpp := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	py := models.Language{Key: "PY3", Name: "Python 3", Extension: "py"}
	text := models.Language{Key: "TEXT", Name: "Text", Extension: "txt", FileOnly: true}
	for _, l := range []*models.Language{&cpp, &py, &text} {
		require.NoError(t, db.DB.Create(l).Error)
	}

	profiles := map[string]models.Profile{}
	profile := func(name string) models.Profile {
		if p, ok := profiles[name]; ok {
			return p
		}
		_, p := seedAccount(t, name, false, false)
		profiles[name] = p
		return p
	}
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", profile("carol").ID).
		Update("is_unlisted", true).Error)

	now := time.Now()
	seq := 0
	// sub stores a submission whose source is `size` bytes long.
	sub := func(user string, lang models.Language, result string, points float64, size int) models.Submission {
		seq++
		runTime := 1.0
		s := models.Submission{
			UserID: profile(user).ID, ProblemID: problem.ID, LanguageID: lang.ID,
			Date: now.Add(time.Duration(seq) * time.Minute), Status: "D", Result: &result,
			Points: &points, Time: &runTime,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
		src := models.SubmissionSource{SubmissionID: s.ID, Source: strings.Repeat("x", size)}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&src).Error)
		return s
	}

	sub("alice", cpp, "AC", 100, 30)
	aliceBest := sub("alice", cpp, "AC", 100, 20)
	sub("alice", cpp, "AC", 100, 20)          // same size, later: alice keeps one row
	bobBest := sub("bob", cpp, "AC", 100, 20) // ties alice, submitted later
	sub("carol", cpp, "AC", 100, 5)           // unlisted profile
	sub("dave", cpp, "WA", 50, 3)             // partial points, not accepted
	erin := sub("erin", cpp, "AC", 100, 4)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = ?", erin.ID).
		Update("is_archived", true).Error)
	frankBest := sub("frank", py, "AC", 100, 10)
	sub("gina", text, "AC", 100, 1) // file-only language

	ids := func(rows []map[string]any) []float64 {
		out := []float64{}
		for _, r := range rows {
			out = append(out, r["id"].(float64))
		}
		return out
	}

	t.Run("one shortest AC per user, smallest first", func(t *testing.T) {
		code, rows, total := listSubmissions(t, "?problem=p1&best=1&sort=size")
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, float64(3), total)
		require.Equal(t, []float64{float64(frankBest.ID), float64(aliceBest.ID), float64(bobBest.ID)}, ids(rows))
		require.Equal(t, float64(10), rows[0]["source_size"])
		require.Equal(t, float64(20), rows[1]["source_size"])
	})

	t.Run("language filter ranks one language", func(t *testing.T) {
		_, rows, total := listSubmissions(t, "?problem=p1&best=1&sort=size&language=CPP17")
		require.Equal(t, float64(2), total)
		require.Equal(t, []float64{float64(aliceBest.ID), float64(bobBest.ID)}, ids(rows))
	})

	t.Run("best by points carries no size", func(t *testing.T) {
		_, rows, _ := listSubmissions(t, "?problem=p1&best=1")
		require.NotEmpty(t, rows)
		require.NotContains(t, rows[0], "source_size")
	})

	t.Run("sort=size needs a problem", func(t *testing.T) {
		_, rows, _ := listSubmissions(t, "?user=alice&best=1&sort=size")
		require.NotEmpty(t, rows)
		require.NotContains(t, rows[0], "source_size")
	})

	t.Run("sort=size needs best mode", func(t *testing.T) {
		_, rows, total := listSubmissions(t, "?problem=p1&sort=size")
		require.Equal(t, float64(seq-1), total, "all but unlisted carol's")
		require.NotContains(t, rows[0], "source_size")
	})
}

// GET /submissions/stats: v1's result chart, same filters as the list.
func TestSubmissionResultStats(t *testing.T) {
	setupAdminSubmissionDB(t)

	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)
	problem := models.Problem{Code: "p1", Name: "Problem", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	other := models.Problem{Code: "p2", Name: "Other", GroupID: group.ID, IsPublic: true, TimeLimit: 1, MemoryLimit: 256}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	cpp := models.Language{Key: "CPP17", Name: "C++17", Extension: "cpp"}
	py := models.Language{Key: "PY3", Name: "Python 3", Extension: "py"}
	require.NoError(t, db.DB.Create(&cpp).Error)
	require.NoError(t, db.DB.Create(&py).Error)
	_, alice := seedAccount(t, "alice", false, false)

	sub := func(prob models.Problem, lang models.Language, result *string) {
		s := models.Submission{UserID: alice.ID, ProblemID: prob.ID, LanguageID: lang.ID,
			Date: time.Now(), Status: "D", Result: result}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	}
	str := func(s string) *string { return &s }
	sub(problem, cpp, str("AC"))
	sub(problem, cpp, str("AC"))
	sub(problem, cpp, str("WA"))
	sub(problem, py, str("TLE"))
	sub(problem, cpp, nil) // still queued
	sub(other, cpp, str("AC"))

	stats := func(query string) (int, map[string]float64, float64) {
		t.Helper()
		router := authedRouter(0, http.MethodGet, "/submissions/stats", SubmissionResultStats)
		w := doRequest(router, http.MethodGet, "/submissions/stats"+query, "")
		if w.Code != http.StatusOK {
			return w.Code, nil, 0
		}
		var body struct {
			Data []struct {
				Result string  `json:"result"`
				Count  float64 `json:"count"`
			} `json:"data"`
			Total float64 `json:"total"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		counts := map[string]float64{}
		for _, r := range body.Data {
			counts[r.Result] = r.Count
		}
		return w.Code, counts, body.Total
	}

	t.Run("counts a problem's graded submissions", func(t *testing.T) {
		code, counts, total := stats("?problem=p1")
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, map[string]float64{"AC": 2, "WA": 1, "TLE": 1}, counts)
		require.Equal(t, float64(4), total)
	})

	t.Run("ignores the verdict filter and best mode", func(t *testing.T) {
		_, counts, _ := stats("?problem=p1&result=AC&best=1")
		require.Equal(t, map[string]float64{"AC": 2, "WA": 1, "TLE": 1}, counts)
	})

	t.Run("applies the language filter", func(t *testing.T) {
		_, counts, total := stats("?problem=p1&language=PY3")
		require.Equal(t, map[string]float64{"TLE": 1}, counts)
		require.Equal(t, float64(1), total)
	})

	t.Run("needs a scope", func(t *testing.T) {
		code, _, _ := stats("")
		require.Equal(t, http.StatusBadRequest, code)
	})
}
