package auth

import "slices"

// adminPage says what opens a page of the admin menu: one of Any, and And as
// well if it is set. Without Any the page is for superusers only.
type adminPage struct {
	Any []string
	And string
}

// adminPages by their path below /admin. The menu shows a person the pages that
// open for them; TestAdminPagesMatchTheRoutes compares this with the routes that
// the pages load, and TestAdminPagesMatchTheMenu with the menu.
var adminPages = map[string]adminPage{
	"suggestions":   {Any: []string{PermManageSuggestions, "judge.add_organization"}},
	"problems":      {Any: []string{"judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"}},
	"contests":      {Any: []string{"judge.edit_own_contest", "judge.edit_all_contest"}},
	"contests/tags": {Any: []string{"judge.view_contesttag", "judge.add_contesttag", "judge.change_contesttag", "judge.delete_contesttag"}},
	"taxonomy": {Any: []string{
		"judge.view_problemtype", "judge.add_problemtype", "judge.change_problemtype", "judge.delete_problemtype",
		"judge.view_problemgroup", "judge.add_problemgroup", "judge.change_problemgroup", "judge.delete_problemgroup",
	}},
	"blog-posts": {Any: []string{"judge.view_blogpost", "judge.change_blogpost", "judge.edit_all_post"}},
	"updates":    {Any: []string{"judge.edit_all_post"}},
	"lessons":    {Any: []string{"judge.edit_lesson", "judge.publish_lesson"}},
	"exams":      {Any: []string{"judge.edit_exam", "judge.publish_exam"}},
	"licenses":   {Any: []string{"judge.view_license", "judge.add_license", "judge.change_license", "judge.delete_license"}},

	"users":                 {Any: []string{"judge.view_profile", "judge.change_profile", "auth.view_user", "auth.change_user"}},
	"burst-flags":           {Any: []string{"judge.restrict_user"}},
	"registrations":         {Any: []string{"auth.view_user", "auth.change_user"}},
	"groups":                {Any: []string{"auth.view_group", "auth.change_group"}},
	"organizations":         {Any: []string{"judge.view_organization", "judge.change_organization", "judge.edit_all_organization"}},
	"classes":               {Any: []string{"judge.view_class", "judge.change_class"}},
	"organization-requests": {Any: []string{"judge.view_organizationrequest", "judge.change_organizationrequest"}},
	"tickets":               {Any: []string{"judge.view_ticket", "judge.change_ticket"}},
	"comments":              {Any: []string{"judge.view_comment", "judge.change_comment"}},
	"comment-locks":         {Any: []string{"judge.view_commentlock", "judge.change_commentlock"}},
	"achievements":          {Any: []string{"judge.manage_achievements"}},
	"streak-freezes":        {Any: settingsPerms},

	"submissions":     {Any: []string{"judge.view_all_submission", "judge.edit_own_problem"}},
	"judges":          {Any: []string{"judge.view_judge", "judge.change_judge"}},
	"languages":       {Any: []string{"judge.view_language", "judge.add_language", "judge.change_language", "judge.delete_language"}},
	"language-limits": {Any: []string{"judge.edit_own_problem", "judge.edit_all_problem", "judge.edit_public_problem"}},
	"plagiarism":      {Any: []string{"judge.edit_own_contest", "judge.edit_all_contest"}, And: "judge.moss_contest"},

	"stats":               {},
	"navigation-bars":     {Any: []string{"judge.view_navigationbar", "judge.change_navigationbar"}},
	"flat-pages":          {Any: []string{"flatpages.view_flatpage", "flatpages.change_flatpage"}},
	"redirects":           {Any: []string{"redirects.view_redirect", "redirects.change_redirect"}},
	"name-styles":         {Any: settingsPerms}, // the looks are public, the page is a setting
	"site-theme":          {Any: settingsPerms},
	"oauth-apps":          {},
	"contribution-values": {Any: settingsPerms},
	"misc-configs":        {Any: settingsPerms},
	"audit-logs":          {Any: []string{"admin.view_logentry"}},
}

var settingsPerms = []string{"judge.view_miscconfig", "judge.change_miscconfig"}

// AdminPagesOf are the pages of the admin menu that open for a person, sorted.
// There are none without admin area access.
func AdminPagesOf(a *UserAccess) []string {
	pages := []string{}
	if a == nil || !a.IsActive || !a.IsStaff && !a.IsSuperuser {
		return pages
	}
	for key, p := range adminPages {
		if a.IsSuperuser || slices.ContainsFunc(p.Any, a.HasPerm) && (p.And == "" || a.HasPerm(p.And)) {
			pages = append(pages, key)
		}
	}
	slices.Sort(pages)
	return pages
}
