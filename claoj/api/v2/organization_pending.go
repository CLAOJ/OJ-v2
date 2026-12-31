package v2

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// organizationKinds are the suggestions that are about an organization. Their sender
// follows them under "My organizations", all others under "My suggestions".
var organizationKinds = []string{models.SuggestOrganization, models.SuggestRight}

// openInvitations are those that the person can accept now.
func openInvitations(profileID uint, now time.Time) *gorm.DB {
	return db.DB.Table("organization_invitation i").
		Where("i.profile_id = ? AND i.state = ? AND i.expires_at > ?", profileID, models.InvitationWaiting, now).
		Where("i.organization_id NOT IN (SELECT organization_id FROM organization_dissolution)")
}

type organizationName struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type pendingInvitation struct {
	Organization organizationName `json:"organization" gorm:"embedded;embeddedPrefix:org_"`
	InvitedBy    string           `json:"invited_by"`
	SentAt       time.Time        `json:"sent_at"`
	ExpiresAt    time.Time        `json:"expires_at"`
}

type pendingJoinRequest struct {
	Organization struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
		// Whether the sender can open its page. A private one keeps its name here only.
		Reachable bool `json:"reachable"`
	} `json:"organization" gorm:"embedded;embeddedPrefix:org_"`
	SentAt time.Time `json:"sent_at"`
}

// OrganizationsPending - GET /api/me/organizations/pending
// What is under way between the viewer and organizations.
func OrganizationsPending(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("sign in first"))
		return
	}
	const name = "o.id AS org_id, o.name AS org_name, o.slug AS org_slug"
	invitations, joins, rows := []pendingInvitation{}, []pendingJoinRequest{}, []models.Suggestion{}
	err := errors.Join(
		openInvitations(profileID, time.Now()).Select(name+", u.username AS invited_by, i.sent_at, i.expires_at").
			Joins("JOIN judge_organization o ON o.id = i.organization_id").
			Joins("JOIN judge_profile p ON p.id = i.invited_by").Joins("JOIN auth_user u ON u.id = p.user_id").
			Order("i.expires_at, i.id").Scan(&invitations).Error,
		// Nothing here may tell that a request is ignored. v1 could store several.
		db.DB.Table("judge_organizationrequest r").Select(name+", o.id NOT IN ("+models.PrivateOrganizationsSQL+") AS org_reachable, r.time AS sent_at").
			Joins("JOIN judge_organization o ON o.id = r.organization_id").
			Where("r.user_id = ? AND r.state = 'P'", profileID).
			Where("NOT EXISTS (SELECT 1 FROM judge_organizationrequest e WHERE e.user_id = r.user_id AND e.organization_id = r.organization_id AND e.state = 'P' AND e.id > r.id)").
			Where("NOT EXISTS (SELECT 1 FROM judge_profile_organizations m WHERE m.profile_id = r.user_id AND m.organization_id = r.organization_id)").
			Where("r.organization_id NOT IN (SELECT organization_id FROM organization_dissolution)").
			Order("r.time DESC, r.id DESC").Scan(&joins).Error,
		ownSuggestions(profileID).Where("kind IN ?", organizationKinds).Find(&rows).Error)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	shown, err := ownSuggestionRows(c, rows)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	requests, earlier := []suggestionRow{}, []suggestionRow{}
	for _, s := range shown {
		if s.Unseen || slices.Contains([]string{models.SuggestionWaiting, models.SuggestionChanges}, s.State) {
			requests = append(requests, s)
		} else {
			earlier = append(earlier, s)
		}
	}
	c.JSON(http.StatusOK, gin.H{"invitations": invitations, "requests": requests, "join_requests": joins, "earlier": earlier})
}
