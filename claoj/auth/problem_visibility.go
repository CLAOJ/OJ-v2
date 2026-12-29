// claoj/auth/problem_visibility.go
package auth

import (
	"github.com/CLAOJ/claoj/db"
	"github.com/gin-gonic/gin"
)

// VisibleProblemFilter returns a parenthesized SQL boolean expression (and its
// bind arguments) restricting judge_problem rows to those the request user is
// allowed to see. It mirrors Problem.get_visible_problems
// (OJ/judge/models/problem.py:309-348).
//
// The surrounding query must expose the problem table as "judge_problem".
// Use VisibleProblemFilterFor when it is aliased. The result is parenthesized,
// so it is safe to AND with other conditions.
func VisibleProblemFilter(c *gin.Context) (string, []any) {
	return VisibleProblemFilterFor(c, "judge_problem")
}

// VisibleProblemFilterFor is VisibleProblemFilter with an explicit name for the
// judge_problem table/alias used by the surrounding query (e.g. "pr" when the
// query does JOIN judge_problem pr ...).
func VisibleProblemFilterFor(c *gin.Context, t string) (string, []any) {
	access := GetAccess(c)
	// v1 only honours the edit_* problem perms on top of edit_own_problem.
	editOwn := access.HasPerm("judge.edit_own_problem")
	// Users who may see every problem, including non-public ones.
	if (access.IsSuperuser && access.IsActive) ||
		access.HasPerm("judge.see_private_problem") ||
		(editOwn && access.HasPerm("judge.edit_all_problem")) {
		return "(1 = 1)", nil
	}

	authorCuratorTester := "EXISTS (SELECT 1 FROM judge_problem_authors a WHERE a.problem_id = " + t + ".id AND a.profile_id = ?) " +
		"OR EXISTS (SELECT 1 FROM judge_problem_curators cu WHERE cu.problem_id = " + t + ".id AND cu.profile_id = ?) " +
		"OR EXISTS (SELECT 1 FROM judge_problem_testers te WHERE te.problem_id = " + t + ".id AND te.profile_id = ?) "

	profileID, ok := CurrentProfileID(c)
	if !ok {
		// Anonymous users only see fully public problems.
		return "(" + t + ".is_public = ? AND " + t + ".is_organization_private = ?)",
			[]any{true, false}
	}

	// Users who may see all organization-private problems (or edit public ones)
	// are not constrained by organization membership; everyone else must be a
	// member of one of an organization-private problem's organizations.
	var publicPart string
	args := []any{}
	if access.HasPerm("judge.see_organization_problem") || (editOwn && access.HasPerm("judge.edit_public_problem")) {
		publicPart = t + ".is_public = ?"
		args = append(args, true)
	} else {
		orgMember := "EXISTS (SELECT 1 FROM judge_problem_organizations po " +
			"JOIN judge_profile_organizations pu ON pu.organization_id = po.organization_id " +
			"WHERE po.problem_id = " + t + ".id AND pu.profile_id = ?)"
		publicPart = t + ".is_public = ? AND (" +
			t + ".is_organization_private = ? OR (" + t + ".is_organization_private = ? AND " + orgMember + "))"
		args = append(args, true, false, true, profileID)
	}

	// Problem editors see every organization-private problem (public or not)
	// of the organizations they administer.
	if editOwn {
		publicPart = "(" + publicPart + ") OR (" + t + ".is_organization_private = ? AND EXISTS (" +
			"SELECT 1 FROM judge_problem_organizations po JOIN judge_organization_admins oa " +
			"ON oa.organization_id = po.organization_id WHERE po.problem_id = " + t + ".id AND oa.profile_id = ?))"
		args = append(args, true, profileID)
	}

	// Authors, curators, and testers always see their own problems (even hidden).
	// So do suggesters with their drafts until a contest uses them (fillsDraft), and
	// reviewers with what was suggested (CanEditProblem).
	// Both forms keep MariaDB from reading all of judge_contestproblem first.
	drafts := "OR EXISTS (SELECT 1 FROM suggestion_draft sd LEFT JOIN judge_contestproblem dcp ON dcp.problem_id = sd.object_id " +
		"WHERE sd.kind = 'problem' AND sd.object_id = " + t + ".id AND sd.author_id = ? AND dcp.problem_id IS NULL)"
	args = append(args, profileID, profileID, profileID, profileID)
	if access.HasPerm(PermManageSuggestions) {
		drafts += " OR (" + t + ".is_public = 0 AND " + t + ".suggester_id IS NOT NULL AND (" +
			"EXISTS (SELECT 1 FROM suggestion_draft rd WHERE rd.kind = 'problem' AND rd.object_id = " + t + ".id) OR " +
			"(SELECT COUNT(*) FROM judge_contestproblem rcp WHERE rcp.problem_id = " + t + ".id) = 0))"
	}
	expr := "((" + publicPart + ") OR " + authorCuratorTester + drafts + ")"
	return expr, args
}

// userInProblemOrg reports whether the profile belongs to any organization the
// problem is private to (judge_problem_organizations ∩ the user's
// judge_profile_organizations).
func userInProblemOrg(problemID, profileID uint) bool {
	var count int64
	db.DB.Table("judge_problem_organizations AS po").
		Joins("JOIN judge_profile_organizations AS pu ON pu.organization_id = po.organization_id").
		Where("po.problem_id = ? AND pu.profile_id = ?", problemID, profileID).
		Count(&count)
	return count > 0
}
