package auth

import (
	"slices"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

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
func AdminPagesOf(a *UserAccess) []string {
	pages := []string{}
	if a == nil || !a.IsActive {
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

// EntersAdmin reports whether the admin area opens for a person: it does for
// whoever may open one of its pages. auth_user.is_staff has no say in it.
func (a *UserAccess) EntersAdmin() bool { return len(AdminPagesOf(a)) > 0 }

// IsAdminAccount reports whether an account needs the protection of an
// administrator's, against a takeover for example. It says yes when the rights
// cannot be read, and for a deactivated account too: its rights are back as soon
// as somebody activates it.
func IsAdminAccount(user models.AuthUser) bool {
	if user.IsStaff || user.IsSuperuser {
		return true
	}
	access, err := LoadUserAccess(user.ID)
	if err != nil {
		return true
	}
	active := *access
	active.IsActive = true
	return active.EntersAdmin()
}

// AdminUserIDs selects the auth_user ids of everybody whose rights open the admin
// area, for lists: UserAccess.EntersAdmin asked of the database. The And of a page
// is left out, which is right as long as its Any opens another page as well.
func AdminUserIDs() (*gorm.DB, error) {
	var perms []struct {
		ID       uint
		AppLabel string
		Codename string
	}
	if err := db.DB.Table("auth_permission").
		Joins("JOIN django_content_type ON django_content_type.id = auth_permission.content_type_id").
		Select("auth_permission.id, django_content_type.app_label, auth_permission.codename").
		Scan(&perms).Error; err != nil {
		return nil, err
	}
	ids := []uint{0} // never an empty IN ()
	for _, perm := range perms {
		for _, page := range adminPages {
			if slices.Contains(page.Any, perm.AppLabel+"."+perm.Codename) {
				ids = append(ids, perm.ID)
				break
			}
		}
	}
	return db.DB.Table("auth_user AS entering").Select("entering.id").Where(`entering.is_superuser = ?
		OR entering.id IN (SELECT user_id FROM auth_user_user_permissions WHERE permission_id IN ?)
		OR entering.id IN (SELECT ug.user_id FROM auth_user_groups ug
			JOIN auth_group_permissions gp ON gp.group_id = ug.group_id WHERE gp.permission_id IN ?)`, true, ids, ids), nil
}
