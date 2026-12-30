package v2

import (
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// mayPost is the one rule for writing posts in an organization. reason tells a member
// why not: "off" when only administrators and deputies post, or "banned".
func mayPost(c *gin.Context, orgID, profileID uint, role string) (ok bool, reason string, err error) {
	if models.RunsOrganization(role) {
		return true, "", nil
	}
	if role != "" {
		banned, err := models.BannedFromPosting(db.DB, orgID, profileID)
		if err != nil {
			return false, "", err
		}
		all, err := models.MembersMayPost(db.DB, orgID)
		switch {
		case err != nil:
			return false, "", err
		case banned:
			reason = "banned"
		case all:
			return true, "", nil
		default:
			reason = "off"
		}
	}
	return auth.HasPerm(c, "judge.edit_all_post"), reason, nil
}

// checkMayPost is mayPost for who sends a post. It writes the answer when it refuses.
func checkMayPost(c *gin.Context, orgID, profileID uint) bool {
	role, err := models.OrganizationRoleOf(db.DB, orgID, profileID)
	if err == nil {
		var ok bool
		var reason string
		if ok, reason, err = mayPost(c, orgID, profileID, role); err == nil && !ok {
			switch reason {
			case "banned":
				err = &orgRefusal{http.StatusForbidden, "banned", "the organization does not let you write posts"}
			case "off":
				err = &orgRefusal{http.StatusForbidden, "off", "only administrators and deputies write posts in this organization"}
			default:
				err = &orgRefusal{http.StatusForbidden, "not_member", "only members of the organization can post in it"}
			}
		}
	}
	return answerOrgError(c, err)
}

// OrganizationPosting - GET /api/organization/:id/posting
func OrganizationPosting(c *gin.Context) {
	org, _, _, _, ok := runsOrganization(c)
	if !ok {
		return
	}
	writePosting(c, org.ID)
}

func writePosting(c *gin.Context, orgID uint) {
	all, err := models.MembersMayPost(db.DB, orgID)
	banned := []string{}
	if err == nil {
		err = db.DB.Table("organization_post_ban b").Joins("JOIN judge_profile p ON p.id = b.profile_id").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("b.organization_id = ?", orgID).Order("u.username").Pluck("u.username", &banned).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"members_post": all, "banned": banned})
}

// OrganizationPostingUpdate - PATCH /api/organization/:id/posting
func OrganizationPostingUpdate(c *gin.Context) {
	orgID, _, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var req struct {
		MembersPost *bool    `json:"members_post"`
		Ban         []string `json:"ban" binding:"max=50"`
		Unban       []string `json:"unban" binding:"max=50"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, role string) error {
		if !models.RunsOrganization(role) {
			return errNotOrgStaff
		}
		if req.MembersPost != nil {
			if err := tx.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"members_post"})}).
				Create(&models.OrganizationSetting{OrganizationID: org.ID, MembersPost: *req.MembersPost}).Error; err != nil {
				return err
			}
		}
		for _, name := range req.Unban {
			target, err := namedProfile(tx, name)
			if err != nil {
				return err
			}
			if err := tx.Where("organization_id = ? AND profile_id = ?", org.ID, target.ID).Delete(&models.OrganizationPostBan{}).Error; err != nil {
				return err
			}
		}
		for _, name := range req.Ban {
			target, err := namedProfile(tx, name)
			if err != nil {
				return err
			}
			targetRole, err := models.OrganizationRoleOf(tx, org.ID, target.ID)
			if err != nil {
				return err
			}
			if targetRole != models.OrgRoleMember {
				return &orgRefusal{http.StatusBadRequest, "not_ordinary_member", "only ordinary members can be kept from posting"}
			}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.OrganizationPostBan{
				OrganizationID: org.ID, ProfileID: target.ID, BannedBy: profile.ID, CreatedAt: time.Now()}).Error; err != nil {
				return err
			}
		}
		return nil
	}) {
		return
	}
	writePosting(c, orgID)
}
