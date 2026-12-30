package v2

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/CLAOJ/claoj/service/organization"
	"github.com/CLAOJ/claoj/suggestion"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OrganizationList – GET /api/v2/organizations
func OrganizationList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	search := c.Query("search")

	// Only listed organizations are shown (Django parity:
	// Organization.objects.filter(is_unlisted=False)).
	countQ := db.DB.Model(&models.Organization{}).Where("is_unlisted = ?", false)
	listQ := db.DB.Model(&models.Organization{}).Where("is_unlisted = ?", false)
	if search != "" {
		like := "%" + search + "%"
		countQ = countQ.Where("name LIKE ? OR short_name LIKE ?", like, like)
		listQ = listQ.Where("name LIKE ? OR short_name LIKE ?", like, like)
	}

	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var orgs []models.Organization
	if err := listQ.
		Order("name ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&orgs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID          uint    `json:"id"`
		Name        string  `json:"name"`
		Slug        string  `json:"slug"`
		ShortName   string  `json:"short_name"`
		About       string  `json:"about"`
		IsOpen      bool    `json:"is_open"`
		IsUnlisted  bool    `json:"is_unlisted"`
		MemberCount int     `json:"member_count"`
		PP          float64 `json:"performance_points"`
		Logo        string  `json:"logo_override_image"`
	}
	items := make([]Item, len(orgs))
	for i, o := range orgs {
		items[i] = Item{o.ID, o.Name, o.Slug, o.ShortName, o.About, o.IsOpen, o.IsUnlisted, o.MemberCount, o.PerformancePoints, o.LogoOverrideImage}
	}
	c.JSON(http.StatusOK, apiListWithTotal(items, total))
}

// OrganizationDetail – GET /api/v2/organization/:id
// ?sort=points|problem_count|rating|performance_points&order=asc|desc orders the
// member table (v1 OrganizationUsers: all four sorts default to descending).
func OrganizationDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	org, knows, ok := knownOrganization(c, id)
	if !ok {
		return
	}
	settings, err := models.OrganizationSettingOf(db.DB, org.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// The requesting user's own profile id, so the client can tell whether the
	// viewer is one of this organization's admins. 0 for anonymous requests.
	viewerProfileID, _ := auth.CurrentProfileID(c)
	if knows == knowsIntroduction {
		organizationIntroduction(c, org, viewerProfileID)
		return
	}
	viewerRole, err := models.OrganizationRoleOf(db.DB, org.ID, viewerProfileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Member struct {
		ID                uint    `json:"id"`
		Username          string  `json:"username"`
		DisplayName       string  `json:"display_name"`
		Role              string  `json:"role"`
		JoinedAt          string  `json:"joined_at"`
		Points            float64 `json:"points"`
		ProblemCount      int     `json:"problem_count"`
		Rating            *int    `json:"rating"`
		PerformancePoints float64 `json:"performance_points"`
	}

	// One joined query for the member table: the stats live on judge_profile,
	// so nothing else has to be loaded. Unknown sort columns fall back to the
	// v1 default (-performance_points).
	memberSorts := map[string]string{
		"points":             "judge_profile.points",
		"problem_count":      "judge_profile.problem_count",
		"rating":             "COALESCE(judge_profile.rating, 0)",
		"performance_points": "judge_profile.performance_points",
	}
	sortExpr, ok := memberSorts[c.DefaultQuery("sort", "performance_points")]
	if !ok {
		sortExpr = memberSorts["performance_points"]
	}
	orderDir := "DESC"
	if c.Query("order") == "asc" {
		orderDir = "ASC"
	}

	// Who runs the organization sees unlisted members too, or could not manage them.
	listed := func(tx *gorm.DB) *gorm.DB {
		if models.RunsOrganization(viewerRole) {
			return tx
		}
		return tx.Where("judge_profile.is_unlisted = ?", false)
	}

	var memberRows []struct {
		models.Profile
		Username string
	}
	if err := db.DB.Model(&models.Profile{}).
		Select("judge_profile.*, au.username").
		Joins("JOIN judge_profile_organizations po ON po.profile_id = judge_profile.id").
		Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("po.organization_id = ?", org.ID).
		Scopes(listed).
		Order(sortExpr + " " + orderDir).
		Order("judge_profile.id ASC").
		Find(&memberRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var adminRows []struct {
		models.Profile
		Username string
	}
	if err := db.DB.Model(&models.Profile{}).
		Select("judge_profile.*, au.username").
		Joins("JOIN judge_organization_admins oa ON oa.profile_id = judge_profile.id").
		Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("oa.organization_id = ?", org.ID).
		Scopes(listed).
		Order("judge_profile.performance_points DESC").
		Order("judge_profile.id ASC").
		Find(&adminRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Members who are also admins are labelled with the "admin" role.
	adminIDs := make(map[uint]bool, len(adminRows))
	for _, a := range adminRows {
		adminIDs[a.ID] = true
	}
	var deputies []uint
	if err := db.DB.Model(&models.OrganizationDeputy{}).Where("organization_id = ?", org.ID).Pluck("profile_id", &deputies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	toMember := func(p models.Profile, username string) Member {
		role := "member"
		if adminIDs[p.ID] {
			role = models.OrgRoleAdmin
		} else if slices.Contains(deputies, p.ID) {
			role = models.OrgRoleDeputy
		}
		return Member{
			ID:          p.ID,
			Username:    username,
			DisplayName: p.UsernameDisplayOverride,
			Role:        role,
			// judge_profile_organizations has no join timestamp; left empty.
			JoinedAt:          "",
			Points:            p.Points,
			ProblemCount:      p.ProblemCount,
			Rating:            p.Rating,
			PerformancePoints: p.PerformancePoints,
		}
	}
	members := make([]Member, len(memberRows))
	for i, m := range memberRows {
		members[i] = toMember(m.Profile, m.Username)
	}
	admins := make([]Member, len(adminRows))
	for i, a := range adminRows {
		admins[i] = toMember(a.Profile, a.Username)
	}

	// Viewer-scoped state for the organization page. Membership cannot be read
	// off the member table: unlisted profiles are filtered out of it, and the
	// join/request UI must not offer to join an organization you are in.
	type viewerRequestInfo struct {
		ID     uint      `json:"id"`
		State  string    `json:"state"`
		Time   time.Time `json:"time"`
		Reason string    `json:"reason"`
	}
	viewerIsMember, viewerIsAdmin := viewerRole != "", viewerRole == models.OrgRoleAdmin
	var viewerRequest *viewerRequestInfo
	var viewerInvitation gin.H
	if viewerProfileID > 0 {
		// Nothing here may tell that the request is ignored.
		var last []models.OrganizationRequest
		err = db.DB.Where("user_id = ? AND organization_id = ? AND state <> ?", viewerProfileID, org.ID, requestWithdrawn).
			Order("time DESC, id DESC").Limit(1).Find(&last).Error
		if len(last) > 0 {
			viewerRequest = &viewerRequestInfo{last[0].ID, last[0].State, last[0].Time, last[0].Reason}
		}
		if err == nil && !viewerIsMember {
			viewerInvitation, err = invitationOf(org.ID, viewerProfileID)
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}
	canPost, postReason, err := mayPost(c, org.ID, viewerProfileID, viewerRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	rights, err := viewerOrganizationRights(c, org.ID, viewerRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	viewerRights := gin.H{"problems": rights.Problems, "contests": rights.Contests, "prefix": organizationPrefix(org.Slug)}
	if viewerIsAdmin && !rights.Problems {
		asked, err := suggestion.RightOf(db.DB, org.ID, time.Now())
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		viewerRights["request"], viewerRights["again"] = asked.Request, asked.Again
		viewerRights["request_mine"] = asked.Request != nil && asked.Author == viewerProfileID
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                  org.ID,
		"name":                org.Name,
		"slug":                org.Slug,
		"short_name":          org.ShortName,
		"about":               org.About,
		"is_open":             org.IsOpen,
		"is_unlisted":         org.IsUnlisted,
		"member_count":        org.MemberCount,
		"performance_points":  org.PerformancePoints,
		"logo_override_image": org.LogoOverrideImage,
		"creation_date":       org.CreationDate,
		"user_id":             viewerProfileID,
		"is_private":          settings.IsPrivate,
		"requests_paused":     settings.Paused(),
		"viewer_introduction": false,
		"viewer_is_member":    viewerIsMember,
		"viewer_is_admin":     viewerIsAdmin,
		"viewer_is_deputy":    viewerRole == models.OrgRoleDeputy,
		"viewer_can_post":     canPost,
		"viewer_post_reason":  postReason,
		"viewer_invitation":   viewerInvitation,
		"viewer_request":      viewerRequest,
		"viewer_rights":       viewerRights,
		"members":             members,
		"admins":              admins,
	})
}

// organizationIntroduction answers with what an invited person may know of a private
// organization, in the shape of OrganizationDetail.
func organizationIntroduction(c *gin.Context, org models.Organization, viewerProfileID uint) {
	invitation, err := invitationOf(org.ID, viewerProfileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id": org.ID, "name": org.Name, "slug": org.Slug, "short_name": org.ShortName, "about": org.About,
		"logo_override_image": org.LogoOverrideImage, "member_count": org.MemberCount,
		"is_open": org.IsOpen, "is_unlisted": org.IsUnlisted, "is_private": true, "requests_paused": true,
		"performance_points": 0, "creation_date": org.CreationDate, "user_id": viewerProfileID,
		"viewer_introduction": true, "viewer_is_member": false, "viewer_is_admin": false, "viewer_is_deputy": false,
		"viewer_can_post": false, "viewer_post_reason": "", "viewer_invitation": invitation, "viewer_request": nil,
		"viewer_rights": gin.H{"problems": false, "contests": false},
		"members":       []any{}, "admins": []any{},
	})
}

// PublicOrganizationCreateRequest is the v1 CreateOrganization form: about,
// logo_override_image, admins (plus the organization's own name/slug, which
// the v2 form collects explicitly).
type PublicOrganizationCreateRequest struct {
	Name              string `json:"name" binding:"required"`
	Slug              string `json:"slug" binding:"required"`
	ShortName         string `json:"short_name"`
	About             string `json:"about"`
	LogoOverrideImage string `json:"logo_override_image"`
	Admins            []uint `json:"admins"`
}

// organizationAdminLimit mirrors v1 settings.CLAOJ_ORGANIZATION_ADMIN_LIMIT:
// how many organizations one profile may administer before creating more is
// refused. v1's spam_organization escape hatch can only ever resolve true for
// a superuser (no such Django permission exists), so superusers are exempt.
const organizationAdminLimit = 3

// PublicOrganizationCreate – POST /api/v2/organizations
// v1 CreateOrganization: judge.add_organization, the admin-of limit, and the
// caller becomes an administrator of the new organization.
func PublicOrganizationCreate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	if !auth.HasPerm(c, "judge.add_organization") {
		c.JSON(http.StatusForbidden, apiUserError("you are not allowed to create new organizations"))
		return
	}

	if !auth.GetAccess(c).IsSuperuser {
		var adminOf int64
		db.DB.Table("judge_organization_admins").Where("profile_id = ?", profile.ID).Count(&adminOf)
		if adminOf >= organizationAdminLimit {
			c.JSON(http.StatusForbidden, apiUserError("you are already an administrator of "+
				strconv.Itoa(int(adminOf))+" organizations; the limit is "+
				strconv.Itoa(organizationAdminLimit)))
			return
		}
	}

	var req PublicOrganizationCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}

	// v1 sets the short name to the slug's first 20 characters.
	shortName := req.ShortName
	if shortName == "" {
		shortName = req.Slug
	}
	if len(shortName) > 20 {
		shortName = shortName[:20]
	}

	adminIDs := []uint{profile.ID}
	for _, id := range req.Admins {
		if id != profile.ID {
			adminIDs = append(adminIDs, id)
		}
	}
	missing, err := missingProfileIDs(adminIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if len(missing) > 0 {
		c.JSON(http.StatusBadRequest, apiUserError(fmt.Sprintf("unknown profile IDs: %v", missing)))
		return
	}

	created, err := getOrgService().CreateOrganization(organization.CreateOrganizationRequest{
		Name:      req.Name,
		Slug:      req.Slug,
		ShortName: shortName,
		About:     req.About,
		// v1 defaults a new organization to unlisted and closed.
		IsUnlisted:        true,
		LogoOverrideImage: req.LogoOverrideImage,
		AdminIDs:          adminIDs,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "organization created",
		"organization": gin.H{
			"id":   created.ID,
			"name": created.Name,
			"slug": created.Slug,
		},
	})
}

// UpdateOrganization – PATCH /api/v2/organization/:id
// Lets an organization's own administrators edit its settings (distinct from
// the site-admin endpoint at /admin/organization/:id).
func UpdateOrganization(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	if !isOrgAdmin(db.DB, org.ID, profile.ID) {
		c.JSON(http.StatusForbidden, apiUserError("access denied: not an organization administrator"))
		return
	}

	var req struct {
		Name       *string `json:"name"`
		ShortName  *string `json:"short_name"`
		About      *string `json:"about"`
		IsOpen     *bool   `json:"is_open"`
		IsUnlisted *bool   `json:"is_unlisted"`
		Slots      *int    `json:"slots"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Organization admins edit the about text (as in v1 OrganizationForm) and
	// whether the organization is open and listed; it starts closed and unlisted.
	// Name, short name and member slots are site settings
	// (judge.change_organization). Values sent back unchanged are accepted.
	if !auth.HasPerm(c, "judge.change_organization") {
		slotsChanged := false
		if req.Slots != nil {
			cur := 0
			if org.Slots != nil {
				cur = *org.Slots
			}
			slotsChanged = *req.Slots != cur && !(*req.Slots <= 0 && cur <= 0)
		}
		if (req.Name != nil && *req.Name != org.Name) ||
			(req.ShortName != nil && *req.ShortName != org.ShortName) || slotsChanged {
			c.JSON(http.StatusForbidden, apiUserError("only site staff can change the organization's name or slots"))
			return
		}
		// The limit counts when a request is accepted, not when someone joins an
		// open organization, so opening one would lift it.
		if req.IsOpen != nil && *req.IsOpen && !org.IsOpen && org.Slots != nil && *org.Slots > 0 {
			c.JSON(http.StatusForbidden, apiUserError("only site staff can open an organization with a member limit"))
			return
		}
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = sanitization.SanitizeTitle(*req.Name)
	}
	if req.ShortName != nil {
		updates["short_name"] = sanitization.SanitizeTitle(*req.ShortName)
	}
	if req.About != nil {
		updates["about"] = sanitization.SanitizeBlogContent(*req.About)
	}
	if req.IsOpen != nil {
		updates["is_open"] = *req.IsOpen
	}
	if req.IsUnlisted != nil {
		updates["is_unlisted"] = *req.IsUnlisted
	}
	if req.Slots != nil {
		// A zero (or negative) slot count means "unlimited" (NULL).
		if *req.Slots > 0 {
			updates["slots"] = *req.Slots
		} else {
			updates["slots"] = gorm.Expr("NULL")
		}
	}

	if len(updates) > 0 && !organizationTx(c, org.ID, func(tx *gorm.DB, locked models.Organization, _ string) error {
		if err := organization.CheckLocked(tx, locked, req.IsOpen, req.IsUnlisted); err != nil {
			return err
		}
		return tx.Model(&locked).Updates(updates).Error
	}) {
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "organization updated"})
}

// maxOpenOrganizations is v1 DMOJ_USER_MAX_ORGANIZATION_COUNT.
const maxOpenOrganizations = 3

// requestWithdrawn is the state of a request to join that its sender took back.
const requestWithdrawn = "W"

// acceptsPeople refuses who comes on their own while requests to join are paused.
// Invited people may.
func acceptsPeople(tx *gorm.DB, orgID, profileID uint) error {
	s, err := models.OrganizationSettingOf(tx, orgID)
	if err != nil || !s.Paused() {
		return err
	}
	invitation, err := waitingInvitation(tx, orgID, profileID)
	if err == nil && invitation == nil {
		err = errRequestsPaused
	}
	return err
}

// JoinOrganization – POST /api/v2/organization/:id/join
func JoinOrganization(c *gin.Context) {
	orgID, _, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, role string) error {
		if role == "" {
			if err := acceptsPeople(tx, org.ID, profile.ID); err != nil {
				return err
			}
		}
		if !org.IsOpen {
			return errors.New("this organization is not open; please request to join")
		}
		if role != "" {
			return errAlreadyMember
		}

		// v1 JoinOrganization: at most DMOJ_USER_MAX_ORGANIZATION_COUNT open
		// organizations per user.
		var openCount int64
		if err := tx.Table("judge_profile_organizations po").
			Joins("JOIN judge_organization o ON o.id = po.organization_id").
			Where("po.profile_id = ? AND o.is_open = ?", profile.ID, true).
			Count(&openCount).Error; err != nil {
			return err
		}
		if openCount >= maxOpenOrganizations {
			return fmt.Errorf("you may not be part of more than %d public organizations", maxOpenOrganizations)
		}
		return organization.AddMember(tx, org.ID, profile.ID)
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "joined successfully"})
}

// LeaveOrganization – POST /api/v2/organization/:id/leave
func LeaveOrganization(c *gin.Context) {
	orgID, user, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	role := ""
	if !organizationTx(c, orgID, func(tx *gorm.DB, org models.Organization, current string) error {
		role = current
		return organization.RemoveMember(tx, org.ID, profile.ID)
	}) {
		return
	}
	if models.RunsOrganization(role) {
		auditOrganization(c, user, "ROLE", orgID, gin.H{"user": user.Username, "from": role, "left": true})
	}
	c.JSON(http.StatusOK, gin.H{"message": "left successfully"})
}

// RequestJoinOrganization – POST /api/v2/organization/:id/request
func RequestJoinOrganization(c *gin.Context) {
	orgID, user, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var reqBody struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	var org models.Organization
	joined, ignored := false, int64(0)
	if !organizationTx(c, orgID, func(tx *gorm.DB, locked models.Organization, role string) error {
		org = locked
		if role != "" {
			return errAlreadyMember
		}
		if err := acceptsPeople(tx, org.ID, profile.ID); err != nil {
			return err
		}
		if org.IsOpen {
			return errors.New("this organization is open; you can join directly")
		}
		var waiting int64
		if err := tx.Model(&models.OrganizationRequest{}).
			Where("user_id = ? AND organization_id = ? AND state = 'P'", profile.ID, org.ID).
			Count(&waiting).Error; err != nil {
			return err
		}
		if waiting > 0 {
			return errors.New("you already have a pending request to join this organization")
		}
		if err := tx.Model(&models.OrganizationIgnored{}).
			Where("organization_id = ? AND profile_id = ?", org.ID, profile.ID).Count(&ignored).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.OrganizationRequest{
			UserID:         profile.ID,
			OrganizationID: org.ID,
			Time:           time.Now(),
			State:          "P",
			Reason:         reqBody.Reason,
		}).Error; err != nil {
			return err
		}
		// Both sides have said yes. A full organization decides later.
		invitation, err := waitingInvitation(tx, org.ID, profile.ID)
		if err != nil || invitation == nil {
			return err
		}
		if organizationFull(org) {
			// While requests are paused, none may be left waiting.
			s, err := models.OrganizationSettingOf(tx, org.ID)
			if err == nil && s.Paused() {
				err = errOrganizationFull
			}
			return err
		}
		joined = true
		return organization.AddMember(tx, org.ID, profile.ID)
	}) {
		return
	}
	if joined {
		c.JSON(http.StatusOK, gin.H{"message": "joined successfully", "joined": true})
		return
	}
	if ignored == 0 {
		notifyJoinRequest(org, user.Username)
	}
	c.JSON(http.StatusOK, gin.H{"message": "request sent successfully", "joined": false})
}

// WithdrawOrganizationRequest – DELETE /api/organization/:id/request
func WithdrawOrganizationRequest(c *gin.Context) {
	orgID, _, profile, ok := orgAndViewer(c)
	if !ok {
		return
	}
	if !organizationTxFor(c, orgID, true, func(tx *gorm.DB, org models.Organization, _ string) error {
		res := tx.Model(&models.OrganizationRequest{}).
			Where("user_id = ? AND organization_id = ? AND state = ?", profile.ID, org.ID, "P").Update("state", requestWithdrawn)
		if res.Error == nil && res.RowsAffected == 0 {
			return &orgRefusal{http.StatusConflict, "no_request", "you have no request that waits"}
		}
		return res.Error
	}) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "request withdrawn"})
}

// notifyJoinRequest tells who runs the organization. Best effort: the request is
// saved, and the badges count it.
func notifyJoinRequest(org models.Organization, username string) {
	staff, err := models.OrganizationStaffUsers(db.DB, org.ID)
	rows := make([]models.Notification, len(staff))
	for i, id := range staff {
		rows[i] = models.TemplatedNotification(id, "organization", "organizationJoinRequest",
			map[string]any{"user": username, "organization": org.Name}, organizationManageLink(org.ID), time.Now())
	}
	if err == nil && len(rows) > 0 {
		err = db.DB.Create(&rows).Error
	}
	if err != nil {
		log.Printf("organization %d: notify of a join request: %v", org.ID, err)
	}
}

// OrganizationRequestList – GET /api/v2/organization/:id/requests, for who runs it.
// ?state=P (default, pending) | ignored | A | R | log (approved+rejected) | all
// mirrors v1 OrganizationRequestView / OrganizationRequestLog.
func OrganizationRequestList(c *gin.Context) {
	org, _, _, _, ok := runsOrganization(c)
	if !ok {
		return
	}

	// Usernames are resolved with an explicit JOIN: request.user_id is a
	// judge_profile id and Preload("User.User") guesses has-one here (same
	// trap as judge_ticket/contest participation).
	all := db.DB.Table("judge_organizationrequest r").
		Joins("JOIN judge_profile p ON p.id = r.user_id").
		Joins("JOIN auth_user au ON au.id = p.user_id").
		Joins("LEFT JOIN organization_ignored i ON i.organization_id = r.organization_id AND i.profile_id = r.user_id AND r.state = 'P'").
		Where("r.organization_id = ? AND r.state <> ?", org.ID, requestWithdrawn).Session(&gorm.Session{})
	q := all.
		Select("r.id, r.user_id, au.username, r.time, r.reason, r.state, iu.username AS ignored_by, " +
			"EXISTS (SELECT 1 FROM judge_organizationrequest e WHERE e.organization_id = r.organization_id AND e.user_id = r.user_id AND e.state = 'R' AND e.id < r.id) AS rejected_before").
		Joins("LEFT JOIN judge_profile ip ON ip.id = i.ignored_by").
		Joins("LEFT JOIN auth_user iu ON iu.id = ip.user_id")
	switch state := c.DefaultQuery("state", "P"); state {
	case "P":
		q = q.Where("r.state = 'P' AND i.profile_id IS NULL")
	case "ignored":
		q = q.Where("i.profile_id IS NOT NULL")
	case "A", "R":
		q = q.Where("r.state = ?", state)
	case "log":
		q = q.Where("r.state IN ?", []string{"A", "R"})
	case "all":
	default:
		c.JSON(http.StatusBadRequest, apiUserError("invalid state"))
		return
	}

	items := []struct {
		ID             uint      `json:"id"`
		UserID         uint      `json:"user_id"`
		Username       string    `json:"username"`
		Time           time.Time `json:"time"`
		Reason         string    `json:"reason"`
		State          string    `json:"state"`
		IgnoredBy      *string   `json:"ignored_by"`
		RejectedBefore bool      `json:"rejected_before"`
	}{} // not nil: the page expects a list
	var groups []struct {
		State   string
		Ignored bool
		N       int
	}
	if err := errors.Join(q.Order("r.time DESC, r.id DESC").Scan(&items).Error,
		all.Select("r.state, i.profile_id IS NOT NULL AS ignored, COUNT(*) AS n").Group("r.state, ignored").Scan(&groups).Error); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// How many each list holds, by its name in ?state.
	counts := map[string]int{"P": 0, "ignored": 0, "A": 0, "R": 0}
	for _, g := range groups {
		if g.Ignored {
			counts["ignored"] += g.N
		} else {
			counts[g.State] += g.N
		}
	}
	counts["log"] = counts["A"] + counts["R"]
	s, err := models.OrganizationSettingOf(db.DB, org.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "counts": counts, "paused": s.Paused()})
}

// HandleOrganizationRequest – POST /api/v2/organization/request/:rid/handle
func HandleOrganizationRequest(c *gin.Context) {
	rid, ok := numericParam(c, "rid")
	if !ok {
		return
	}
	user, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	var reqBody struct {
		Action string `json:"action" binding:"required"` // "approve", "reject", "ignore" or "restore"
	}
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	var req models.OrganizationRequest
	if err := db.DB.First(&req, rid).Error; err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("request not found"))
		return
	}
	if knows, err := viewerKnows(c, req.OrganizationID); err != nil || knows == knowsNothing {
		c.JSON(http.StatusBadRequest, apiUserError("request not found"))
		return
	}

	var org models.Organization
	if !organizationTx(c, req.OrganizationID, func(tx *gorm.DB, locked models.Organization, role string) error {
		org = locked
		if !models.RunsOrganization(role) {
			return errNotOrgStaff
		}
		if err := tx.First(&req, rid).Error; err != nil {
			return err
		}
		if req.State != "P" {
			return &orgRefusal{http.StatusConflict, "handled", "this request was already accepted, rejected or withdrawn"}
		}
		ignored := tx.Where("organization_id = ? AND profile_id = ?", org.ID, req.UserID)
		switch reqBody.Action {
		case "approve":
			if organizationFull(org) {
				return errOrganizationFull
			}
			return organization.AddMember(tx, org.ID, req.UserID)
		case "reject":
			return errors.Join(tx.Model(&req).Update("state", "R").Error, ignored.Delete(&models.OrganizationIgnored{}).Error)
		case "ignore":
			return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.OrganizationIgnored{
				OrganizationID: org.ID, ProfileID: req.UserID, IgnoredBy: profile.ID, IgnoredAt: time.Now()}).Error
		case "restore":
			return ignored.Delete(&models.OrganizationIgnored{}).Error
		}
		return errors.New("invalid action")
	}) {
		return
	}

	action := map[string]string{"approve": "ACCEPT", "reject": "REJECT", "ignore": "IGNORE", "restore": "IGNORE"}[reqBody.Action]
	auditOrganization(c, user, action, org.ID, gin.H{"request": req.ID, "profile": req.UserID, "action": reqBody.Action})
	key := map[string]string{"approve": "organizationAccepted", "reject": "organizationRejected"}[reqBody.Action]
	if key != "" { // the sender is not told of the other two
		notifyMember(org, req.UserID, key, nil)
	}
	c.JSON(http.StatusOK, gin.H{"message": "request handled successfully"})
}

// KickUser – POST /api/v2/organization/:id/kick
// A deputy removes ordinary members, an administrator also deputies.
func KickUser(c *gin.Context) {
	orgID, user, _, ok := orgAndViewer(c)
	if !ok {
		return
	}
	var reqBody struct {
		Username string `json:"username" binding:"required"`
	}
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	var org models.Organization
	var target models.Profile
	if !organizationTx(c, orgID, func(tx *gorm.DB, locked models.Organization, role string) (err error) {
		org = locked
		if !models.RunsOrganization(role) {
			return errNotOrgStaff
		}
		if target, err = namedProfile(tx, reqBody.Username); err != nil {
			return err
		}
		targetRole, err := models.OrganizationRoleOf(tx, org.ID, target.ID)
		switch {
		case err != nil:
			return err
		case targetRole == models.OrgRoleAdmin:
			return errors.New("cannot kick an administrator")
		case targetRole == models.OrgRoleDeputy && role != models.OrgRoleAdmin:
			return errNotOrgAdministrator
		}
		return organization.RemoveMember(tx, org.ID, target.ID)
	}) {
		return
	}
	auditOrganization(c, user, "REMOVE", org.ID, gin.H{"user": reqBody.Username})
	notifyMember(org, target.ID, "organizationRemoved", nil)
	c.JSON(http.StatusOK, gin.H{"message": "user kicked successfully"})
}

// ============================================================
// ORGANIZATION PUBLIC TABS
//
// v1 gates the problems and submissions lists behind
// CustomOrganizationMixin.dispatch: an organization member, or a holder of
// the view's bypass permissions. The row filters below then mirror
// ProblemListOrganization.get_filter and SubmissionListOrganization.
//
// The contests list has no such gate (deliberate v2 departure, 2026-12):
// VisibleContestFilter alone decides each row, so a public contest tied to
// the organization is visible to anyone, and an organization-private one
// only to its members, authors/curators/testers, or see_private_contest
// holders. Without this, an organization's public contests never appeared
// anywhere on its page, which Search Console was flagging as soft-404 thin
// content for organizations with no other visible activity.
// ============================================================

// loadOrganization resolves the :id path param, writing 400/404 itself. A private
// organization is not found by who may not see all of it.
func loadOrganization(c *gin.Context) (models.Organization, bool) {
	id, ok := numericParam(c, "id")
	if !ok {
		return models.Organization{}, false
	}
	org, knows, ok := knownOrganization(c, id)
	if ok && knows != knowsAll {
		c.JSON(http.StatusNotFound, apiUserError("organization not found"))
		return models.Organization{}, false
	}
	return org, ok
}

// knownOrganization finds the organization and what the viewer may know of it. It
// answers 404 itself if that is nothing.
func knownOrganization(c *gin.Context, id string) (org models.Organization, knows knowledge, ok bool) {
	err := db.DB.Scopes(models.NotDissolved).First(&org, id).Error
	if err == nil {
		knows, err = viewerKnows(c, org.ID)
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return org, knows, false
	}
	if knows == knowsNothing {
		c.JSON(http.StatusNotFound, apiUserError("organization not found"))
		return org, knows, false
	}
	return org, knows, true
}

// orgTabAccess reports whether the viewer may read one of the organization's
// private tabs: a member, a superuser, or a holder of one of the bypass
// permissions (v1 CustomOrganizationMixin.permission_bypass).
func orgTabAccess(c *gin.Context, orgID uint, bypass ...string) (uint, bool) {
	profileID, _ := auth.CurrentProfileID(c)
	if role, err := models.OrganizationRoleOf(db.DB, orgID, profileID); err == nil && role != "" {
		return profileID, true
	}
	access := auth.GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return profileID, true
	}
	for _, perm := range bypass {
		if access.HasPerm(perm) {
			return profileID, true
		}
	}
	return profileID, false
}

func orgForbidden(c *gin.Context) {
	c.JSON(http.StatusForbidden, apiUserError("you must join the organization to view its private data"))
}

// OrganizationProblemList – GET /api/v2/organization/:id/problems
// v1 ProblemListOrganization.get_filter: everything in the organization when
// the viewer holds judge.see_private_problem, otherwise the public problems plus
// the ones they author/curate/test.
func OrganizationProblemList(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	profileID, allowed := orgTabAccess(c, org.ID, "judge.see_organization_problem", "judge.edit_all_problem")
	if !allowed {
		orgForbidden(c)
		return
	}
	page, pageSize := parsePagination(c)

	// v1 lists the organization's problems newest first; ?sort= keeps the same
	// allow-list as the problem table (unknown columns fall back to -date).
	problemSorts := map[string]string{
		"code":       "judge_problem.code",
		"name":       "judge_problem.name",
		"points":     "judge_problem.points",
		"date":       "judge_problem.date",
		"user_count": "judge_problem.user_count",
	}
	sortExpr, valid := problemSorts[c.DefaultQuery("sort", "date")]
	if !valid {
		sortExpr = problemSorts["date"]
	}
	orderDir := "DESC"
	if c.Query("order") == "asc" {
		orderDir = "ASC"
	}

	visExpr, visArgs := auth.VisibleProblemFilter(c)
	q := db.DB.Model(&models.Problem{}).
		Where(visExpr, visArgs...).
		Where("judge_problem.id IN (SELECT problem_id FROM judge_problem_organizations WHERE organization_id = ?)", org.ID)

	// ?search= narrows by code/name. The org contest form's problem picker
	// reads the org's problems through this same member-gated list.
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		like := "%" + search + "%"
		q = q.Where("(judge_problem.code LIKE ? OR judge_problem.name LIKE ?)", like, like)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var problems []models.Problem
	if err := q.Session(&gorm.Session{}).
		Preload("Group").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, judge_problem.points, judge_problem.partial, judge_problem.is_public, judge_problem.is_organization_private, judge_problem.user_count, judge_problem.ac_rate, judge_problem.group_id, judge_problem.date").
		Order(sortExpr + " " + orderDir + ", judge_problem.id ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&problems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, apiListWithTotal(problemListItems(c, problems, profileID), total))
}

// OrganizationContestList – GET /api/v2/organization/:id/contests
// Past contests tied to the organization, newest first: public ones for any
// viewer, organization-private ones only for those VisibleContestFilter
// admits. No membership gate (see the package comment above).
func OrganizationContestList(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	page, pageSize := parsePagination(c)

	visExpr, visArgs := auth.ListedContestFilterFor(c, "judge_contest")
	q := db.DB.Model(&models.Contest{}).
		Where(visExpr, visArgs...).
		Where("id IN (SELECT contest_id FROM judge_contest_organizations WHERE organization_id = ?)", org.ID).
		Where("end_time < ?", time.Now())

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var contests []models.Contest
	if err := q.Session(&gorm.Session{}).
		Select("judge_contest.id, judge_contest.key, judge_contest.name, judge_contest.start_time, judge_contest.end_time, judge_contest.is_rated, judge_contest.format_name, judge_contest.user_count").
		Order("start_time DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&contests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		Key       string    `json:"key"`
		Name      string    `json:"name"`
		StartTime time.Time `json:"start_time"`
		EndTime   time.Time `json:"end_time"`
		IsRated   bool      `json:"is_rated"`
		Format    string    `json:"format"`
		UserCount int       `json:"user_count"`
	}
	items := make([]Item, len(contests))
	for i, ct := range contests {
		items[i] = Item{ct.Key, ct.Name, ct.StartTime, ct.EndTime, ct.IsRated, ct.FormatName, ct.UserCount}
	}
	c.JSON(http.StatusOK, apiListWithTotal(items, total))
}

// OrganizationSubmissionList – GET /api/v2/organization/:id/submissions
// v1 SubmissionListOrganization: submissions to this organization's problems,
// with the base contest visibility rules applied.
func OrganizationSubmissionList(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	if _, allowed := orgTabAccess(c, org.ID, "judge.view_all_submission"); !allowed {
		orgForbidden(c)
		return
	}
	page, pageSize := parsePagination(c)

	q := db.DB.Model(&models.Submission{}).
		Joins("JOIN judge_profile jp ON jp.id = judge_submission.user_id").
		Joins("JOIN auth_user au ON au.id = jp.user_id").
		Joins("JOIN judge_problem pr ON pr.id = judge_submission.problem_id").
		Joins("JOIN judge_language l ON l.id = judge_submission.language_id").
		Where("pr.id IN (SELECT problem_id FROM judge_problem_organizations WHERE organization_id = ?)", org.ID)

	// Problem.get_visible_problems: a submission is only listed when its problem
	// is visible to the viewer (hidden org problems appear for their authors).
	visExpr, visArgs := auth.VisibleProblemFilterFor(c, "pr")
	q = q.Where(visExpr, visArgs...)

	ctExpr, ctArgs := auth.ContestSubmissionFilter(c)
	q = q.Where(ctExpr, ctArgs...)

	writeSubmissionList(c, hideUnlistedSubmitters(c, q), page, pageSize, submissionOrderDate, true, false)
}

// helpers

func isOrgAdmin(tx *gorm.DB, orgID, profileID uint) bool {
	var count int64
	tx.Table("judge_organization_admins").
		Where("organization_id = ? AND profile_id = ?", orgID, profileID).
		Count(&count)
	return count > 0
}

func parseInt(s string) int {
	val, _ := strconv.Atoi(s)
	return val
}
