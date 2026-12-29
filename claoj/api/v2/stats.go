package v2

import (
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// unlistedProfiles selects the accounts that site statistics leave out (admins,
// the test account), as scoring.UpdateProblemStats and the submission list do.
func unlistedProfiles() *gorm.DB {
	return db.DB.Model(&models.Profile{}).Select("id").Where("is_unlisted = ?", true)
}

// ProblemStats – GET /api/v2/problem/:code/stats
func ProblemStats(c *gin.Context) {
	code := c.Param("code")

	// Same visibility gate as ProblemDetail: hidden problems are a 404.
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").
		Where("code = ?", code).First(&problem).Error; err != nil || !auth.CanViewProblem(c, &problem) {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	type StatusCount struct {
		Result string `json:"result"`
		Count  int    `json:"count"`
	}
	var counts []StatusCount

	err := db.DB.Raw(`
		SELECT result, COUNT(*) as count
		FROM judge_submission s
		JOIN judge_problem p ON s.problem_id = p.id
		WHERE p.code = ? AND s.user_id NOT IN (?)
		GROUP BY result
	`, code, unlistedProfiles()).Scan(&counts).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"problem": code,
		"stats":   counts,
	})
}

// OverallStats - GET /api/v2/stats/overall
// Returns overall site statistics
func OverallStats(c *gin.Context) {
	type Stats struct {
		TotalUsers         int64 `json:"total_users"`
		TotalProblems      int64 `json:"total_problems"`
		TotalSubmissions   int64 `json:"total_submissions"`
		TotalContests      int64 `json:"total_contests"`
		TotalOrganizations int64 `json:"total_organizations"`
		ActiveJudges       int64 `json:"active_judges"`
	}

	var stats Stats

	// Problems and contests count only what the public listings show.
	if err := errors.Join(
		db.DB.Model(&models.Profile{}).Where("is_unlisted = ?", false).Count(&stats.TotalUsers).Error,
		db.DB.Model(&models.Problem{}).
			Where("is_public = ? AND is_organization_private = ?", true, false).
			Count(&stats.TotalProblems).Error,
		db.DB.Model(&models.Submission{}).Where("user_id NOT IN (?)", unlistedProfiles()).Count(&stats.TotalSubmissions).Error,
		db.DB.Model(&models.Contest{}).
			Where("is_visible = ? AND is_organization_private = ? AND is_private = ?", true, false, false).
			Where("NOT " + models.ContestUnlistedSQL("judge_contest")).
			Count(&stats.TotalContests).Error,
		db.DB.Model(&models.Organization{}).Where("is_unlisted = ?", false).Count(&stats.TotalOrganizations).Error,
		db.DB.Model(&models.Judge{}).Where("online = ?", true).Count(&stats.ActiveJudges).Error,
	); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ProblemStatsList - GET /api/v2/stats/problems
// Returns problem statistics
func ProblemStatsList(c *gin.Context) {
	type ProblemStat struct {
		Code        string  `json:"code"`
		Name        string  `json:"name"`
		Points      float64 `json:"points"`
		Submissions int64   `json:"submissions"`
		Solvers     int64   `json:"solvers"`
		ACRate      float64 `json:"ac_rate"`
	}

	stats := []ProblemStat{}
	if err := db.DB.Raw(`
		SELECT p.code, p.name, p.points,
		       COUNT(s.id) as submissions,
		       COUNT(DISTINCT CASE WHEN s.result = 'AC' THEN s.user_id END) as solvers,
		       SUM(CASE WHEN s.result = 'AC' THEN 1 ELSE 0 END) * 100.0 / COUNT(*) as ac_rate
		FROM judge_problem p
		LEFT JOIN judge_submission s ON p.id = s.problem_id AND s.user_id NOT IN (?)
		WHERE p.is_public = true AND p.is_organization_private = false
		GROUP BY p.id, p.code, p.name, p.points
		ORDER BY submissions DESC
		LIMIT 100
	`, unlistedProfiles()).Scan(&stats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, apiList(stats))
}

// RequireStatsAdmin lets only superusers see site administration statistics, as
// v1 stats.all_data.
func RequireStatsAdmin(c *gin.Context) {
	if !auth.GetAccess(c).IsSuperuser {
		c.AbortWithStatusJSON(http.StatusForbidden, apiUserError("only superusers can view site statistics"))
	}
}

// JudgeStats - GET /api/v2/admin/stats/judges
// Every judge, and how many submissions wait for or are being judged.
func JudgeStats(c *gin.Context) {
	type JudgeStat struct {
		Name     string   `json:"name"`
		Online   bool     `json:"online"`
		LastPing *float64 `json:"last_ping"`
		Load     *float64 `json:"load"`
	}

	judges := []JudgeStat{}
	var queueSize int64
	if err := errors.Join(
		db.DB.Raw("SELECT name, ping AS last_ping, `load`, online FROM judge_judge ORDER BY online DESC, name").
			Scan(&judges).Error,
		db.DB.Model(&models.Submission{}).Where("status IN ?", []string{"QU", "P", "G"}).Count(&queueSize).Error,
	); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"judges": judges, "queue_size": queueSize})
}

// UserStats - GET /api/v2/admin/stats/users
func UserStats(c *gin.Context) {
	var stat struct {
		Total      int64 `json:"total"`
		Active     int64 `json:"active"` // logged in within 30 days
		Banned     int64 `json:"banned"`
		Unverified int64 `json:"unverified"`
	}

	// Both kinds have is_active = 0; only a ban leaves a reason (see RejectInactive).
	inactive := func() *gorm.DB {
		return db.DB.Table("auth_user").
			Joins("LEFT JOIN judge_profile p ON p.user_id = auth_user.id").
			Where("auth_user.is_active = ?", false)
	}
	if err := errors.Join(
		db.DB.Model(&models.Profile{}).Where("is_unlisted = ?", false).Count(&stat.Total).Error,
		db.DB.Table("auth_user").
			Where("last_login > ? AND id NOT IN (?)", time.Now().AddDate(0, 0, -30), unlistedProfiles().Select("user_id")).
			Count(&stat.Active).Error,
		inactive().Where("COALESCE(p.ban_reason, '') <> ''").Count(&stat.Banned).Error,
		inactive().Where("COALESCE(p.ban_reason, '') = ''").Count(&stat.Unverified).Error,
	); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, stat)
}

// ContestStatsList - GET /api/v2/stats/contests
// Returns contest statistics
func ContestStatsList(c *gin.Context) {
	type ContestStat struct {
		Key          string    `json:"key"`
		Name         string    `json:"name"`
		StartTime    time.Time `json:"start_time"`
		EndTime      time.Time `json:"end_time"`
		Participants int64     `json:"participants"`
		Submissions  int64     `json:"submissions"`
	}

	stats := []ContestStat{}
	if err := db.DB.Raw(`
		SELECT c.key, c.name, c.start_time, c.end_time,
		       COUNT(DISTINCT cp.id) as participants,
		       COUNT(cs.submission_id) as submissions
		FROM judge_contest c
		LEFT JOIN judge_contestparticipation cp ON c.id = cp.contest_id
		LEFT JOIN judge_contestsubmission cs ON cs.participation_id = cp.id
		WHERE c.is_visible = true AND c.is_organization_private = false AND c.is_private = false
		  AND NOT `+models.ContestUnlistedSQL("c")+`
		GROUP BY c.id, c.key, c.name, c.start_time, c.end_time
		ORDER BY c.start_time DESC
		LIMIT 50
	`).Scan(&stats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, apiList(stats))
}
