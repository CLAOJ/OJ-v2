package v2

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

var achievementTemplates = map[string][]string{
	"problem_group_complete": {"group_id"},
	"contest_top_n":          {"contest_id", "n"},
	"type_count":             {"type_id", "n"},
	"org_member_solves":      {"org_id", "n"},
}

type adminAchievementView struct {
	ID        uint            `json:"id"`
	Key       string          `json:"key"`
	Builtin   bool            `json:"builtin"`
	Kind      string          `json:"kind"`
	Template  string          `json:"template"`
	Params    json.RawMessage `json:"params"`
	NameVi    string          `json:"name_vi"`
	NameEn    string          `json:"name_en"`
	DescVi    string          `json:"desc_vi"`
	DescEn    string          `json:"desc_en"`
	Icon      string          `json:"icon"`
	Colour    string          `json:"colour"`
	Hidden    bool            `json:"hidden"`
	Active    bool            `json:"active"`
	Levels    []int           `json:"levels"`
	Holders   []int           `json:"holders"`
	CreatedAt time.Time       `json:"created_at"`
}

func adminAchievementFrom(a models.Achievement) adminAchievementView {
	levels := a.Thresholds()
	if levels == nil {
		levels = []int{}
	}
	holders := parseHolders(a.Holders)
	if holders == nil {
		holders = []int{}
	}
	var params json.RawMessage
	if a.Params != "" {
		params = json.RawMessage(a.Params)
	}
	return adminAchievementView{
		ID: a.ID, Key: a.Key, Builtin: a.Builtin, Kind: a.Kind, Template: a.Template,
		Params: params, NameVi: a.NameVi, NameEn: a.NameEn, DescVi: a.DescVi, DescEn: a.DescEn,
		Icon: a.Icon, Colour: a.Colour, Hidden: a.Hidden, Active: a.Active,
		Levels: levels, Holders: holders, CreatedAt: a.CreatedAt,
	}
}

// AdminAchievementList - GET /api/admin/achievements
func AdminAchievementList(c *gin.Context) {
	var list []models.Achievement
	if err := db.DB.Order("id ASC").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	views := make([]adminAchievementView, len(list))
	for i, a := range list {
		views[i] = adminAchievementFrom(a)
	}
	c.JSON(http.StatusOK, gin.H{"data": views})
}

type adminAchievementBody struct {
	NameVi   *string         `json:"name_vi"`
	NameEn   *string         `json:"name_en"`
	DescVi   *string         `json:"desc_vi"`
	DescEn   *string         `json:"desc_en"`
	Icon     *string         `json:"icon"`
	Colour   *string         `json:"colour"`
	Hidden   *bool           `json:"hidden"`
	Active   *bool           `json:"active"`
	Kind     *string         `json:"kind"`
	Template *string         `json:"template"`
	Params   json.RawMessage `json:"params"`
}

func (b adminAchievementBody) touchesMoreThanFlags() bool {
	return b.NameVi != nil || b.NameEn != nil || b.DescVi != nil || b.DescEn != nil ||
		b.Icon != nil || b.Colour != nil || b.Kind != nil || b.Template != nil ||
		len(b.Params) > 0
}

// validateTemplate checks a template name and its parameters, returning the
// canonical params JSON.
func validateTemplate(name string, raw json.RawMessage) (string, bool) {
	required, known := achievementTemplates[name]
	if !known {
		return "", false
	}
	var params map[string]float64
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &params); err != nil {
			return "", false
		}
	}
	for _, key := range required {
		if params[key] <= 0 {
			return "", false
		}
	}
	out, err := json.Marshal(params)
	if err != nil {
		return "", false
	}
	return string(out), true
}

// AdminAchievementCreate - POST /api/admin/achievements
func AdminAchievementCreate(c *gin.Context) {
	var body adminAchievementBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid request body"))
		return
	}
	kind := "manual"
	if body.Kind != nil {
		kind = *body.Kind
	}
	if kind != "manual" && kind != "template" {
		c.JSON(http.StatusBadRequest, apiUserError("kind must be manual or template"))
		return
	}
	if body.NameVi == nil || *body.NameVi == "" || body.NameEn == nil || *body.NameEn == "" {
		c.JSON(http.StatusBadRequest, apiUserError("name_vi and name_en are required"))
		return
	}

	templateName, params := "", ""
	if kind == "template" {
		if body.Template == nil {
			c.JSON(http.StatusBadRequest, apiUserError("template is required"))
			return
		}
		canonical, ok := validateTemplate(*body.Template, body.Params)
		if !ok {
			c.JSON(http.StatusBadRequest, apiUserError("unknown template or missing parameters"))
			return
		}
		templateName, params = *body.Template, canonical
	}

	row := models.Achievement{
		Key:  "custom:pending:" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Kind: kind, Template: templateName, Params: params,
		NameVi: *body.NameVi, NameEn: *body.NameEn,
		Icon: "Award", Colour: "#037d75", Active: true, CreatedAt: time.Now(),
	}
	if body.DescVi != nil {
		row.DescVi = *body.DescVi
	}
	if body.DescEn != nil {
		row.DescEn = *body.DescEn
	}
	if body.Icon != nil {
		row.Icon = *body.Icon
	}
	if body.Colour != nil {
		row.Colour = *body.Colour
	}
	if body.Hidden != nil {
		row.Hidden = *body.Hidden
	}
	if body.Active != nil {
		row.Active = *body.Active
	}
	if err := db.DB.Create(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	row.Key = "custom:" + strconv.Itoa(int(row.ID))
	if err := db.DB.Model(&models.Achievement{}).Where("id = ?", row.ID).
		Update("`key`", row.Key).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	enqueueAchievementBackfill(row)
	c.JSON(http.StatusCreated, gin.H{"data": adminAchievementFrom(row)})
}

// achievementBackfillAsync is false in tests so the backfill finishes before
// the test's DB cleanup.
var achievementBackfillAsync = true

func enqueueAchievementBackfill(row models.Achievement) {
	if row.Kind != "template" {
		return
	}
	// Capture the handle now: a later db.DB reset must not reach this work.
	database := db.DB
	id := row.ID
	run := func() {
		if err := achievement.BackfillAchievement(database, id); err != nil {
			log.Printf("api: achievement backfill %d: %v", id, err)
		}
	}
	if !achievementBackfillAsync {
		run()
		return
	}
	go jobs.Safely("api: achievement backfill", run)
}

// AdminAchievementUpdate - PATCH /api/admin/achievements/:id
func AdminAchievementUpdate(c *gin.Context) {
	id, ok := achievementIDParam(c)
	if !ok {
		return
	}
	var row models.Achievement
	if err := db.DB.First(&row, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("achievement not found"))
		return
	}
	var body adminAchievementBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid request body"))
		return
	}

	if row.Builtin {
		if body.touchesMoreThanFlags() {
			c.JSON(http.StatusBadRequest, apiUserError("built-in achievements only allow hidden and active"))
			return
		}
		updates := map[string]any{}
		if body.Hidden != nil {
			updates["hidden"] = *body.Hidden
		}
		if body.Active != nil {
			updates["active"] = *body.Active
		}
		if len(updates) > 0 {
			if err := db.DB.Model(&models.Achievement{}).Where("id = ?", id).
				Updates(updates).Error; err != nil {
				c.JSON(http.StatusInternalServerError, apiError(err.Error()))
				return
			}
		}
		db.DB.First(&row, id)
		c.JSON(http.StatusOK, gin.H{"data": adminAchievementFrom(row)})
		return
	}

	kind := row.Kind
	if body.Kind != nil {
		kind = *body.Kind
	}
	if kind != "manual" && kind != "template" {
		c.JSON(http.StatusBadRequest, apiUserError("kind must be manual or template"))
		return
	}
	templateName, params := "", ""
	if kind == "template" {
		name := row.Template
		if body.Template != nil {
			name = *body.Template
		}
		raw := body.Params
		if len(raw) == 0 && name == row.Template {
			raw = json.RawMessage(row.Params)
		}
		canonical, ok := validateTemplate(name, raw)
		if !ok {
			c.JSON(http.StatusBadRequest, apiUserError("unknown template or missing parameters"))
			return
		}
		templateName, params = name, canonical
	}

	updates := map[string]any{
		"kind": kind, "template": templateName, "params": params,
	}
	if body.NameVi != nil {
		updates["name_vi"] = *body.NameVi
	}
	if body.NameEn != nil {
		updates["name_en"] = *body.NameEn
	}
	if body.DescVi != nil {
		updates["desc_vi"] = *body.DescVi
	}
	if body.DescEn != nil {
		updates["desc_en"] = *body.DescEn
	}
	if body.Icon != nil {
		updates["icon"] = *body.Icon
	}
	if body.Colour != nil {
		updates["colour"] = *body.Colour
	}
	if body.Hidden != nil {
		updates["hidden"] = *body.Hidden
	}
	if body.Active != nil {
		updates["active"] = *body.Active
	}
	if err := db.DB.Model(&models.Achievement{}).Where("id = ?", id).
		Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	db.DB.First(&row, id)
	enqueueAchievementBackfill(row)
	c.JSON(http.StatusOK, gin.H{"data": adminAchievementFrom(row)})
}

type awardBody struct {
	Username string `json:"username"`
}

func achievementAwardTarget(c *gin.Context) (models.Achievement, models.Profile, bool) {
	id, ok := achievementIDParam(c)
	if !ok {
		return models.Achievement{}, models.Profile{}, false
	}
	var row models.Achievement
	if err := db.DB.First(&row, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("achievement not found"))
		return models.Achievement{}, models.Profile{}, false
	}
	if row.Kind != "manual" {
		c.JSON(http.StatusBadRequest, apiUserError("only manual achievements can be awarded or revoked"))
		return models.Achievement{}, models.Profile{}, false
	}
	var body awardBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Username == "" {
		c.JSON(http.StatusBadRequest, apiUserError("username is required"))
		return models.Achievement{}, models.Profile{}, false
	}
	profile, err := profileByUsername(body.Username)
	if err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return models.Achievement{}, models.Profile{}, false
	}
	return row, *profile, true
}

// AdminAchievementAward - POST /api/admin/achievements/:id/award
func AdminAchievementAward(c *gin.Context) {
	row, profile, ok := achievementAwardTarget(c)
	if !ok {
		return
	}
	_, admin, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	if err := achievement.Award(db.DB, row.ID, profile.ID, admin.ID); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminAchievementRevoke - DELETE /api/admin/achievements/:id/award
func AdminAchievementRevoke(c *gin.Context) {
	row, profile, ok := achievementAwardTarget(c)
	if !ok {
		return
	}
	if err := achievement.Revoke(db.DB, row.ID, profile.ID); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
