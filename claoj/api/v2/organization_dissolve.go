package v2

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OrganizationLoss - GET /api/organization/:id/dissolve
// What the administrator has to know before dissolving it.
func OrganizationLoss(c *gin.Context) {
	org, _, profile, role, ok := runsOrganization(c)
	if !ok {
		return
	}
	if role != models.OrgRoleAdmin {
		answerOrgError(c, errNotOrgAdministrator)
		return
	}
	loss, err := organization.LossOf(db.DB, org.ID)
	others, errOthers := models.OtherAdmins(db.DB, org.ID, profile.ID)
	if err := errors.Join(err, errOthers); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, struct {
		organization.Loss
		Name      string `json:"name"`
		LastAdmin bool   `json:"last_admin"`
	}{loss, org.Name, others == 0})
}

// OrganizationDissolve - POST /api/organization/:id/dissolve
func OrganizationDissolve(c *gin.Context) {
	orgID, user, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, role string) error {
		if role != models.OrgRoleAdmin {
			return errNotOrgAdministrator
		}
		err := organization.Dissolve(tx, org, profile.ID, req.Name)
		switch {
		case errors.Is(err, organization.ErrNotLastAdmin):
			return &orgRefusal{http.StatusConflict, "not_last_admin", "another administrator remains; you can leave instead"}
		case errors.Is(err, organization.ErrWrongName):
			return &orgRefusal{http.StatusBadRequest, "wrong_name", "type the exact name of the organization"}
		}
		return err
	}) {
		return
	}
	auditOrganization(c, user, "DISSOLVE", orgID, gin.H{"name": req.Name})
	c.JSON(http.StatusOK, gin.H{"message": "dissolved"})
}

// AdminDissolvedOrganizations - GET /api/admin/organizations/dissolved
func AdminDissolvedOrganizations(c *gin.Context) {
	rows := []struct {
		ID          uint       `json:"id"`
		Name        string     `json:"name"`
		DissolvedBy string     `json:"dissolved_by"`
		DissolvedAt time.Time  `json:"dissolved_at"`
		EraseAt     time.Time  `json:"erase_at"`
		ErasingAt   *time.Time `json:"-"`
		Erasing     bool       `json:"erasing" gorm:"-"`
	}{}
	if err := db.DB.Table("organization_dissolution d").
		Select("o.id, o.name, u.username AS dissolved_by, d.dissolved_at, d.erase_at, d.erasing_at").
		Joins("JOIN judge_organization o ON o.id = d.organization_id").
		Joins("JOIN judge_profile p ON p.id = d.dissolved_by").Joins("JOIN auth_user u ON u.id = p.user_id").
		Order("d.erase_at").Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	for i := range rows {
		rows[i].Erasing = rows[i].ErasingAt != nil
	}
	c.JSON(http.StatusOK, apiList(rows))
}

// AdminOrganizationRestore - POST /api/admin/organization/:id/restore
func AdminOrganizationRestore(c *gin.Context) {
	orgID, user, _, ok := orgAndViewer(c)
	if !ok {
		return
	}
	err := db.InTx(db.DB, func(tx *gorm.DB) error { return organization.Restore(tx, orgID) })
	switch {
	case errors.Is(err, organization.ErrNotDissolved):
		err = &orgRefusal{http.StatusNotFound, "not_dissolved", "this organization is not dissolved"}
	case errors.Is(err, organization.ErrErasing):
		err = &orgRefusal{http.StatusConflict, "erasing", "this organization is being erased and cannot be restored any more"}
	}
	if !answerOrgError(c, err) {
		return
	}
	auditOrganization(c, user, "RESTORE", orgID, nil)
	// Its administrators may have closed their accounts meanwhile; staff appoint one then.
	admins, err := models.OtherAdmins(db.DB, orgID, 0)
	if err != nil {
		log.Printf("organization %d: count administrators: %v", orgID, err)
	}
	c.JSON(http.StatusOK, gin.H{"message": "restored", "without_admin": err == nil && admins == 0})
}
