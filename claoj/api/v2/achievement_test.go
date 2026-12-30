package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func setupAchievementAPI(t *testing.T) {
	t.Helper()
	achievementBackfillAsync = false
	t.Cleanup(func() { achievementBackfillAsync = true })
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.ProblemGroup{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{}, &models.ProblemType{},
		&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.ContestParticipation{}, &models.Rating{},
		&models.UserStreak{}, &models.StreakFreezeGrant{}, &models.Notification{},
		&models.Achievement{}, &models.UserAchievement{}, &models.FeaturedAchievement{}, &models.MiscConfig{},
		&models.Ticket{}, // the bug_hunter rule reads judge_ticket
		&models.ExamAttempt{}, &models.ExamAttemptProblem{},
	))
	require.NoError(t, achievement.Seed(db.DB))
}

var achProblemSeq int

func newAchProblem(t *testing.T, public bool) models.Problem {
	t.Helper()
	achProblemSeq++
	code := "ach" + strconv.Itoa(achProblemSeq)
	p := models.Problem{
		Code: code, Name: code, GroupID: 1, TimeLimit: 1, MemoryLimit: 256,
		Points: 100, IsPublic: public,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	return p
}

func addAchAC(t *testing.T, profileID uint, problemID uint, at time.Time) {
	t.Helper()
	result := "AC"
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
		UserID: profileID, ProblemID: problemID, LanguageID: 1, Date: at, Status: "D", Result: &result,
	}).Error)
}

func TestUserAchievements_ShapeAndRarity(t *testing.T) {
	setupAchievementAPI(t)
	_, profile := seedAccount(t, "solver", false, false)
	for i := 0; i < 10; i++ {
		p := newAchProblem(t, true)
		addAchAC(t, profile.ID, p.ID, time.Now())
	}
	require.NoError(t, achievement.Sweep(db.DB, time.Now(), time.Now()))

	w, body := profileGet(t, 0, "/user/solver/achievements", "/user/:user/achievements", UserAchievements)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	items, ok := body["items"].([]any)
	require.True(t, ok)
	var solver map[string]any
	for _, raw := range items {
		item := raw.(map[string]any)
		if item["key"] == "solver" {
			solver = item
		}
	}
	require.NotNil(t, solver, "solver is listed")
	require.Equal(t, float64(1), solver["level"])
	require.Equal(t, float64(10), solver["value"])
	require.Equal(t, float64(20), solver["next_threshold"])
	require.Equal(t, float64(100), solver["rarity"], "rarity is for the level the user holds")
	require.Equal(t, []any{float64(100), float64(0), float64(0), float64(0), float64(0), float64(0), float64(0), float64(0)}, solver["rarity_by_level"])
	require.Equal(t, float64(1), solver["holders"], "holders count the same level as rarity")
	require.Equal(t, []any{float64(1), float64(0), float64(0), float64(0), float64(0), float64(0), float64(0), float64(0)}, solver["holders_by_level"])
	require.Equal(t, []any{float64(10), float64(20), float64(50), float64(100), float64(200), float64(500), float64(1000), float64(2000)}, solver["levels"])
	require.NotNil(t, solver["unlocked_at"])
	require.Equal(t, false, solver["hidden"])
	require.Equal(t, "Nhà giải thuật", solver["name"], "vi is the default locale")

	enRouter := gin.New()
	enRouter.GET("/user/:user/achievements", func(c *gin.Context) {
		c.Request.Header.Set("Accept-Language", "en-US")
		UserAchievements(c)
	})
	enW := doRequest(enRouter, http.MethodGet, "/user/solver/achievements", "")
	require.Equal(t, http.StatusOK, enW.Code)
	enBody := map[string]any{}
	require.NoError(t, json.Unmarshal(enW.Body.Bytes(), &enBody))
	enItems := enBody["items"].([]any)
	for _, raw := range enItems {
		item := raw.(map[string]any)
		if item["key"] == "solver" {
			require.Equal(t, "Solver", item["name"])
		}
	}

	require.Equal(t, []any{}, body["featured"])
}

func TestUserAchievements_HiddenNotLeaked(t *testing.T) {
	setupAchievementAPI(t)
	_, first := seedAccount(t, "first", false, false)
	_, target := seedAccount(t, "target", false, false)
	problem := newAchProblem(t, true)
	addAchAC(t, first.ID, problem.ID, time.Now().Add(-time.Hour))
	addAchAC(t, target.ID, problem.ID, time.Now())

	w, body := profileGet(t, 0, "/user/target/achievements", "/user/:user/achievements", UserAchievements)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "pioneer", "locked hidden keys never leak")
	require.NotContains(t, w.Body.String(), "Người tiên phong")
	require.NotContains(t, w.Body.String(), "Pioneer")
	require.GreaterOrEqual(t, body["hidden_remaining"].(float64), float64(1))

	// Unlock pioneer: first eligible solve on a fresh problem.
	fresh := newAchProblem(t, true)
	addAchAC(t, target.ID, fresh.ID, time.Now())
	require.NoError(t, achievement.Check(db.DB, target.ID, achievement.EventAC{
		ProfileID: target.ID, ProblemID: fresh.ID,
	}, false))

	w, body = profileGet(t, 0, "/user/target/achievements", "/user/:user/achievements", UserAchievements)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "pioneer", "an unlocked hidden achievement appears")
	found := false
	for _, raw := range body["items"].([]any) {
		item := raw.(map[string]any)
		if item["key"] == "pioneer" {
			found = true
			require.Equal(t, true, item["hidden"])
			require.Equal(t, float64(1), item["level"])
		}
	}
	require.True(t, found)
}

func TestFeatured_RejectsLockedAndTooMany(t *testing.T) {
	setupAchievementAPI(t)
	user, profile := seedAccount(t, "solver", false, false)
	problem := newAchProblem(t, true)
	addAchAC(t, profile.ID, problem.ID, time.Now())
	require.NoError(t, achievement.Check(db.DB, profile.ID, achievement.EventBackfill{}, false))

	router := authedRouter(user.ID, http.MethodPut, "/me/featured-achievements", FeaturedAchievementsUpdate)
	w := doRequest(router, http.MethodPut, "/me/featured-achievements", `{"keys":["a","b","c","d"]}`)
	require.Equal(t, http.StatusBadRequest, w.Code)

	w = doRequest(router, http.MethodPut, "/me/featured-achievements", `{"keys":["solver"]}`)
	require.Equal(t, http.StatusBadRequest, w.Code, "a locked achievement cannot be featured")

	w = doRequest(router, http.MethodPut, "/me/featured-achievements", `{"keys":["first_blood"]}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestFeatured_RevokeRemoves(t *testing.T) {
	setupAchievementAPI(t)
	user, profile := seedAccount(t, "solver", false, false)

	manual := models.Achievement{
		Key: "custom:revokable", Kind: "manual", NameVi: "Tự chọn", NameEn: "Manual",
		Active: true, CreatedAt: time.Now(),
	}
	require.NoError(t, db.DB.Create(&manual).Error)
	require.NoError(t, achievement.Award(db.DB, manual.ID, profile.ID, profile.ID))

	router := authedRouter(user.ID, http.MethodPut, "/me/featured-achievements", FeaturedAchievementsUpdate)
	w := doRequest(router, http.MethodPut, "/me/featured-achievements", `{"keys":["custom:revokable"]}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	require.NoError(t, achievement.Revoke(db.DB, manual.ID, profile.ID))

	w = doRequest(router, http.MethodPut, "/me/featured-achievements", `{"keys":["custom:revokable"]}`)
	require.Equal(t, http.StatusBadRequest, w.Code, "a revoked badge is locked again")

	var n int64
	require.NoError(t, db.DB.Model(&models.FeaturedAchievement{}).
		Where("user_id = ?", profile.ID).Count(&n).Error)
	require.Zero(t, n)
}

func adminAchievementRouter(userID uint, method, path string, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Handle(method, path,
		func(c *gin.Context) { c.Set("user_id", userID); c.Next() },
		auth.RequirePerm("judge.manage_achievements"),
		handler,
	)
	return r
}

func TestAdminAchievement_PermRequired(t *testing.T) {
	setupAchievementAPI(t)
	staff, _ := seedAccount(t, "staff", true, false)
	root, _ := seedAccount(t, "root", true, true)

	router := adminAchievementRouter(staff.ID, http.MethodGet, "/admin/achievements", AdminAchievementList)
	w := doRequest(router, http.MethodGet, "/admin/achievements", "")
	require.Equal(t, http.StatusForbidden, w.Code)

	router = adminAchievementRouter(root.ID, http.MethodGet, "/admin/achievements", AdminAchievementList)
	w = doRequest(router, http.MethodGet, "/admin/achievements", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestAdminAchievement_CreateTemplateValidates(t *testing.T) {
	setupAchievementAPI(t)
	root, _ := seedAccount(t, "root", true, true)
	router := adminAchievementRouter(root.ID, http.MethodPost, "/admin/achievements", AdminAchievementCreate)

	w := doRequest(router, http.MethodPost, "/admin/achievements",
		`{"name_vi":"x","name_en":"x","kind":"template","template":"nope","params":{}}`)
	require.Equal(t, http.StatusBadRequest, w.Code)

	w = doRequest(router, http.MethodPost, "/admin/achievements",
		`{"name_vi":"x","name_en":"x","kind":"template","template":"type_count","params":{"type_id":1}}`)
	require.Equal(t, http.StatusBadRequest, w.Code, "n is required")

	w = doRequest(router, http.MethodPost, "/admin/achievements",
		`{"name_vi":"x","name_en":"x","kind":"template","template":"type_count","params":{"type_id":1,"n":2}}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	resp := map[string]any{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	key := resp["data"].(map[string]any)["key"].(string)
	require.True(t, strings.HasPrefix(key, "custom:"))
	var row models.Achievement
	require.NoError(t, db.DB.Where("`key` = ?", key).First(&row).Error)
	require.Equal(t, "type_count", row.Template)
	require.False(t, row.Builtin)
}

func TestAdminAchievement_BuiltinOnlyHiddenActive(t *testing.T) {
	setupAchievementAPI(t)
	root, _ := seedAccount(t, "root", true, true)
	var solver models.Achievement
	require.NoError(t, db.DB.Where("`key` = ?", "solver").First(&solver).Error)

	router := adminAchievementRouter(root.ID, http.MethodPatch, "/admin/achievements/:id", AdminAchievementUpdate)
	target := "/admin/achievements/" + strconv.Itoa(int(solver.ID))

	w := doRequest(router, http.MethodPatch, target, `{"name_en":"Hacked"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)

	w = doRequest(router, http.MethodPatch, target, `{"hidden":true}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var reloaded models.Achievement
	require.NoError(t, db.DB.First(&reloaded, solver.ID).Error)
	require.True(t, reloaded.Hidden)
	require.Equal(t, "Solver", reloaded.NameEn)
}

func TestEnqueueAchievementBackfill_UsesCapturedDB(t *testing.T) {
	setupAchievementAPI(t)
	root, _ := seedAccount(t, "root", true, true)
	_, solver := seedAccount(t, "solver", false, false)
	problem := newAchProblem(t, true)
	addAchAC(t, solver.ID, problem.ID, time.Now())

	router := adminAchievementRouter(root.ID, http.MethodPost, "/admin/achievements", AdminAchievementCreate)
	w := doRequest(router, http.MethodPost, "/admin/achievements",
		`{"name_vi":"x","name_en":"x","kind":"template","template":"problem_group_complete","params":{"group_id":1}}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	resp := map[string]any{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	key := resp["data"].(map[string]any)["key"].(string)
	var row models.Achievement
	require.NoError(t, db.DB.Where("`key` = ?", key).First(&row).Error)

	var n int64
	require.NoError(t, db.DB.Model(&models.UserAchievement{}).
		Where("user_id = ? AND achievement_id = ?", solver.ID, row.ID).Count(&n).Error)
	require.Equal(t, int64(1), n, "the backfill stored a holder row in the test DB")
}

func TestAdminAchievement_AwardManualOnly(t *testing.T) {
	setupAchievementAPI(t)
	root, _ := seedAccount(t, "root", true, true)
	_, target := seedAccount(t, "target", false, false)

	manual := models.Achievement{
		Key: "custom:manual", Kind: "manual", NameVi: "Tự chọn", NameEn: "Manual",
		Active: true, CreatedAt: time.Now(),
	}
	require.NoError(t, db.DB.Create(&manual).Error)
	var builtin models.Achievement
	require.NoError(t, db.DB.Where("`key` = ?", "solver").First(&builtin).Error)

	router := adminAchievementRouter(root.ID, http.MethodPost, "/admin/achievements/:id/award", AdminAchievementAward)
	body := `{"username":"target"}`

	w := doRequest(router, http.MethodPost, "/admin/achievements/"+strconv.Itoa(int(builtin.ID))+"/award", body)
	require.Equal(t, http.StatusBadRequest, w.Code, "built-ins are automatic")

	w = doRequest(router, http.MethodPost, "/admin/achievements/"+strconv.Itoa(int(manual.ID))+"/award", body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var n int64
	require.NoError(t, db.DB.Model(&models.UserAchievement{}).
		Where("user_id = ? AND achievement_id = ?", target.ID, manual.ID).Count(&n).Error)
	require.Equal(t, int64(1), n)
}

func TestNewAchievements_CountUntilSeenAndAgainOnLevelUp(t *testing.T) {
	setupAchievementAPI(t)
	user, profile := seedAccount(t, "solver", false, false)
	solve := func(n int) {
		for i := 0; i < n; i++ {
			addAchAC(t, profile.ID, newAchProblem(t, true).ID, time.Now())
		}
		require.NoError(t, achievement.Check(db.DB, profile.ID, achievement.EventBackfill{}, false))
	}
	newOnes := func() (int, []string) {
		router := authedRouter(user.ID, http.MethodGet, "/me/achievements/new", MyNewAchievements)
		w := doRequest(router, http.MethodGet, "/me/achievements/new", "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct {
			Count int      `json:"count"`
			Keys  []string `json:"keys"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Count, body.Keys
	}
	markSeen := func() {
		router := authedRouter(user.ID, http.MethodPost, "/me/achievements/seen", MarkAchievementsSeen)
		w := doRequest(router, http.MethodPost, "/me/achievements/seen", "")
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}

	solve(10) // First Blood + Solver I
	n, keys := newOnes()
	require.Equal(t, len(keys), n)
	require.Contains(t, keys, "first_blood")
	require.Contains(t, keys, "solver")

	markSeen()
	n, _ = newOnes()
	require.Zero(t, n)

	solve(10) // Solver II: new again
	n, keys = newOnes()
	require.Equal(t, 1, n)
	require.Equal(t, []string{"solver"}, keys)
}

func TestPercent_KeepsTinySharesAboveZero(t *testing.T) {
	require.InDelta(t, 100.0/3000, percent(1, 3000), 1e-9)
	require.Equal(t, float64(0), percent(0, 3000))
	require.Equal(t, float64(0), percent(1, 0))
}
