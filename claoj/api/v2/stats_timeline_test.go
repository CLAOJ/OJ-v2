package v2

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestSubmissionTimeline(t *testing.T) {
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	setupVisibilityDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Language{}))
	require.NoError(t, db.DB.Create(&models.Language{Key: "CPP17", Name: "C++17"}).Error)
	_, listed := seedAccount(t, "listed", false, false)
	_, unlisted := seedAccount(t, "unlisted", false, false)
	require.NoError(t, db.DB.Model(&unlisted).Update("is_unlisted", true).Error)

	add := func(user uint, date, result string) {
		t.Helper()
		at, err := time.Parse(time.RFC3339, date)
		require.NoError(t, err)
		s := models.Submission{UserID: user, ProblemID: 1, LanguageID: 1, Date: at, Status: "D"}
		if result != "" {
			s.Result = &result
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	}
	add(listed.ID, "2026-01-31T16:59:59Z", "AC") // 31 Jan 23:59 in Vietnam
	add(listed.ID, "2026-01-31T17:00:00Z", "WA") // 1 Feb 00:00 in Vietnam, a Sunday
	add(listed.ID, "2026-02-02T03:00:00Z", "AC") // Monday
	add(listed.ID, "2026-02-02T03:00:00Z", "")   // not graded yet
	add(unlisted.ID, "2026-02-02T03:00:00Z", "AC")

	staff, _ := seedAccount(t, "staff", true, false)
	require.Equal(t, http.StatusForbidden, getAnon(authedRouter(staff.ID, http.MethodGet, "/t", SubmissionTimeline), "/t").Code)

	r := superRouter(1, http.MethodGet, "/t", SubmissionTimeline)
	type body struct {
		From, To, Group string
		Buckets         []timelineBucket
		ByLanguage      []struct {
			Language string
			Count    int64
			ACCount  int64 `json:"ac_count"`
		} `json:"by_language"`
	}
	get := func(query string) (b body) {
		t.Helper()
		w := getAnon(r, "/t"+query)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &b))
		return b
	}
	bucket := func(date string, results map[string]int64) timelineBucket {
		return timelineBucket{Date: date, Results: results}
	}

	day := get("?from=2026-01-31&to=2026-02-03")
	require.Equal(t, "day", day.Group)
	require.Equal(t, []timelineBucket{
		bucket("2026-01-31", map[string]int64{"AC": 1}),
		bucket("2026-02-01", map[string]int64{"WA": 1}),
		bucket("2026-02-02", map[string]int64{"AC": 1}),
		bucket("2026-02-03", map[string]int64{}),
	}, day.Buckets)
	require.Len(t, day.ByLanguage, 1)
	require.EqualValues(t, 3, day.ByLanguage[0].Count)
	require.EqualValues(t, 2, day.ByLanguage[0].ACCount)

	require.Equal(t, []timelineBucket{
		bucket("2026-01-26", map[string]int64{"AC": 1, "WA": 1}),
		bucket("2026-02-02", map[string]int64{"AC": 1}),
	}, get("?from=2026-01-31&to=2026-02-03&group=week").Buckets)
	require.Equal(t, []timelineBucket{
		bucket("2026-01-01", map[string]int64{"AC": 1}),
		bucket("2026-02-01", map[string]int64{"WA": 1, "AC": 1}),
	}, get("?from=2026-01-31&to=2026-02-03&group=month").Buckets)

	require.Equal(t, "2026-01-31", get("").From, "defaults to the first submission")
	require.Equal(t, "week", get("?from=2025-03-01&to=2026-02-03").Group)
	require.Equal(t, "month", get("?from=2024-01-01&to=2026-02-03").Group)

	for _, q := range []string{
		"?from=x", "?to=2026-13-01", "?from=1999-01-01", "?from=2026-02-02&to=2026-02-01",
		"?group=year", "?from=2024-01-01&to=2026-01-01&group=day",
	} {
		require.Equal(t, http.StatusBadRequest, getAnon(r, "/t"+q).Code, q)
	}
}
