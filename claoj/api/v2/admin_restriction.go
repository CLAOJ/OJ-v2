package v2

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// burstSource matches the "burst_flag:<digits>" source plan 2 sends.
var burstSource = regexp.MustCompile(`^burst_flag:[0-9]+$`)

type adminRestrictionItem struct {
	ID             uint       `json:"id" gorm:"column:id"`
	Kind           string     `json:"kind" gorm:"column:kind"`
	Reason         string     `json:"reason" gorm:"column:reason"`
	StartsAt       time.Time  `json:"starts_at" gorm:"column:starts_at"`
	EndsAt         *time.Time `json:"ends_at" gorm:"column:ends_at"`
	IssuedBy       *uint      `json:"issued_by" gorm:"column:issued_by"`
	Issuer         string     `json:"issuer" gorm:"column:issuer"`
	LiftedAt       *time.Time `json:"lifted_at" gorm:"column:lifted_at"`
	LiftedBy       *uint      `json:"lifted_by" gorm:"column:lifted_by"`
	Lifter         string     `json:"lifter" gorm:"column:lifter"`
	Source         string     `json:"source" gorm:"column:source"`
	AppealTicketID *uint      `json:"appeal_ticket_id" gorm:"column:appeal_ticket_id"`
	Active         bool       `json:"active" gorm:"-"`
}

// AdminRestrictionList - GET /admin/user/:id/restrictions
func AdminRestrictionList(c *gin.Context) {
	profileID, ok := parseProfileParam(c)
	if !ok {
		return
	}
	if _, ok := authorizeAccountAction(c, profileID); !ok {
		return
	}
	var rows []adminRestrictionItem
	if err := restrictionHistory(profileID, &rows); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	now := time.Now()
	for i := range rows {
		rows[i].Active = rows[i].LiftedAt == nil &&
			!rows[i].StartsAt.After(now) && (rows[i].EndsAt == nil || rows[i].EndsAt.After(now))
	}
	c.JSON(http.StatusOK, apiList(rows))
}

func restrictionHistory(profileID uint, rows *[]adminRestrictionItem) error {
	*rows = []adminRestrictionItem{} // JSON [] not null: the web reads .length
	return db.DB.Table("user_restriction r").
		Select("r.*, issuer.username AS issuer, lifter.username AS lifter").
		Joins("LEFT JOIN judge_profile ip ON ip.id = r.issued_by").
		Joins("LEFT JOIN auth_user issuer ON issuer.id = ip.user_id").
		Joins("LEFT JOIN judge_profile lp ON lp.id = r.lifted_by").
		Joins("LEFT JOIN auth_user lifter ON lifter.id = lp.user_id").
		Where("r.user_id = ?", profileID).
		Order("r.id DESC").Scan(rows).Error
}

// AdminRestrictionCreate - POST /admin/user/:id/restrictions
func AdminRestrictionCreate(c *gin.Context) {
	profileID, ok := parseProfileParam(c)
	if !ok {
		return
	}
	target, ok := authorizeAccountAction(c, profileID)
	if !ok {
		return
	}
	if target.UserID == c.GetUint("user_id") {
		c.JSON(http.StatusBadRequest, apiUserError("you cannot restrict your own account"))
		return
	}

	var input struct {
		Kind   string  `json:"kind"`
		Reason string  `json:"reason"`
		EndsAt *string `json:"ends_at"`
		Source string  `json:"source"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if !restriction.ValidKind(input.Kind) {
		c.JSON(http.StatusBadRequest, apiUserError("unknown restriction kind"))
		return
	}
	if strings.TrimSpace(input.Reason) == "" {
		c.JSON(http.StatusBadRequest, apiUserError("a reason is required"))
		return
	}
	source := input.Source
	if source == "" {
		source = "manual"
	}
	if source != "manual" && !burstSource.MatchString(source) {
		c.JSON(http.StatusBadRequest, apiUserError(`source must be "manual" or "burst_flag:<id>"`))
		return
	}
	var endsAt *time.Time
	if input.EndsAt != nil && *input.EndsAt != "" {
		parsed, err := time.Parse(time.RFC3339, *input.EndsAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, apiUserError("ends_at must be an RFC3339 timestamp"))
			return
		}
		endsAt = &parsed
	}

	issuedBy, _ := auth.CurrentProfileID(c)
	row, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: profileID, Kind: input.Kind, Reason: strings.TrimSpace(input.Reason),
		Source: source, EndsAt: endsAt, IssuedBy: &issuedBy,
	}, time.Now())
	if errors.Is(err, restriction.ErrLastSuperuser) {
		lastSuperuser(c)
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{
		"id": row.ID, "kind": row.Kind, "reason": row.Reason,
		"starts_at": row.StartsAt, "ends_at": row.EndsAt, "source": row.Source,
	})
}

// AdminRestrictionLift - POST /admin/restriction/:id/lift
func AdminRestrictionLift(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid restriction ID"))
		return
	}
	var row models.UserRestriction
	if err := db.DB.First(&row, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("restriction not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	target, ok := authorizeAccountAction(c, row.UserID)
	if !ok {
		return
	}
	if target.UserID == c.GetUint("user_id") {
		c.JSON(http.StatusBadRequest, apiUserError("you cannot lift your own restriction"))
		return
	}
	liftedBy, _ := auth.CurrentProfileID(c)
	if err := restriction.Lift(db.DB, row.ID, &liftedBy, time.Now()); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func parseProfileParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user ID"))
		return 0, false
	}
	return uint(id), true
}