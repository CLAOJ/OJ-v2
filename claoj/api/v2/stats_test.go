package v2

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// Submissions and accounts that are unlisted (admins, the test account) stay
// out of every site statistic.
func TestStats_LeaveOutUnlisted(t *testing.T) {
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	setupVisibilityDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Language{}, &models.Judge{}))
	require.NoError(t, db.DB.Create(&models.Language{Key: "CPP17", Name: "C++17"}).Error)
	problem := models.Problem{Code: "pub", Name: "P", IsPublic: true}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)

	_, listed := seedAccount(t, "listed", false, false)
	_, unlisted := seedAccount(t, "unlisted", false, false)
	require.NoError(t, db.DB.Model(&unlisted).Update("is_unlisted", true).Error)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("1 = 1").Update("last_login", time.Now()).Error)
	ac, wa := "AC", "WA"
	for _, s := range []struct {
		user   uint
		result *string
	}{{listed.ID, &ac}, {unlisted.ID, &wa}, {unlisted.ID, &ac}} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
			UserID: s.user, ProblemID: problem.ID, LanguageID: 1, Date: time.Now(), Result: s.result, Status: "D",
		}).Error)
	}

	r := gin.New()
	r.GET("/problem/:code", ProblemStats)
	r.GET("/overall", OverallStats)
	r.GET("/problems", ProblemStatsList)
	r.GET("/users", UserStats)
	r.GET("/judges", JudgeStats)
	get := func(path string) map[string]any {
		t.Helper()
		w := getAnon(r, path)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	only := func(rows any) map[string]any {
		t.Helper()
		require.Len(t, rows, 1)
		return rows.([]any)[0].(map[string]any)
	}

	require.EqualValues(t, 1, only(get("/problem/pub")["stats"])["count"])
	overall := get("/overall")
	require.EqualValues(t, 1, overall["total_users"])
	require.EqualValues(t, 1, overall["total_submissions"])
	row := only(get("/problems")["data"])
	require.EqualValues(t, 1, row["submissions"])
	require.EqualValues(t, 1, row["solvers"])

	// A ban leaves a reason; any other inactive account is unverified.
	banned, bannedProfile := seedAccount(t, "banned", false, false)
	pending, _ := seedAccount(t, "pending", false, false)
	pending2, _ := seedAccount(t, "pending2", false, false)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).
		Where("id IN ?", []uint{banned.ID, pending.ID, pending2.ID}).Update("is_active", false).Error)
	require.NoError(t, db.DB.Model(&bannedProfile).Update("ban_reason", "cheating").Error)
	users := get("/users")
	require.EqualValues(t, 4, users["total"])
	require.EqualValues(t, 1, users["active"])
	require.EqualValues(t, 1, users["banned"])
	require.EqualValues(t, 2, users["unverified"])

	for _, status := range []string{"QU", "P", "G"} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
			UserID: listed.ID, ProblemID: problem.ID, LanguageID: 1, Date: time.Now(), Status: status,
		}).Error)
	}
	judges := get("/judges")
	require.EqualValues(t, 3, judges["queue_size"])
	require.Equal(t, []any{}, judges["judges"], "an empty list is [], not null")
}

func TestRequireStatsAdmin(t *testing.T) {
	setupVisibilityDB(t)
	staff, _ := seedAccount(t, "staff", true, false)
	super, _ := seedAccount(t, "super", true, true)
	for id, want := range map[uint]int{staff.ID: http.StatusForbidden, super.ID: http.StatusOK} {
		r := gin.New()
		r.GET("/t", func(c *gin.Context) { c.Set("user_id", id) }, RequireStatsAdmin, func(c *gin.Context) { c.Status(http.StatusOK) })
		require.Equal(t, want, getAnon(r, "/t").Code)
	}
}
