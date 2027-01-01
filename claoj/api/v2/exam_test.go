package v2

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// openExamDB is in-memory SQLite, or a database of its own on the MariaDB server
// in EXAM_TEST_DSN, such as root:pw@tcp(127.0.0.1:3306)/, dropped afterwards.
func openExamDB(t *testing.T) *gorm.DB {
	t.Helper()
	quiet := &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)}
	server := os.Getenv("EXAM_TEST_DSN")
	if server == "" {
		database, err := gorm.Open(sqlite.Open(":memory:"), quiet)
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		sqlDB.SetMaxOpenConns(1)
		return database
	}
	open := func(name string) *gorm.DB {
		database, err := gorm.Open(mysql.Open(strings.TrimSuffix(server, "/")+"/"+name+"?charset=utf8mb4&parseTime=True&loc=UTC"), quiet)
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		t.Cleanup(func() { sqlDB.Close() })
		return database
	}
	random := make([]byte, 6)
	_, err := rand.Read(random)
	require.NoError(t, err)
	name := "exam_test_" + hex.EncodeToString(random)
	admin := open("")
	require.NoError(t, admin.Exec("CREATE DATABASE "+name+" COLLATE utf8mb4_general_ci").Error)
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name) })
	return open(name)
}

type examFixture struct {
	users    map[string]models.AuthUser
	profiles map[string]models.Profile
	problems map[string]models.Problem
	cats     map[string]uint
	exams    map[string]uint
}

var examPerms = map[string][]string{
	"editor": {"judge.edit_exam"}, "publisher": {"judge.publish_exam"}, "staff": {"judge.view_all_submission"},
}

// setupExamDB seeds problems a1 to a5 (public), org (organization-private, seen
// by member) and hid (not public, seen by tester), and these exams:
//
//	ts10   TS10 Đắk Lắk 2023, dak-lak, a1 org hid a2, 5 originally
//	la     HSG9 Long An 2024, long-an, a3 on day 1, a4 on day 2
//	tn     HSG9 Tây Ninh 2025, tay-ninh, a5
//	olp    Olympic 30/4 2024, national, a1
//	secret TS10 Huế 2026, hue, hid only
//	draft  TS10 Cà Mau 2027, a draft with a1
func setupExamDB(t *testing.T) examFixture {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database := openExamDB(t)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{},
		&models.Solution{}, &models.Submission{}, &models.Contest{}, &models.ContestProblem{}, &models.ContestParticipation{},
		&models.ExamCategory{}, &models.Exam{}, &models.ExamProblem{}, &models.ExamSlug{}, &models.ExamSuggestionDismissal{},
		&models.ContestRegistration{}, &models.ExamAttempt{}, &models.ExamAttemptProblem{}, &models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.Language{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}, &models.Judge{}, &models.SubmissionSource{}, &models.SubmissionTestCase{}, &models.ContestSubmission{},
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Comment{}, &models.BlogPost{}, &models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{}, &models.ProblemTestCase{},
	))
	db.DB = database
	for _, table := range []string{"testers", "view_contest_submissions"} {
		if !database.Migrator().HasTable("judge_contest_" + table) {
			require.NoError(t, database.Exec("CREATE TABLE judge_contest_"+table+" (contest_id INT, profile_id INT)").Error)
		}
	}

	// An account without a profile, so that no profile id equals its user id.
	require.NoError(t, db.DB.Create(&models.AuthUser{Username: "noprofile"}).Error)
	fx := examFixture{map[string]models.AuthUser{}, map[string]models.Profile{}, map[string]models.Problem{},
		map[string]uint{}, map[string]uint{}}
	for _, name := range []string{"student", "member", "tester", "editor", "publisher", "staff", "admin"} {
		fx.users[name], fx.profiles[name] = seedAccount(t, name, false, false)
	}

	group := models.ProblemGroup{Name: "hsg", FullName: "HSG Tỉnh"}
	require.NoError(t, db.DB.Create(&group).Error)
	for i, code := range []string{"a1", "a2", "a3", "a4", "a5", "org", "hid"} {
		p := models.Problem{Code: code, Name: "Problem " + code, Points: float64(i + 1), AcRate: 50, GroupID: group.ID,
			IsPublic: code != "hid", IsOrganizationPrivate: code == "org"}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		require.NoError(t, db.DB.Model(&p).UpdateColumns(map[string]any{"is_public": p.Code != "hid", "is_organization_private": p.Code == "org"}).Error)
		fx.problems[code] = p
	}
	org := models.Organization{Name: "Org", Slug: "org", ShortName: "org"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&org).Error)
	link := func(table string, row map[string]any) { require.NoError(t, db.DB.Table(table).Create(row).Error) }
	link("judge_problem_organizations", map[string]any{"problem_id": fx.problems["org"].ID, "organization_id": org.ID})
	link("judge_profile_organizations", map[string]any{"profile_id": fx.profiles["member"].ID, "organization_id": org.ID})
	link("judge_problem_testers", map[string]any{"problem_id": fx.problems["hid"].ID, "profile_id": fx.profiles["tester"].ID})

	for i, slug := range []string{"ts10", "hsg9", "olympic"} {
		cat := models.ExamCategory{Slug: slug, Name: map[string]string{"ts10": "Tuyển sinh 10", "hsg9": "HSG THCS", "olympic": "Olympic 30/4"}[slug], Position: i + 1}
		require.NoError(t, db.DB.Create(&cat).Error)
		fx.cats[slug] = cat.ID
	}
	five := 5
	fx.addExam(t, models.Exam{Slug: "ts10", Name: "TS10 Đắk Lắk 2023", Year: 2023, Scope: "province", Place: "dak-lak", OriginalCount: &five, IsPublic: true, Note: "Ghi chú"},
		"ts10", "a1", "org", "hid", "a2")
	fx.addExam(t, models.Exam{Slug: "la", Name: "HSG9 Long An 2024", Year: 2024, Scope: "province", Place: "long-an", IsPublic: true}, "hsg9", "a3", "a4")
	require.NoError(t, db.DB.Exec("UPDATE exam_problem SET day = position WHERE exam_id = ?", fx.exams["la"]).Error)
	fx.addExam(t, models.Exam{Slug: "tn", Name: "HSG9 Tây Ninh 2025", Year: 2025, Scope: "province", Place: "tay-ninh", IsPublic: true}, "hsg9", "a5")
	fx.addExam(t, models.Exam{Slug: "olp", Name: "Olympic 30/4 2024", Year: 2024, Scope: "national", IsPublic: true}, "olympic", "a1")
	fx.addExam(t, models.Exam{Slug: "secret", Name: "TS10 Huế 2026", Year: 2026, Scope: "province", Place: "hue", IsPublic: true}, "ts10", "hid")
	fx.addExam(t, models.Exam{Slug: "draft", Name: "TS10 Cà Mau 2027", Year: 2027, Scope: "province", Place: "ca-mau"}, "ts10", "a1")
	return fx
}

func (fx examFixture) addExam(t *testing.T, e models.Exam, category string, codes ...string) {
	t.Helper()
	e.CategoryID, e.Version = fx.cats[category], 1
	if e.IsPublic {
		now := time.Now()
		e.PublishedAt = &now
	}
	require.NoError(t, db.DB.Create(&e).Error)
	fx.exams[e.Slug] = e.ID
	for i, code := range codes {
		require.NoError(t, db.DB.Create(&models.ExamProblem{ExamID: e.ID, ProblemID: fx.problems[code].ID, Position: i + 1}).Error)
	}
}

// call runs a request as a user of the fixture, or as a guest for "".
func (fx examFixture) call(t *testing.T, as, method, route, target string, body any, h gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	raw := ""
	if body != nil {
		raw = toJSON(t, body)
	}
	if as == "" {
		return doRequest(cmsRouter(0, method, route, h), method, target, raw)
	}
	access := &auth.UserAccess{UserID: fx.users[as].ID, IsActive: true, IsSuperuser: as == "admin", Perms: auth.PermSet{}}
	for _, p := range examPerms[as] {
		access.Perms[p] = struct{}{}
	}
	return doRequest(authedRouter(fx.users[as].ID, method, route, func(c *gin.Context) {
		c.Set("django_access", access)
		h(c)
	}), method, target, raw)
}

func (fx examFixture) submit(t *testing.T, as, code, result string, points float64, archived bool) {
	t.Helper()
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
		UserID: fx.profiles[as].ID, ProblemID: fx.problems[code].ID, Date: time.Now(), Result: &result,
		CasePoints: points, CaseTotal: 100, IsArchived: archived,
	}).Error)
}

type examListBody struct {
	Data       []examOut           `json:"data"`
	Total      int                 `json:"total"`
	Categories []examCategoryFacet `json:"categories"`
	Years      []examYearFacet     `json:"years"`
	Places     []examPlaceFacet    `json:"places"`
}

func (b examListBody) slugs() string {
	out := []string{}
	for _, e := range b.Data {
		out = append(out, e.Slug)
	}
	return strings.Join(out, " ")
}

func (fx examFixture) list(t *testing.T, as, query string) examListBody {
	t.Helper()
	w := fx.call(t, as, http.MethodGet, "/exams", "/exams?"+query, nil, ExamList)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body examListBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

type examDetailBody struct {
	examOut
	Problems []examProblemRow `json:"problems"`
	Note     string           `json:"note"`
}

func (b examDetailBody) codes() string {
	out := []string{}
	for _, p := range b.Problems {
		out = append(out, p.Code)
	}
	return strings.Join(out, " ")
}

func (fx examFixture) detail(t *testing.T, as, slug string) (examDetailBody, int) {
	t.Helper()
	w := fx.call(t, as, http.MethodGet, "/exam/:slug", "/exam/"+slug, nil, ExamDetail)
	var body examDetailBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body, w.Code
}

func TestExamListOrderAndPages(t *testing.T) {
	fx := setupExamDB(t)
	date := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	require.NoError(t, db.DB.Model(&models.Exam{}).Where("slug = ?", "olp").Update("date", date).Error)

	got := fx.list(t, "", "")
	require.Equal(t, "tn olp la ts10", got.slugs(), "year, then known dates, then name")
	require.Equal(t, 4, got.Total)
	require.Equal(t, "2024-03-05", *got.Data[1].Date)
	require.Nil(t, got.Data[1].Place)
	require.Equal(t, "Đắk Lắk", got.Data[3].Place.Name)
	require.Equal(t, 1.0, got.Data[3].PointsMin)
	require.Equal(t, 2.0, got.Data[3].PointsMax)

	got = fx.list(t, "", "page=2&page_size=3")
	require.Equal(t, "ts10", got.slugs())
	require.Equal(t, 4, got.Total)
	require.Empty(t, fx.list(t, "", "page=9").Data)
}

// People count once, from a quarter of the time on, and one who finished early by
// the time they took.
func TestExamTakers(t *testing.T) {
	fx := setupExamDB(t)
	sit := func(exam, who string, began, lasted time.Duration, minutes int) {
		t.Helper()
		start := time.Now().UTC().Add(-began)
		require.NoError(t, db.DB.Create(&models.ExamAttempt{ExamID: fx.exams[exam], UserID: fx.profiles[who].ID, ExamName: exam, Mode: "ioi", Minutes: minutes, StartedAt: start, EndsAt: start.Add(lasted)}).Error)
	}
	const day = 24 * time.Hour
	sit("la", "student", day, 40*time.Minute, 150)
	sit("la", "student", 2*day, 150*time.Minute, 150) // again
	sit("la", "member", day, 37*time.Minute, 150)
	sit("la", "editor", day, 37*time.Minute+30*time.Second, 150) // exactly a quarter
	sit("ts10", "tester", 10*time.Minute, time.Hour, 60)         // runs, too short so far
	sit("olp", "tester", 16*time.Minute, time.Hour, 60)          // runs

	got := fx.list(t, "", "sort=takers")
	require.Equal(t, "la olp tn ts10", got.slugs(), "equal ones keep the usual order")
	require.Equal(t, []int{2, 1, 0, 0}, []int{got.Data[0].TakerCount, got.Data[1].TakerCount, got.Data[2].TakerCount, got.Data[3].TakerCount})
	require.Equal(t, "tn la olp ts10", fx.list(t, "", "").slugs())
	require.Equal(t, "tn", fx.list(t, "", "sort=takers&page=2&page_size=2").Data[0].Slug)
}

func TestExamVisibility(t *testing.T) {
	fx := setupExamDB(t)
	for as, want := range map[string]struct {
		codes  string
		secret bool
	}{
		"": {"a1 a2", false}, "student": {"a1 a2", false}, "editor": {"a1 a2", false},
		"member": {"a1 org a2", false}, "tester": {"a1 hid a2", true},
	} {
		got, code := fx.detail(t, as, "ts10")
		require.Equal(t, http.StatusOK, code)
		require.Equal(t, want.codes, got.codes(), as)
		require.Equal(t, len(got.Problems), got.ProblemCount)
		require.Equal(t, 5, *got.OriginalCount)
		require.Equal(t, "Ghi chú", got.Note)

		list := fx.list(t, as, "")
		require.Equal(t, want.secret, strings.Contains(list.slugs(), "secret"), as)
		require.Equal(t, len(got.Problems), list.Data[len(list.Data)-1].ProblemCount, as)
		_, code = fx.detail(t, as, "secret")
		require.Equal(t, want.secret, code == http.StatusOK, as)
		for _, slug := range []string{"draft", "nope"} {
			_, code = fx.detail(t, as, slug)
			require.Equal(t, http.StatusNotFound, code)
		}
		// The place of the hidden exam and the category count give nothing away.
		hue := false
		for _, p := range list.Places {
			hue = hue || p.Code == "hue"
			require.NotEqual(t, "ca-mau", p.Code, "the draft's place")
		}
		require.Equal(t, want.secret, hue, as)
		if !want.secret {
			require.Equal(t, 1, list.Categories[0].Count)
		}
	}
	draft := fx.call(t, "", http.MethodGet, "/exam/:slug", "/exam/draft", nil, ExamDetail).Body.String()
	require.Equal(t, fx.call(t, "", http.MethodGet, "/exam/:slug", "/exam/nope", nil, ExamDetail).Body.String(), draft)
}

func TestExamDaysAndFormerAddress(t *testing.T) {
	fx := setupExamDB(t)
	require.NoError(t, db.DB.Create(&models.ExamSlug{Slug: "old", ExamID: fx.exams["la"]}).Error)
	require.NoError(t, db.DB.Create(&models.ExamSlug{Slug: "old-draft", ExamID: fx.exams["draft"]}).Error)
	got, code := fx.detail(t, "", "old")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "la", got.Slug)
	require.Equal(t, []int{1, 2}, []int{got.Problems[0].Day, got.Problems[1].Day})
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", got.Problems[0].Code).First(&p).Error)
	require.Equal(t, p.ID, got.Problems[0].ID, "for the contest form")
	_, code = fx.detail(t, "", "old-draft")
	require.Equal(t, http.StatusNotFound, code)
}

func TestExamSearchAndFacets(t *testing.T) {
	fx := setupExamDB(t)
	for query, want := range map[string]string{
		"dak lak ts10": "ts10", "Đắk Lắk": "ts10", "HSG9 2025": "tn", "hsg9 long": "la", "hsg9 2023": "",
		"tuyen sinh": "ts10", "30/4": "olp", "hsg thcs": "tn la",
	} {
		require.Equal(t, want, fx.list(t, "", "search="+url.QueryEscape(query)).slugs(), query)
	}
	require.Equal(t, "tn la", fx.list(t, "", "place=tay-ninh").slugs(), "a present province includes the merged ones")
	require.Equal(t, "la", fx.list(t, "", "place=long-an").slugs())
	require.Equal(t, "la", fx.list(t, "", "category=hsg9&year=2024").slugs())
	require.Empty(t, fx.list(t, "", "year=abc").Data)
	require.Empty(t, fx.list(t, "", "category=nope").Data)

	got := fx.list(t, "", "category=hsg9")
	require.Equal(t, []examYearFacet{{2025, 1}, {2024, 1}}, got.Years)
	require.Len(t, got.Categories, 3, "a facet ignores its own filter")
	require.Equal(t, 2024, got.Categories[1].FirstYear)
	require.Equal(t, 2025, got.Categories[1].LastYear)
	require.Equal(t, "tay-ninh", got.Places[0].Code)
	require.Equal(t, 2, got.Places[0].Count)
	require.Equal(t, "Tây Ninh", got.Places[1].MergedInto)

	got = fx.list(t, "", "category=olympic&year=2023&place=long-an")
	require.Empty(t, got.Data)
	require.Contains(t, got.Years, examYearFacet{2023, 0}, "a chosen value stays")
	require.Equal(t, 0, got.Places[0].Count)

	// SC-005: every value offered leads somewhere, also with other filters set.
	for _, base := range []string{"", "category=hsg9", "year=2024", "place=tay-ninh", "search=hsg9"} {
		b := fx.list(t, "", base)
		try := func(n int, param string) {
			require.Len(t, fx.list(t, "", param+"&"+base).Data, n, "%s with %s", param, base)
		}
		if !strings.Contains(base, "category") {
			for _, v := range b.Categories {
				try(v.Count, "category="+v.Slug)
			}
		}
		if !strings.Contains(base, "year") {
			for _, v := range b.Years {
				try(v.Count, fmt.Sprintf("year=%d", v.Year))
			}
		}
		if !strings.Contains(base, "place") {
			for _, v := range b.Places {
				try(v.Count, "place="+v.Code)
			}
		}
	}
}

func TestExamProgress(t *testing.T) {
	fx := setupExamDB(t)
	fx.submit(t, "student", "a1", "WA", 0, false)
	fx.submit(t, "student", "a1", "AC", 100, false)
	fx.submit(t, "student", "a2", "AC", 50, false) // partial
	fx.submit(t, "student", "a5", "AC", 100, true) // archived
	fx.submit(t, "student", "hid", "AC", 100, false)
	fx.submit(t, "member", "a3", "AC", 100, false)

	got, _ := fx.detail(t, "student", "ts10")
	require.Equal(t, 1, got.SolvedCount)
	require.True(t, got.Problems[0].IsSolved)
	require.False(t, got.Problems[1].IsSolved)
	require.True(t, got.Problems[1].IsAttempted)
	got, _ = fx.detail(t, "", "ts10")
	require.False(t, got.Problems[0].IsAttempted)

	// SC-007: the marks of the exams and of the problem list agree.
	w := fx.call(t, "student", http.MethodGet, "/problems", "/problems", nil, ProblemList)
	var problems struct{ Data []problemListItem }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &problems))
	solved := map[string]bool{}
	for _, p := range problems.Data {
		solved[p.Code] = p.IsSolved
	}
	for _, e := range fx.list(t, "student", "").Data {
		d, _ := fx.detail(t, "student", e.Slug)
		n := 0
		for _, p := range d.Problems {
			require.Equal(t, solved[p.Code], p.IsSolved, p.Code)
			if p.IsSolved {
				n++
			}
		}
		require.Equal(t, n, e.SolvedCount, e.Slug)
	}
}

// enterContest puts the student in a running contest with the problems.
func (fx examFixture) enterContest(t *testing.T, start time.Time, virtual int, codes ...string) {
	t.Helper()
	contest := models.Contest{Key: fmt.Sprint("c", time.Now().UnixNano()), Name: "C", IsVisible: true,
		StartTime: time.Now().Add(-5 * time.Hour), EndTime: time.Now().Add(-3 * time.Hour)}
	if virtual == 0 {
		contest.EndTime = time.Now().Add(time.Hour)
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)
	for i, code := range codes {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ContestID: contest.ID, ProblemID: fx.problems[code].ID, Order: uint(i)}).Error)
	}
	part := models.ContestParticipation{ContestID: contest.ID, UserID: fx.profiles["student"].ID, RealStart: start, Virtual: virtual}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&part).Error)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["student"].ID).Update("current_contest_id", part.ID).Error)
}

func TestExamEditorialsAndTopics(t *testing.T) {
	fx := setupExamDB(t)
	yesterday, tomorrow := time.Now().Add(-24*time.Hour), time.Now().Add(24*time.Hour)
	for code, at := range map[string]*time.Time{"a1": &yesterday, "a2": &tomorrow} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Solution{ProblemID: fx.problems[code].ID, IsPublic: true, PublishOn: at, Content: "x"}).Error)
	}
	topic := models.ProblemType{Name: "dp", FullName: "Quy hoạch động"}
	require.NoError(t, db.DB.Create(&topic).Error)
	for _, code := range []string{"a1", "hid"} {
		require.NoError(t, db.DB.Table("judge_problem_types").Create(map[string]any{"problem_id": fx.problems[code].ID, "problemtype_id": topic.ID}).Error)
	}

	got, _ := fx.detail(t, "student", "ts10")
	require.True(t, got.Problems[0].HasEditorial)
	require.False(t, got.Problems[1].HasEditorial, "not published yet")
	page := fx.call(t, "student", http.MethodGet, "/exam/:slug", "/exam/ts10", nil, ExamDetail).Body.String()
	require.NotContains(t, page, "Quy hoạch", "topics only at their own address")

	w := fx.call(t, "", http.MethodGet, "/exam/:slug/topics", "/exam/ts10/topics", nil, ExamTopics)
	require.JSONEq(t, `{"data":{"a1":[{"slug":"dp","name":"Quy hoạch động"}],"a2":[]}}`, w.Body.String())
	w = fx.call(t, "", http.MethodGet, "/exam/:slug/topics", "/exam/secret/topics", nil, ExamTopics)
	require.Equal(t, http.StatusNotFound, w.Code)

	fx.enterContest(t, time.Now().Add(-time.Minute), 0, "a5")
	got, _ = fx.detail(t, "student", "ts10")
	require.False(t, got.Problems[0].HasEditorial, "closed during a contest")
}

func TestProblemExams(t *testing.T) {
	fx := setupExamDB(t)
	get := func(as, code string) string {
		w := fx.call(t, as, http.MethodGet, "/problem/:code/exams", "/problem/"+code+"/exams", nil, ProblemExams)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct{ Data []problemExamOut }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.NotNil(t, body.Data)
		out := []string{}
		for _, e := range body.Data {
			codes := []string{}
			for _, p := range e.Problems {
				codes = append(codes, p.Code)
			}
			out = append(out, e.Slug+":"+strings.Join(codes, ","))
		}
		return strings.Join(out, " ")
	}
	require.Equal(t, "olp:a1 ts10:a1,a2", get("", "a1"), "two exams, not the draft, no hidden sibling")
	require.Equal(t, "olp:a1 ts10:a1,hid,a2", get("tester", "a1"))
	require.Empty(t, get("", "hid"))
	require.Empty(t, get("", "nope"))

	fx.enterContest(t, time.Now().Add(-time.Minute), 0, "a5")
	require.NotEmpty(t, get("student", "a1"), "in a contest without the problem")
	fx.enterContest(t, time.Now().Add(-time.Minute), 0, "a1", "a5")
	require.Empty(t, get("student", "a1"))
	require.NotEmpty(t, get("member", "a1"), "others are not affected")
	fx.enterContest(t, time.Now().Add(-time.Minute), 1, "a1", "a5")
	require.Empty(t, get("student", "a1"), "a virtual participation")
	fx.enterContest(t, time.Now().Add(-3*time.Hour), 2, "a1", "a5")
	require.NotEmpty(t, get("student", "a1"), "the virtual time is over")
	fx.enterContest(t, time.Now().Add(-time.Minute), 0, "a1")
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["student"].ID).Update("current_contest_id", nil).Error)
	require.NotEmpty(t, get("student", "a1"), "after leaving")
}

func TestProblemExamsSaysWhoAsked(t *testing.T) {
	fx := setupExamDB(t)
	for as, want := range map[string]string{"": `"signed_in":false`, "student": `"signed_in":true`} {
		for _, code := range []string{"a1", "nope"} {
			w := fx.call(t, as, http.MethodGet, "/problem/:code/exams", "/problem/"+code+"/exams", nil, ProblemExams)
			require.Contains(t, w.Body.String(), want)
		}
	}
}

func TestExamListHugePage(t *testing.T) {
	fx := setupExamDB(t)
	for _, page := range []string{"9223372036854775807", "500000000000000000"} {
		w := fx.call(t, "", http.MethodGet, "/exams", "/exams?page="+page, nil, ExamList)
		require.Equal(t, http.StatusOK, w.Code)
		require.Contains(t, w.Body.String(), `"data":[]`)
	}
}

func TestSitemapExams(t *testing.T) {
	fx := setupExamDB(t)
	body := fx.call(t, "", http.MethodGet, "/sitemap-exams.xml", "/sitemap-exams.xml", nil, SitemapExams).Body.String()
	require.Equal(t, 4, strings.Count(body, "<loc>"))
	require.Contains(t, body, "/exams/ts10</loc>")
	require.NotContains(t, body, "secret")
	require.NotContains(t, body, "draft")
}
