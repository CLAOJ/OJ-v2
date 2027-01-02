package v2

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// makeAuthor links the user's profile to the problem as an author.
func makeAuthor(t *testing.T, userID, problemID uint) {
	t.Helper()
	var p models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", userID).First(&p).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_authors (problem_id, profile_id) VALUES (?, ?)", problemID, p.ID).Error)
}

func grantPerms(t *testing.T, userID uint, codenames ...string) {
	t.Helper()
	for _, c := range codenames {
		grantSubmissionPerm(t, userID, c)
	}
}

// Item 1: PATCH submission needs the problem to be editable by the caller.
func TestAdminSubmissionUpdate_RequiresEditableProblem(t *testing.T) {
	setupAdminSubmissionDB(t)
	f := seedAdminSubmission(t)
	u := newSubmissionUser(t, "staff", false)
	grantPerms(t, u.ID, "change_submission", "edit_own_problem")
	r := authedRouter(u.ID, http.MethodPatch, "/admin/submission/:id", AdminSubmissionUpdate)

	require.Equal(t, http.StatusForbidden, doRequest(r, http.MethodPatch, "/admin/submission/1", `{"points": 5}`).Code)
	makeAuthor(t, u.ID, f.problem.ID)
	require.Equal(t, http.StatusOK, doRequest(r, http.MethodPatch, "/admin/submission/1", `{"points": 5}`).Code)
}

// Item 5: batch rejudge / rescore only reach problems the caller can edit.
func TestAdminSubmissionBatch_ScopedToEditableProblems(t *testing.T) {
	setupAdminSubmissionDB(t)
	f := seedAdminSubmission(t)
	u := newSubmissionUser(t, "staff", false)
	grantPerms(t, u.ID, "rejudge_submission_lot", "rejudge_submission", "edit_own_problem")

	count := func(path string, h gin.HandlerFunc) float64 {
		r := authedRouter(u.ID, http.MethodPost, path, h)
		w := doRequest(r, http.MethodPost, path, `{"submission_ids":[`+itoa(f.sub.ID)+`],"dry_run":true}`)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body["count"].(float64)
	}
	rejudge, rescore := "/admin/submissions/batch-rejudge", "/admin/submissions/batch-rescore"
	require.Zero(t, count(rejudge, AdminSubmissionBatchRejudge))
	require.Zero(t, count(rescore, AdminSubmissionBatchRescore))
	makeAuthor(t, u.ID, f.problem.ID)
	require.EqualValues(t, 1, count(rejudge, AdminSubmissionBatchRejudge))
	require.EqualValues(t, 1, count(rescore, AdminSubmissionBatchRescore))

	// edit_own_problem is required on top of the lot permission.
	noEdit := newSubmissionUser(t, "noedit", false)
	grantPerms(t, noEdit.ID, "rejudge_submission_lot", "rejudge_submission")
	r := authedRouter(noEdit.ID, http.MethodPost, "/b", AdminSubmissionBatchRejudge)
	require.Equal(t, http.StatusForbidden, doRequest(r, http.MethodPost, "/b", `{"dry_run":true}`).Code)
}

// Item 9: edit_own_problem holders read admin submissions of their problems only.
func TestAdminSubmissionDetail_EditOwnProblemScope(t *testing.T) {
	setupAdminSubmissionDB(t)
	f := seedAdminSubmission(t)
	u := newSubmissionUser(t, "staff", false)
	grantPerms(t, u.ID, "edit_own_problem")
	r := authedRouter(u.ID, http.MethodGet, "/admin/submission/:id", AdminSubmissionDetail)

	require.Equal(t, http.StatusNotFound, doRequest(r, http.MethodGet, "/admin/submission/1", "").Code)
	makeAuthor(t, u.ID, f.problem.ID)
	require.Equal(t, http.StatusOK, doRequest(r, http.MethodGet, "/admin/submission/1", "").Code)

	// The route gate lets edit_own_problem in, and keeps out staff with neither perm.
	gate := auth.RequireAnyPerm("judge.view_all_submission", "judge.edit_own_problem")
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	require.Equal(t, http.StatusOK, doRequest(leftoversRouter(u.ID, http.MethodGet, "/s", []gin.HandlerFunc{gate}, ok), http.MethodGet, "/s", "").Code)
	none := newSubmissionUser(t, "none", false)
	require.Equal(t, http.StatusForbidden, doRequest(leftoversRouter(none.ID, http.MethodGet, "/s", []gin.HandlerFunc{gate}, ok), http.MethodGet, "/s", "").Code)
}

// Item 2: privileged problem fields are ignored without their permission.
func TestAdminProblemUpdate_PrivilegedFieldsNeedPerms(t *testing.T) {
	setupAdminSubmissionDB(t)
	f := seedAdminSubmission(t)
	require.NoError(t, db.DB.Model(&f.problem).Update("description", "x").Error)
	body := `{"is_public":true,"allowed_lang_ids":[1],"is_manually_managed":true,"is_full_markup":true,"is_organization_private":true}`
	patch := func(uid uint, b string) (int, models.Problem) {
		r := authedRouter(uid, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate)
		w := doRequest(r, http.MethodPatch, "/admin/problem/aplusb", b)
		var p models.Problem
		require.NoError(t, db.DB.First(&p, f.problem.ID).Error)
		return w.Code, p
	}

	plain := newSubmissionUser(t, "plain", false)
	grantPerms(t, plain.ID, "edit_own_problem", "edit_all_problem")
	code, p := patch(plain.ID, body)
	require.Equal(t, http.StatusOK, code)
	require.False(t, p.IsPublic || p.IsManuallyManaged || p.IsFullMarkup || p.IsOrganizationPrivate)

	// create_private_problem alone: org-private + public ok, the rest still ignored.
	priv := newSubmissionUser(t, "priv", false)
	grantPerms(t, priv.ID, "edit_own_problem", "edit_all_problem", "create_private_problem")
	code, p = patch(priv.ID, body)
	require.Equal(t, http.StatusOK, code)
	require.True(t, p.IsPublic && p.IsOrganizationPrivate)
	require.False(t, p.IsManuallyManaged || p.IsFullMarkup)

	// Publishing a non-private problem without change_public_visibility is a 403.
	require.NoError(t, db.DB.Model(&p).Updates(map[string]any{"is_public": false, "is_organization_private": false}).Error)
	code, _ = patch(priv.ID, `{"is_public":true}`)
	require.Equal(t, http.StatusForbidden, code)

	root := newSubmissionUser(t, "root", true)
	code, p = patch(root.ID, body)
	require.Equal(t, http.StatusOK, code)
	require.True(t, p.IsPublic && p.IsManuallyManaged && p.IsFullMarkup && p.IsOrganizationPrivate)
}

// Item 2 (translations): full-markup problems need problem_full_markup to touch translations.
func TestFullMarkupTranslationGate(t *testing.T) {
	setupAdminSubmissionDB(t)
	f := seedAdminSubmission(t)
	u := newSubmissionUser(t, "staff", false)
	grantPerms(t, u.ID, "edit_own_problem") // opens the admin area
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	run := func() int {
		r := leftoversRouter(u.ID, http.MethodPost, "/admin/problem/:code/translations",
			[]gin.HandlerFunc{auth.RequireFullMarkupForTranslations()}, ok)
		return doRequest(r, http.MethodPost, "/admin/problem/aplusb/translations", "").Code
	}
	require.Equal(t, http.StatusOK, run())
	require.NoError(t, db.DB.Model(&f.problem).Update("is_full_markup", true).Error)
	require.Equal(t, http.StatusForbidden, run())
	grantPerms(t, u.ID, "problem_full_markup")
	require.Equal(t, http.StatusOK, run())
}

// Item 3: privileged contest fields are ignored without their permission.
func TestAdminContestUpdate_PrivilegedFieldsNeedPerms(t *testing.T) {
	setupAdminSubmissionDB(t)
	require.NoError(t, db.DB.Migrator().DropTable("judge_contestproblem"))
	require.NoError(t, db.DB.Migrator().CreateTable(&models.ContestProblem{}))
	contestService = nil
	f := seedAdminSubmission(t)
	body := `{"is_rated":true,"rate_all":true,"access_code":"secret","is_private":true,"is_visible":true}`
	patch := func(uid uint, b string) (int, models.Contest) {
		r := authedRouter(uid, http.MethodPatch, "/admin/contest/:key", AdminContestUpdate)
		w := doRequest(r, http.MethodPatch, "/admin/contest/tik25", b)
		var c models.Contest
		require.NoError(t, db.DB.First(&c, f.contest.ID).Error)
		return w.Code, c
	}

	plain := newSubmissionUser(t, "plain", false)
	grantPerms(t, plain.ID, "edit_own_contest", "edit_all_contest")
	code, c := patch(plain.ID, body)
	require.Equal(t, http.StatusOK, code)
	require.False(t, c.IsRated || c.RateAll || c.IsPrivate || c.IsVisible)
	require.Empty(t, c.AccessCode)

	root := newSubmissionUser(t, "root", true)
	code, c = patch(root.ID, body)
	require.Equal(t, http.StatusOK, code)
	require.True(t, c.IsRated && c.RateAll && c.IsPrivate && c.IsVisible)
	require.Equal(t, "secret", c.AccessCode)
}

// Items 4, 6, 7, 8 and the contest lock: route-level permission guards
// (same chain as api/router.go).
func TestAdminRouteGuards_NeedMatchingPerm(t *testing.T) {
	setupAdminSubmissionDB(t)
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	cases := []struct {
		name  string
		guard gin.HandlerFunc
		perm  string
	}{
		{"user list/detail", auth.RequireAnyPerm("judge.view_profile", "judge.change_profile", "auth.view_user", "auth.change_user"), "view_profile"},
		{"user update", auth.RequireAnyPerm("judge.change_profile", "auth.change_user"), "change_profile"},
		{"user ban/unban/delete", auth.RequireAnyPerm("judge.deactivate_users", "auth.change_user"), "deactivate_users"},
		{"problem delete", auth.RequirePerm("judge.delete_problem"), "delete_problem"},
		{"contest delete", auth.RequirePerm("judge.delete_contest"), "delete_contest"},
		{"contest lock", auth.RequirePerm("judge.lock_contest"), "lock_contest"},
		{"judge update", auth.RequirePerm("judge.change_judge"), "change_judge"},
	}
	for i, tc := range cases {
		denied := newSubmissionUser(t, "denied"+itoa(uint(i)), false)
		allowed := newSubmissionUser(t, "allowed"+itoa(uint(i)), false)
		// Both may enter the admin area, so that only the guard of the route decides.
		grantPerms(t, denied.ID, "view_ticket")
		grantPerms(t, allowed.ID, "view_ticket", tc.perm)
		for uid, want := range map[uint]int{denied.ID: http.StatusForbidden, allowed.ID: http.StatusOK} {
			r := leftoversRouter(uid, http.MethodGet, "/x", []gin.HandlerFunc{tc.guard}, ok)
			require.Equal(t, want, doRequest(r, http.MethodGet, "/x", "").Code, tc.name)
		}
	}
}
