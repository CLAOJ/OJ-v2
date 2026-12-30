// claoj/auth/contest_visibility.go
package auth

import (
	"time"

	"github.com/CLAOJ/claoj/contest_format"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// VisibleContestFilter returns a parenthesized SQL boolean expression (and its
// bind arguments) restricting judge_contest rows to those the request user is
// allowed to see. It mirrors Contest.get_visible_contests
// (OJ/judge/models/contest.py:391-417).
//
// The surrounding query must expose the contest table as "judge_contest"
// (e.g. db.DB.Model(&models.Contest{}) or "... FROM judge_contest ..."). When
// the contest table is aliased, use VisibleContestFilterFor instead. The result
// is wrapped in parentheses, so it is safe to AND with other conditions.
func VisibleContestFilter(c *gin.Context) (string, []any) {
	return VisibleContestFilterFor(c, "judge_contest")
}

// VisibleContestFilterFor is VisibleContestFilter with an explicit name for the
// judge_contest table/alias used by the surrounding query (e.g. "jc" when the
// query does JOIN judge_contest jc ...). Column references and the correlated
// subqueries are qualified with t, so t must match the table/alias in scope.
func VisibleContestFilterFor(c *gin.Context, t string) (string, []any) {
	access := GetAccess(c)
	if (access.IsSuperuser && access.IsActive) ||
		access.HasPerm("judge.see_private_contest") ||
		access.HasPerm("judge.edit_all_contest") {
		return "(1 = 1)", nil
	}

	// Correlated EXISTS fragments, each referencing the outer contest row by
	// t.id and binding a single judge_profile id argument.
	orgMember := "EXISTS (SELECT 1 FROM judge_contest_organizations co " +
		"JOIN judge_profile_organizations po ON po.organization_id = co.organization_id " +
		"WHERE co.contest_id = " + t + ".id AND po.profile_id = ?)"
	privateContestant := "EXISTS (SELECT 1 FROM judge_contest_private_contestants pc " +
		"WHERE pc.contest_id = " + t + ".id AND pc.profile_id = ?)"
	editorOrTester := "EXISTS (SELECT 1 FROM judge_contest_authors a WHERE a.contest_id = " + t + ".id AND a.profile_id = ?) " +
		"OR EXISTS (SELECT 1 FROM judge_contest_curators cu WHERE cu.contest_id = " + t + ".id AND cu.profile_id = ?) " +
		"OR EXISTS (SELECT 1 FROM judge_contest_testers te WHERE te.contest_id = " + t + ".id AND te.profile_id = ?)"

	profileID, ok := CurrentProfileID(c)
	if !ok {
		// Anonymous users only see visible, fully public contests.
		return "(" + t + ".is_visible = ? AND " + t + ".is_organization_private = ? AND " + t + ".is_private = ?)",
			[]any{true, false, false}
	}

	// Authenticated, non-privileged user: mirror the Q(...) disjunction of
	// get_visible_contests. A visible contest is shown when it is fully public,
	// or the user satisfies the private / organization membership it requires;
	// additionally, authors/curators/testers always see their own contests
	// (even while hidden).
	expr := "(" +
		"(" + t + ".is_visible = ? AND (" +
		"EXISTS (SELECT 1 FROM judge_contest_view_contest_scoreboard vs WHERE vs.contest_id = " + t + ".id AND vs.profile_id = ?) " +
		"OR (" + t + ".is_organization_private = ? AND " + t + ".is_private = ?) " +
		"OR (" + t + ".is_organization_private = ? AND " + t + ".is_private = ? AND " + privateContestant + ") " +
		"OR (" + t + ".is_organization_private = ? AND " + t + ".is_private = ? AND " + orgMember + ") " +
		"OR (" + t + ".is_organization_private = ? AND " + t + ".is_private = ? AND " + orgMember + " AND " + privateContestant + ")" +
		")) " +
		"OR " + editorOrTester +
		")"

	args := []any{
		true,         // is_visible
		profileID,    // per-contest scoreboard viewer
		false, false, // fully public
		false, true, profileID, // private only (+ private contestant)
		true, false, profileID, // organization private only (+ org member)
		true, true, profileID, profileID, // both (+ org member, + private contestant)
		profileID, profileID, profileID, // author / curator / tester
	}
	return expr, args
}

// ListedContestFilterFor is VisibleContestFilterFor for lists that show contests
// to someone who did not ask for a certain one: it leaves out unlisted contests
// unless the viewer has joined or registered for them, or runs them. t is the
// name of judge_contest in the query.
func ListedContestFilterFor(c *gin.Context, t string) (string, []any) {
	visExpr, args := VisibleContestFilterFor(c, t)
	if args == nil { // sees every contest
		return visExpr, nil
	}
	listed := "NOT " + models.ContestUnlistedSQL(t)
	if profileID, ok := CurrentProfileID(c); ok {
		for _, table := range []string{"judge_contest_authors", "judge_contest_curators", "judge_contest_testers", "contest_registration"} {
			listed += " OR EXISTS (SELECT 1 FROM " + table + " um WHERE um.contest_id = " + t + ".id AND um.profile_id = ?)"
			args = append(args, profileID)
		}
		listed += " OR EXISTS (SELECT 1 FROM judge_contestparticipation up WHERE up.contest_id = " + t + ".id AND up.user_id = ?)"
		args = append(args, profileID)
	}
	return "(" + visExpr + " AND (" + listed + "))", args
}

// contestHasMember reports whether profileID appears in one of a contest's
// profile join tables (judge_contest_authors / _curators / _testers /
// _private_contestants). joinTable must be a trusted constant, never user input.
func contestHasMember(contestID uint, joinTable string, profileID uint) bool {
	var count int64
	db.DB.Table(joinTable).
		Where("contest_id = ? AND profile_id = ?", contestID, profileID).
		Count(&count)
	return count > 0
}

// userInContestOrg reports whether the profile belongs to any organization the
// contest is private to (judge_contest_organizations ∩ the user's
// judge_profile_organizations).
func userInContestOrg(contestID, profileID uint) bool {
	var count int64
	db.DB.Table("judge_contest_organizations AS co").
		Joins("JOIN judge_profile_organizations AS po ON po.organization_id = co.organization_id").
		Where("co.contest_id = ? AND po.profile_id = ?", contestID, profileID).
		Count(&count)
	return count > 0
}

// Contest scoreboard_visibility values (judge/models/contest.py:63-66).
const (
	scoreboardAfterContest       = "C"
	scoreboardAfterParticipation = "P"
)

// CanSeeContestScoreboard mirrors Contest.can_see_full_scoreboard
// (OJ/judge/models/contest.py:245-274). The full scoreboard is public once the
// contest has started unless scoreboard_visibility hides it for the duration:
//
//	V – always visible once started
//	C – hidden until the contest ends
//	P – hidden until the viewer's own live participation has ended (per-user
//	    window for time-limited contests, otherwise the contest end)
//
// Superusers, holders of see_private_contest / edit_all_contest, contest
// authors/curators and the per-contest scoreboard viewers always see it.
// When this reports false, callers show at most the viewer's own row (v1
// ContestRanking.get_ranking_list); never anyone else's.
func CanSeeContestScoreboard(c *gin.Context, contest *models.Contest) bool {
	now := time.Now()
	if !now.Before(contest.StartTime) {
		hiddenForDuration := contest.ScoreboardVisibility == scoreboardAfterContest ||
			contest.ScoreboardVisibility == scoreboardAfterParticipation
		if !hiddenForDuration || !now.Before(contest.EndTime) {
			return true
		}
	}

	access := GetAccess(c)
	if access.IsSuperuser && access.IsActive {
		return true
	}
	if access.HasPerm("judge.see_private_contest") || access.HasPerm("judge.edit_all_contest") {
		return true
	}

	profileID, ok := CurrentProfileID(c)
	if !ok {
		return false
	}
	if contestHasMember(contest.ID, "judge_contest_authors", profileID) ||
		contestHasMember(contest.ID, "judge_contest_curators", profileID) ||
		contestHasMember(contest.ID, "judge_contest_view_contest_scoreboard", profileID) {
		return true
	}
	return contest.ScoreboardVisibility == scoreboardAfterParticipation && hasEndedLiveParticipation(contest, profileID, now)
}

// hasEndedLiveParticipation mirrors Contest.has_completed_contest: a live
// (virtual = 0) participation whose ContestParticipation.end_time has passed -
// real_start + time_limit for time-limited contests, otherwise contest end.
func hasEndedLiveParticipation(contest *models.Contest, profileID uint, now time.Time) bool {
	var participations []models.ContestParticipation
	if err := db.DB.
		Where("contest_id = ? AND user_id = ? AND virtual = 0", contest.ID, profileID).
		Find(&participations).Error; err != nil {
		return false
	}
	for i := range participations {
		if ParticipationEnd(contest, &participations[i]).Before(now) {
			return true
		}
	}
	return false
}

// ParticipationEnd is when the time of a participation is over.
func ParticipationEnd(contest *models.Contest, p *models.ContestParticipation) time.Time {
	return contest_format.ParticipationEnd(contest, p)
}

// CurrentLiveContest is v1's request.profile.current_contest after
// Profile.update_contest: the contest of the viewer's current participation,
// only while that participation is still running and the contest is still
// accessible to them. v2 never clears current_contest when a contest ends, so
// the pointer alone is not enough. The contest comes back with Authors and
// Curators preloaded.
func CurrentLiveContest(c *gin.Context) (*models.Contest, bool) {
	contest, _, ok := CurrentLiveParticipation(c)
	return contest, ok
}

// CurrentLiveParticipation is CurrentLiveContest plus the participation row.
func CurrentLiveParticipation(c *gin.Context) (*models.Contest, *models.ContestParticipation, bool) {
	profileID, ok := CurrentProfileID(c)
	if !ok {
		return nil, nil, false
	}
	var profile models.Profile
	if db.DB.Select("current_contest_id").First(&profile, profileID).Error != nil || profile.CurrentContestID == nil {
		return nil, nil, false
	}
	var part models.ContestParticipation
	if db.DB.First(&part, *profile.CurrentContestID).Error != nil || part.UserID != profileID {
		return nil, nil, false
	}
	var contest models.Contest
	if db.DB.Preload("Authors").Preload("Curators").First(&contest, part.ContestID).Error != nil {
		return nil, nil, false
	}
	now := time.Now()
	if now.Before(part.RealStart) || !now.Before(ParticipationEnd(&contest, &part)) ||
		!CanViewContest(c, &contest) {
		return nil, nil, false
	}
	return &contest, &part, true
}

// CanSeeContestProblems is v1 contest.html's gate for a contest's problem
// list, clarifications and announcements: everyone once the contest has
// ended, otherwise only contest editors, testers and viewers currently in
// the contest. Load the contest with Preload("Authors").Preload("Curators").
func CanSeeContestProblems(c *gin.Context, ct *models.Contest) bool {
	if time.Now().After(ct.EndTime) || CanEditContest(c, ct) || InThisContest(c, ct.ID) {
		return true
	}
	return IsContestTester(c, ct)
}

// IsContestTester reports whether the viewer is one of the contest's testers.
func IsContestTester(c *gin.Context, ct *models.Contest) bool {
	profileID, ok := CurrentProfileID(c)
	return ok && contestHasMember(ct.ID, "judge_contest_testers", profileID)
}

// ContestSubmissionFilter is v1 SubmissionsListBase._get_queryset's contest
// rule for submission lists not scoped to one contest, as a parenthesized SQL
// expression over judge_submission. It keeps the viewer's own submissions,
// submissions outside any contest, and submissions of contests whose
// submissions they may see: contest editors, testers with
// tester_see_submissions, the per-contest submission viewers, and everyone once
// the contest has ended. Unlike v1, a running contest with an always-visible
// scoreboard only shows peer rows to viewers currently in it, so guests and
// non-participants cannot read its hidden problem list off the rows.
// see_private_contest holders (and superusers) see everything.
func ContestSubmissionFilter(c *gin.Context) (string, []any) {
	if HasPerm(c, "judge.see_private_contest") {
		return "(1 = 1)", nil
	}
	profileID, _ := CurrentProfileID(c) // 0 for guests matches no profile
	now := time.Now()
	// Ended and running contests open their submissions only to viewers who
	// may see the contest itself: hidden, private and organization-private
	// contests stay closed to everyone but their editors, testers and viewers.
	visExpr, visArgs := VisibleContestFilterFor(c, "c")
	args := []any{profileID, profileID, profileID, true, profileID, profileID}
	args = append(args, visArgs...)
	args = append(args, now, "V", "C", "P", "V", profileID)
	return "(judge_submission.user_id = ?" +
			" OR judge_submission.contest_object_id IS NULL" +
			" OR judge_submission.contest_object_id IN (SELECT c.id FROM judge_contest c WHERE" +
			" EXISTS (SELECT 1 FROM judge_contest_authors a WHERE a.contest_id = c.id AND a.profile_id = ?)" +
			" OR EXISTS (SELECT 1 FROM judge_contest_curators cu WHERE cu.contest_id = c.id AND cu.profile_id = ?)" +
			" OR (c.tester_see_submissions = ? AND EXISTS (SELECT 1 FROM judge_contest_testers te WHERE te.contest_id = c.id AND te.profile_id = ?))" +
			" OR EXISTS (SELECT 1 FROM judge_contest_view_contest_submissions vcs WHERE vcs.contest_id = c.id AND vcs.profile_id = ?)" +
			" OR (" + visExpr + " AND ((c.end_time < ? AND c.scoreboard_visibility IN (?, ?, ?))" +
			" OR (c.scoreboard_visibility = ? AND EXISTS (SELECT 1 FROM judge_profile p" +
			" JOIN judge_contestparticipation cp ON cp.id = p.current_contest_id" +
			" WHERE p.id = ? AND cp.contest_id = c.id))))))",
		args
}
