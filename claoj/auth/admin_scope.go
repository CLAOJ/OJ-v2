package auth

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Admin list scoping, mirroring v1's ModelAdmin.get_queryset: staff see only
// the rows they may edit unless they hold the matching edit_all_* permission.
// col is the column holding the problem / contest / organization id.

// ScopeEditableProblems mirrors Problem.get_editable_problems: everything with
// edit_all_problem; otherwise problems the user authors or curates, plus public
// problems with edit_public_problem.
func ScopeEditableProblems(c *gin.Context, q *gorm.DB, col string) *gorm.DB {
	if HasPerm(c, "judge.edit_all_problem") {
		return q
	}
	pid, ok := CurrentProfileID(c)
	if !ok {
		return q.Where("1 = 0")
	}
	cond := col + " IN (SELECT problem_id FROM judge_problem_authors WHERE profile_id = ?" +
		" UNION SELECT problem_id FROM judge_problem_curators WHERE profile_id = ?"
	if HasPerm(c, "judge.edit_public_problem") {
		cond += " UNION SELECT id FROM judge_problem WHERE is_public = 1"
	}
	return q.Where(cond+")", pid, pid)
}

// ScopeEditableContests mirrors ContestAdmin.get_queryset.
func ScopeEditableContests(c *gin.Context, q *gorm.DB, col string) *gorm.DB {
	if HasPerm(c, "judge.edit_all_contest") {
		return q
	}
	pid, ok := CurrentProfileID(c)
	if !ok {
		return q.Where("1 = 0")
	}
	return q.Where(col+" IN (SELECT contest_id FROM judge_contest_authors WHERE profile_id = ?"+
		" UNION SELECT contest_id FROM judge_contest_curators WHERE profile_id = ?)", pid, pid)
}

// ScopeAdminOrganizations mirrors OrganizationAdmin.get_queryset: orgs the
// user administers unless edit_all_organization.
func ScopeAdminOrganizations(c *gin.Context, q *gorm.DB, col string) *gorm.DB {
	if HasPerm(c, "judge.edit_all_organization") {
		return q
	}
	pid, ok := CurrentProfileID(c)
	if !ok {
		return q.Where("1 = 0")
	}
	return q.Where(col+" IN (SELECT organization_id FROM judge_organization_admins WHERE profile_id = ?)", pid)
}

// ScopeAdminClasses mirrors ClassAdmin.get_queryset: classes the user
// administers directly or through their organization.
func ScopeAdminClasses(c *gin.Context, q *gorm.DB, idCol, orgCol string) *gorm.DB {
	if HasPerm(c, "judge.edit_all_organization") {
		return q
	}
	pid, ok := CurrentProfileID(c)
	if !ok {
		return q.Where("1 = 0")
	}
	return q.Where("("+idCol+" IN (SELECT class_id FROM judge_class_admins WHERE profile_id = ?) OR "+
		orgCol+" IN (SELECT organization_id FROM judge_organization_admins WHERE profile_id = ?))", pid, pid)
}

// InScope reports whether the row with this id survives the scope: detail
// endpoints use it to 404 rows hidden from the list.
func InScope(base *gorm.DB, scoped func(*gorm.DB) *gorm.DB, idCol string, id any) bool {
	var n int64
	scoped(base.Where(idCol+" = ?", id)).Count(&n)
	return n > 0
}

// ScopeAdminSubmissions mirrors SubmissionAdmin.get_queryset: submissions to
// problems the user authors or curates, unless edit_all_problem (or
// view_all_submission, which already opens every source on the site).
func ScopeAdminSubmissions(c *gin.Context, q *gorm.DB, problemCol string) *gorm.DB {
	if HasPerm(c, "judge.edit_all_problem") || HasPerm(c, "judge.view_all_submission") {
		return q
	}
	pid, ok := CurrentProfileID(c)
	if !ok {
		return q.Where("1 = 0")
	}
	return q.Where(problemCol+" IN (SELECT problem_id FROM judge_problem_authors WHERE profile_id = ?"+
		" UNION SELECT problem_id FROM judge_problem_curators WHERE profile_id = ?)", pid, pid)
}
