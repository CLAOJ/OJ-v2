package main

import "github.com/CLAOJ/claoj/models"

// Everything here is invented. Names are common Vietnamese given names, not
// real accounts.

// password is every mock account's password.
const password = "claoj123"

type mockUser struct {
	username, first, last string
	skill                 float64 // 0..1, drives the mock verdicts
	group                 string  // auth_group name, "" for a student
	superuser, staff      bool
}

var users = []mockUser{
	{username: "admin", first: "Quản trị", last: "CLAOJ", superuser: true, staff: true},
	{username: "setter", first: "Ra đề", last: "Trần", group: "Problem Setters", staff: true},
	{username: "moderator", first: "Kiểm duyệt", last: "Lê", group: "Moderators", staff: true},
	{username: "student", first: "Học Sinh", last: "Nguyễn", skill: 0.75},
	{username: "newbie", first: "Mới", last: "Phạm", skill: 0}, // never submits: empty states
	{username: "an_nguyen", first: "An", last: "Nguyễn", skill: 0.95},
	{username: "binh_tran", first: "Bình", last: "Trần", skill: 0.9},
	{username: "chi_le", first: "Chi", last: "Lê", skill: 0.85},
	{username: "dung_pham", first: "Dũng", last: "Phạm", skill: 0.8},
	{username: "giang_vo", first: "Giang", last: "Võ", skill: 0.7},
	{username: "ha_dang", first: "Hà", last: "Đặng", skill: 0.65},
	{username: "hung_bui", first: "Hùng", last: "Bùi", skill: 0.6},
	{username: "khanh_do", first: "Khánh", last: "Đỗ", skill: 0.55},
	{username: "lan_ho", first: "Lan", last: "Hồ", skill: 0.5},
	{username: "minh_ngo", first: "Minh", last: "Ngô", skill: 0.45},
	{username: "nga_duong", first: "Nga", last: "Dương", skill: 0.4},
	{username: "phuc_ly", first: "Phúc", last: "Lý", skill: 0.35},
	{username: "quynh_mai", first: "Quỳnh", last: "Mai", skill: 0.3},
	{username: "son_vu", first: "Sơn", last: "Vũ", skill: 0.25},
	{username: "thao_dinh", first: "Thảo", last: "Đinh", skill: 0.2},
}

// permissions are the codenames the API checks. The lesson, restriction and
// achievement ones are missing on purpose: their packages seed their own.
var permissions = []string{
	"admin.view_logentry", "flatpages.change_flatpage", "redirects.change_redirect", "redirects.view_redirect",
	"auth.add_user", "auth.change_group", "auth.change_user", "auth.view_group", "auth.view_permission", "auth.view_user",
	"judge.abort_any_submission", "judge.add_class", "judge.add_commentlock", "judge.add_contest", "judge.add_contesttag",
	"judge.add_judge", "judge.add_language", "judge.add_license", "judge.add_miscconfig", "judge.add_organization", "judge.add_problem", "judge.add_problemgroup",
	"judge.add_problemtype", "judge.archive_submission",
	"judge.change_blogpost", "judge.change_class", "judge.change_comment", "judge.change_commentlock",
	"judge.change_contest_visibility", "judge.change_contesttag", "judge.change_judge", "judge.change_language",
	"judge.change_license", "judge.change_manually_managed", "judge.change_miscconfig", "judge.change_navigationbar",
	"judge.change_organization", "judge.change_organizationrequest", "judge.change_problemgroup", "judge.change_problemtype",
	"judge.change_profile", "judge.change_public_visibility", "judge.change_submission", "judge.change_ticket",
	"judge.clone_contest", "judge.clone_problem", "judge.contest_access_code", "judge.contest_problem_label",
	"judge.contest_rating", "judge.create_organization_problem", "judge.create_private_contest", "judge.create_private_problem",
	"judge.deactivate_users", "judge.delete_class", "judge.delete_commentlock", "judge.delete_contest", "judge.delete_contesttag",
	"judge.delete_judge", "judge.delete_language", "judge.delete_license", "judge.delete_miscconfig", "judge.delete_problem",
	"judge.delete_problemgroup", "judge.delete_problemtype", "judge.delete_submission",
	"judge.delete_ticket", "judge.edit_all_contest", "judge.edit_all_organization", "judge.edit_all_post", "judge.edit_all_problem",
	"judge.edit_organization_post", "judge.edit_own_contest", "judge.edit_own_problem", "judge.edit_public_problem",
	"judge.lock_contest", "judge.lock_submission", "judge.moss_contest", "judge.organization_admin",
	"judge.override_comment_lock", "judge.override_performance_ceiling", "judge.problem_full_markup", "judge.rejudge_submission",
	"judge.rejudge_submission_lot", "judge.resubmit_other", "judge.see_organization_problem", "judge.see_private_contest",
	"judge.see_private_problem", "judge.see_private_solution", "judge.spam_submission", "judge.suggest_new_problem",
	"judge.upload_image_server", "judge.view_all_submission", "judge.view_blogpost", "judge.view_class", "judge.view_comment",
	"judge.view_commentlock", "judge.view_contesttag", "judge.view_judge", "judge.view_language", "judge.view_license",
	"judge.view_miscconfig", "judge.view_navigationbar", "judge.view_organization", "judge.view_organizationrequest",
	"judge.view_problemgroup", "judge.view_problemtype", "judge.view_profile", "judge.view_ticket",
}

var groupPermissions = map[string][]string{
	"Problem Setters": {
		"add_problem", "edit_own_problem", "create_private_problem", "clone_problem", "suggest_new_problem", "problem_full_markup",
		"add_contest", "edit_own_contest", "create_private_contest", "clone_contest", "upload_image_server", "rejudge_submission",
		"edit_lesson", "edit_exam",
	},
	"Moderators": {
		"change_comment", "view_comment", "add_commentlock", "change_commentlock", "delete_commentlock", "view_commentlock",
		"change_ticket", "view_ticket", "edit_all_post", "change_blogpost", "view_blogpost", "view_profile", "view_user",
		"restrict_user", "view_all_submission",
	},
}

// groupStyles in the order of the groups.
var groupStyles = [][2]string{{"Problem Setters", "teacher"}, {"Moderators", "staff"}}

// {key, name, short name, common name, ace mode, pygments, extension, template}.
// The keys are the judge's executor names.
var languages = [][8]string{
	{"CPP17", "C++17", "C++17", "C++", "c_cpp", "cpp", "cpp", cppTemplate},
	{"CPP20", "C++20", "C++20", "C++", "c_cpp", "cpp", "cpp", cppTemplate},
	{"C11", "C11", "C11", "C", "c_cpp", "c", "c", "#include <stdio.h>\n\nint main() {\n    return 0;\n}\n"},
	{"PY3", "Python 3", "PY3", "Python", "python", "python3", "py", ""},
	{"PYPY3", "PyPy 3", "PYPY3", "Python", "python", "python3", "py", ""},
	{"PAS", "Pascal", "PAS", "Pascal", "pascal", "pascal", "pas", "begin\nend.\n"},
}

const cppTemplate = "#include <bits/stdc++.h>\n\nusing namespace std;\n\nint main() {\n    return 0;\n}\n"

var groups = [][2]string{{"basic", "Cơ bản"}, {"practice", "Luyện tập"}, {"contest", "Đề thi"}}

var types = [][2]string{
	{"implementation", "Cài đặt"}, {"math", "Toán"}, {"string", "Xâu"},
	{"data-structures", "Cấu trúc dữ liệu"}, {"graphs", "Đồ thị"}, {"dp", "Quy hoạch động"},
}

// {key, label, path, regex}, as v1 stored them.
var navigation = [][4]string{
	{"problems", "Bài tập", "/problems/", "^/problem"},
	{"submit", "Bài nộp", "/submissions/", "^/submi|^/src/"},
	{"user", "Thành viên", "/users/", "^/user"},
	{"contest", "Kỳ thi", "/contests/", "^/contest"},
	{"exam", "Đề thi", "/exams/", "^/exam"},
	{"about", "Giới thiệu", "/about/", "^/about/$"},
}

type mockLesson struct {
	stage                         int
	slug, title, summary, content string
	problems                      []string // the first is required, the rest optional
	requires                      string
	draft                         bool
}

// After the first course, which lesson.SeedCourses makes.
var courses = []models.LessonCourse{
	{Slug: "cpp", Title: "C++ cho người mới", Summary: "Học C++ từ con số không.", IsPublic: true},
	{Slug: "python", Title: "Python cho người mới", Summary: "Khóa học đang soạn."},
}

var stages = []models.LessonStage{
	{CourseID: 1, Title: "Những chương trình đầu tiên", Summary: "Nhập, xuất, biến và vòng lặp.", Position: 1},
	{CourseID: 1, Title: "Kỹ thuật cốt lõi", Summary: "Tổng tiền tố, đồ thị và quy hoạch động.", Position: 2},
	{CourseID: 2, Title: "Làm quen với C++", Summary: "Chương trình đầu tiên.", Position: 1},
	{CourseID: 3, Title: "Làm quen với Python", Position: 1},
}

var lessons = []mockLesson{
	{
		slug: "nhap-xuat", title: "Nhập và xuất", summary: "Đọc hai số rồi in ra tổng.",
		content: "## Khi nào dùng\n\nMọi bài tập đều bắt đầu bằng việc đọc dữ liệu và in kết quả.\n\n## Code mẫu\n\n" +
			"```cpp\n#include <iostream>\nint main() {\n    long long a, b;\n    std::cin >> a >> b;\n    std::cout << a + b;\n}\n```\n\n" +
			"```python\na, b = map(int, input().split())\nprint(a + b)\n```\n\n## Lỗi thường gặp\n\n- Dùng `int` cho số lớn hơn $2^{31} - 1$.",
		problems: []string{"aplusb"},
	},
	{
		slug: "vong-lap", title: "Vòng lặp", summary: "Duyệt một dãy số.", requires: "nhap-xuat",
		content: "## Ý tưởng\n\nGiữ giá trị lớn nhất đã gặp, cập nhật khi gặp số lớn hơn.\n\n## Lỗi thường gặp\n\n" +
			"- Khởi tạo bằng `0` khi dãy toàn số âm.",
		problems: []string{"maxarray", "palin"},
	},
	{
		stage: 1, slug: "tong-tien-to", title: "Tổng tiền tố", summary: "Trả lời tổng đoạn trong $O(1)$.", requires: "vong-lap",
		content:  "## Công thức\n\n$$S_i = S_{i-1} + a_i$$\n\nTổng đoạn $[l, r]$ là $S_r - S_{l-1}$.",
		problems: []string{"prefixsum"},
	},
	{
		stage: 1, slug: "bfs", title: "Tìm kiếm theo chiều rộng", summary: "Đường đi ngắn nhất khi mọi cạnh dài bằng nhau.", requires: "vong-lap",
		content:  "## Ý tưởng\n\nDuyệt theo từng lớp khoảng cách bằng một hàng đợi.",
		problems: []string{"mazebfs"},
	},
	{
		stage: 1, slug: "quy-hoach-dong", title: "Quy hoạch động", summary: "Lưu lại kết quả của bài toán con.", requires: "tong-tien-to",
		content:  "## Ý tưởng\n\n$f(c)$ là giá trị lớn nhất với sức chứa $c$.",
		problems: []string{"knapsack", "lis", "fibmod"},
	},
	{stage: 2, slug: "cpp-chuong-trinh-dau-tien", title: "Chương trình C++ đầu tiên", summary: "Đọc hai số bằng cin.",
		content: "Mọi chương trình C++ bắt đầu ở hàm `main`.\n", problems: []string{"aplusb"}},
	{stage: 2, slug: "cpp-mang", title: "Mảng trong C++", summary: "Lưu một dãy số.", requires: "cpp-chuong-trinh-dau-tien",
		content: "Mảng giữ nhiều giá trị cùng kiểu.\n", problems: []string{"maxarray"}},
	{stage: 3, slug: "python-chuong-trinh-dau-tien", title: "Chương trình Python đầu tiên", summary: "Đọc hai số bằng input.",
		content: "Khóa học này đang ẩn nên người học không thấy bài này.\n", problems: []string{"aplusb"}},
	{stage: 1, slug: "ban-nhap", title: "Bài học đang viết", summary: "Bản nháp, chỉ người soạn thấy.", content: "Chưa xong.", draft: true},
}

// Problems whose names say which exam they are from, for the suggestions on
// /admin/exams/suggestions. Statements only; no exam below holds them.
var examProblems = [][2]string{
	{"ts10hn_22_1", "TS10 Hà Nội 2022 - Bài 1"},
	{"ts10hn_22_2", "TS10 Hà Nội 2022 - Bài 2"},
	{"ts10hn_22_3", "TS10 Hà Nội 2022 – Bài 3"},
	{"olp24_10_1", "Olympic 30/4 - năm 2024 - Khối 10 - Đường đi ngắn"},
	{"olp24_10_2", "Olympic 30/4 - năm 2024 - Khối 10 - Bảng điện tử"},
	{"hsg9la_24_4", "HSG9 Long An 2024 - Bài 4"},
	{"dicu", "Di cư"},
}

type mockExam struct {
	category, slug, name, place, date string
	year, original, duration          int
	note                              string
	days                              [][]string
	scores                            []float64 // of the problems, in order
	cutoffs                           []models.ExamCutoff
	draft                             bool
}

var exams = []mockExam{
	{category: "tuyen-sinh-10", slug: "ts10-dak-lak-2025", name: "TS10 Đắk Lắk 2025", place: "dak-lak", date: "2025-06-06", year: 2025,
		original: 3, duration: 150, scores: []float64{3, 3.5, 3.5}, cutoffs: []models.ExamCutoff{{Name: "Chuyên Tin", Score: 7.5}, {Name: "Đạt", Score: 5}}, note: "Dữ liệu giả. Xem [đề gốc](https://example.com/).", days: [][]string{{"aplusb", "maxarray", "prefixsum"}}},
	{category: "tuyen-sinh-10", slug: "ts10-tp-hcm-2023", name: "TS10 TP.HCM 2023", place: "tp-ho-chi-minh", year: 2023,
		days: [][]string{{"palin", "fibmod"}}},
	{category: "hsg-thcs", slug: "hsg9-long-an-2024", name: "HSG9 Long An 2024", place: "long-an", year: 2024, original: 4, duration: 150,
		days: [][]string{{"maxarray", "palin", "orgonly"}}},
	{category: "hsg-thcs", slug: "hsg9-tay-ninh-2026", name: "HSG9 Tây Ninh 2026", place: "tay-ninh", year: 2026,
		days: [][]string{{"prefixsum", "mazebfs"}}},
	{category: "hsg-quoc-gia", slug: "hsg-quoc-gia-2024", name: "HSG quốc gia 2024", year: 2024, original: 5, duration: 180, scores: []float64{6, 7, 7, 10, 10},
		cutoffs: []models.ExamCutoff{{Name: "Giải Nhất", Score: 34}, {Name: "Giải Nhì", Score: 28}, {Name: "Giải Ba", Score: 20}},
		days:    [][]string{{"fibmod", "mazebfs", "knapsack"}, {"prefixsum", "lis"}}},
	{category: "olympic-30-4", slug: "olympic-30-4-2019-khoi-10", name: "Olympic 30/4 - năm 2019 - Khối 10", year: 2019,
		days: [][]string{{"aplusb", "knapsack", "lis"}}},
	{category: "trai-he", slug: "trai-he-phuong-nam-2025", name: "Trại hè Phương Nam 2025", year: 2025, draft: true,
		days: [][]string{{"lis"}}},
}
