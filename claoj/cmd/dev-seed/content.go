package main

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
	"auth.add_user", "auth.change_group", "auth.change_user", "auth.view_group", "auth.view_permission", "auth.view_user",
	"judge.abort_any_submission", "judge.add_class", "judge.add_commentlock", "judge.add_contest", "judge.add_contesttag",
	"judge.add_judge", "judge.add_miscconfig", "judge.add_organization", "judge.add_problem", "judge.archive_submission",
	"judge.change_blogpost", "judge.change_class", "judge.change_comment", "judge.change_commentlock",
	"judge.change_contest_visibility", "judge.change_contesttag", "judge.change_judge", "judge.change_language",
	"judge.change_license", "judge.change_manually_managed", "judge.change_miscconfig", "judge.change_navigationbar",
	"judge.change_organization", "judge.change_organizationrequest", "judge.change_problemgroup", "judge.change_problemtype",
	"judge.change_profile", "judge.change_public_visibility", "judge.change_submission", "judge.change_ticket",
	"judge.clone_contest", "judge.clone_problem", "judge.contest_access_code", "judge.contest_problem_label",
	"judge.contest_rating", "judge.create_organization_problem", "judge.create_private_contest", "judge.create_private_problem",
	"judge.deactivate_users", "judge.delete_class", "judge.delete_commentlock", "judge.delete_contest", "judge.delete_contesttag",
	"judge.delete_judge", "judge.delete_language", "judge.delete_miscconfig", "judge.delete_problem", "judge.delete_submission",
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
		"edit_lesson",
	},
	"Moderators": {
		"change_comment", "view_comment", "add_commentlock", "change_commentlock", "delete_commentlock", "view_commentlock",
		"change_ticket", "view_ticket", "edit_all_post", "change_blogpost", "view_blogpost", "view_profile", "view_user",
		"restrict_user", "view_all_submission",
	},
}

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
	{"about", "Giới thiệu", "/about/", "^/about/$"},
}

type mockLesson struct {
	stage                         int
	slug, title, summary, content string
	problems                      []string // the first is required, the rest optional
	requires                      string
	draft                         bool
}

var stages = [][2]string{
	{"Những chương trình đầu tiên", "Nhập, xuất, biến và vòng lặp."},
	{"Kỹ thuật cốt lõi", "Tổng tiền tố, đồ thị và quy hoạch động."},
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
	{stage: 1, slug: "ban-nhap", title: "Bài học đang viết", summary: "Bản nháp, chỉ người soạn thấy.", content: "Chưa xong.", draft: true},
}
