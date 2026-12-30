// claoj/auth/access.go
package auth

import (
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// CurrentProfileID resolves the request user's judge_profile id.
func CurrentProfileID(c *gin.Context) (uint, bool) {
	userID, ok := c.Get("user_id")
	if !ok {
		return 0, false
	}
	if v, ok := c.Get("current_profile_id"); ok {
		return v.(uint), true
	}
	var profile models.Profile
	if err := db.DB.Select("id").Where("user_id = ?", userID.(uint)).First(&profile).Error; err != nil {
		return 0, false
	}
	c.Set("current_profile_id", profile.ID)
	return profile.ID, true
}

func profileInList(profiles []models.Profile, profileID uint) bool {
	for _, p := range profiles {
		if p.ID == profileID {
			return true
		}
	}
	return false
}

// problemEditorIDs mirrors Problem.editor_ids (OJ problem.py:374-381):
// authors ∪ curators ∪ suggester.
func isProblemEditor(problem *models.Problem, profileID uint) bool {
	if profileInList(problem.Authors, profileID) || profileInList(problem.Curators, profileID) {
		return true
	}
	return problem.SuggesterID != nil && *problem.SuggesterID == profileID
}

// CanEditProblem reports whether the viewer may edit the problem: by v1's rule, for an
// organization that may create problems (editsOrgProblem), or as a reviewer of
// suggestions while it is hidden. The suggester of a draft is not among them, see CanFillDraft: an editor also reads everyone's submissions and tickets.
// The problem must be loaded with Preload("Authors").Preload("Curators").
func CanEditProblem(c *gin.Context, problem *models.Problem) bool {
	if editsProblem(c, problem) || editsOrgProblem(c, problem) {
		return true
	}
	return reviewsProblem(c, problem)
}

// reviewsProblem: a reviewer of suggestions edits a suggested problem while it is hidden.
func reviewsProblem(c *gin.Context, problem *models.Problem) bool {
	if problem.IsPublic || problem.SuggesterID == nil || !HasPerm(c, PermManageSuggestions) {
		return false
	}
	if isDraft(models.SuggestProblem, problem.ID) {
		return true
	}
	// A problem suggested the old way has no draft row, and neither has one that was
	// published and then hidden. The latter is mostly hidden for a contest, which is
	// not a matter of suggestions.
	used, err := usedByContest(problem.ID)
	return err == nil && !used
}

func usedByContest(problemID uint) (bool, error) {
	var used []uint
	err := db.DB.Model(&models.ContestProblem{}).Where("problem_id = ?", problemID).Limit(1).Pluck("id", &used).Error
	return len(used) > 0, err
}

// fillsDraft reports whether the viewer suggested the problem and it is still a draft
// that no contest uses. They may take part in that contest, so from then on they
// neither edit nor see the problem, nor submit to it.
func fillsDraft(c *gin.Context, problem *models.Problem) (bool, error) {
	if problem.IsPublic || !ownsDraft(c, models.SuggestProblem, problem.ID) {
		return false, nil
	}
	used, err := usedByContest(problem.ID)
	return err == nil && !used, err
}

// CanFillDraft also lets in the suggester of an unpublished draft, for its statement
// and tests, until a contest uses it.
func CanFillDraft(c *gin.Context, problem *models.Problem) (bool, error) {
	if CanEditProblem(c, problem) {
		return true, nil
	}
	return fillsDraft(c, problem)
}

// editsProblem mirrors Problem.is_editable_by (OJ problem.py:229-238).
func editsProblem(c *gin.Context, problem *models.Problem) bool {
	access := GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return true
	}
	// v2 addition: a suggester manages their own suggestion (statement, test
	// data) while it is hidden, without edit_own_problem. Publishing still
	// needs change_public_visibility (AdminProblemUpdate).
	if !problem.IsPublic && problem.SuggesterID != nil && access.HasPerm("judge.suggest_new_problem") {
		if profileID, ok := CurrentProfileID(c); ok && *problem.SuggesterID == profileID {
			return true
		}
	}
	if !access.HasPerm("judge.edit_own_problem") {
		return false
	}
	if access.HasPerm("judge.edit_all_problem") {
		return true
	}
	if access.HasPerm("judge.edit_public_problem") && problem.IsPublic {
		return true
	}
	profileID, ok := CurrentProfileID(c)
	if !ok {
		return false
	}
	if isProblemEditor(problem, profileID) {
		return true
	}
	// Admins of an organization a private problem belongs to.
	if !problem.IsOrganizationPrivate {
		return false
	}
	var n int64
	db.DB.Table("judge_problem_organizations AS po").
		Joins("JOIN judge_organization_admins AS oa ON oa.organization_id = po.organization_id").
		Where("po.problem_id = ? AND oa.profile_id = ?", problem.ID, profileID).
		Count(&n)
	return n > 0
}

// CanViewProblem mirrors Problem.is_accessible_by (OJ problem.py:240-284). A
// public problem that is private to organizations is only visible to members of
// those organizations (or holders of see_organization_problem); hidden problems
// require see_private_problem, editability, or being a tester.
// Load with Preload("Authors").Preload("Curators").Preload("Testers").
func CanViewProblem(c *gin.Context, problem *models.Problem) bool {
	access := GetAccess(c)

	// Public problems are visible unless they are restricted to organizations.
	if problem.IsPublic {
		if !problem.IsOrganizationPrivate {
			return true
		}
		if access.HasPerm("judge.see_organization_problem") {
			return true
		}
		if profileID, ok := CurrentProfileID(c); ok && userInProblemOrg(problem.ID, profileID) {
			return true
		}
		// Not an organization member - editors, testers, or see_private_problem
		// below may still grant access.
	}

	if access.IsSuperuser && access.IsActive {
		return true
	}
	if access.HasPerm("judge.see_private_problem") {
		return true
	}
	if CanEditProblem(c, problem) {
		return true
	}
	if fills, err := fillsDraft(c, problem); err == nil && fills {
		return true
	}
	profileID, ok := CurrentProfileID(c)
	if !ok {
		return false
	}
	// v1 is_accessible_by: a private problem is open to the viewer while it is
	// part of the contest they are currently in.
	return profileInList(problem.Testers, profileID) || problemInCurrentContest(problem.ID, profileID)
}

// problemInCurrentContest: the profile's current participation is in a
// running contest that contains the problem.
// ponytail: checks contest end_time only, not per-user time-limit windows.
func problemInCurrentContest(problemID, profileID uint) bool {
	var count int64
	db.DB.Table("judge_profile AS p").
		Joins("JOIN judge_contestparticipation AS cp ON cp.id = p.current_contest_id").
		Joins("JOIN judge_contest AS ct ON ct.id = cp.contest_id").
		Joins("JOIN judge_contestproblem AS q ON q.contest_id = cp.contest_id").
		Where("p.id = ? AND q.problem_id = ? AND ct.end_time > ?", profileID, problemID, time.Now()).
		Count(&count)
	return count > 0
}

// InThisContest mirrors v1 contest.is_in_contest(user): the viewer's current
// participation (profile.current_contest) belongs to this contest.
func InThisContest(c *gin.Context, contestID uint) bool {
	profileID, ok := CurrentProfileID(c)
	if !ok {
		return false
	}
	var count int64
	db.DB.Table("judge_profile AS p").
		Joins("JOIN judge_contestparticipation AS cp ON cp.id = p.current_contest_id").
		Where("p.id = ? AND cp.contest_id = ?", profileID, contestID).
		Count(&count)
	return count > 0
}

// contestEditorIDs mirrors Contest.editor_ids: authors ∪ curators.
func isContestEditor(contest *models.Contest, profileID uint) bool {
	return profileInList(contest.Authors, profileID) || profileInList(contest.Curators, profileID)
}

// CanEditContest: v1's rule, or a contest of an organization (editsOrgContest).
// Load with Preload("Authors").Preload("Curators").
func CanEditContest(c *gin.Context, contest *models.Contest) bool {
	return editsContest(c, contest) || editsOrgContest(c, contest)
}

// editsContest mirrors Contest.is_editable_by (OJ contest.py:380-389).
func editsContest(c *gin.Context, contest *models.Contest) bool {
	access := GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return true
	}
	if access.HasPerm("judge.edit_all_contest") {
		return true
	}
	if !access.HasPerm("judge.edit_own_contest") {
		return false
	}
	profileID, ok := CurrentProfileID(c)
	return ok && isContestEditor(contest, profileID)
}

// CanViewContest mirrors Contest.access_check (OJ contest.py:321-370). It fully
// enforces organization-private and private-contestant restrictions: a merely
// visible contest is NOT automatically viewable if it is limited to an
// organization or a private contestant list. Membership is resolved from the
// database by contest id, so the caller only needs the contest's id and its
// is_visible / is_organization_private / is_private flags populated (a plain
// row load is enough - no association preloads required).
func CanViewContest(c *gin.Context, contest *models.Contest) bool {
	access := GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return true
	}
	if access.HasPerm("judge.see_private_contest") || access.HasPerm("judge.edit_all_contest") {
		return true
	}

	profileID, authed := CurrentProfileID(c)

	// Authors, curators and testers may always view their contest, even while
	// it is hidden (the editor/tester short-circuits in access_check).
	if authed && (contestHasMember(contest.ID, "judge_contest_authors", profileID) ||
		contestHasMember(contest.ID, "judge_contest_curators", profileID) ||
		contestHasMember(contest.ID, "judge_contest_testers", profileID)) {
		return true
	}

	// Everyone else needs the contest to be publicly visible first.
	if !contest.IsVisible {
		return false
	}

	// A visible contest with no privacy restrictions is open to all.
	if !contest.IsOrganizationPrivate && !contest.IsPrivate {
		return true
	}
	// v1 access_check: the per-contest scoreboard viewers may open it.
	if authed && contestHasMember(contest.ID, "judge_contest_view_contest_scoreboard", profileID) {
		return true
	}

	// Restricted contests require an authenticated member of every restriction
	// that applies (organization membership and/or the private-contestant list).
	if !authed {
		return false
	}
	if contest.IsOrganizationPrivate && !userInContestOrg(contest.ID, profileID) {
		return false
	}
	if contest.IsPrivate && !contestHasMember(contest.ID, "judge_contest_private_contestants", profileID) {
		return false
	}
	return true
}

// CanViewSolution mirrors Solution.is_accessible_by (OJ problem.py:630-637).
func CanViewSolution(c *gin.Context, solution *models.Solution, problem *models.Problem) bool {
	if solution.IsPublic && solution.PublishOn != nil && solution.PublishOn.Before(time.Now()) {
		return true
	}
	if HasPerm(c, "judge.see_private_solution") {
		return true
	}
	return CanEditProblem(c, problem)
}

// CanRejudge mirrors Problem.is_rejudgeable_by (OJ problem.py:286-287).
func CanRejudge(c *gin.Context, problem *models.Problem) bool {
	access := GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return true
	}
	return access.HasPerm("judge.rejudge_submission") && CanEditProblem(c, problem)
}

// userIsOrgAdmin reports whether profileID is an administrator of the
// organization (membership in judge_organization_admins). joinTable columns
// are the Django defaults for Organization.admins.
func userIsOrgAdmin(orgID, profileID uint) bool {
	var count int64
	db.DB.Table("judge_organization_admins").
		Where("organization_id = ? AND profile_id = ?", orgID, profileID).
		Count(&count)
	return count > 0
}

// CanEditOrganization mirrors DMOJ organization-edit authority
// (OJ/judge/models/profile.py:81 + org mixins): superuser, OR
// judge.edit_all_organization, OR the judge.organization_admin bypass, OR being
// an administrator of this specific organization.
func CanEditOrganization(c *gin.Context, orgID uint) bool {
	if EditsAllOrganizations(c) {
		return true
	}
	profileID, ok := CurrentProfileID(c)
	return ok && userIsOrgAdmin(orgID, profileID)
}

// EditsAllOrganizations is the part of CanEditOrganization for site staff.
func EditsAllOrganizations(c *gin.Context) bool {
	access := GetAccess(c)
	return access.IsSuperuser && access.IsActive || access.HasPerm("judge.edit_all_organization") || access.HasPerm("judge.organization_admin")
}
