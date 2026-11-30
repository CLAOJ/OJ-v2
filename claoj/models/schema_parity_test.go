package models

import (
	"sync"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// v1Required is every column of v1's schema (prod information_schema,
// 2026-11-30) that is NOT NULL with no DB default. MariaDB runs with
// STRICT_TRANS_TABLES, so a model that leaves one out fails on every insert
// (registration, contest/org creation, test-case upload all broke this way)
// while SQLite tests built from the models pass. Refresh it when the schema
// changes.
var v1Required = []struct {
	model any
	cols  []string
}{
	{&AuthGroup{}, []string{"name"}},
	{&AuthGroupPermission{}, []string{"group_id", "permission_id"}},
	{&AuthPermission{}, []string{"name", "content_type_id", "codename"}},
	{&AuthUser{}, []string{"password", "is_superuser", "username", "first_name", "last_name", "email", "is_staff", "is_active", "date_joined"}},
	{&AuthUserGroup{}, []string{"user_id", "group_id"}},
	{&AuthUserPermission{}, []string{"user_id", "permission_id"}},
	{&BackupCode{}, []string{"user_id", "code", "created_at"}},
	{&DjangoContentType{}, []string{"app_label", "model"}},
	{&FlatPage{}, []string{"url", "title", "content", "enable_comments", "template_name", "registration_required"}},
	{&FlatPageSite{}, []string{"flatpage_id", "site_id"}},
	{&Redirect{}, []string{"site_id", "old_path", "new_path"}},
	{&BlogPost{}, []string{"title", "slug", "visible", "sticky", "publish_on", "content", "summary", "og_image", "global_post", "score"}},
	{&BlogVote{}, []string{"score", "blog_id", "voter_id"}},
	{&Class{}, []string{"name", "slug", "description", "is_active", "organization_id"}},
	{&Comment{}, []string{"time", "page", "score", "body", "hidden", "lft", "rght", "tree_id", "level", "author_id", "revisions"}},
	{&CommentLock{}, []string{"page"}},
	{&CommentRevision{}, []string{"comment_id", "editor_id", "time", "body"}},
	{&CommentVote{}, []string{"score", "comment_id", "voter_id"}},
	{&Contest{}, []string{"key", "name", "description", "start_time", "end_time", "is_visible", "is_rated", "use_clarifications", "rate_all", "is_private", "hide_problem_tags", "run_pretests_only", "og_image", "logo_override_image", "user_count", "summary", "access_code", "format_name", "is_organization_private", "problem_label_script", "points_precision", "scoreboard_visibility", "hide_problem_authors", "show_short_display", "push_announcements", "scoreboard_cache_timeout", "virtual_count", "limit_join_organizations", "tester_see_scoreboard", "tester_see_submissions"}},
	{&ContestAnnouncement{}, []string{"title", "description", "date", "contest_id"}},
	{&ContestClarification{}, []string{"contest_id", "question", "time", "author_id"}},
	{&ContestMoss{}, []string{"language", "submission_count", "contest_id", "problem_id"}},
	{&ContestParticipation{}, []string{"start", "score", "cumtime", "virtual", "contest_id", "user_id", "is_disqualified", "tiebreaker"}},
	{&ContestProblem{}, []string{"points", "partial", "is_pretested", "order", "contest_id", "problem_id"}},
	{&ContestSubmission{}, []string{"points", "is_pretest", "participation_id", "problem_id", "submission_id"}},
	{&ContestTag{}, []string{"name", "color", "description"}},
	{&GeneralIssue{}, []string{"issue_url"}},
	{&Judge{}, []string{"name", "created", "auth_key", "is_blocked", "online", "description", "is_disabled", "tier"}},
	{&Language{}, []string{"key", "name", "common_name", "ace", "pygments", "template", "info", "description", "extension", "file_only", "file_size_limit", "include_in_problem"}},
	{&LanguageLimit{}, []string{"time_limit", "memory_limit", "language_id", "problem_id"}},
	{&License{}, []string{"key", "link", "name", "display", "icon", "text"}},
	{&MiscConfig{}, []string{"key", "value"}},
	{&NavigationBar{}, []string{"order", "key", "label", "path", "regex", "lft", "rght", "tree_id", "level"}},
	{&Organization{}, []string{"name", "slug", "short_name", "about", "creation_date", "is_open", "logo_override_image", "member_count", "is_unlisted", "performance_points", "class_required"}},
	{&OrganizationRequest{}, []string{"time", "state", "reason", "organization_id", "user_id"}},
	{&Problem{}, []string{"code", "name", "description", "time_limit", "memory_limit", "short_circuit", "points", "partial", "is_public", "is_manually_managed", "og_image", "summary", "user_count", "ac_rate", "is_organization_private", "group_id", "is_full_markup", "submission_source_visibility_mode", "pdf_url", "testcase_visibility_mode", "source"}},
	{&ProblemClarification{}, []string{"description", "date", "problem_id"}},
	{&ProblemData{}, []string{"feedback", "checker", "checker_args", "problem_id", "grader", "grader_args"}},
	{&ProblemGroup{}, []string{"name", "full_name"}},
	{&ProblemPointsVote{}, []string{"points", "note", "vote_time", "problem_id", "voter_id"}},
	{&ProblemTestCase{}, []string{"order", "type", "input_file", "output_file", "generator_args", "is_pretest", "checker", "checker_args", "dataset_id", "batch_dependencies"}},
	{&ProblemTranslation{}, []string{"language", "name", "description", "problem_id"}},
	{&ProblemType{}, []string{"name", "full_name"}},
	{&Profile{}, []string{"timezone", "points", "performance_points", "problem_count", "ace_theme", "last_access", "display_rank", "mute", "is_unlisted", "user_script", "math_engine", "is_totp_enabled", "language_id", "user_id", "is_webauthn_enabled", "last_totp_timecode", "contribution_points", "username_display_override", "site_theme", "is_banned_from_problem_voting"}},
	{&Rating{}, []string{"rank", "rating", "last_rated", "contest_id", "participation_id", "user_id", "mean", "performance"}},
	{&RuntimeVersion{}, []string{"name", "version", "priority", "judge_id", "language_id"}},
	{&Solution{}, []string{"is_public", "publish_on", "content", "problem_id", "pdf_url"}},
	{&Submission{}, []string{"date", "status", "current_testcase", "batch", "case_points", "case_total", "is_pretested", "language_id", "problem_id", "user_id", "is_archived"}},
	{&SubmissionSource{}, []string{"source", "submission_id"}},
	{&SubmissionTestCase{}, []string{"case", "status", "feedback", "extended_feedback", "output", "submission_id"}},
	{&Ticket{}, []string{"title", "time", "notes", "object_id", "is_open", "content_type_id", "user_id", "is_contributive"}},
	{&TicketMessage{}, []string{"body", "time", "ticket_id", "user_id"}},
	{&WebAuthnCredential{}, []string{"name", "cred_id", "public_key", "counter", "user_id"}},
	{&Notification{}, []string{"user_id", "type", "title", "message", "created_at"}},
	{&NotificationPreference{}, []string{"user_id"}},
	{&PlagiarismAIReference{}, []string{"problem_id", "language", "source", "origin", "created_at"}},
	{&PlagiarismResult{}, []string{"contest_id", "problem_id", "language", "created_at"}},
	{&ProfileAvatar{}, []string{"profile_id", "url", "updated_at"}},
	{&RegistrationProfile{}, []string{"activation_key", "user_id", "activated"}},
	{&TotpDevice{}, []string{"user_id", "secret", "created_at"}},
}

func TestModelsDeclareV1RequiredColumns(t *testing.T) {
	for _, tc := range v1Required {
		s, err := schema.Parse(tc.model, &sync.Map{}, schema.NamingStrategy{})
		if err != nil {
			t.Fatal(err)
		}
		for _, col := range tc.cols {
			if s.LookUpField(col) == nil {
				t.Errorf("%s: model has no field for NOT NULL column %q (inserts fail on MariaDB)", s.Table, col)
			}
		}
	}
}

// judge_profile_organizations has no model: AddOrganizationMember must write
// sort_value (v1's sortedm2m order).
func TestAddOrganizationMemberWritesSortValue(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE judge_profile_organizations (id integer PRIMARY KEY AUTOINCREMENT, profile_id int NOT NULL, organization_id int NOT NULL, sort_value int NOT NULL)").Error; err != nil {
		t.Fatal(err)
	}
	for _, org := range []uint{7, 9, 7} { // the repeat is a no-op
		if err := AddOrganizationMember(db, 1, org); err != nil {
			t.Fatal(err)
		}
	}
	var rows []struct{ OrganizationID, SortValue int }
	db.Raw("SELECT organization_id, sort_value FROM judge_profile_organizations ORDER BY sort_value").Scan(&rows)
	if len(rows) != 2 || rows[0].OrganizationID != 7 || rows[0].SortValue != 1 || rows[1].OrganizationID != 9 || rows[1].SortValue != 2 {
		t.Fatalf("got %+v, want org 7 at 1 then org 9 at 2", rows)
	}
}
