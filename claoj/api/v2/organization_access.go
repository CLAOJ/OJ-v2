package v2

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// WHO MAY DO WHAT IN AN ORGANIZATION
//
// models.OrganizationRoleOf is the only source of a role. Changes of roles and
// members go through organizationTx, which locks the organization first.
// ============================================================

// orgRefusal is a refusal that the page can tell by its code.
type orgRefusal struct {
	status     int
	code, text string
}

func (r *orgRefusal) Error() string { return r.text }

var (
	errNotOrgStaff         = &orgRefusal{http.StatusForbidden, "not_staff", "access denied: only administrators and deputies of the organization may do this"}
	errNotOrgAdministrator = &orgRefusal{http.StatusForbidden, "not_admin", "access denied: not an organization administrator"}
	errOrganizationFull    = &orgRefusal{http.StatusConflict, "organization_full", "organization is full"}
	errAlreadyMember       = &orgRefusal{http.StatusBadRequest, "member", "you are already a member of this organization"}
	errRequestsPaused      = &orgRefusal{http.StatusConflict, "requests_paused", "this organization accepts no requests to join at the moment"}
	errPrivateLocks        = &orgRefusal{http.StatusConflict, "organization_private", organization.ErrLocked.Error()}
	errUnknownUser         = &orgRefusal{http.StatusBadRequest, "unknown", "target user not found"}
)

// answerOrgError writes the answer to a failed change; true when there was none.
func answerOrgError(c *gin.Context, err error) bool {
	var refused *orgRefusal
	var privacy *privacyRefusal
	switch {
	case err == nil:
		return true
	case errors.As(err, &privacy):
		c.JSON(privacy.status, gin.H{"error": privacy.text, "code": privacy.code, "state": privacy.state})
	case errors.As(err, &refused):
		c.JSON(refused.status, gin.H{"error": refused.text, "code": refused.code})
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, apiUserError("organization not found"))
	case errors.Is(err, models.ErrLastAdmin):
		c.JSON(http.StatusConflict, gin.H{"error": models.ErrLastAdmin.Error(), "code": "last_admin"})
	case errors.Is(err, organization.ErrLocked):
		c.JSON(errPrivateLocks.status, gin.H{"error": errPrivateLocks.text, "code": errPrivateLocks.code})
	case errors.Is(err, organization.ErrNotMember):
		c.JSON(http.StatusBadRequest, gin.H{"error": "this person is not a member of the organization", "code": "not_member"})
	default:
		c.JSON(http.StatusBadRequest, apiClientError(err))
	}
	return false
}

// What a viewer may know of an organization. Only a private one is unknown to anybody.
type knowledge int

const (
	knowsNothing      knowledge = iota // it does not exist for them
	knowsIntroduction                  // invited: name, logo, description, number of members
	knowsAll                           // what is not for members only is not limited further
)

// orgViewer is who asks, read before a transaction: SQLite has one connection only.
type orgViewer struct {
	profileID uint
	staff     bool // may edit all organizations
}

func organizationViewer(c *gin.Context) orgViewer {
	profileID, _ := auth.CurrentProfileID(c)
	return orgViewer{profileID, auth.EditsAllOrganizations(c)}
}

// knowsOrganization is the one rule for who may know of an organization. role is the
// viewer's in it.
func knowsOrganization(tx *gorm.DB, viewer orgViewer, orgID uint, role string) (knowledge, error) {
	if role != "" || viewer.staff {
		return knowsAll, nil
	}
	s, err := models.OrganizationSettingOf(tx, orgID)
	if err != nil {
		return knowsNothing, err
	}
	if !s.IsPrivate {
		return knowsAll, nil
	}
	if viewer.profileID == 0 {
		return knowsNothing, nil
	}
	invitation, err := waitingInvitation(tx, orgID, viewer.profileID)
	if err != nil || invitation == nil {
		return knowsNothing, err
	}
	return knowsIntroduction, nil
}

// viewerKnows is knowsOrganization with the role looked up.
func viewerKnows(c *gin.Context, orgID uint) (knowledge, error) {
	viewer := organizationViewer(c)
	role, err := models.OrganizationRoleOf(db.DB, orgID, viewer.profileID)
	if err != nil {
		return knowsNothing, err
	}
	return knowsOrganization(db.DB, viewer, orgID, role)
}

// organizationTx runs a change with the organization locked and the viewer's role in
// it. It writes the answer itself when the change fails, and for a viewer who may not
// know of the organization.
func organizationTx(c *gin.Context, orgID uint, change func(tx *gorm.DB, org models.Organization, role string) error) bool {
	return organizationTxFor(c, orgID, false, change)
}

// organizationTxFor also runs a change that is about the viewer's own request or
// invitation (own). What it refuses then tells no more than an unknown organization.
func organizationTxFor(c *gin.Context, orgID uint, own bool, change func(tx *gorm.DB, org models.Organization, role string) error) bool {
	viewer := organizationViewer(c)
	return answerOrgError(c, db.InTx(db.DB, func(tx *gorm.DB) error {
		org, err := models.LockOrganization(tx, orgID)
		if err != nil {
			return err
		}
		role, err := models.OrganizationRoleOf(tx, orgID, viewer.profileID)
		if err != nil {
			return err
		}
		knows, err := knowsOrganization(tx, viewer, orgID, role)
		if err != nil {
			return err
		}
		if knows == knowsNothing && !own {
			return gorm.ErrRecordNotFound
		}
		err = change(tx, org, role)
		var refused *orgRefusal
		if knows == knowsNothing && errors.As(err, &refused) {
			return gorm.ErrRecordNotFound
		}
		return err
	}))
}

// orgAndViewer reads the id of the organization and who asks.
func orgAndViewer(c *gin.Context) (orgID uint, user *models.AuthUser, profile *models.Profile, ok bool) {
	id, ok := numericParam(c, "id")
	if !ok {
		return 0, nil, nil, false
	}
	user, profile, ok = resolveUserProfile(c)
	return uint(parseInt(id)), user, profile, ok
}

// runsOrganization lets administrators and deputies pass and answers others itself.
func runsOrganization(c *gin.Context) (org models.Organization, user *models.AuthUser, profile *models.Profile, role string, ok bool) {
	if org, ok = loadOrganization(c); !ok {
		return
	}
	if user, profile, ok = resolveUserProfile(c); !ok {
		return
	}
	role, err := models.OrganizationRoleOf(db.DB, org.ID, profile.ID)
	if err == nil && !models.RunsOrganization(role) {
		err = errNotOrgStaff
	}
	return org, user, profile, role, answerOrgError(c, err)
}

func organizationFull(org models.Organization) bool {
	return org.Slots != nil && *org.Slots > 0 && org.MemberCount >= *org.Slots
}

func namedProfile(tx *gorm.DB, username string) (models.Profile, error) {
	var found []models.Profile
	err := tx.Joins("JOIN auth_user u ON u.id = judge_profile.user_id").Where("u.username = ?", username).Limit(1).Find(&found).Error
	if err == nil && len(found) == 0 {
		err = errUnknownUser
	}
	if err != nil {
		return models.Profile{}, err
	}
	return found[0], nil
}

func organizationLink(orgID uint) string { return fmt.Sprintf("/organization/%d", orgID) }

func organizationManageLink(orgID uint) string { return organizationLink(orgID) + "/manage" }

// notifyMember tells one person about something in the organization. Best effort.
func notifyMember(org models.Organization, profileID uint, key string, params map[string]any) {
	all := map[string]any{"organization": org.Name}
	for k, v := range params {
		all[k] = v
	}
	var userID uint
	err := db.DB.Model(&models.Profile{}).Where("id = ?", profileID).Pluck("user_id", &userID).Error
	if err == nil && userID != 0 {
		n := models.TemplatedNotification(userID, "organization", key, all, organizationLink(org.ID), time.Now())
		err = db.DB.Create(&n).Error
	}
	if err != nil {
		log.Printf("organization %d: notify profile %d: %v", org.ID, profileID, err)
	}
}

// auditOrganization records who did what, for site staff. Best effort.
func auditOrganization(c *gin.Context, user *models.AuthUser, action string, orgID uint, details gin.H) {
	if auditlog.Default == nil {
		return
	}
	text, _ := json.Marshal(details)
	if err := auditlog.Default.Write(auditlog.Entry{
		UserID: user.ID, Username: user.Username, Action: action, Resource: "Organization", ResourceID: strconv.FormatUint(uint64(orgID), 10),
		IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent(), Details: string(text), Status: "success", CreatedAt: time.Now(),
	}); err != nil {
		log.Printf("organization %d: audit %s: %v", orgID, action, err)
	}
}

type myOrganization struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Role    string `json:"role"`
	CanPost bool   `json:"can_post" gorm:"-"`

	MembersPost bool `json:"-"`
	Banned      bool `json:"-"`
}

// myOrganizations are all organizations of a person, unlisted ones too, with mayPost
// worked out for all of them in one query.
func myOrganizations(c *gin.Context, profileID uint) ([]myOrganization, error) {
	rows := []myOrganization{}
	err := db.DB.Table("judge_organization o").
		Select("o.id, o.name, o.slug, CASE WHEN a.profile_id IS NOT NULL THEN ? WHEN d.profile_id IS NOT NULL THEN ? ELSE ? END AS role, "+
			"COALESCE(s.members_post, 0) AS members_post, b.profile_id IS NOT NULL AS banned", models.OrgRoleAdmin, models.OrgRoleDeputy, models.OrgRoleMember).
		Joins("JOIN judge_profile_organizations m ON m.organization_id = o.id").
		Joins("LEFT JOIN judge_organization_admins a ON a.organization_id = o.id AND a.profile_id = m.profile_id").
		Joins("LEFT JOIN organization_deputy d ON d.organization_id = o.id AND d.profile_id = m.profile_id").
		Joins("LEFT JOIN organization_setting s ON s.organization_id = o.id").
		Joins("LEFT JOIN organization_post_ban b ON b.organization_id = o.id AND b.profile_id = m.profile_id").
		Where("m.profile_id = ?", profileID).Order("o.name, o.id").Scan(&rows).Error
	for i := range rows {
		r := &rows[i]
		r.CanPost = models.RunsOrganization(r.Role) || r.MembersPost && !r.Banned || auth.HasPerm(c, "judge.edit_all_post")
	}
	return rows, err
}
