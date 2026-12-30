package auth

// The catalogue of permissions that the admin pages offer. It says which object
// and level each belongs to, so that a group is set up by choosing one level for
// each object. catalogue_test.go compares it with the codenames the code checks.

// PermObject is one row of the permission picker.
type PermObject struct {
	Key    string   `json:"key"`
	Area   string   `json:"area"`
	Levels []string `json:"levels"` // without "none"; a level includes those before it
}

// PermObjects in the order shown.
var PermObjects = []PermObject{
	{"problems", "content", []string{"own", "all"}},
	{"contests", "content", []string{"own", "all"}},
	{"lessons", "content", []string{"write", "publish"}},
	{"exams", "content", []string{"write", "publish"}},
	{"posts", "content", []string{"view", "manage"}},
	{"taxonomy", "content", []string{"view", "manage"}},
	{"suggestions", "content", []string{"manage"}},
	{"members", "community", []string{"view", "manage"}},
	{"organizations", "community", []string{"view", "manage"}},
	{"comments", "community", []string{"view", "manage"}},
	{"tickets", "community", []string{"view", "manage"}},
	{"achievements", "community", []string{"manage"}},
	{"submissions", "judging", []string{"view", "manage"}},
	{"judges", "judging", []string{"view", "manage"}},
	{"languages", "judging", []string{"view", "manage"}},
	{"pages", "system", []string{"view", "manage"}},
	{"settings", "system", []string{"view", "manage"}},
	{"audit", "system", []string{"view"}},
}

// PermInfo places one permission.
type PermInfo struct {
	Object string
	Level  int  // 1 or 2; 0 for a special permission, which no level switches on
	Danger bool // hard to undo, or a way to more rights
	// NeedsAdmin: has an effect only behind AdminRequiredMiddleware.
	NeedsAdmin bool
}

// PermCatalogue by codename. Codenames in it are offered, all others are not.
var PermCatalogue = buildCatalogue()

// permsNotOffered are checked by the code but left out on purpose: they only
// open the pages of groups for reading, although their names promise more.
// auth.view_group is offered for that.
var permsNotOffered = map[string]bool{"auth.change_group": true, "auth.view_permission": true}

func buildCatalogue() map[string]PermInfo {
	c := map[string]PermInfo{}
	add := func(object string, level int, needsAdmin bool, codenames ...string) {
		for _, name := range codenames {
			c[name] = PermInfo{Object: object, Level: level, NeedsAdmin: needsAdmin}
		}
	}
	add("problems", 1, false, "judge.add_problem", "judge.edit_own_problem", "judge.clone_problem", "judge.create_private_problem")
	add("problems", 2, false, "judge.edit_all_problem", "judge.edit_public_problem", "judge.see_private_problem",
		"judge.see_organization_problem", "judge.see_private_solution", "judge.change_public_visibility")
	add("problems", 0, false, "judge.create_organization_problem", "judge.suggest_new_problem", "judge.problem_full_markup",
		"judge.change_manually_managed")
	add("problems", 0, true, "judge.delete_problem")

	add("contests", 1, false, "judge.add_contest", "judge.edit_own_contest", "judge.clone_contest", "judge.create_private_contest")
	add("contests", 2, false, "judge.edit_all_contest", "judge.see_private_contest", "judge.change_contest_visibility")
	add("contests", 0, false, "judge.contest_access_code", "judge.moss_contest", "judge.contest_problem_label", "judge.override_performance_ceiling")
	add("contests", 0, true, "judge.contest_rating", "judge.lock_contest", "judge.delete_contest")

	add("lessons", 1, false, "judge.edit_lesson")
	add("lessons", 2, false, "judge.publish_lesson")
	add("exams", 1, false, "judge.edit_exam")
	add("exams", 2, false, "judge.publish_exam")

	add("posts", 1, true, "judge.view_blogpost")
	add("posts", 2, true, "judge.change_blogpost")
	add("posts", 2, false, "judge.edit_all_post")
	add("posts", 0, false, "judge.upload_image_server")

	add("taxonomy", 1, true, "judge.view_problemtype", "judge.view_problemgroup", "judge.view_contesttag", "judge.view_license")
	add("taxonomy", 2, true, "judge.add_problemtype", "judge.change_problemtype", "judge.delete_problemtype",
		"judge.add_problemgroup", "judge.change_problemgroup", "judge.delete_problemgroup",
		"judge.add_contesttag", "judge.change_contesttag", "judge.delete_contesttag",
		"judge.add_license", "judge.change_license", "judge.delete_license")

	add("suggestions", 1, false, PermManageSuggestions)

	add("members", 1, true, "judge.view_profile", "auth.view_user")
	add("members", 2, true, "judge.change_profile", "auth.add_user")
	add("members", 0, true, "judge.restrict_user", "judge.deactivate_users", "auth.change_user", "auth.view_group")

	add("organizations", 1, true, "judge.view_organization", "judge.view_class", "judge.view_organizationrequest")
	add("organizations", 2, false, "judge.add_organization", "judge.edit_all_organization")
	add("organizations", 2, true, "judge.change_organization", "judge.change_organizationrequest",
		"judge.add_class", "judge.change_class", "judge.delete_class")
	add("organizations", 0, false, "judge.organization_admin")

	add("comments", 1, true, "judge.view_comment", "judge.view_commentlock")
	add("comments", 2, false, "judge.change_comment")
	add("comments", 2, true, "judge.add_commentlock", "judge.change_commentlock", "judge.delete_commentlock")
	add("comments", 0, false, "judge.override_comment_lock")

	add("tickets", 1, true, "judge.view_ticket")
	add("tickets", 2, false, "judge.change_ticket")
	add("tickets", 2, true, "judge.delete_ticket")

	add("achievements", 1, true, "judge.manage_achievements")

	add("submissions", 1, false, "judge.view_all_submission")
	add("submissions", 2, false, "judge.abort_any_submission")
	// Rejudging one submission is a button for staff only.
	add("submissions", 2, true, "judge.change_submission", "judge.rejudge_submission")
	add("submissions", 0, false, "judge.rejudge_submission_lot", "judge.resubmit_other", "judge.spam_submission")
	add("submissions", 0, true, "judge.lock_submission", "judge.archive_submission", "judge.delete_submission")

	add("judges", 1, true, "judge.view_judge")
	add("judges", 2, true, "judge.add_judge", "judge.change_judge", "judge.delete_judge")
	add("languages", 1, true, "judge.view_language")
	add("languages", 2, true, "judge.add_language", "judge.change_language", "judge.delete_language")

	add("pages", 1, true, "judge.view_navigationbar", "flatpages.view_flatpage", "redirects.view_redirect")
	add("pages", 2, true, "judge.change_navigationbar", "flatpages.change_flatpage", "redirects.change_redirect")
	add("settings", 1, true, "judge.view_miscconfig")
	add("settings", 2, true, "judge.add_miscconfig", "judge.change_miscconfig", "judge.delete_miscconfig")
	add("audit", 1, true, "admin.view_logentry")

	for _, name := range []string{
		"judge.delete_problem", "judge.delete_contest", "judge.contest_rating", "judge.delete_submission",
		"judge.rejudge_submission_lot", "judge.problem_full_markup",
		"judge.restrict_user", "judge.deactivate_users", "auth.change_user",
	} {
		info := c[name]
		info.Danger = true
		c[name] = info
	}
	return c
}

// AdminAreaPerms are the codenames, without their app, of the permissions that need the admin area, by app.
func AdminAreaPerms() map[string][]string {
	out := map[string][]string{}
	for name, info := range PermCatalogue {
		if info.NeedsAdmin {
			app, codename := splitPerm(name)
			out[app] = append(out[app], codename)
		}
	}
	return out
}

func splitPerm(name string) (app, codename string) {
	for i := range name {
		if name[i] == '.' {
			return name[:i], name[i+1:]
		}
	}
	return "", name
}
