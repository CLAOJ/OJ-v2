package suggestion

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/utils"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// author is a profile id that is no user id.
const author = uint(7)

func setup(t *testing.T) *gorm.DB {
	t.Helper()
	t.Chdir(t.TempDir())
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.Suggestion{}, &models.SuggestionFile{}))
	for id := author; id < author+2; id++ {
		require.NoError(t, database.Omit(clause.Associations).Create(&models.Profile{ID: id, UserID: id + 100}).Error)
	}
	return database
}

func upload(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "upload")
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// pdfOf is a PDF whose page i is 100+i points wide.
func pdfOf(pages int) []byte {
	var buf bytes.Buffer
	var offsets []int
	object := func(format string, args ...any) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", len(offsets), fmt.Sprintf(format, args...))
	}
	buf.WriteString("%PDF-1.4\n")
	object("<</Type/Catalog/Pages 2 0 R>>")
	kids := ""
	for i := range pages {
		kids += fmt.Sprintf("%d 0 R ", 3+i)
	}
	object("<</Type/Pages/Kids[%s]/Count %d>>", kids, pages)
	for i := range pages {
		object("<</Type/Page/Parent 2 0 R/MediaBox[0 0 %d 200]/Resources<<>>>>", 101+i)
	}
	start := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, start)
	return buf.Bytes()
}

func requireCode(t *testing.T, err error, code string) *Refusal {
	t.Helper()
	var r *Refusal
	require.True(t, errors.As(err, &r), "want refusal %s, got %v", code, err)
	require.Equal(t, code, r.Code, r.Text)
	return r
}

func TestContentCheck(t *testing.T) {
	pkg := func(id string) Report { return Report{Package: id == "pkg", Name: "Từ gói"} }
	problem := func(p Problem) error {
		c := Content{Problem: &p}
		return c.Check(models.SuggestProblem, pkg)
	}
	require.NoError(t, problem(Problem{Name: " A ", Statement: "x"}))
	require.NoError(t, problem(Problem{Name: "A", StatementFile: Material{Link: "https://drive.google.com/x"}}))
	requireCode(t, problem(Problem{Statement: "x"}), "required")
	requireCode(t, problem(Problem{Name: "A"}), "statement_required")
	requireCode(t, problem(Problem{Name: "A", Archive: Material{File: "tests"}}), "statement_required")
	for _, link := range []string{"http://a.vn/x", "javascript:alert(1)", "https://user:pw@a.vn/", "https://localhost/x", "x"} {
		requireCode(t, problem(Problem{Name: "A", StatementFile: Material{Link: link}}), "bad_link")
	}
	requireCode(t, problem(Problem{Name: "A", Statement: strings.Repeat("x", maxStatement+1)}), "too_long")

	// A Polygon package is enough by itself and brings the name.
	fromPackage := Content{Problem: &Problem{Archive: Material{File: "pkg"}}}
	require.NoError(t, fromPackage.Check(models.SuggestProblem, pkg))
	require.Equal(t, "Từ gói", fromPackage.Title())

	exam := func(change func(*Exam)) error {
		e := Exam{Name: "E", Date: "2026-03-05", CategoryName: "New", Paper: Material{File: "f"},
			Problems: []ExamProblem{{Problem: Problem{Name: "A"}, Points: 2.5}, {Existing: "aplusb", Points: 1}}}
		change(&e)
		c := Content{Exam: &e}
		return c.Check(models.SuggestExam, pkg)
	}
	require.NoError(t, exam(func(*Exam) {}), "a problem may rely on the paper")
	requireCode(t, exam(func(e *Exam) { e.Paper = Material{} }), "paper_required")
	requireCode(t, exam(func(e *Exam) { e.Date = "5/3/2026" }), "bad_date")
	requireCode(t, exam(func(e *Exam) { e.CategoryName = "" }), "required")
	requireCode(t, exam(func(e *Exam) { e.Problems = nil }), "problem_count")
	require.Equal(t, "problems.1.points", requireCode(t, exam(func(e *Exam) { e.Problems[1].Points = 0 }), "bad_points").Field)
	requireCode(t, exam(func(e *Exam) { e.Problems = append(e.Problems, ExamProblem{Existing: "APLUSB", Points: 1}) }), "listed_twice")

	org := func(change func(*Organization)) error {
		o := Organization{Name: "O", Slug: "o-1", About: strings.Repeat("ă", minAbout), Purpose: strings.Repeat("ă", minPurpose)}
		change(&o)
		c := Content{Organization: &o}
		return c.Check(models.SuggestOrganization, nil)
	}
	require.NoError(t, org(func(o *Organization) { o.Logo = "/org-icons/x.svg" }))
	requireCode(t, org(func(o *Organization) { o.Slug = "O 1" }), "bad_slug")
	requireCode(t, org(func(o *Organization) { o.About = o.About[2:] }), "too_short")
	for _, logo := range []string{"//evil.example/x.svg", "javascript:alert(1)", "http://a.vn/x.png", "x.png"} {
		requireCode(t, org(func(o *Organization) { o.Logo = logo }), "bad_logo")
	}
	requireCode(t, (&Content{Organization: &Organization{}}).Check(models.SuggestProblem, pkg), "invalid")
}

func TestCheckContacts(t *testing.T) {
	_, err := CheckContacts(models.SuggestProblem, []Contact{{"email", " "}})
	requireCode(t, err, "contact_required")
	_, err = CheckContacts(models.SuggestExam, []Contact{{"email", "nobody"}})
	requireCode(t, err, "bad_email")
	_, err = CheckContacts(models.SuggestExam, []Contact{{"fax", "1"}})
	requireCode(t, err, "bad_contact")
	got, err := CheckContacts(models.SuggestProblem, []Contact{{"email", ""}, {"zalo", " 0900 "}})
	require.NoError(t, err)
	require.Equal(t, []Contact{{"zalo", "0900"}}, got)
	got, err = CheckContacts(models.SuggestOrganization, nil)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestReport(t *testing.T) {
	report := func(files map[string]string) Report {
		r, err := readReport(upload(t, zipOf(t, files)))
		require.NoError(t, err)
		return r
	}
	require.Equal(t, 2, report(map[string]string{"1.in": "", "1.out": "", "2.in": "", "2.out": ""}).Tests)

	r := report(map[string]string{"de/a/1.in": "", "de/a/1.out": "", "de/a/2.in": "", "de/a/2.out": "", "de/b/1.in": "", "de/b/1.out": ""})
	require.Equal(t, []Group{{"a", "de/a/", 2}, {"b", "de/b/", 1}}, r.Groups)
	require.Equal(t, 3, r.Tests)

	// Themis keeps one folder for each test of one problem.
	r = report(map[string]string{"Test01/a.inp": "", "Test01/a.out": "", "Test02/a.inp": "", "Test02/a.out": ""})
	require.Empty(t, r.Groups)

	r = report(map[string]string{"readme.txt": "hi"})
	require.Zero(t, r.Tests)
	require.NotEmpty(t, r.Problem, "an unknown layout is described, not refused")

	r = report(map[string]string{"problem.xml": `<?xml version="1.0"?><problem><names><name language="russian" value="Р"/><name language="english" value="Domino"/></names></problem>`})
	require.True(t, r.Package)
	require.Equal(t, "Domino", r.Name)
}

func TestTestsOfFolder(t *testing.T) {
	setup(t)
	require.NoError(t, os.MkdirAll(root(), 0o700))
	require.NoError(t, os.WriteFile(Path("x"), zipOf(t, map[string]string{"a/1.in": "A", "a/1.out": "1", "ab/1.in": "B", "ab/1.out": "2"}), 0o600))
	cases, err := Tests("x", "a/")
	require.NoError(t, err)
	require.Len(t, cases, 1)
}

func TestCutPages(t *testing.T) {
	setup(t)
	require.NoError(t, os.MkdirAll(root(), 0o700))
	require.NoError(t, os.WriteFile(Path("x"), pdfOf(5), 0o600))
	cut, err := CutPages("x", "2-3, 5")
	require.NoError(t, err)
	pages, err := api.PageCount(cut, nil)
	require.NoError(t, err)
	require.Equal(t, 3, pages)

	n, err := PageCount("x")
	require.NoError(t, err)
	require.True(t, PagesWithin(fmt.Sprintf("1-2,%d", n), n))
	for _, bad := range []string{fmt.Sprint(n + 1), fmt.Sprintf("2-%d", n+1), "0", "3-2"} {
		require.False(t, PagesWithin(bad, n), bad)
	}

	_, err = CutPages("x", "all")
	require.Error(t, err)
	require.NoError(t, os.WriteFile(Path("bad"), []byte("%PDF-1.4\nnothing"), 0o600))
	_, err = CutPages("bad", "1")
	require.Error(t, err)
}

func TestStoreChecksContent(t *testing.T) {
	database := setup(t)
	_, err := Store(database, author, FilePDF, "a.pdf", upload(t, []byte("<html><script>")))
	requireCode(t, err, "bad_file_pdf")
	_, err = Store(database, author, FileProof, "a.png", upload(t, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)))
	requireCode(t, err, "bad_file_proof")
	_, err = Store(database, author, FileArchive, "a.zip", upload(t, []byte("PK\x03\x04broken")))
	requireCode(t, err, "bad_file_archive")
	_, err = Store(database, author, "exe", "a", upload(t, []byte("x")))
	requireCode(t, err, "invalid")

	big := upload(t, []byte("\x89PNG\r\n\x1a\n"))
	require.NoError(t, os.Truncate(big, MaxBytes[FileProof]+1))
	_, err = Store(database, author, FileProof, "a.png", big)
	requireCode(t, err, "file_too_big")

	f, err := Store(database, author, FilePDF, "../../đề\u202e.pdf", upload(t, pdfOf(1)))
	require.NoError(t, err)
	require.Equal(t, "đề.pdf", f.Name)
	require.FileExists(t, Path(f.ID))

	// All waiting files of one person together have a limit.
	require.NoError(t, database.Create(&models.SuggestionFile{ID: "big", OwnerID: author, Size: MaxPersonBytes}).Error)
	_, err = Store(database, author, FilePDF, "b.pdf", upload(t, pdfOf(2)))
	requireCode(t, err, "storage_full")
	_, err = Store(database, author+1, FilePDF, "b.pdf", upload(t, pdfOf(2)))
	require.NoError(t, err)
}

func TestAttach(t *testing.T) {
	database := setup(t)
	store := func(owner uint, pages int) string {
		f, err := Store(database, owner, FilePDF, "a.pdf", upload(t, pdfOf(pages)))
		require.NoError(t, err)
		return f.ID
	}
	save := func(state string) *models.Suggestion {
		s := models.Suggestion{Kind: models.SuggestProblem, AuthorID: author, State: state}
		require.NoError(t, database.Create(&s).Error)
		return &s
	}
	with := func(id string) *Content {
		return &Content{Problem: &Problem{StatementFile: Material{File: id}}}
	}
	first, one := save(models.SuggestionWaiting), store(author, 1)
	require.NoError(t, Attach(database, first, with(one)))
	requireCode(t, Attach(database, save(models.SuggestionWaiting), with(one)), "file_gone")
	requireCode(t, Attach(database, save(models.SuggestionWaiting), with(store(author+1, 3))), "file_gone")
	requireCode(t, Attach(database, save(models.SuggestionWaiting), with("../../etc/passwd")), "file_gone")
	requireCode(t, Attach(database, first, &Content{Problem: &Problem{Archive: Material{File: one}}}), "file_gone")

	same := store(author, 1)
	r := requireCode(t, Attach(database, save(models.SuggestionWaiting), with(same)), "duplicate")
	require.Equal(t, first.ID, r.Args["id"])
	require.NoError(t, database.Model(first).Update("state", models.SuggestionDeclined).Error)
	require.NoError(t, Attach(database, save(models.SuggestionWaiting), with(same)), "a declined one may be sent again")

	// A file that is replaced is let go.
	two := store(author, 2)
	require.NoError(t, Attach(database, first, with(two)))
	var free models.SuggestionFile
	require.NoError(t, database.First(&free, "id = ?", one).Error)
	require.Nil(t, free.SuggestionID)
}

func TestUsage(t *testing.T) {
	database := setup(t)
	now := time.Now()
	add := func(n int, s models.Suggestion) {
		for range n {
			row := s
			row.AuthorID = author
			if row.Kind == "" {
				row.Kind = models.SuggestProblem
			}
			require.NoError(t, database.Create(&row).Error)
		}
	}
	refused := func(kind string, trusted bool) string {
		u, err := UsageOf(database, author, trusted, now)
		require.NoError(t, err)
		if r := u.Refused(kind); r != nil {
			return r.Code
		}
		return ""
	}
	old := now.Add(-48 * time.Hour)
	require.Empty(t, refused(models.SuggestProblem, false))
	add(4, models.Suggestion{State: models.SuggestionWaiting, CreatedAt: old})
	add(1, models.Suggestion{State: models.SuggestionAccepting, CreatedAt: old, Kind: models.SuggestExam})
	add(9, models.Suggestion{State: models.SuggestionChanges, CreatedAt: old})
	require.Equal(t, "limit_waiting", refused(models.SuggestExam, false))
	require.Empty(t, refused(models.SuggestProblem, true))
	add(1, models.Suggestion{State: models.SuggestionAccepted, CreatedAt: old})
	require.Empty(t, refused(models.SuggestProblem, false), "an accepted one raises the limit to 20")
	add(15, models.Suggestion{State: models.SuggestionWaiting, CreatedAt: old})
	require.Equal(t, "limit_waiting", refused(models.SuggestProblem, false))
	add(4, models.Suggestion{State: models.SuggestionAccepted, CreatedAt: old})
	require.Empty(t, refused(models.SuggestProblem, false))

	add(30, models.Suggestion{State: models.SuggestionDeclined, CreatedAt: now.Add(-time.Hour)})
	require.Equal(t, "limit_today", refused(models.SuggestProblem, true))
	require.Empty(t, refused(models.SuggestOrganization, false))

	declined := now.Add(-6 * 24 * time.Hour)
	add(1, models.Suggestion{Kind: models.SuggestOrganization, State: models.SuggestionDeclined, DecidedAt: &declined, CreatedAt: old})
	require.Equal(t, "organization_again", refused(models.SuggestOrganization, false))
	add(1, models.Suggestion{Kind: models.SuggestOrganization, State: models.SuggestionWaiting, CreatedAt: old})
	require.Equal(t, "organization_waiting", refused(models.SuggestOrganization, false))
}

func TestUsageSpam(t *testing.T) {
	database := setup(t)
	now := time.Now()
	blocked := func() bool {
		u, err := UsageOf(database, author, true, now)
		require.NoError(t, err)
		return u.BlockedUntil != nil
	}
	mark := func(ago time.Duration) models.Suggestion {
		at := now.Add(-ago)
		s := models.Suggestion{Kind: models.SuggestProblem, AuthorID: author, State: models.SuggestionDeclined, SpamAt: &at, CreatedAt: at}
		require.NoError(t, database.Create(&s).Error)
		return s
	}
	const day = 24 * time.Hour
	mark(120 * day)
	last := mark(day)
	require.False(t, blocked(), "the marks are more than 90 days apart")
	mark(50 * day)
	require.True(t, blocked())
	require.NoError(t, database.Model(&last).Update("spam_at", nil).Error)
	require.False(t, blocked(), "taking a mark back lifts the block")
}

func TestCleanFiles(t *testing.T) {
	database := setup(t)
	require.NoError(t, os.MkdirAll(root(), 0o700))
	now := time.Now()
	ago := func(days int) *time.Time { at := now.AddDate(0, 0, -days); return &at }
	file := func(id, kind, state string, decided *time.Time) {
		f := models.SuggestionFile{ID: id, OwnerID: author, Kind: kind, CreatedAt: now.AddDate(0, 0, -200)}
		if state != "" {
			s := models.Suggestion{Kind: models.SuggestProblem, AuthorID: author, State: state, DecidedAt: decided}
			require.NoError(t, database.Create(&s).Error)
			f.SuggestionID = &s.ID
		}
		require.NoError(t, database.Create(&f).Error)
		require.NoError(t, os.WriteFile(Path(id), nil, 0o600))
	}
	file("unused", FilePDF, "", nil)
	file("waiting", FilePDF, models.SuggestionWaiting, nil)
	file("accepted", FilePDF, models.SuggestionAccepted, ago(100))
	file("declined-new", FilePDF, models.SuggestionDeclined, ago(80))
	file("declined-old", FilePDF, models.SuggestionDeclined, ago(91))
	file("withdrawn-old", FilePDF, models.SuggestionWithdrawn, ago(91))
	file("proof-new", FileProof, models.SuggestionAccepted, ago(29))
	file("proof-old", FileProof, models.SuggestionAccepted, ago(31))
	require.NoError(t, CleanFiles(database, now))

	var left []string
	require.NoError(t, database.Model(&models.SuggestionFile{}).Order("id").Pluck("id", &left).Error)
	require.Equal(t, []string{"accepted", "declined-new", "proof-new", "waiting"}, left)
	onDisk, err := os.ReadDir(root())
	require.NoError(t, err)
	require.Len(t, onDisk, 4)
	var noted int64
	require.NoError(t, database.Model(&models.Suggestion{}).Where("files_deleted_at IS NOT NULL").Count(&noted).Error)
	require.EqualValues(t, 3, noted)
}

func TestReportOfTooManyEntries(t *testing.T) {
	old := utils.MaxZipEntries
	t.Cleanup(func() { utils.MaxZipEntries = old })
	utils.MaxZipEntries = 3
	tests := map[string]string{"1.in": "", "1.out": "", "2.in": "", "2.out": ""}
	report, err := readReport(upload(t, zipOf(t, tests)))
	require.NoError(t, err)
	require.Contains(t, report.Problem, "limit is 3")
	require.Zero(t, report.Tests)

	tests["problem.xml"] = "<problem/>"
	report, err = readReport(upload(t, zipOf(t, tests)))
	require.NoError(t, err)
	require.True(t, report.Package, "a package has limits of its own")
}
