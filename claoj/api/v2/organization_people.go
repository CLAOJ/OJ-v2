package v2

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// ROLES AND INVITATIONS OF AN ORGANIZATION
// ============================================================

// OrganizationSetRole - PUT /api/organization/:id/role
func OrganizationSetRole(c *gin.Context) {
	orgID, user, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		Username string `json:"username" binding:"required"`
		Role     string `json:"role" binding:"required,oneof=admin deputy member"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	var org models.Organization
	var target models.Profile
	before := ""
	if !organizationTx(c, orgID, func(tx *gorm.DB, locked models.Organization, role string) (err error) {
		org = locked
		if role != models.OrgRoleAdmin {
			return errNotOrgAdministrator
		}
		if target, err = namedProfile(tx, req.Username); err != nil {
			return err
		}
		if before, err = models.OrganizationRoleOf(tx, org.ID, target.ID); err != nil {
			return err
		}
		return organization.SetRole(tx, org.ID, target.ID, profile.ID, req.Role)
	}) {
		return
	}
	if before != req.Role {
		auditOrganization(c, user, "ROLE", org.ID, gin.H{"user": req.Username, "from": before, "to": req.Role})
		if target.ID != profile.ID {
			notifyMember(org, target.ID, "organizationRole", map[string]any{"role": req.Role})
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "saved", "role": req.Role})
}

const (
	maxInvitedPerDay  = 200
	invitationsOnPage = 200
)

// waitingInvitation is the invitation that the person can accept now, nil if none.
func waitingInvitation(tx *gorm.DB, orgID, profileID uint) (*models.OrganizationInvitation, error) {
	var found []models.OrganizationInvitation
	err := tx.Where("organization_id = ? AND profile_id = ? AND state = ? AND expires_at > ?", orgID, profileID, models.InvitationWaiting, time.Now()).
		Order("id DESC").Limit(1).Find(&found).Error
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

// invitationOf is what the invited person sees on the organization's page: an
// invitation that waits or has expired.
func invitationOf(orgID, profileID uint) (gin.H, error) {
	var found []struct {
		models.OrganizationInvitation
		Username string
	}
	err := db.DB.Table("organization_invitation i").Select("i.*, u.username").
		Joins("JOIN judge_profile p ON p.id = i.invited_by").Joins("JOIN auth_user u ON u.id = p.user_id").
		Where("i.organization_id = ? AND i.profile_id = ?", orgID, profileID).Order("i.id DESC").Limit(1).Scan(&found).Error
	if err != nil || len(found) == 0 || found[0].State != models.InvitationWaiting {
		return nil, err
	}
	i := found[0]
	return gin.H{"id": i.ID, "invited_by": i.Username, "sent_at": i.SentAt, "expires_at": i.ExpiresAt, "state": i.StateAt(time.Now())}, nil
}

// OrganizationInvitationList - GET /api/organization/:id/invitations
func OrganizationInvitationList(c *gin.Context) {
	org, _, _, _, ok := runsOrganization(c)
	if !ok {
		return
	}
	var rows []struct {
		models.OrganizationInvitation
		Username string
		Inviter  string
	}
	if err := db.DB.Table("organization_invitation i").Select("i.*, u.username, iu.username AS inviter").
		Joins("JOIN judge_profile p ON p.id = i.profile_id").Joins("JOIN auth_user u ON u.id = p.user_id").
		Joins("JOIN judge_profile ip ON ip.id = i.invited_by").Joins("JOIN auth_user iu ON iu.id = ip.user_id").
		Where("i.organization_id = ?", org.ID).Order("i.id DESC").Limit(invitationsOnPage).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	now := time.Now()
	out := make([]gin.H, len(rows))
	for i, r := range rows {
		out[i] = gin.H{"id": r.ID, "username": r.Username, "invited_by": r.Inviter, "state": r.StateAt(now), "sent_at": r.SentAt, "expires_at": r.ExpiresAt, "answered_at": r.AnsweredAt}
	}
	c.JSON(http.StatusOK, apiList(out))
}

// OrganizationInvite - POST /api/organization/:id/invitations
func OrganizationInvite(c *gin.Context) {
	orgID, user, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		Usernames []string `json:"usernames" binding:"required,min=1,max=50"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	type refused struct {
		Username string `json:"username"`
		Code     string `json:"code"`
	}
	var org models.Organization
	var invited, joined []models.Profile
	var refusals []refused
	names := map[uint]string{}
	if !organizationTx(c, orgID, func(tx *gorm.DB, locked models.Organization, role string) error {
		org, invited, joined, refusals = locked, nil, nil, []refused{} // the transaction may run again
		if !models.RunsOrganization(role) {
			return errNotOrgStaff
		}
		now := time.Now()
		var today int64
		if err := tx.Model(&models.OrganizationInvitation{}).
			Where("organization_id = ? AND sent_at > ?", org.ID, now.Add(-24*time.Hour)).Count(&today).Error; err != nil {
			return err
		}
		seen := []uint{}
		for _, name := range req.Usernames {
			target, err := namedProfile(tx.Where("u.is_active = ?", true), name)
			if errors.Is(err, errUnknownUser) {
				refusals = append(refusals, refused{name, errUnknownUser.code})
				continue
			}
			if err != nil {
				return err
			}
			if slices.Contains(seen, target.ID) {
				continue
			}
			seen = append(seen, target.ID)
			names[target.ID] = name
			code, asked, err := mayInvite(tx, org.ID, target.ID, now)
			if err != nil {
				return err
			}
			switch {
			case code != "":
			case asked && !organizationFull(org): // both sides have said yes
				if err := organization.AddMember(tx, org.ID, target.ID); err != nil {
					return err
				}
				org.MemberCount++
				joined = append(joined, target)
				continue
			case today >= maxInvitedPerDay:
				code = "limit"
			}
			if code != "" {
				refusals = append(refusals, refused{name, code})
				continue
			}
			if err := tx.Create(&models.OrganizationInvitation{OrganizationID: org.ID, ProfileID: target.ID, InvitedBy: profile.ID,
				State: models.InvitationWaiting, SentAt: now, ExpiresAt: now.Add(models.InvitationLife)}).Error; err != nil {
				return err
			}
			today++
			invited = append(invited, target)
		}
		return nil
	}) {
		return
	}
	sent, now := []string{}, []string{}
	for _, p := range invited {
		sent = append(sent, names[p.ID])
		notifyMember(org, p.ID, "organizationInvited", map[string]any{"user": user.Username})
	}
	for _, p := range joined {
		now = append(now, names[p.ID])
		auditOrganization(c, user, "ACCEPT", org.ID, gin.H{"user": names[p.ID], "invited": true})
		notifyMember(org, p.ID, "organizationAccepted", nil)
	}
	c.JSON(http.StatusOK, gin.H{"invited": sent, "joined": now, "refused": refusals})
}

// mayInvite says why the person cannot be invited now ("" if they can), and whether
// a request of theirs waits.
func mayInvite(tx *gorm.DB, orgID, profileID uint, now time.Time) (code string, asked bool, err error) {
	role, err := models.OrganizationRoleOf(tx, orgID, profileID)
	if err != nil || role != "" {
		return "member", false, err
	}
	if waiting, err := waitingInvitation(tx, orgID, profileID); err != nil || waiting != nil {
		return "waiting", false, err
	}
	var declined, requests int64
	err = errors.Join(
		tx.Model(&models.OrganizationInvitation{}).Where("organization_id = ? AND profile_id = ? AND state = ? AND answered_at > ?",
			orgID, profileID, models.InvitationDeclined, now.Add(-models.InvitationLife)).Count(&declined).Error,
		tx.Model(&models.OrganizationRequest{}).Where("organization_id = ? AND user_id = ? AND state = ?", orgID, profileID, "P").Count(&requests).Error)
	if requests == 0 && declined > 0 {
		return "declined", false, err
	}
	return "", requests > 0, err
}

// OrganizationInvitationWithdraw - DELETE /api/organization/:id/invitation/:iid
func OrganizationInvitationWithdraw(c *gin.Context) {
	iid, ok := numericParam(c, "iid")
	if !ok {
		return
	}
	orgID, _, _, ok := orgAndViewer(c)
	if !ok {
		return
	}
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, role string) error {
		if !models.RunsOrganization(role) {
			return errNotOrgStaff
		}
		res := tx.Model(&models.OrganizationInvitation{}).Where("id = ? AND organization_id = ? AND state = ?", iid, org.ID, models.InvitationWaiting).
			Updates(map[string]any{"state": models.InvitationWithdrawn, "answered_at": time.Now()})
		if res.Error == nil && res.RowsAffected == 0 {
			return errNoInvitation
		}
		return res.Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "invitation withdrawn"})
}

var (
	errNoInvitation      = &orgRefusal{http.StatusConflict, "no_invitation", "this invitation is no longer waiting"}
	errInvitationExpired = &orgRefusal{http.StatusConflict, "expired", "this invitation has expired; you can ask to join instead"}
)

// OrganizationInvitationAnswer - POST /api/organization/:id/invitation
func OrganizationInvitationAnswer(c *gin.Context) {
	orgID, _, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		Accept *bool `json:"accept" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, _ string) error {
		var last []models.OrganizationInvitation
		if err := tx.Where("organization_id = ? AND profile_id = ?", org.ID, profile.ID).Order("id DESC").Limit(1).Find(&last).Error; err != nil {
			return err
		}
		switch {
		case len(last) == 0 || last[0].State != models.InvitationWaiting:
			return errNoInvitation
		case last[0].StateAt(time.Now()) == models.InvitationExpired:
			return errInvitationExpired
		case !*req.Accept:
			return tx.Model(&last[0]).Updates(map[string]any{"state": models.InvitationDeclined, "answered_at": time.Now()}).Error
		case organizationFull(org):
			return errOrganizationFull
		}
		return organization.AddMember(tx, org.ID, profile.ID)
	}) {
		return
	}
	// Its notification has done its work.
	readNotifications(c.GetUint("user_id"), "title = ? AND link = ?", "@organizationInvited", organizationLink(orgID))
	c.JSON(http.StatusOK, gin.H{"message": "saved", "joined": *req.Accept})
}
