package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/contest_format"
	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/lesson"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/CLAOJ/claoj/streak"
	"github.com/CLAOJ/claoj/suggestion"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	// profileOffset keeps judge_profile.id away from auth_user.id, as in
	// production: code that mixes the two up must fail here.
	profileOffset = 100
	testsPerCase  = 5 // the sample and four generated ones
	casePoints    = 20
	maxCasePoints = testsPerCase * casePoints
	day           = 24 * time.Hour
)

// seeder holds what later steps look up. The random source is fixed, so every
// seed gives the same data, with dates relative to now.
type seeder struct {
	db         *gorm.DB
	r          *rand.Rand
	now        time.Time
	orgProblem uint                      // private to an organization
	profiles   map[string]models.Profile // by username
	skill      map[uint]float64          // by profile id
	langs      map[string]uint
	problems   map[string]models.Problem
	types      map[string]uint // django_content_type ids of app judge
	orgs       []models.Organization
	planned    []plannedSubmission
}

type plannedSubmission struct {
	at      time.Time
	profile uint
	mock    mockProblem
	verdict string
	passed  int                          // cases, of testsPerCase
	part    *models.ContestParticipation // nil outside contests
	contest *models.Contest
	entry   models.ContestProblem
}

func seed(database *gorm.DB) error {
	s := &seeder{
		db: database.Session(&gorm.Session{Logger: logger.New(log.Default(), logger.Config{
			LogLevel: logger.Error, IgnoreRecordNotFoundError: true, // absent settings are normal here
		})}),
		r:        rand.New(rand.NewPCG(2026, 12)),
		now:      time.Now().UTC().Truncate(time.Second),
		profiles: map[string]models.Profile{}, skill: map[uint]float64{}, langs: map[string]uint{},
		problems: map[string]models.Problem{}, types: map[string]uint{},
	}
	for _, step := range []struct {
		name string
		run  func() error
	}{
		{"permissions", s.permissions}, {"languages and taxonomy", s.taxonomy}, {"users", s.users},
		{"problems", s.addProblems}, {"organizations", s.organizations}, {"practice", s.practice},
		{"contests", s.contests}, {"submissions", s.submissions}, {"scores", s.scores},
		{"posts, comments and tickets", s.community}, {"lessons", s.addLessons}, {"exams", s.addExams}, {"suggestions", s.addSuggestions},
	} {
		if err := step.run(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
		fmt.Println("dev-seed:", step.name)
	}
	return nil
}

func ptr[T any](v T) *T { return &v }

func (s *seeder) ago(d time.Duration) time.Time { return s.now.Add(-d) }

func (s *seeder) create(rows ...any) error {
	for _, row := range rows {
		if err := s.db.Omit("User", "Language", "Problem", "Organization").Create(row).Error; err != nil {
			return fmt.Errorf("%T: %w", row, err)
		}
	}
	return nil
}

// link adds rows to a many2many table.
func (s *seeder) link(table, left, right string, id uint, others ...uint) error {
	for _, other := range others {
		if err := s.db.Table(table).Create(map[string]any{left: id, right: other}).Error; err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
	}
	return nil
}

func (s *seeder) permissions() error {
	contentTypes := map[string]uint{}
	contentType := func(app, model string) (uint, error) {
		key := app + "." + model
		if id, ok := contentTypes[key]; ok {
			return id, nil
		}
		row := models.DjangoContentType{AppLabel: app, Model: model}
		if err := s.db.Create(&row).Error; err != nil {
			return 0, err
		}
		contentTypes[key] = row.ID
		if app == "judge" {
			s.types[model] = row.ID
		}
		return row.ID, nil
	}
	for _, model := range []string{"problem", "contest", "profile"} {
		if _, err := contentType("judge", model); err != nil {
			return err
		}
	}
	for _, p := range permissions {
		app, codename, _ := strings.Cut(p, ".")
		model := "problem" // only the app label matters for the custom ones
		if action, rest, ok := strings.Cut(codename, "_"); ok && !strings.Contains(rest, "_") &&
			slices.Contains([]string{"add", "change", "delete", "view"}, action) {
			model = rest
		}
		id, err := contentType(app, model)
		if err != nil {
			return err
		}
		if err := s.create(&models.AuthPermission{Name: "Can " + strings.ReplaceAll(codename, "_", " "), ContentTypeID: id, Codename: codename}); err != nil {
			return err
		}
	}
	if err := restriction.SeedPermission(s.db); err != nil {
		return err
	}
	if err := lesson.SeedPermissions(s.db); err != nil {
		return err
	}
	if err := exam.Seed(s.db); err != nil {
		return err
	}
	if err := auth.SeedSuggestionPermission(s.db); err != nil {
		return err
	}
	for name, codenames := range groupPermissions {
		group := models.AuthGroup{Name: name}
		if err := s.create(&group); err != nil {
			return err
		}
		var ids []uint
		if err := s.db.Model(&models.AuthPermission{}).Where("codename IN ?", codenames).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) != len(codenames) {
			return fmt.Errorf("group %s: %d of %d permissions exist", name, len(ids), len(codenames))
		}
		if err := s.link("auth_group_permissions", "group_id", "permission_id", group.ID, ids...); err != nil {
			return err
		}
	}
	for i, g := range groupStyles {
		var group models.AuthGroup
		if err := s.db.Where("name = ?", g[0]).First(&group).Error; err != nil {
			return err
		}
		if err := s.create(&models.PermissionGroupSetting{GroupID: group.ID, Position: i + 1, Style: g[1]}); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) taxonomy() error {
	for _, l := range languages {
		row := models.Language{Key: l[0], Name: l[1], ShortName: ptr(l[2]), CommonName: l[3], Ace: l[4], Pygments: l[5],
			Extension: l[6], Template: l[7], FileSizeLimit: 0, IncludeInProblem: true}
		if err := s.create(&row); err != nil {
			return err
		}
		s.langs[row.Key] = row.ID
	}
	for i, n := range navigation {
		if err := s.create(&models.NavigationBar{Key: n[0], Label: n[1], Path: n[2], Regex: n[3], Order: i + 1, Lft: 1, Rght: 2, TreeID: i + 1}); err != nil {
			return err
		}
	}
	page := models.FlatPage{URL: "/about/", Title: "Giới thiệu", Content: "Đây là bản CLAOJ chạy thử trên máy cá nhân, với dữ liệu giả."}
	if err := s.create(&page); err != nil {
		return err
	}
	return s.create(&models.FlatPageSite{FlatPageID: page.ID, SiteID: models.CMSSiteID},
		&models.License{Key: "CC-BY-4.0", Name: "Creative Commons BY 4.0", Display: "CC BY 4.0", Link: "https://creativecommons.org/licenses/by/4.0/"})
}

func (s *seeder) users() error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	for i, u := range users {
		joined := s.ago(time.Duration(200-i) * day)
		account := models.AuthUser{Username: u.username, Password: hash, FirstName: u.first, LastName: u.last,
			Email: u.username + "@example.com", IsActive: true, IsStaff: u.staff, IsSuperuser: u.superuser, DateJoined: joined}
		if err := s.create(&account); err != nil {
			return err
		}
		rank := "user"
		if u.superuser {
			rank = "admin"
		}
		profile := models.Profile{ID: account.ID + profileOffset, UserID: account.ID, Timezone: "Asia/Ho_Chi_Minh",
			LanguageID: s.langs["CPP17"], AceTheme: "auto", SiteTheme: "auto", DisplayRank: rank, MathEngine: "jax",
			LastAccess: s.ago(time.Duration(i) * time.Hour)}
		if u.skill > 0.9 {
			profile.About = ptr("Thích **quy hoạch động** và cà phê sữa đá.")
		}
		if err := s.create(&profile); err != nil {
			return err
		}
		s.profiles[u.username] = profile
		s.skill[profile.ID] = u.skill
		if u.group != "" {
			var group models.AuthGroup
			if err := s.db.Where("name = ?", u.group).First(&group).Error; err != nil {
				return err
			}
			if err := s.create(&models.AuthUserGroup{UserID: account.ID, GroupID: group.ID}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *seeder) addProblems() error {
	groupIDs, typeIDs := map[string]uint{}, map[string]uint{}
	for _, g := range groups {
		row := models.ProblemGroup{Name: g[0], FullName: g[1]}
		if err := s.create(&row); err != nil {
			return err
		}
		groupIDs[g[0]] = row.ID
	}
	for _, t := range types {
		row := models.ProblemType{Name: t[0], FullName: t[1]}
		if err := s.create(&row); err != nil {
			return err
		}
		typeIDs[t[0]] = row.ID
	}
	var allLangs []uint
	for _, id := range s.langs {
		allLangs = append(allLangs, id)
	}
	slices.Sort(allLangs)

	for i, m := range problems {
		p := models.Problem{Code: m.code, Name: m.name, Description: m.statement(), GroupID: groupIDs[m.group],
			TimeLimit: 1, MemoryLimit: 262144, Points: m.points, Partial: true, IsPublic: !m.hidden,
			Date: ptr(s.ago(time.Duration(150-i) * day)), Source: "Dữ liệu giả", LicenseID: ptr(uint(1))}
		if err := s.create(&p); err != nil {
			return err
		}
		s.problems[m.code] = p
		if err := s.link("judge_problem_types", "problem_id", "problemtype_id", p.ID, typeIDs[m.typ]); err != nil {
			return err
		}
		if err := s.link("judge_problem_authors", "problem_id", "profile_id", p.ID, s.profiles["setter"].ID); err != nil {
			return err
		}
		if err := s.link("judge_problem_allowed_languages", "problem_id", "language_id", p.ID, allLangs...); err != nil {
			return err
		}
		if err := s.testData(m, p.ID); err != nil {
			return fmt.Errorf("%s: %w", m.code, err)
		}
	}
	for _, code := range []string{"knapsack", "prefixsum"} {
		m := problems[slices.IndexFunc(problems, func(m mockProblem) bool { return m.code == code })]
		sol := models.Solution{ProblemID: s.problems[code].ID, IsPublic: true, IsOfficial: true, PublishOn: ptr(s.ago(60 * day)), Language: "vi",
			Summary: "Lời giải chuẩn.", Content: "## Lời giải\n\nXem code mẫu:\n\n```cpp\n" + m.cpp + "```"}
		if err := s.create(&sol); err != nil {
			return err
		}
		if err := s.link("judge_solution_authors", "solution_id", "profile_id", sol.ID, s.profiles["setter"].ID); err != nil {
			return err
		}
	}
	for code, role := range map[string]string{"palin": "curators", "fibmod": "curators", "knapsack": "testers"} {
		if err := s.link("judge_problem_"+role, "problem_id", "profile_id", s.problems[code].ID, s.profiles["moderator"].ID); err != nil {
			return err
		}
	}
	// Statements only, not in s.problems: nobody submits to these.
	for _, p := range []models.Problem{
		{Code: "suggested", Name: "Bài được đề xuất", SuggesterID: ptr(s.profiles["student"].ID)},
		{Code: "orgonly", Name: "Bài nội bộ của tổ chức", IsPublic: true, IsOrganizationPrivate: true},
	} {
		p.Description, p.Points, p.GroupID, p.TimeLimit, p.MemoryLimit = "Đề bài giả, không có bộ test.", 3, groupIDs[groups[0][0]], 1, 262144
		p.Date, p.Source = ptr(s.ago(5*day)), "Dữ liệu giả"
		if err := s.create(&p); err != nil {
			return err
		}
		if p.IsOrganizationPrivate {
			s.orgProblem = p.ID
			if err := s.link("judge_problem_authors", "problem_id", "profile_id", p.ID, s.profiles["setter"].ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// testData writes the cases where the API's editor and the judge read them.
func (s *seeder) testData(m mockProblem, id uint) error {
	files := map[string][]byte{}
	dir := filepath.Join("data", "problems", m.code, "testcase")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := s.create(&models.ProblemData{ProblemID: id, Checker: "standard", Grader: "standard", Zipfile: m.code + "/" + m.code + "_v2.zip"}); err != nil {
		return err
	}
	var cases []problemdata.Case
	for i := range testsPerCase {
		in := m.sampleIn
		if i > 0 {
			in = m.gen(s.r)
		}
		inName, outName := fmt.Sprintf("%d.in", i), fmt.Sprintf("%d.out", i)
		files[inName], files[outName] = []byte(in), []byte(m.solve(in))
		cases = append(cases, problemdata.Case{In: inName, Out: outName, Points: casePoints})
		if err := s.create(&models.ProblemTestCase{DatasetID: id, Order: i, Type: "C", InputFile: inName, OutputFile: outName, Points: ptr(float64(casePoints))}); err != nil {
			return err
		}
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	_, err := problemdata.Write(m.code, cases, func(name string) ([]byte, error) { return files[name], nil })
	return err
}

func (s *seeder) organizations() error {
	for _, o := range []struct {
		models.Organization
		members int
	}{
		{models.Organization{Name: "THPT Chuyên Thử Nghiệm", Slug: "chuyen-thu-nghiem", ShortName: "CTN", About: "Câu lạc bộ Tin học **mở cho mọi người**.", IsOpen: true}, 12},
		{models.Organization{Name: "Đội tuyển Tin học", Slug: "doi-tuyen", ShortName: "DT", About: "Nhóm kín, cần được duyệt."}, 5},
	} {
		org := o.Organization
		org.CreationDate = s.ago(180 * day)
		if err := s.create(&org); err != nil {
			return err
		}
		admin := s.profiles["setter"].ID
		if err := s.link("judge_organization_admins", "organization_id", "profile_id", org.ID, admin); err != nil {
			return err
		}
		members := []uint{admin}
		for _, u := range users[3:] {
			if u.skill > 0 && len(members) < o.members {
				members = append(members, s.profiles[u.username].ID)
			}
		}
		for _, id := range members {
			if err := models.AddOrganizationMember(s.db, id, org.ID); err != nil {
				return err
			}
		}
		// GORM writes the model's default (1) for an explicit false.
		if err := s.db.Model(&org).Updates(map[string]any{"is_unlisted": false, "member_count": len(members)}).Error; err != nil {
			return err
		}
		s.orgs = append(s.orgs, org)
	}
	// The closed one has a deputy, a request and somebody who was invited.
	team, setter := s.orgs[1].ID, s.profiles["setter"].ID
	deputy, invited := s.profiles["moderator"].ID, s.profiles["son_vu"].ID
	if err := errors.Join(models.AddOrganizationMember(s.db, deputy, team),
		s.db.Model(&models.Organization{}).Where("id = ?", team).Update("member_count", gorm.Expr("member_count + 1")).Error); err != nil {
		return err
	}
	if err := s.create(&models.OrganizationDeputy{OrganizationID: team, ProfileID: deputy, AppointedBy: setter, CreatedAt: s.ago(30 * day)}); err != nil {
		return err
	}
	if err := s.create(&models.OrganizationInvitation{OrganizationID: team, ProfileID: invited, InvitedBy: setter, State: models.InvitationWaiting,
		SentAt: s.ago(day), ExpiresAt: s.ago(-29 * day)}); err != nil {
		return err
	}
	return s.create(&models.OrganizationRequest{UserID: s.profiles["newbie"].ID, OrganizationID: team,
		Time: s.ago(2 * day), State: "P", Reason: "Em muốn tham gia đội tuyển ạ."})
}

// attempt plans one user's tries at one problem: some failures, then maybe an AC.
func (s *seeder) attempt(at time.Time, step time.Duration, base plannedSubmission) {
	skill, hard := s.skill[base.profile], base.mock.difficulty
	solves := s.r.Float64() < 0.35+skill-0.6*hard
	fails := s.r.IntN(2 + int(3*(1-skill)))
	if !solves {
		fails++
	}
	for i := range fails {
		sub := base
		sub.at = at.Add(time.Duration(i) * step)
		sub.verdict = []string{"WA", "WA", "WA", "TLE", "RTE", "CE"}[s.r.IntN(6)]
		if sub.verdict != "CE" {
			sub.passed = s.r.IntN(testsPerCase)
		}
		s.planned = append(s.planned, sub)
	}
	if solves {
		base.at, base.verdict, base.passed = at.Add(time.Duration(fails)*step), "AC", testsPerCase
		s.planned = append(s.planned, base)
	}
}

// round1 is the only contest the demo account took part in.
var round1 = []string{"aplusb", "maxarray", "prefixsum"}

func (s *seeder) practice() error {
	for _, u := range users {
		if u.skill == 0 {
			continue
		}
		id, solved := s.profiles[u.username].ID, 0
		for _, m := range problems {
			if m.hidden {
				continue
			}
			if u.username == "student" {
				// One new solve a day up to today: a live streak on the demo
				// account. Only first solves count, so round1's are left out.
				if !slices.Contains(round1, m.code) {
					s.planned = append(s.planned, plannedSubmission{at: s.ago(time.Duration(solved)*day + time.Minute), profile: id, mock: m, verdict: "AC", passed: testsPerCase})
					solved++
				}
				continue
			}
			if s.r.Float64() < 0.3+0.6*u.skill {
				at := s.ago(time.Duration(2+s.r.IntN(100))*day + time.Duration(s.r.IntN(86400))*time.Second)
				s.attempt(at, time.Duration(3+s.r.IntN(20))*time.Minute, plannedSubmission{profile: id, mock: m})
			}
		}
	}
	return nil
}

func (s *seeder) contests() error {
	tag := models.ContestTag{Name: "thu-nghiem", Color: "#2563eb", Description: "Kỳ thi giả"}
	if err := s.create(&tag); err != nil {
		return err
	}
	window := func(start time.Time, length time.Duration) models.Contest {
		return models.Contest{StartTime: start, EndTime: start.Add(length), IsVisible: true, ScoreboardVisibility: "V", UseClarifications: true, FormatName: "default", PointsPrecision: 3}
	}
	for _, c := range []struct {
		key, name string
		base      models.Contest
		format    string
		rated     bool
		problems  []string
		players   int
		orgOnly   bool
	}{
		{"round1", "CLAOJ Round 1", window(s.ago(75*day), 3*time.Hour), "default", true, round1, 17, false},
		{"round2", "CLAOJ Round 2", window(s.ago(40*day), 3*time.Hour), "ioi16", true, []string{"palin", "fibmod", "mazebfs", "knapsack"}, 14, false},
		{"icpc1", "Thi đồng đội ICPC", window(s.ago(15*day), 5*time.Hour), "icpc", false, []string{"maxarray", "mazebfs", "lis"}, 9, false},
		{"noibo", "Kiểm tra nội bộ", window(s.ago(8*day), 2*time.Hour), "default", false, []string{"palin", "prefixsum"}, 4, true},
		{"live", "Kỳ thi đang diễn ra", window(s.ago(time.Hour), 7*day), "default", true, []string{"digitsum", "coins"}, 8, false},
		{"round3", "CLAOJ Round 3", window(s.now.Add(3*day), 3*time.Hour), "default", true, []string{"digitsum", "coins"}, 0, false},
	} {
		contest := c.base
		contest.Key, contest.Name, contest.FormatName, contest.IsRated, contest.IsOrganizationPrivate = c.key, c.name, c.format, c.rated, c.orgOnly
		contest.Description = "Kỳ thi giả để thử nghiệm trên máy cá nhân.\n\n- Mỗi bài 100 điểm\n- Được nộp nhiều lần"
		contest.Summary = c.name
		if err := s.create(&contest); err != nil {
			return err
		}
		if err := s.link("judge_contest_authors", "contest_id", "profile_id", contest.ID, s.profiles["setter"].ID); err != nil {
			return err
		}
		if role := map[string]string{"round1": "curators", "round2": "testers", "live": "testers"}[c.key]; role != "" {
			if err := s.link("judge_contest_"+role, "contest_id", "profile_id", contest.ID, s.profiles["moderator"].ID); err != nil {
				return err
			}
		}
		if err := s.link("judge_contest_tags", "contest_id", "contesttag_id", contest.ID, tag.ID); err != nil {
			return err
		}
		if c.orgOnly {
			if err := s.link("judge_contest_organizations", "contest_id", "organization_id", contest.ID, s.orgs[1].ID); err != nil {
				return err
			}
			if err := s.link("judge_problem_organizations", "problem_id", "organization_id", s.orgProblem, s.orgs[1].ID); err != nil {
				return err
			}
		}
		var entries []models.ContestProblem
		for i, code := range c.problems {
			entry := models.ContestProblem{ContestID: contest.ID, ProblemID: s.problems[code].ID, Points: maxCasePoints, Partial: c.format != "icpc", Order: uint(i + 1)}
			if err := s.create(&entry); err != nil {
				return err
			}
			entries = append(entries, entry)
		}
		players := 0
		for _, u := range users {
			if u.skill == 0 || players == c.players || (u.username == "student" && c.key != "round1") {
				continue // the demo account can still join the running contest
			}
			players++
			// Everyone joins in the first minutes; the running one is an hour old.
			part := models.ContestParticipation{ContestID: contest.ID, UserID: s.profiles[u.username].ID,
				RealStart: contest.StartTime.Add(time.Duration(s.r.IntN(300)) * time.Second), FormatData: models.JSONField{}}
			if err := s.create(&part); err != nil {
				return err
			}
			length := min(contest.EndTime.Sub(contest.StartTime), 55*time.Minute)
			slot := length / time.Duration(len(entries))
			for i, entry := range entries {
				m := problems[slices.IndexFunc(problems, func(m mockProblem) bool { return m.code == c.problems[i] })]
				at := part.RealStart.Add(time.Duration(i)*slot + time.Duration(s.r.IntN(120))*time.Second)
				s.attempt(at, slot/12, plannedSubmission{profile: part.UserID, mock: m, part: &part, contest: &contest, entry: entry})
			}
		}
		if err := models.RefreshContestUserCount(s.db, contest.ID); err != nil {
			return err
		}
		switch c.key {
		case "live":
			if err := s.create(
				&models.ContestAnnouncement{ContestID: contest.ID, Title: "Chào mừng", Description: "Chúc các bạn làm bài tốt!", Date: contest.StartTime.Add(time.Minute)},
				&models.ContestClarification{ContestID: contest.ID, AuthorID: s.profiles["binh_tran"].ID, CreateTime: s.ago(30 * time.Minute),
					Question: "Bài Đổi tiền có được dùng một mệnh giá nhiều lần không ạ?", Answer: ptr("Có."), IsAnswered: true},
				&models.ContestClarification{ContestID: contest.ID, AuthorID: s.profiles["chi_le"].ID, CreateTime: s.ago(5 * time.Minute),
					Question: "Giới hạn thời gian là bao nhiêu ạ?"}); err != nil {
				return err
			}
		case "round3":
			for _, name := range []string{"an_nguyen", "binh_tran", "chi_le"} {
				if err := s.create(&models.ContestRegistration{ContestID: contest.ID, ProfileID: s.profiles[name].ID, CreatedAt: s.ago(day)}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *seeder) submissions() error {
	slices.SortStableFunc(s.planned, func(a, b plannedSubmission) int { return cmp.Compare(a.at.Unix(), b.at.Unix()) })
	for _, p := range s.planned {
		if p.at.After(s.now) {
			p.at = s.ago(time.Second)
		}
		language, source := "PY3", p.mock.wrong
		if p.verdict == "AC" {
			source = p.mock.py
			if s.r.IntN(3) > 0 {
				language, source = []string{"CPP17", "CPP20"}[s.r.IntN(2)], p.mock.cpp
			}
		}
		share := float64(p.passed) / testsPerCase
		sub := models.Submission{UserID: p.profile, ProblemID: s.problems[p.mock.code].ID, LanguageID: s.langs[language], Date: p.at,
			Status: "D", Result: ptr(p.verdict), JudgedDate: ptr(p.at.Add(3 * time.Second)), CurrentTestcase: testsPerCase,
			CasePoints: float64(p.passed * casePoints), CaseTotal: maxCasePoints, Points: ptr(p.mock.points * share),
			Time: ptr(0.02 + 0.3*s.r.Float64()), Memory: ptr(float64(3000 + s.r.IntN(9000)))}
		if p.verdict == "TLE" {
			sub.Time = ptr(1.0)
		}
		if p.contest != nil {
			sub.ContestObjectID = &p.contest.ID
		}
		if p.verdict == "CE" {
			source = "print('chưa xong'\n"
			sub.Status, sub.Time, sub.Memory, sub.Points = "CE", nil, nil, ptr(0.0)
			sub.CurrentTestcase, sub.CaseTotal = 0, 0
			sub.Error = ptr("SyntaxError: '(' was never closed")
		}
		if err := s.create(&sub); err != nil {
			return err
		}
		if err := s.create(&models.SubmissionSource{SubmissionID: sub.ID, Source: source}); err != nil {
			return err
		}
		if p.verdict != "CE" {
			if err := s.testCases(sub, p); err != nil {
				return err
			}
		}
		if p.contest != nil {
			points := share * float64(p.entry.Points)
			if !p.entry.Partial && p.passed < testsPerCase {
				points = 0
			}
			if err := s.db.Omit("Submission", "Problem", "Participation").Create(&models.ContestSubmission{SubmissionID: sub.ID,
				ProblemID: p.entry.ID, ParticipationID: p.part.ID, Points: points}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *seeder) testCases(sub models.Submission, p plannedSubmission) error {
	rows := make([]models.SubmissionTestCase, testsPerCase)
	for i := range rows {
		rows[i] = models.SubmissionTestCase{SubmissionID: sub.ID, Case: i + 1, Status: "AC", Time: ptr(*sub.Time * (0.5 + 0.1*float64(i))),
			Memory: sub.Memory, Points: ptr(float64(casePoints)), Total: ptr(float64(casePoints))}
		if i >= p.passed {
			rows[i].Status, rows[i].Points = p.verdict, ptr(0.0)
		}
	}
	return s.db.Omit("Submission").Create(&rows).Error
}

// scores fills every derived number with the code the API itself uses.
func (s *seeder) scores() error {
	var contests []models.Contest
	if err := s.db.Order("end_time").Find(&contests).Error; err != nil {
		return err
	}
	for i := range contests {
		var parts []models.ContestParticipation
		if err := s.db.Where("contest_id = ?", contests[i].ID).Find(&parts).Error; err != nil {
			return err
		}
		format := contest_format.GetFormat(contests[i].FormatName, &contests[i], contests[i].FormatConfig)
		for j := range parts {
			if err := format.UpdateParticipation(&parts[j]); err != nil {
				return err
			}
		}
	}
	for _, p := range s.problems {
		if err := scoring.UpdateProblemStats(s.db, p.ID); err != nil {
			return err
		}
	}
	for _, p := range s.profiles {
		if err := scoring.CalculateProfilePoints(s.db, p.ID); err != nil {
			return err
		}
	}
	for _, o := range s.orgs {
		if err := scoring.CalculateOrganizationPoints(s.db, o.ID); err != nil {
			return err
		}
	}
	if err := achievement.Seed(s.db); err != nil {
		return err
	}
	for _, c := range contests {
		if c.IsRated && c.EndTime.Before(s.now) {
			if err := jobs.RateFrom(s.db, c.ID); err != nil {
				return err
			}
		}
	}
	if err := streak.Sweep(s.db, s.now); err != nil {
		return err
	}
	if _, err := contribution.FixDrift(s.db); err != nil {
		return err
	}
	return achievement.Backfill(s.db)
}

func (s *seeder) community() error {
	setter, moderator := s.profiles["setter"].ID, s.profiles["moderator"].ID
	var pages []string
	for i, b := range []models.BlogPost{
		{Title: "Chào mừng đến với CLAOJ", Slug: "chao-mung", Sticky: true, Content: "Đây là dữ liệu giả để thử nghiệm.\n\nCông thức: $E = mc^2$.", Summary: "Bài viết ghim."},
		{Title: "Kết quả CLAOJ Round 2", Slug: "ket-qua-round-2", Content: "Cảm ơn các bạn đã tham gia **CLAOJ Round 2**.", Summary: "Tổng kết kỳ thi."},
		{Title: "Lịch luyện tập tháng này", Slug: "lich-luyen-tap", Content: "| Tuần | Chủ đề |\n|---|---|\n| 1 | Đồ thị |\n| 2 | Quy hoạch động |"},
	} {
		b.Visible, b.GlobalPost, b.PublishOn, b.Score = true, true, s.ago(time.Duration(70-30*i)*day), 3-i
		if err := s.create(&b); err != nil {
			return err
		}
		if err := s.link("judge_blogpost_authors", "blogpost_id", "profile_id", b.ID, setter); err != nil {
			return err
		}
		for _, u := range users[5 : 8-i] {
			if err := s.db.Omit("Blog", "Voter").Create(&models.BlogVote{BlogID: b.ID, VoterID: s.profiles[u.username].ID, Score: 1}).Error; err != nil {
				return err
			}
		}
		pages = append(pages, fmt.Sprintf("b:%d", b.ID))
	}

	// One tree per page: a comment with a reply.
	for i, page := range append(pages, "p:aplusb", "p:mazebfs", "c:round1") {
		author, replier := s.profiles[users[5+i].username].ID, s.profiles[users[8+i].username].ID
		at := s.ago(time.Duration(9-i) * day)
		root := models.Comment{AuthorID: author, Time: at, Page: page, Body: "Bài này hay quá, cảm ơn ban ra đề!", Score: 1, Revisions: 1, Lft: 1, Rght: 4, TreeID: i + 1}
		if err := s.db.Omit("Author", "Parent").Create(&root).Error; err != nil {
			return err
		}
		reply := models.Comment{AuthorID: replier, Time: at.Add(time.Hour), Page: page, Body: "Mình cũng thấy vậy.", ParentID: &root.ID, Revisions: 1, Lft: 2, Rght: 3, TreeID: i + 1, Level: 1}
		if err := s.db.Omit("Author", "Parent").Create(&reply).Error; err != nil {
			return err
		}
		if err := s.db.Omit("Comment", "Voter").Create(&models.CommentVote{CommentID: root.ID, VoterID: replier, Score: 1}).Error; err != nil {
			return err
		}
	}

	for i, t := range []struct {
		from, problem, title, body, answer string
	}{
		{"student", "mazebfs", "Đề bài chưa rõ", "Có được đi chéo không ạ?", ""},
		{"lan_ho", "knapsack", "Sai giới hạn", "Giới hạn trong đề hình như thiếu.", "Đã sửa, cảm ơn bạn."},
	} {
		at := s.ago(time.Duration(4+i) * day)
		reporter := s.profiles[t.from].ID
		ticket := models.Ticket{Title: t.title, UserID: reporter, Time: at, ContentTypeID: s.types["problem"], ObjectID: s.problems[t.problem].ID}
		if err := s.db.Omit("User", "Messages", "Assignees").Create(&ticket).Error; err != nil {
			return err
		}
		if err := s.db.Omit("User", "Ticket").Create(&models.TicketMessage{TicketID: ticket.ID, UserID: reporter, Body: t.body, Time: at}).Error; err != nil {
			return err
		}
		if t.answer == "" {
			continue
		}
		if err := s.db.Omit("User", "Ticket").Create(&models.TicketMessage{TicketID: ticket.ID, UserID: moderator, Body: t.answer, Time: at.Add(time.Hour)}).Error; err != nil {
			return err
		}
		if err := s.link("judge_ticket_assignees", "ticket_id", "profile_id", ticket.ID, moderator); err != nil {
			return err
		}
		if err := s.db.Model(&ticket).Update("is_open", false).Error; err != nil { // the model's default is 1
			return err
		}
	}
	// notification.user_id is an auth_user id.
	return s.create(&models.Notification{UserID: s.profiles["student"].UserID, Type: "contest", Title: "Kỳ thi đang diễn ra",
		Message: "Bạn có thể tham gia ngay bây giờ.", Link: "/contest/live", CreatedAt: s.ago(time.Hour)})
}

// addSuggestions leaves one of each kind waiting for a review.
func (s *seeder) addSuggestions() error {
	for i, x := range []struct {
		from, kind string
		content    suggestion.Content
	}{
		{"an_nguyen", models.SuggestProblem, suggestion.Content{Problem: &suggestion.Problem{Name: "Chia kẹo",
			Statement: "Có $n$ viên kẹo chia đều cho $k$ bạn. In ra số kẹo còn thừa.\n\n## Input\n\nHai số nguyên $n$, $k$.\n\n## Output\n\nSố kẹo còn thừa.",
			Solution:  "In ra n mod k."}}},
		{"chi_le", models.SuggestExam, suggestion.Content{Exam: &suggestion.Exam{Name: "Chọn đội tuyển tỉnh 2026", Date: "2026-10-05",
			CategoryName: "Chọn đội tuyển", Paper: suggestion.Material{Link: "https://drive.example.com/de-thi.pdf"},
			Problems: []suggestion.ExamProblem{{Problem: suggestion.Problem{Name: "Dãy số"}, Points: 6}, {Problem: suggestion.Problem{Name: "A cộng B"}, Existing: "aplusb", Points: 4}}}}},
		{"binh_tran", models.SuggestOrganization, suggestion.Content{Organization: &suggestion.Organization{Name: "CLB Tin học Trấn Biên", Slug: "clb-tin-tran-bien",
			About:   "Câu lạc bộ Tin học của học sinh trường THPT Trấn Biên, sinh hoạt vào chiều thứ bảy hằng tuần.",
			Purpose: "Tổ chức kỳ thi nội bộ hằng tháng cho thành viên.", Logo: "/org-icons/emoji-laptop.svg"}}},
	} {
		author, at := s.profiles[x.from].ID, s.ago(time.Duration(3-i)*day)
		contacts := []suggestion.Contact{}
		if x.kind != models.SuggestOrganization {
			contacts = append(contacts, suggestion.Contact{Type: "email", Value: x.from + "@example.com"})
		}
		row := models.Suggestion{Kind: x.kind, AuthorID: author, State: models.SuggestionWaiting, Title: x.content.Title(), Version: 1,
			Content: suggestion.JSON(x.content), Contacts: suggestion.JSON(contacts), Notes: "[]", SentAt: at, CreatedAt: at}
		if err := s.create(&row); err != nil {
			return err
		}
		if err := s.create(&models.SuggestionEvent{SuggestionID: row.ID, ActorID: author, Action: "sent", CreatedAt: at}); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) addLessons() error {
	if err := lesson.SeedCourses(s.db); err != nil {
		return err
	}
	for i, course := range courses {
		course.Position = i + 2
		if err := s.create(&course); err != nil {
			return err
		}
	}
	stageIDs := make([]uint, len(stages))
	for i, row := range stages {
		if err := s.create(&row); err != nil {
			return err
		}
		stageIDs[i] = row.ID
	}
	bySlug := map[string]uint{}
	for i, l := range lessons {
		row := models.Lesson{StageID: stageIDs[l.stage], Slug: l.slug, Title: l.title, Summary: l.summary, Content: l.content, Position: i + 1,
			AuthorID: ptr(s.profiles["setter"].ID), IsPublic: !l.draft, Version: 1, CreatedAt: s.ago(30 * day), UpdatedAt: s.ago(20 * day)}
		if !l.draft {
			row.PublishedAt = ptr(s.ago(20 * day))
		}
		if err := s.create(&row); err != nil {
			return err
		}
		bySlug[l.slug] = row.ID
		for j, code := range l.problems {
			if err := s.create(&models.LessonProblem{LessonID: row.ID, ProblemID: s.problems[code].ID, Position: j + 1, IsRequired: j == 0}); err != nil {
				return err
			}
		}
		if l.requires != "" {
			if err := s.create(&models.LessonRequirement{LessonID: row.ID, RequiresID: bySlug[l.requires]}); err != nil {
				return err
			}
		}
	}
	for i, t := range []struct {
		models.LessonTrack
		items map[string]int
	}{
		{models.LessonTrack{Slug: "tin-hoc-tre", Title: "Tin học trẻ", Summary: "Ôn thi từ con số không.", Note: "Dữ liệu giả.", Kind: "exam"},
			map[string]int{"nhap-xuat": 1, "vong-lap": 1, "tong-tien-to": 2, "quy-hoach-dong": 3}},
		{models.LessonTrack{Slug: "do-thi", Title: "Đồ thị", Summary: "Chuyên đề đồ thị.", Kind: "topic", AfterLessonID: ptr(bySlug["vong-lap"])},
			map[string]int{"bfs": 1}},
	} {
		track := t.LessonTrack
		track.Position, track.IsPublic, track.Version = i+1, true, 1
		if err := s.create(&track); err != nil {
			return err
		}
		for slug, level := range t.items {
			if err := s.create(&models.LessonTrackItem{TrackID: track.ID, LessonID: bySlug[slug], Level: level}); err != nil {
				return err
			}
		}
	}
	return s.create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: s.profiles["student"].ID, CreatedAt: s.ago(6 * day)})
}

func (s *seeder) addExams() error {
	group := models.ProblemGroup{Name: "exam", FullName: "HSG Tỉnh"}
	if err := s.create(&group); err != nil {
		return err
	}
	for i, p := range examProblems {
		row := models.Problem{Code: p[0], Name: p[1], Description: "Đề bài giả, không có bộ test.", GroupID: group.ID, TimeLimit: 1,
			MemoryLimit: 262144, Points: float64(i + 1), IsPublic: true, Date: ptr(s.ago(5 * day)), Source: "Dữ liệu giả"}
		if err := s.create(&row); err != nil {
			return err
		}
	}

	var categories []models.ExamCategory
	if err := s.db.Find(&categories).Error; err != nil {
		return err
	}
	categoryIDs := map[string]uint{}
	for _, c := range categories {
		categoryIDs[c.Slug] = c.ID
	}
	for _, m := range exams {
		row := models.Exam{Slug: m.slug, Name: m.name, CategoryID: categoryIDs[m.category], Year: m.year, Place: m.place, Note: m.note,
			Cutoffs: m.cutoffs, IsPublic: !m.draft, Version: 1, CreatedAt: s.ago(10 * day), UpdatedAt: s.ago(9 * day)}
		switch {
		case m.place != "":
			row.Scope = "province"
		case m.category == "hsg-quoc-gia":
			row.Scope = "national"
		}
		if m.date != "" {
			date, err := time.Parse(time.DateOnly, m.date)
			if err != nil {
				return err
			}
			row.Date = &date
		}
		if m.original > 0 {
			row.OriginalCount = ptr(m.original)
		}
		if m.duration > 0 {
			row.Duration = ptr(m.duration)
		}
		if !m.draft {
			row.PublishedAt = ptr(s.ago(9 * day))
		}
		if err := s.create(&row); err != nil {
			return err
		}
		position := 0
		for d, codes := range m.days {
			for _, code := range codes {
				id := s.problems[code].ID
				if code == "orgonly" {
					id = s.orgProblem
				}
				position++
				item := models.ExamProblem{ExamID: row.ID, ProblemID: id, Position: position}
				if len(m.days) > 1 {
					item.Day = d + 1
				}
				if m.scores != nil {
					item.MaxScore = &m.scores[position-1]
				}
				if err := s.create(&item); err != nil {
					return err
				}
			}
		}
	}
	return s.addExamAttempts()
}

// addExamAttempts gives the student two ended mock exams: one around a
// submission that is already there, and an empty one the day before.
func (s *seeder) addExamAttempts() error {
	var e models.Exam
	if err := s.db.Where("slug = ?", "ts10-dak-lak-2025").Take(&e).Error; err != nil {
		return err
	}
	var problems []models.ExamProblem
	if err := s.db.Where("exam_id = ?", e.ID).Order("position").Find(&problems).Error; err != nil {
		return err
	}
	ids := make([]uint, len(problems))
	for i, p := range problems {
		ids[i] = p.ProblemID
	}
	student := s.profiles["student"].ID
	var last models.Submission
	if err := s.db.Where("user_id = ? AND problem_id IN ? AND date < ?", student, ids, s.ago(4*time.Hour)).Order("date DESC").Take(&last).Error; err != nil {
		return err
	}
	for i, mode := range []string{models.ExamModeExam, models.ExamModePractice} {
		start := last.Date.Add(-40*time.Minute - time.Duration(i)*day).Truncate(time.Second)
		a := models.ExamAttempt{UserID: student, ExamID: e.ID, ExamName: e.Name, Mode: mode, Minutes: 150,
			StartedAt: start, EndsAt: start.Add(time.Duration(150-60*i) * time.Minute)}
		if err := s.create(&a); err != nil {
			return err
		}
		for _, p := range problems {
			if err := s.create(&models.ExamAttemptProblem{AttemptID: a.ID, ProblemID: p.ProblemID, Position: p.Position, MaxScore: *p.MaxScore}); err != nil {
				return err
			}
		}
	}
	return nil
}
