package v2

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Titles of the notifications on an organization's request to create problems. They
// go to every administrator and count under "My organizations", all others of type
// "suggestion" under "My suggestions", or "My organizations" if they are about a request
// for a new organization, except what tells staff to review something.
var organizationRightTitles = []string{"@organizationRightAccepted", "@organizationRightDeclined", "@organizationRightChanges"}

// readNotifications marks unread notifications of one auth_user as read. Best effort.
func readNotifications(userID uint, where string, args ...any) {
	if err := db.DB.Model(&models.Notification{}).Where("user_id = ? AND `read` = ?", userID, false).
		Where(where, args...).Update("read", true).Error; err != nil {
		log.Printf("notifications of user %d: mark as read: %v", userID, err)
	}
}

// administratorQuestions are the open questions in contests of organizations, in the
// contests that their administrators can open.
func administratorQuestions(q *gorm.DB) *gorm.DB {
	return q.Joins("JOIN judge_contest_organizations co ON co.contest_id = c.id").
		Where("c.is_organization_private = ? AND c.is_visible = ? AND c.is_private = ?", true, true, false)
}

// ownContests leaves out contests that an author may not edit, as they could not
// answer there either (auth.CanEditContest).
func ownContests(c *gin.Context, q *gorm.DB, profileID uint) *gorm.DB {
	if auth.HasPerm(c, "judge.edit_own_contest") || auth.HasPerm(c, "judge.edit_all_contest") {
		return q
	}
	return q.Where("c.is_organization_private = ? AND c.is_rated = ?", true, false).
		Where("c.id IN (SELECT contest_id FROM judge_contest_organizations WHERE organization_id IN ("+models.OrganizationStaffSQL+"))", profileID, profileID)
}

type organizationBadge struct {
	ID        uint   `json:"id"`
	Slug      string `json:"slug"`
	Requests  int64  `json:"requests"`
	Questions int64  `json:"questions"`
	Decisions int64  `json:"decisions"`
}

type contestBadge struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	Questions int64  `json:"questions"`
}

// Badges - GET /api/me/badges
// What waits for the viewer: each thing counts once, where they handle it.
func Badges(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("sign in first"))
		return
	}
	userID, now := c.GetUint("user_id"), time.Now()

	// A question in two organizations of one administrator counts in the first.
	inOrganizations := func() *gorm.DB {
		return administratorQuestions(openQuestions(now)).
			Joins("JOIN judge_organization_admins oa ON oa.organization_id = co.organization_id").Where("oa.profile_id = ?", profileID)
	}
	var invitations int64
	var answers []struct {
		Organization bool
		N            int64
	}
	organizations := []organizationBadge{}
	var questions, decisions []struct {
		OrganizationID uint
		N              int64
	}
	contests := []contestBadge{}
	unread := func() *gorm.DB {
		return db.DB.Table("notification n").Where("n.user_id = ? AND n.`read` = ? AND n.type = ?", userID, false, "suggestion")
	}
	// What the viewer has is joined, not looked up with IN: MariaDB would go through every
	// organization and every question for each request.
	err := errors.Join(
		openInvitations(profileID, now).Count(&invitations).Error,
		// A notification has no kind, but leads to the organization or to the request.
		unread().Select("(n.link LIKE '/organization/%' OR s.id IS NOT NULL) AS organization, COUNT(*) AS n").
			Joins("LEFT JOIN suggestion s ON s.author_id = ? AND s.kind = ? AND n.link = CONCAT('/suggest/', s.id)", profileID, models.SuggestOrganization).
			Where("n.title NOT IN ? AND n.link NOT LIKE ?", organizationRightTitles, "/admin/%").
			Group("organization").Scan(&answers).Error,
		db.DB.Table("judge_organization o").Joins("JOIN ("+models.OrganizationStaffSQL+") s ON s.organization_id = o.id", profileID, profileID).
			Select("o.id, o.slug, (SELECT COUNT(*) FROM judge_organizationrequest r WHERE r.organization_id = o.id AND r.state = 'P' AND "+
				"NOT EXISTS (SELECT 1 FROM organization_setting p WHERE p.organization_id = o.id AND (p.is_private = 1 OR p.requests_paused = 1)) AND "+
				"NOT EXISTS (SELECT 1 FROM organization_ignored i WHERE i.organization_id = r.organization_id AND i.profile_id = r.user_id)) AS requests").
			Order("o.name, o.id").Scan(&organizations).Error,
		db.DB.Table("(?) x", inOrganizations().Select("q.id, MIN(co.organization_id) AS organization_id").Group("q.id")).
			Select("organization_id, COUNT(*) AS n").Group("organization_id").Scan(&questions).Error,
		db.DB.Table("judge_organization_admins oa").Select("oa.organization_id, COUNT(*) AS n").
			Joins("JOIN notification n ON n.link = CONCAT('/organization/', oa.organization_id, '/manage')").
			Where("oa.profile_id = ? AND n.user_id = ? AND n.`read` = ? AND n.title IN ?", profileID, userID, false, organizationRightTitles).
			Group("oa.organization_id").Scan(&decisions).Error,
		ownContests(c, openQuestions(now), profileID).
			Joins("JOIN (SELECT contest_id FROM judge_contest_authors WHERE profile_id = ? UNION SELECT contest_id FROM judge_contest_curators WHERE profile_id = ?) mine ON mine.contest_id = c.id", profileID, profileID).
			Where("c.id NOT IN (?)", inOrganizations().Select("c.id")).
			Select("c.key, c.name, COUNT(*) AS questions").Group("c.id, c.key, c.name").Order("c.end_time, c.id").Scan(&contests).Error)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	var suggestions, requests int64
	for _, a := range answers {
		if a.Organization {
			requests = a.N
		} else {
			suggestions = a.N
		}
	}
	total := suggestions + requests + invitations
	for i := range organizations {
		o := &organizations[i]
		for _, q := range questions {
			if q.OrganizationID == o.ID {
				o.Questions = q.N
			}
		}
		for _, d := range decisions {
			if d.OrganizationID == o.ID {
				o.Decisions = d.N
			}
		}
		total += o.Requests + o.Questions + o.Decisions
	}
	for _, ct := range contests {
		total += ct.Questions
	}
	c.JSON(http.StatusOK, gin.H{"total": total, "suggestions": suggestions, "invitations": invitations, "organization_requests": requests, "organizations": organizations, "contests": contests})
}
