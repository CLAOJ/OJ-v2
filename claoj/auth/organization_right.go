package auth

import (
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// orgOnlyKey is set on a request that may edit a problem or contest only as an
// administrator or deputy of the organization it is private to.
const orgOnlyKey = "organization_only"

// OrganizationOnly reports whether RequireContestEdit or RequireProblemEdit let the
// request in only as an administrator of the organization. Such a person does not
// take the problem or contest out of it, nor set what the judges run without a sandbox.
func OrganizationOnly(c *gin.Context) bool { return c.GetBool(orgOnlyKey) }

// editsOrgContest: every organization may hold contests of its own, so its
// administrators and deputies edit those they wrote or curate. One that staff made rated is
// theirs no longer: its times, problems and points decide ratings.
func editsOrgContest(c *gin.Context, contest *models.Contest) bool {
	if !contest.IsOrganizationPrivate || contest.IsRated || !GetAccess(c).IsActive {
		return false
	}
	profileID, ok := CurrentProfileID(c)
	if !ok || !isContestEditor(contest, profileID) {
		return false
	}
	var n int64
	err := db.DB.Table("judge_contest_organizations co").
		Where("co.contest_id = ? AND co.organization_id IN ("+models.OrganizationStaffSQL+")", contest.ID, profileID, profileID).Count(&n).Error
	return err == nil && n > 0
}

// CanAnswerClarifications: the contest's editors, and the administrators of an
// organization that it is private to.
func CanAnswerClarifications(c *gin.Context, contest *models.Contest) bool {
	if CanEditContest(c, contest) {
		return true
	}
	profileID, ok := CurrentProfileID(c)
	if !ok || !contest.IsOrganizationPrivate || !GetAccess(c).IsActive || !CanViewContest(c, contest) {
		return false
	}
	var n int64
	err := db.DB.Table("judge_contest_organizations co").
		Joins("JOIN judge_organization_admins oa ON oa.organization_id = co.organization_id").
		Where("co.contest_id = ? AND oa.profile_id = ?", contest.ID, profileID).Count(&n).Error
	return err == nil && n > 0
}

// editsOrgProblem: the same for problems, while the organization has the right to
// create them.
func editsOrgProblem(c *gin.Context, problem *models.Problem) bool {
	if !problem.IsOrganizationPrivate || !GetAccess(c).IsActive {
		return false
	}
	profileID, ok := CurrentProfileID(c)
	if !ok || !(profileInList(problem.Authors, profileID) || profileInList(problem.Curators, profileID)) {
		return false
	}
	var n int64
	err := db.DB.Table("judge_problem_organizations po").
		Joins("JOIN judge_organization_admins oa ON oa.organization_id = po.organization_id").
		Joins("JOIN organization_right r ON r.organization_id = po.organization_id").
		Where("po.problem_id = ? AND oa.profile_id = ?", problem.ID, profileID).Count(&n).Error
	return err == nil && n > 0
}
