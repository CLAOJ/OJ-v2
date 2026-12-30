package v2

import (
	"errors"
	"log"
	"net/http"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// PRIVATE GROUP, AND NO REQUESTS TO JOIN
//
// For administrators of the organization and site staff who may edit all of them.
// models/organization_private.go says what the settings mean.
// ============================================================

// OrganizationPrivacy - GET /api/organization/:id/privacy
func OrganizationPrivacy(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	if !auth.CanEditOrganization(c, org.ID) {
		answerOrgError(c, errNotOrgAdministrator)
		return
	}
	writePrivacy(c, org)
}

func writePrivacy(c *gin.Context, org models.Organization) {
	state, err := organization.PrivacyOf(db.DB, org)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, state)
}

// privacyRefusal carries the state that the change was refused for.
type privacyRefusal struct {
	orgRefusal
	state organization.Privacy
}

func refusePrivacy(tx *gorm.DB, org models.Organization, reason error) error {
	state, err := organization.PrivacyOf(tx, org)
	if err != nil {
		return err
	}
	code := "confirm"
	if errors.Is(reason, organization.ErrContestRunning) {
		code = "contest_running"
	}
	return &privacyRefusal{orgRefusal{http.StatusConflict, code, reason.Error()}, state}
}

// OrganizationPrivacyUpdate - PATCH /api/organization/:id/privacy
func OrganizationPrivacyUpdate(c *gin.Context) {
	orgID, user, _, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		IsPrivate      *bool  `json:"is_private"`
		RequestsPaused *bool  `json:"requests_paused"`
		Confirm        string `json:"confirm"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	staff := auth.EditsAllOrganizations(c)
	var org models.Organization
	var problems []uint
	changed := gin.H{}
	if !organizationTx(c, orgID, func(tx *gorm.DB, locked models.Organization, role string) error {
		org, problems, changed = locked, nil, gin.H{} // the transaction may run again
		if !staff && role != models.OrgRoleAdmin {
			return errNotOrgAdministrator
		}
		before, err := models.OrganizationSettingOf(tx, org.ID)
		if err != nil {
			return err
		}
		if req.RequestsPaused != nil && *req.RequestsPaused != before.RequestsPaused {
			if before.IsPrivate {
				return errPrivateLocks
			}
			changed["requests_paused"] = *req.RequestsPaused
			if err := organization.PauseRequests(tx, org.ID, *req.RequestsPaused); err != nil {
				return err
			}
		}
		if req.IsPrivate != nil && *req.IsPrivate != before.IsPrivate {
			changed["is_private"] = *req.IsPrivate
			if *req.IsPrivate {
				problems, err = organization.MakePrivate(tx, org, req.Confirm)
			} else {
				problems, err = organization.MakePublic(tx, org)
			}
			if errors.Is(err, organization.ErrConfirm) || errors.Is(err, organization.ErrContestRunning) {
				return refusePrivacy(tx, org, err)
			}
			if err != nil {
				return err
			}
		}
		return tx.First(&org, org.ID).Error
	}) {
		return
	}
	if len(changed) > 0 {
		auditOrganization(c, user, "SETTINGS", org.ID, changed)
	}
	if err := organization.RefreshAuthors(db.DB, problems); err != nil {
		log.Printf("organization %d: contribution points: %v", org.ID, err)
	}
	writePrivacy(c, org)
}
