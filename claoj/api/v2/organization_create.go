package v2

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// ============================================================
// ORGANIZATION-SCOPED CONTENT CREATION
//
// v1 ProblemCreateOrganization, ContestCreateOrganization and
// BlogPostCreateOrganization: the create permission plus organization-admin
// membership (v1 CustomAdminOrganizationMixin, 403 otherwise), with the
// organization forced onto the new object. These are NOT staff routes; the
// staff-only /admin/* create handlers keep their own gates.
// ============================================================

// orgCreateAccess applies the v1 gate: the create permission, and either
// administration of this organization or the matching edit-all bypass. granted says
// that the organization's administrators need no permission; limited is true for who
// comes in by that alone. deputies says that a deputy may do what an administrator
// may. It writes the 403 itself.
func orgCreateAccess(c *gin.Context, org models.Organization, perm, editAllPerm string, granted, deputies bool) (profile models.Profile, limited, ok bool) {
	_, found, ok := resolveUserProfile(c)
	if !ok {
		return models.Profile{}, false, false
	}
	role, err := models.OrganizationRoleOf(db.DB, org.ID, found.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return models.Profile{}, false, false
	}
	admin, holds := role == models.OrgRoleAdmin || deputies && role == models.OrgRoleDeputy, auth.HasPerm(c, perm)
	switch {
	case holds && (admin || auth.HasPerm(c, editAllPerm)):
		return *found, false, true
	case admin && granted:
		return *found, true, true
	case holds:
		c.JSON(http.StatusForbidden, apiUserError("access denied: not an organization administrator"))
	default:
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to create this in an organization"))
	}
	return models.Profile{}, false, false
}

// organizationPrefix starts the codes and keys that an organization's administrators
// choose, as in v1: the letters of its slug. They are cut, as a code has 28
// characters at most and needs some of its own.
func organizationPrefix(slug string) string {
	letters := strings.Map(func(r rune) rune {
		if r < 'a' || r > 'z' {
			return -1
		}
		return r
	}, strings.ToLower(slug))
	return letters[:min(len(letters), 16)] + "_"
}

var organizationCodeRe = regexp.MustCompile(`^[a-z]*_[A-Za-z0-9_]+$`)

// checkOrganizationCode refuses a new problem code or contest key without the prefix
// of one of the organizations: the names are shared by the whole site.
func checkOrganizationCode(c *gin.Context, field, code string, slugs ...string) bool {
	for _, slug := range slugs {
		if strings.HasPrefix(code, organizationPrefix(slug)) && len(code) <= models.MaxPageCode && organizationCodeRe.MatchString(code) {
			return true
		}
	}
	prefix := ""
	if len(slugs) > 0 {
		prefix = organizationPrefix(slugs[0])
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"error": fmt.Sprintf("it has to start with %q, followed by letters, digits or _, and be at most %d characters", prefix, models.MaxPageCode),
		"code":  "code_prefix", "prefix": prefix, "field": field,
	})
	return false
}

// organizationSlugs are those of the organizations that a problem or contest is
// private to.
func organizationSlugs(table, column string, id uint) (slugs []string, err error) {
	err = db.DB.Model(&models.Organization{}).
		Joins("JOIN "+table+" o ON o.organization_id = judge_organization.id").
		Where("o."+column+" = ?", id).Pluck("judge_organization.slug", &slugs).Error
	return slugs, err
}

// checkOrganizationRename is checkOrganizationCode for a changed code or key.
func checkOrganizationRename(c *gin.Context, old string, code *string, table, column string, id uint) bool {
	if code == nil || *code == old {
		return true
	}
	slugs, err := organizationSlugs(table, column, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return false
	}
	field := "code"
	if column == "contest_id" {
		field = "key"
	}
	return checkOrganizationCode(c, field, *code, slugs...)
}

// organizationRights is what the viewer may create in the organization.
type organizationRights struct {
	Problems bool `json:"problems"`
	Contests bool `json:"contests"`
}

func viewerOrganizationRights(c *gin.Context, orgID uint, role string) (organizationRights, error) {
	admin := role == models.OrgRoleAdmin
	may := func(perm, editAll string) bool {
		return auth.HasPerm(c, perm) && (admin || auth.HasPerm(c, editAll))
	}
	r := organizationRights{
		Problems: may("judge.create_organization_problem", "judge.edit_all_problem"),
		Contests: models.RunsOrganization(role) || may("judge.create_private_contest", "judge.edit_all_contest"),
	}
	if admin && !r.Problems {
		var err error
		if r.Problems, err = models.OrganizationMayCreateProblems(db.DB, orgID); err != nil {
			return r, err
		}
	}
	return r, nil
}

// orgContestProblems refuses problems that an administrator without site permissions
// may not put into a contest of the organizations: only public ones, and those
// private to the organizations that are visible to the members or their own.
// Otherwise a contest would open any hidden problem to them.
func orgContestProblems(c *gin.Context, orgIDs, ids []uint) bool {
	if len(ids) == 0 {
		return true
	}
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	var n int64
	err := db.DB.Model(&models.Problem{}).Where("id IN ?", ids).
		Where(db.DB.Where("is_public = ? AND is_organization_private = ?", true, false).
			Or(db.DB.Where("is_organization_private = ? AND EXISTS (SELECT 1 FROM judge_problem_organizations o WHERE o.problem_id = judge_problem.id AND o.organization_id IN ?)", true, orgIDs).
				Where(db.DB.Where("is_public = ?", true).Or(visSQL, visArgs...)))).
		Count(&n).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return false
	}
	if n != int64(len(ids)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "a contest of an organization may only have public problems and problems of the organization", "code": "problem_not_allowed"})
		return false
	}
	return true
}

// withProfileID appends id when the list does not already contain it.
func withProfileID(ids []uint, id uint) []uint {
	for _, existing := range ids {
		if existing == id {
			return ids
		}
	}
	return append(ids, id)
}

// OrganizationProblemCreate - POST /api/v2/organization/:id/problems
func OrganizationProblemCreate(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	granted, err := models.OrganizationMayCreateProblems(db.DB, org.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	profile, limited, ok := orgCreateAccess(c, org, "judge.create_organization_problem", "judge.edit_all_problem", granted, false)
	if !ok {
		return
	}
	var input adminProblemCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if limited {
		if !limitsWithin(c, input.TimeLimit, input.MemoryLimit, 0, 0) {
			return
		}
		input.IsManuallyManaged, input.IsFullMarkup, input.PdfURL, input.SuggesterID = false, false, "", nil
	}
	if limited && !checkOrganizationCode(c, "code", input.Code, org.Slug) {
		return
	}
	createProblemFromInput(c, input, &org, profile.ID)
}

// OrganizationContestCreate - POST /api/v2/organization/:id/contests
func OrganizationContestCreate(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	profile, limited, ok := orgCreateAccess(c, org, "judge.create_private_contest", "judge.edit_all_contest", true, true)
	if !ok {
		return
	}
	var input adminContestCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if limited {
		if !checkOrganizationCode(c, "key", input.Key, org.Slug) {
			return
		}
		ids := input.ProblemIDs
		for _, p := range input.Problems {
			ids = append(ids, p.ProblemID)
		}
		if !orgContestProblems(c, []uint{org.ID}, ids) {
			return
		}
	}
	// Ratings are the site's. Who may rate does so in the admin area.
	input.IsRated, input.RateAll = false, false
	createContestFromInput(c, input, &org, profile.ID)
}

// OrganizationBlogPostCreate - POST /api/v2/organization/:id/blog-posts
func OrganizationBlogPostCreate(c *gin.Context) {
	org, ok := loadOrganization(c)
	if !ok {
		return
	}
	_, profile, ok := resolveUserProfile(c)
	if !ok || !checkMayPost(c, org.ID, profile.ID) {
		return
	}
	var req AdminBlogPostCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if !auth.HasPerm(c, "judge.edit_all_post") {
		req.AuthorIDs = nil // nobody writes in the name of others
		req.Sticky = req.Sticky && runsOrg(org.ID, profile.ID)
	}
	createBlogPostFromInput(c, req, profile.ID, &org)
}
