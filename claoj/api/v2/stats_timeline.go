package v2

import (
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// statsZone is the day boundary of the site statistics: Vietnam, no DST.
var statsZone = time.FixedZone("ICT", 7*3600)

// maxDailyStatsDays bounds how many bars a daily chart may ask for.
const maxDailyStatsDays = 366

type timelineBucket struct {
	Date    string           `json:"date"` // first day of the bucket; weeks start on Monday
	Results map[string]int64 `json:"results"`
}

// statsBucketStart is the first day of the day, week or month holding d.
func statsBucketStart(d time.Time, group string) time.Time {
	switch group {
	case "week":
		return d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
	case "month":
		return d.AddDate(0, 0, 1-d.Day())
	}
	return d
}

// SubmissionTimeline - GET /api/v2/admin/stats/submissions?from=&to=&group=
// Graded submissions per day, week or month (Vietnam time), with the verdict
// and language split of the same range. from defaults to the first submission,
// to defaults to today; group defaults to what suits the length of the range.
// Superusers only, as v1 stats.all_data.
func SubmissionTimeline(c *gin.Context) {
	if !auth.GetAccess(c).IsSuperuser {
		c.JSON(http.StatusForbidden, apiUserError("only superusers can view site statistics"))
		return
	}
	now := time.Now().In(statsZone)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, statsZone)
	from, to := today, today

	if v := c.Query("to"); v != "" {
		d, err := time.ParseInLocation(time.DateOnly, v, statsZone)
		if err != nil {
			c.JSON(http.StatusBadRequest, apiUserError("to must be a date like 2026-01-31"))
			return
		}
		if d.Before(today) {
			to = d
		}
	}
	if v := c.Query("from"); v != "" {
		d, err := time.ParseInLocation(time.DateOnly, v, statsZone)
		if err != nil || d.Year() < 2000 {
			c.JSON(http.StatusBadRequest, apiUserError("from must be a date like 2026-01-31, not before 2000"))
			return
		}
		from = d
	} else {
		var first []models.Submission
		if err := db.DB.Select("date").Order("date").Limit(1).Find(&first).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if len(first) > 0 {
			f := first[0].Date.In(statsZone)
			from = time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, statsZone)
		}
	}
	if from.After(to) {
		c.JSON(http.StatusBadRequest, apiUserError("from must not be after to"))
		return
	}

	days := int(to.Sub(from).Hours()/24) + 1
	group := c.Query("group")
	switch group {
	case "":
		switch {
		case days <= 62:
			group = "day"
		case days <= maxDailyStatsDays:
			group = "week"
		default:
			group = "month"
		}
	case "day":
		if days > maxDailyStatsDays {
			c.JSON(http.StatusBadRequest, apiUserError("a daily chart covers at most 366 days"))
			return
		}
	case "week", "month":
	default:
		c.JSON(http.StatusBadRequest, apiUserError("group must be day, week or month"))
		return
	}

	localDay := "DATE_FORMAT(DATE_ADD(date, INTERVAL 7 HOUR), '%Y-%m-%d')"
	if db.DB.Dialector.Name() == "sqlite" {
		localDay = "strftime('%Y-%m-%d', date, '+7 hours')"
	}
	start, end := from.UTC(), to.AddDate(0, 0, 1).UTC()

	var rows []struct {
		D      string
		Result string
		Count  int64
	}
	if err := db.DB.Raw(`
		SELECT `+localDay+` AS d, result, COUNT(*) AS count
		FROM judge_submission
		WHERE date >= ? AND date < ? AND result IS NOT NULL
		  AND user_id NOT IN (SELECT id FROM judge_profile WHERE is_unlisted = 1)
		GROUP BY d, result
	`, start, end).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type languageCount struct {
		Language string `json:"language"`
		Count    int64  `json:"count"`
		ACCount  int64  `json:"ac_count"`
	}
	languages := []languageCount{}
	if err := db.DB.Raw(`
		SELECT l.name AS language, t.count, t.ac_count
		FROM (
			SELECT language_id, COUNT(*) AS count, SUM(CASE WHEN result = 'AC' THEN 1 ELSE 0 END) AS ac_count
			FROM judge_submission
			WHERE date >= ? AND date < ? AND result IS NOT NULL
			  AND user_id NOT IN (SELECT id FROM judge_profile WHERE is_unlisted = 1)
			GROUP BY language_id
		) t
		JOIN judge_language l ON l.id = t.language_id
		ORDER BY t.count DESC, l.name
	`, start, end).Scan(&languages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Every bucket of the range, empty ones too, so gaps show on the chart.
	buckets := []timelineBucket{}
	index := map[string]int{}
	for d := statsBucketStart(from, group); !d.After(to); {
		key := d.Format(time.DateOnly)
		index[key] = len(buckets)
		buckets = append(buckets, timelineBucket{Date: key, Results: map[string]int64{}})
		switch group {
		case "week":
			d = d.AddDate(0, 0, 7)
		case "month":
			d = d.AddDate(0, 1, 0)
		default:
			d = d.AddDate(0, 0, 1)
		}
	}
	for _, r := range rows {
		d, err := time.ParseInLocation(time.DateOnly, r.D, statsZone)
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		buckets[index[statsBucketStart(d, group).Format(time.DateOnly)]].Results[r.Result] += r.Count
	}

	c.JSON(http.StatusOK, gin.H{
		"from":        from.Format(time.DateOnly),
		"to":          to.Format(time.DateOnly),
		"group":       group,
		"buckets":     buckets,
		"by_language": languages,
	})
}
