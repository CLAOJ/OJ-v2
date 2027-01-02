package admin

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/media"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	problemservice "github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// setupPolygonTest is a folder and a database one full import fits into: every
// table CreateProblem and DeleteProblem walk, plus a group, a language and an
// author. The judge data root sits inside the working folder, so a test never
// touches a real data folder.
func setupPolygonTest(t *testing.T) (string, uint, uint) {
	t.Helper()
	t.Chdir(t.TempDir())
	// The judges' folder has to exist for the problem folder to be made beside it.
	root, err := filepath.Abs(filepath.Join("problems", "data"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(root, 0o755))
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	// Two imports of one code share this database, so one connection at a time
	// keeps them from locking each other out.
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.Language{},
		&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ProblemGroup{}, &models.ProblemType{}, &models.Organization{},
		&models.License{}, &models.ProblemClarification{}, &models.Contest{}, &models.ContestProblem{},
		&models.ContestMoss{}, &models.Submission{}, &models.Solution{}, &models.LanguageLimit{},
		&models.ProblemData{}, &models.ProblemTestCase{}, &models.ProblemTranslation{},
		&models.PlagiarismResult{}, &models.PlagiarismAIReference{}, &models.Comment{},
		&models.CommentVote{}, &models.CommentRevision{}, &models.CommentLock{}, &models.LessonProblem{}, &models.ExamProblem{},
		&models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}))
	require.NoError(t, database.Exec("CREATE TABLE judge_problempointsvote (id integer PRIMARY KEY AUTOINCREMENT, problem_id int NOT NULL, voter_id int NOT NULL, points int NOT NULL)").Error)
	db.DB = database

	group := models.ProblemGroup{Name: "imported", FullName: "Imported"}
	require.NoError(t, db.DB.Create(&group).Error)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++17", Ace: "cpp", Pygments: "cpp", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	author := models.Profile{UserID: 1, Timezone: "Asia/Ho_Chi_Minh", LanguageID: lang.ID, UserScript: "auto"}
	require.NoError(t, db.DB.Create(&author).Error)
	return root, group.ID, author.ID
}

// --- the package ---

// pdfStatement is the smallest file http.DetectContentType reads as a PDF.
var pdfStatement = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")

const (
	testlibChecker = `<checker name="c" type="testlib"><source path="files/check.cpp" type="cpp.g++17"/></checker>`
	interactorCpp  = `<interactor name="i"><source path="files/int.cpp" type="cpp.g++17"/></interactor>`
	checkerSource  = "int main() { return 0; }\n"
	interactSource = "int main() { std::cout << 1; }\n"
)

// problemXML is a problem.xml with a testset of tests, the groups, and assets.
func problemXML(tests, groups, assets string) string {
	return `<?xml version="1.0" encoding="utf-8" standalone="no"?>` +
		`<problem revision="7" short-name="domino">` +
		`<names><name language="english" value="Domino tiling"/></names>` +
		`<statements>` +
		`<statement language="english" path="statements/english/problem.pdf" type="application/pdf"/>` +
		`<statement language="english" path="statements/english/problem.tex" type="application/x-tex"/>` +
		`</statements>` +
		`<judging><testset name="tests"><time-limit>1500</time-limit><memory-limit>268435456</memory-limit>` +
		`<test-count>` + strconv.Itoa(strings.Count(tests, "<test ")) + `</test-count>` +
		`<input-path-pattern>tests/%02d</input-path-pattern><answer-path-pattern>tests/%02d.a</answer-path-pattern>` +
		`<tests>` + tests + `</tests><groups>` + groups + `</groups></testset></judging>` +
		`<assets>` + assets + `</assets></problem>`
}

// packageFiles is every file of the package, with forward slashes.
func packageFiles(tests, groups, assets string, extra map[string]string) map[string]string {
	files := map[string]string{
		"problem.xml":                    problemXML(tests, groups, assets),
		"statements/english/problem.pdf": string(pdfStatement),
		"statements/english/problem.tex": "\\begin{document}Dominoes\\end{document}\n",
		"files/check.cpp":                checkerSource,
		"files/int.cpp":                  interactSource,
		"tests/01":                       "1 1\r\n", "tests/01.a": "2\r\n",
		"tests/02": "2 2\r\n", "tests/02.a": "4\r\n",
		"tests/03": "3 3\r\n", "tests/03.a": "6\r\n",
	}
	for name, content := range extra {
		files[name] = content
	}
	return files
}

// unpackPackage writes the package into a folder of its own and reads it.
func unpackPackage(t *testing.T, files map[string]string) (string, *polygon.Package) {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "package.zip")
	file, err := os.Create(zipPath)
	require.NoError(t, err)
	zw := zip.NewWriter(file)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	require.NoError(t, file.Close())
	dir := filepath.Join(t.TempDir(), "unpacked")
	require.NoError(t, polygon.Unpack(context.Background(), zipPath, dir))
	pkg, err := polygon.Read(dir)
	require.NoError(t, err)
	return dir, pkg
}

// tryImport is importPolygon without the notes.
func tryImport(ctx context.Context, dir string, pkg *polygon.Package, opt importOptions) error {
	_, err := importPolygon(ctx, dir, pkg, opt)
	return err
}

// options are the import options of a test.
func options(code string, groupID, authorID uint, langIDs []uint) importOptions {
	return importOptions{Code: code, Name: "Domino tiling", Points: 100, GroupID: groupID, AllowedLangIDs: langIDs, AuthorID: authorID}
}

// --- what the import leaves behind ---

func loadProblem(t *testing.T, code string) models.Problem {
	t.Helper()
	var problem models.Problem
	require.NoError(t, db.DB.Where("code = ?", code).First(&problem).Error)
	return problem
}

func loadProblemData(t *testing.T, code string) models.ProblemData {
	t.Helper()
	var pd models.ProblemData
	require.NoError(t, db.DB.Where("problem_id = ?", loadProblem(t, code).ID).First(&pd).Error)
	return pd
}

func rowTypes(t *testing.T, code string) []models.ProblemTestCase {
	t.Helper()
	var rows []models.ProblemTestCase
	require.NoError(t, db.DB.Where("dataset_id = ?", loadProblem(t, code).ID).Order("`order` ASC").Find(&rows).Error)
	return rows
}

func readInit(t *testing.T, code string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(config.C.App.ProblemDataRoot, code, "init.yml"))
	require.NoError(t, err)
	var init map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &init), string(raw))
	return init
}

// archiveFiles is every file inside the problem's judge archive.
func archiveFiles(t *testing.T, code string) map[string]string {
	t.Helper()
	name, ok := readInit(t, code)["archive"].(string)
	require.True(t, ok, "init.yml names no archive")
	raw, err := os.ReadFile(filepath.Join(config.C.App.ProblemDataRoot, code, name))
	require.NoError(t, err)
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	require.NoError(t, err)
	files := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(rc)
		rc.Close()
		require.NoError(t, err)
		files[f.Name] = string(data)
	}
	return files
}

// --- the imports ---

func TestImportPolygon(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	tests := `<test group="0" points="30"/><test group="1" points="70" sample="true"/>`
	groups := `<group name="0" points-policy="complete-group"/>` +
		`<group name="1" points="70" points-policy="complete-group"><dependencies><dependency group="0"/></dependencies></group>`
	dir, pkg := unpackPackage(t, packageFiles(tests, groups, testlibChecker, nil))

	require.NoError(t, tryImport(context.Background(), dir, pkg, options("domino", groupID, authorID, []uint{1})))

	problem := loadProblem(t, "domino")
	require.False(t, problem.IsPublic, "an import is hidden")
	require.True(t, problem.Partial)
	require.False(t, problem.ShortCircuit)
	require.InDelta(t, 1.5, problem.TimeLimit, 1e-9)
	require.EqualValues(t, 262144, problem.MemoryLimit)
	require.Equal(t, groupID, problem.GroupID)
	require.NotEmpty(t, problem.PdfURL, "pdf_url is set")

	var authors []models.Profile
	require.NoError(t, db.DB.Raw("SELECT judge_profile.* FROM judge_profile JOIN judge_problem_authors ON judge_problem_authors.profile_id = judge_profile.id WHERE judge_problem_authors.problem_id = ?", problem.ID).Scan(&authors).Error)
	require.Len(t, authors, 1)
	require.EqualValues(t, authorID, authors[0].ID)

	var langs []models.Language
	require.NoError(t, db.DB.Model(&problem).Association("AllowedLangs").Find(&langs))
	require.Len(t, langs, 1)
	require.EqualValues(t, 1, langs[0].ID)

	rows := rowTypes(t, "domino")
	var types []string
	for _, row := range rows {
		types = append(types, row.Type)
	}
	require.Equal(t, []string{"S", "C", "E", "S", "C", "E"}, types)
	require.NotNil(t, rows[0].Points)
	require.Equal(t, 30.0, *rows[0].Points)
	require.Equal(t, "1", rows[3].BatchDependencies)
	require.NotNil(t, rows[3].Points)
	require.Equal(t, 70.0, *rows[3].Points)
	require.Nil(t, rows[1].Points, "a case inside a batch has no points of its own")
	for i, row := range rows {
		require.Equal(t, i+1, row.Order)
	}

	init := readInit(t, "domino")
	require.Equal(t, "domino/domino_v2.zip", loadProblemData(t, "domino").Zipfile)
	cases := init["test_cases"].([]any)
	require.Len(t, cases, 2)
	require.Equal(t, []any{1}, cases[1].(map[string]any)["dependencies"])
	require.Equal(t, map[string]any{
		"name": "bridged",
		"args": map[string]any{"type": "testlib", "lang": "CPP17", "files": "check.cpp"},
	}, init["checker"])
	require.NotContains(t, init, "interactive")

	files := archiveFiles(t, "domino")
	require.Equal(t, "1 1\n", files["1.in"], "CRLF is stored as LF")
	require.Equal(t, "2\n", files["1.out"])
	require.Equal(t, "2 2\n", files["2.in"])
	require.Equal(t, "4\n", files["2.out"])

	pd := loadProblemData(t, "domino")
	require.Equal(t, "domino/check.cpp", pd.CustomChecker)
	require.Equal(t, "bridged", pd.Checker)
	require.JSONEq(t, `{"type":"testlib","lang":"CPP17"}`, pd.CheckerArgs)
	require.Equal(t, "standard", pd.Grader)
	require.Empty(t, problem.Source, "the mark of a running import is gone")
	require.FileExists(t, filepath.Join("data", "problems", "domino", problem.PdfURL))
	require.FileExists(t, filepath.Join(root, "domino", "check.cpp"))
}

func TestImportPolygonOtherKinds(t *testing.T) {
	t.Run("interactor", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, interactorCpp, nil))
		require.NoError(t, tryImport(context.Background(), dir, pkg, options("interactive", groupID, authorID, []uint{1})))

		init := readInit(t, "interactive")
		require.Equal(t, map[string]any{"type": "testlib", "lang": "CPP17", "files": "int.cpp"}, init["interactive"])
		require.Equal(t, "standard", init["checker"], "an interactor keeps the standard checker")

		pd := loadProblemData(t, "interactive")
		require.Equal(t, "interactive/int.cpp", pd.CustomGrader)
		require.Equal(t, "interactive", pd.Grader)
		require.JSONEq(t, `{"type":"testlib","lang":"CPP17"}`, pd.GraderArgs)
		require.FileExists(t, filepath.Join(root, "interactive", "int.cpp"))
	})

	t.Run("no checker", func(t *testing.T) {
		_, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
		require.NoError(t, tryImport(context.Background(), dir, pkg, options("plain", groupID, authorID, []uint{1})))

		init := readInit(t, "plain")
		require.Equal(t, "standard", init["checker"])
		require.NotContains(t, init, "interactive")
	})

	t.Run("latex only", func(t *testing.T) {
		_, groupID, authorID := setupPolygonTest(t)
		files := packageFiles(twoTests, twoGroups, "", nil)
		delete(files, "statements/english/problem.pdf")
		files["statements/english/problem.tex"] = "\ufeff\\begin{problem}{D}{in}{out}{1}{2}{\\bf Dominoes}\r\n" +
			"\\exmpfile{example.01}{../../problem.xml}\\end{problem}\r\n"
		files["statements/english/example.01"] = "1 1\r\n"
		dir, pkg := unpackPackage(t, files)
		require.NoError(t, tryImport(context.Background(), dir, pkg, options("latex", groupID, authorID, []uint{1})))

		problem := loadProblem(t, "latex")
		// The example comes from the statement's own folder, and nothing from outside it.
		require.Equal(t, "**Dominoes**\n\n## Ví dụ\n\n### Input\n\n```\n1 1\n```\n\n### Output\n\n**[File: `../../problem.xml`]**", problem.Description)
		require.Empty(t, problem.PdfURL)
		require.NoFileExists(t, filepath.Join("data", "problems", "latex", "statement.pdf"))
	})

	t.Run("one test", func(t *testing.T) {
		_, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(`<test points="100"/>`, "", "", nil))
		require.NoError(t, tryImport(context.Background(), dir, pkg, options("solo", groupID, authorID, []uint{1})))

		require.False(t, loadProblem(t, "solo").Partial)
		rows := rowTypes(t, "solo")
		require.Len(t, rows, 1)
		require.Equal(t, "C", rows[0].Type)
		require.Equal(t, 100.0, *rows[0].Points)
	})
}

// requireNothing is no row and no folder of the code.
func requireNothing(t *testing.T, root, code string) {
	t.Helper()
	for _, model := range []any{&models.Problem{}, &models.ProblemData{}, &models.ProblemTestCase{}} {
		var n int64
		require.NoError(t, db.DB.Model(model).Count(&n).Error)
		require.Zero(t, n)
	}
	require.NoDirExists(t, filepath.Join("data", "problems", code))
	require.NoDirExists(t, filepath.Join(root, code))
}

func requireBadPackage(t *testing.T, err error) {
	t.Helper()
	var refusal *polygon.Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "bad_package", refusal.Code)
}

const (
	twoTests  = `<test group="0" points="30"/><test group="1" points="70"/>`
	twoGroups = `<group name="0" points-policy="complete-group"/><group name="1" points-policy="complete-group"/>`
)

// TestImportPolygonLeavesNothing makes one step of the import fail, in turn.
func TestImportPolygonLeavesNothing(t *testing.T) {
	// blocked makes a folder where the import wants to write a file, once the
	// import has claimed the folder around it.
	blocked := func(path string) context.Context {
		return &stepContext{Context: context.Background(), before: func(int) error {
			if _, err := os.Stat(filepath.Dir(path)); err == nil {
				return os.MkdirAll(path, 0o755)
			}
			return nil
		}}
	}
	for name, fail := range map[string]func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions){
		"no judge root": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			require.NoError(t, os.Remove(root))
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), os.ErrNotExist)
			require.DirExists(t, filepath.Join("data", "problems"), "the parent stays")
		},
		"an unknown group": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			opt.GroupID = 4242
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), problemservice.ErrInvalidGroup)
		},
		"a problem stored but not read back": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			failed, stored := errors.New("read failed"), int64(0)
			// Of all the queries of an import only GetProblem preloads.
			require.NoError(t, db.DB.Callback().Query().Before("gorm:query").Register("fail_read", func(tx *gorm.DB) {
				if len(tx.Statement.Preloads) > 0 {
					tx.Session(&gorm.Session{NewDB: true}).Model(&models.Problem{}).Count(&stored)
					tx.AddError(failed)
				}
			}))
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), failed)
			require.EqualValues(t, 1, stored, "the problem was stored")
		},
		"a missing test file": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			require.NoError(t, os.Remove(filepath.Join(dir, "tests", "02")))
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), os.ErrNotExist)
		},
		"a missing checker": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			require.NoError(t, os.Remove(filepath.Join(dir, "files", "check.cpp")))
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), os.ErrNotExist)
		},
		"judge data that cannot be written": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			ctx := blocked(filepath.Join(root, opt.Code, opt.Code+"_v2.zip"))
			require.ErrorContains(t, tryImport(ctx, dir, pkg, opt), "the judge data: ")
		},
		"a statement that cannot be stored": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			ctx := blocked(filepath.Join("data", "problems", opt.Code, "statement.pdf"))
			require.ErrorContains(t, tryImport(ctx, dir, pkg, opt), "the statement: ")
		},
		"a statement that is not a PDF": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "statements", "english", "problem.pdf"), []byte("not a pdf"), 0o644))
			requireBadPackage(t, tryImport(context.Background(), dir, pkg, opt))
			require.NoDirExists(t, "data", "refused before anything is made")
		},
		"a statement that is too big": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			shrinkWholeFile(t, int64(len(checkerSource)))
			pkg.Statements = []polygon.Statement{{Language: "english", Path: "statements/english/problem.tex"}}
			requireBadPackage(t, tryImport(context.Background(), dir, pkg, opt))
			require.NoDirExists(t, "data", "refused before anything is made")
		},
		"a header that is gone": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "files", "check.cpp"), []byte("#include \"gone.h\"\n"), 0o644))
			var refusal *polygon.Refusal
			require.ErrorAs(t, tryImport(context.Background(), dir, pkg, opt), &refusal)
			require.Equal(t, "missing_header", refusal.Code)
		},
		"a checker with a long name": func(t *testing.T, root, dir string, pkg *polygon.Package, opt importOptions) {
			pkg.Checker = "files/" + strings.Repeat("c", 90) + ".cpp" // with "domino/" 101
			requireBadPackage(t, tryImport(context.Background(), dir, pkg, opt))
			require.NoDirExists(t, "data", "refused before anything is made")
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, groupID, authorID := setupPolygonTest(t)
			dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, testlibChecker, nil))
			opt := options("domino", groupID, authorID, []uint{1})
			fail(t, root, dir, pkg, opt)
			requireNothing(t, root, opt.Code)
		})
	}
}

func shrinkWholeFile(t *testing.T, size int64) {
	old := maxWholeFile
	maxWholeFile = size
	t.Cleanup(func() { maxWholeFile = old })
}

// TestImportPolygonStopped cancels, and then panics, before every step in turn.
func TestImportPolygonStopped(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, testlibChecker, nil))
	opt := options("domino", groupID, authorID, []uint{1})
	for n := 0; ; n++ {
		cancelled := &stepContext{Context: context.Background(), before: func(step int) error {
			if step >= n {
				return context.Canceled
			}
			return nil
		}}
		err := tryImport(cancelled, dir, pkg, opt)
		if err == nil {
			require.Equal(t, 11, n, "every step can be cancelled")
			require.NotEmpty(t, loadProblem(t, opt.Code).PdfURL)
			return
		}
		require.ErrorIs(t, err, context.Canceled)
		requireNothing(t, root, opt.Code)

		panics := &stepContext{Context: context.Background(), before: func(step int) error {
			if step == n {
				panic("stopped")
			}
			return nil
		}}
		require.PanicsWithValue(t, "stopped", func() { _ = tryImport(panics, dir, pkg, opt) })
		requireNothing(t, root, opt.Code)
	}
}

// TestImportPolygonNeverTouchesOthers is about what an import leaves alone.
func TestImportPolygonNeverTouchesOthers(t *testing.T) {
	t.Run("a code that differs only by case", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "abc", Name: "ABC"}).Error)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
		err := tryImport(context.Background(), dir, pkg, options("ABC", groupID, authorID, []uint{1}))
		require.ErrorIs(t, err, errCodeTaken)
		loadProblem(t, "abc")
		require.NoDirExists(t, filepath.Join("data", "problems", "ABC"))
		require.NoDirExists(t, filepath.Join(root, "ABC"))
	})

	dataDir := func(string) string { return filepath.Join("data", "problems", "domino") }
	judgeDir := func(root string) string { return filepath.Join(root, "domino") }
	for name, c := range map[string]struct {
		left  func(root string) string // the file a deleted problem left
		other func(root string) string // the folder that must not be made
	}{
		"a leftover data folder":              {func(string) string { return filepath.Join(dataDir(""), "old.txt") }, judgeDir},
		"a leftover judge folder":             {func(root string) string { return filepath.Join(judgeDir(root), "init.yml") }, dataDir},
		"a file in place of the judge folder": {judgeDir, dataDir},
	} {
		t.Run(name, func(t *testing.T) {
			root, groupID, authorID := setupPolygonTest(t)
			dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
			require.NoError(t, os.MkdirAll(filepath.Dir(c.left(root)), 0o755))
			require.NoError(t, os.WriteFile(c.left(root), []byte("keep"), 0o644))

			err := tryImport(context.Background(), dir, pkg, options("domino", groupID, authorID, []uint{1}))
			require.ErrorIs(t, err, errFilesExist)
			kept, err := os.ReadFile(c.left(root))
			require.NoError(t, err)
			require.Equal(t, "keep", string(kept))
			require.NoDirExists(t, c.other(root))
		})
	}

	t.Run("comments of a deleted problem", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		require.NoError(t, db.DB.Create(&models.CommentLock{Page: "p:domino"}).Error)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
		err := tryImport(context.Background(), dir, pkg, options("domino", groupID, authorID, []uint{1}))
		require.ErrorIs(t, err, errFilesExist)
		var n int64
		require.NoError(t, db.DB.Model(&models.CommentLock{}).Count(&n).Error)
		require.EqualValues(t, 1, n)
		requireNothing(t, root, "domino")
	})

	t.Run("a problem another user creates during the import", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
		theirs := []string{filepath.Join(dataDir(root), "theirs.txt"), filepath.Join(judgeDir(root), "init.yml")}
		ctx := &stepContext{Context: context.Background(), before: func(step int) error {
			if step != 2 { // both folders are claimed and the problem is next
				return nil
			}
			for _, file := range theirs {
				if err := os.WriteFile(file, []byte("keep"), 0o644); err != nil {
					return err
				}
			}
			return db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "domino", Name: "Theirs"}).Error
		}}
		require.ErrorIs(t, tryImport(ctx, dir, pkg, options("domino", groupID, authorID, []uint{1})), errCodeTaken)
		require.Equal(t, "Theirs", loadProblem(t, "domino").Name)
		for _, file := range theirs {
			require.FileExists(t, file)
		}
	})

	t.Run("the same code in another case taken during the import", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, "", nil))
		ctx := &stepContext{Context: context.Background(), before: func(step int) error {
			if step != 2 { // both folders are claimed and still empty
				return nil
			}
			if err := db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "abc", Name: "Theirs"}).Error; err != nil {
				return err
			}
			return context.Canceled // sqlite would take "ABC" beside it, MariaDB refuses
		}}
		require.ErrorIs(t, tryImport(ctx, dir, pkg, options("ABC", groupID, authorID, []uint{1})), context.Canceled)
		loadProblem(t, "abc")
		require.NoDirExists(t, filepath.Join("data", "problems", "ABC"))
		require.NoDirExists(t, filepath.Join(root, "ABC"))
	})

	t.Run("two imports at the same time", func(t *testing.T) {
		root, groupID, authorID := setupPolygonTest(t)
		dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, testlibChecker, nil))
		opt := options("domino", groupID, authorID, []uint{1})

		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range errs {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				errs[i] = tryImport(context.Background(), dir, pkg, opt)
			}(i)
		}
		wg.Wait()

		ok := 0
		for _, err := range errs {
			if err == nil {
				ok++
				continue
			}
			require.True(t, errors.Is(err, errFilesExist) || errors.Is(err, errCodeTaken), "%v", err)
		}
		require.Equal(t, 1, ok, "exactly one import may claim the code")

		init := readInit(t, "domino")
		require.Len(t, init["test_cases"], 2)
		files := archiveFiles(t, "domino")
		require.Equal(t, "1 1\n", files["1.in"])
		require.Equal(t, "2 2\n", files["2.in"])
		require.Equal(t, "4\n", files["2.out"])
		require.FileExists(t, filepath.Join(root, "domino", "check.cpp"))
	})
}

func TestImportPolygonLimits(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	files := packageFiles(`<test points="100"/>`, "", "", nil)
	good := files["problem.xml"]
	for old, bad := range map[string]string{
		"<time-limit>1500<":        "<time-limit>61000<",
		"<memory-limit>268435456<": "<memory-limit>1000000<",
	} {
		files["problem.xml"] = strings.Replace(good, old, bad, 1)
		dir, pkg := unpackPackage(t, files)
		err := tryImport(context.Background(), dir, pkg, options("x", groupID, authorID, []uint{1}))
		require.ErrorIs(t, err, problemservice.ErrInvalidLimits)
		_, code, _, _ := DraftRefusal(err)
		require.Equal(t, "bad_limits", code)
		requireNothing(t, root, "x")
	}
}

func TestImportPolygonOptions(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	dir, pkg := unpackPackage(t, packageFiles(`<test points="100"/>`, "", "", nil))
	for name, change := range map[string]func(*importOptions){
		"no language":              func(o *importOptions) { o.AllowedLangIDs = nil },
		"an unknown language":      func(o *importOptions) { o.AllowedLangIDs = []uint{1, 4242} },
		"an empty name":            func(o *importOptions) { o.Name = "  " },
		"a long name":              func(o *importOptions) { o.Name = strings.Repeat("ă", 101) },
		"no points":                func(o *importOptions) { o.Points = 0 },
		"points below 0":           func(o *importOptions) { o.Points = -5 },
		"points that are NaN":      func(o *importOptions) { o.Points = math.NaN() },
		"endless points":           func(o *importOptions) { o.Points = math.Inf(1) },
		"no code":                  func(o *importOptions) { o.Code = "" },
		"the folder of every code": func(o *importOptions) { o.Code = "." },
		"a code with a path":       func(o *importOptions) { o.Code = "a/../b" },
		"a long code":              func(o *importOptions) { o.Code = strings.Repeat("c", 29) },
	} {
		t.Run(name, func(t *testing.T) {
			opt := options("x", groupID, authorID, []uint{1})
			change(&opt)
			require.ErrorIs(t, tryImport(context.Background(), dir, pkg, opt), errBadOptions)
			require.NoDirExists(t, "data")
			requireNothing(t, root, "x")
		})
	}

	opt := options("x", groupID, authorID, []uint{1, 1})
	opt.Name = " " + strings.Repeat("ă", 100) + " "
	require.NoError(t, tryImport(context.Background(), dir, pkg, opt))
	require.Equal(t, strings.TrimSpace(opt.Name), loadProblem(t, "x").Name)
}

// The file of a picture, as Polygon packs it.
const tinyPNG = "\x89PNG\r\n\x1a\n picture"

func TestImportPolygonSingleTests(t *testing.T) {
	_, groupID, authorID := setupPolygonTest(t)
	dir, pkg := unpackPackage(t, packageFiles(
		`<test group="a" points="2.5"/><test points="0.25"/><test group="b" points="7"/>`,
		`<group name="a" points-policy="complete-group"/><group name="b" points-policy="complete-group"><dependencies><dependency group="a"/></dependencies></group>`,
		"", nil))
	require.NoError(t, tryImport(context.Background(), dir, pkg, options("x", groupID, authorID, []uint{1})))

	var types []string
	for _, row := range rowTypes(t, "x") {
		types = append(types, row.Type)
	}
	require.ElementsMatch(t, []string{"S", "C", "E", "C", "S", "C", "E"}, types)
	cases := readInit(t, "x")["test_cases"].([]any)
	require.Len(t, cases, 3)
	single := 0
	for _, c := range cases {
		c := c.(map[string]any)
		if _, batch := c["batched"]; batch {
			continue
		}
		single++
		require.Equal(t, 0.25, c["points"])
		require.NotContains(t, c, "dependencies")
	}
	require.Equal(t, 1, single)
	require.True(t, loadProblem(t, "x").Partial)
}

// A package with neither points nor groups: every test is worth 1, and the setter chooses
// the scoring.
func TestImportPolygonChoices(t *testing.T) {
	_, groupID, authorID := setupPolygonTest(t)
	files := packageFiles(`<test method="manual"/><test method="manual"/>`, "", "", nil)
	files["problem.xml"] = strings.Replace(files["problem.xml"], "<time-limit>1500<", "<time-limit>61000<", 1)
	dir, pkg := unpackPackage(t, files)
	no, seconds, kilobytes := false, 2.5, uint(65536)
	for code, choose := range map[string]*bool{"default": nil, "whole": &no} {
		opt := options(code, groupID, authorID, []uint{1})
		opt.Partial, opt.TimeLimit, opt.MemoryLimit = choose, &seconds, &kilobytes
		require.NoError(t, tryImport(context.Background(), dir, pkg, opt))
		made := loadProblem(t, code)
		require.Equal(t, choose == nil, made.Partial)
		require.Equal(t, seconds, made.TimeLimit)
		require.EqualValues(t, kilobytes, made.MemoryLimit)
		require.Len(t, rowTypes(t, code), 2)
	}

	// With points the package says how it is scored.
	dir, pkg = unpackPackage(t, packageFiles(`<test points="1"/><test points="2"/>`, "", "", nil))
	opt := options("points", groupID, authorID, []uint{1})
	opt.Partial = &no
	require.NoError(t, tryImport(context.Background(), dir, pkg, opt))
	require.True(t, loadProblem(t, "points").Partial)
}

func TestImportPolygonInteractorAndChecker(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	dir, pkg := unpackPackage(t, packageFiles(twoTests, twoGroups, testlibChecker+interactorCpp, map[string]string{
		"files/check.cpp": "typedef int number;\n#include \"own.h\"\nint main() {}\n", "files/own.h": "number x;"}))
	require.NoError(t, tryImport(context.Background(), dir, pkg, options("both", groupID, authorID, []uint{1})))
	init := readInit(t, "both")
	require.Equal(t, map[string]any{"type": "testlib", "lang": "CPP17", "files": "int.cpp"}, init["interactive"])
	require.Equal(t, "check.cpp", init["checker"].(map[string]any)["args"].(map[string]any)["files"])
	source, err := os.ReadFile(filepath.Join(root, "both", "check.cpp"))
	require.NoError(t, err)
	require.Equal(t, "typedef int number;\n#line 1 \"own.h\"\nnumber x;\n\n#line 2 \"check.cpp\"\n\nint main() {}\n", string(source))
	require.NoFileExists(t, filepath.Join(root, "both", "own.h"))
}

func TestImportPolygonFileNames(t *testing.T) {
	_, groupID, authorID := setupPolygonTest(t)
	files := packageFiles(twoTests, twoGroups, "", nil)
	files["problem.xml"] = strings.Replace(files["problem.xml"], "<judging>", `<judging input-file="a.inp" output-file="">`, 1)
	dir, pkg := unpackPackage(t, files)
	require.NoError(t, tryImport(context.Background(), dir, pkg, options("x", groupID, authorID, []uint{1})))
	require.Equal(t, map[string]any{"input": "a.inp"}, readInit(t, "x")["file_io"])
	require.JSONEq(t, `{"io_method":"file","io_input_file":"a.inp","io_output_file":""}`, loadProblemData(t, "x").GraderArgs)
}

func TestImportPolygonPictures(t *testing.T) {
	_, groupID, authorID := setupPolygonTest(t)
	require.NoError(t, db.DB.AutoMigrate(&models.UserImage{}))
	old := media.Dir
	media.Dir = filepath.Join(t.TempDir(), "media")
	t.Cleanup(func() { media.Dir = old })
	files := packageFiles(twoTests, twoGroups, "", nil)
	delete(files, "statements/english/problem.pdf")
	files["statements/english/problem.tex"] = `\begin{problem}{D}{}{}{}{}\includegraphics{a.png}\includegraphics{a}\includegraphics{b.eps}` +
		`\includegraphics{../../secret.png}\includegraphics{c.png}\includegraphics{big.png}\end{problem}`
	files["statements/english/a.png"] = tinyPNG
	files["statements/english/b.eps"] = "%!PS"
	files["statements/english/c.png"] = "not a picture"
	files["statements/english/big.png"] = tinyPNG + strings.Repeat("0", media.MaxBytes)
	files["secret.png"] = tinyPNG
	dir, pkg := unpackPackage(t, files)
	stored := func() []string {
		found, err := filepath.Glob(filepath.Join(media.Dir, "*"))
		require.NoError(t, err)
		return found
	}
	rows := func() (n int64) {
		require.NoError(t, db.DB.Model(&models.UserImage{}).Count(&n).Error)
		return n
	}

	// The problem cannot be made after the picture is stored: it goes again.
	opt := options("x", groupID+100, authorID, []uint{1})
	require.Error(t, tryImport(context.Background(), dir, pkg, opt))
	require.Empty(t, stored())
	require.Zero(t, rows())

	opt.GroupID = groupID
	notes, err := importPolygon(context.Background(), dir, pkg, opt)
	require.NoError(t, err)
	require.Len(t, stored(), 1)
	require.EqualValues(t, 1, rows())
	var image models.UserImage
	require.NoError(t, db.DB.First(&image).Error)
	require.Equal(t, authorID, image.ProfileID)
	require.Equal(t, "a.png", image.Name)
	text := loadProblem(t, "x").Description
	require.Equal(t, 2, strings.Count(text, "![]("+image.URL+")"), text)
	require.Contains(t, text, "b.eps")
	codes := map[string]string{}
	for _, n := range notes {
		codes[n.Code] = n.Args["files"]
	}
	require.Contains(t, codes, "statement_latex")
	require.Equal(t, `b.eps, "../../secret.png", c.png, big.png`, codes["pictures_left_out"])
}

func TestCopyTestFile(t *testing.T) {
	source, target := filepath.Join(t.TempDir(), "in"), filepath.Join(t.TempDir(), "out")
	long := strings.Repeat("x", 4095) // CR ends the first read, LF starts the next
	require.NoError(t, os.WriteFile(source, []byte(long+"\r\na\rb\n\r\r\n\r"), 0o644))
	require.NoError(t, copyTestFile(source, target))
	got, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, long+"\na\rb\n\r\n\r", string(got))
}

// Without the bucket the upload endpoint does not look at the content.
func TestAdminProblemPdfUploadLocal(t *testing.T) {
	setupPolygonTest(t)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "P1", Name: "P1"}).Error)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("pdf_file", "any.pdf")
	require.NoError(t, err)
	_, err = part.Write([]byte("not a pdf"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/problem/:code/pdf", AdminProblemPdfUpload)
	req := httptest.NewRequest(http.MethodPost, "/problem/P1/pdf", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.JSONEq(t, `{"message":"PDF uploaded successfully","pdf_url":"statement.pdf","pdf_path":"data/problems/P1/statement.pdf"}`, w.Body.String())
	require.Equal(t, "statement.pdf", loadProblem(t, "P1").PdfURL)
	stored, err := os.ReadFile("data/problems/P1/statement.pdf")
	require.NoError(t, err)
	require.Equal(t, "not a pdf", string(stored))
}

// stepContext runs before at each step of an import, which asks Err once a step.
type stepContext struct {
	context.Context
	step   int
	before func(step int) error
}

func (s *stepContext) Err() error {
	err := s.before(s.step)
	s.step++
	return err
}

// --- the endpoints ---

const polygonUpload = "0123456789abcdef0123456789abcdef"

// polygonRouter signs in the user the X-User header names.
func polygonRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		id, _ := strconv.Atoi(c.GetHeader("X-User"))
		c.Set("user_id", uint(id))
	})
	r.POST("/chunk", AdminPolygonChunk)
	r.POST("/preview", AdminPolygonPreview)
	r.POST("/import", AdminPolygonImport)
	return r
}

func polygonPost(r http.Handler, user, url, contentType string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, url, body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-User", user)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// uploadPackage sends the package as user 1, in three slices.
func uploadPackage(t *testing.T, r http.Handler, files map[string]string) {
	t.Helper()
	var packed bytes.Buffer
	zw := zip.NewWriter(&packed)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	z := packed.Bytes()
	for i := range 3 {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		require.NoError(t, mw.WriteField("upload_id", polygonUpload))
		require.NoError(t, mw.WriteField("index", strconv.Itoa(i)))
		part, err := mw.CreateFormFile("chunk", "blob")
		require.NoError(t, err)
		_, err = part.Write(z[i*len(z)/3 : (i+1)*len(z)/3])
		require.NoError(t, err)
		require.NoError(t, mw.Close())
		w := polygonPost(r, "1", "/chunk", mw.FormDataContentType(), &body)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.JSONEq(t, `{"received":`+strconv.Itoa(i)+`}`, w.Body.String())
	}
}

// uploads is what the upload folder holds.
func uploads(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(chunkRoot())
	require.NoError(t, err)
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func requireRefused(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	require.Equal(t, status, w.Code, w.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, code, body["code"], w.Body.String())
	require.NotEmpty(t, body["error"])
	require.IsType(t, map[string]any{}, body["args"], "args is never null")
}

func TestPolygonEndpoints(t *testing.T) {
	root, groupID, authorID := setupPolygonTest(t)
	// The user id and the profile id differ, so one cannot pass for the other.
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", authorID).Update("user_id", 7).Error)
	require.NoError(t, db.DB.Create(&models.Profile{UserID: 1, Timezone: "UTC", LanguageID: 1, UserScript: "auto"}).Error)
	const slices = "polygon~1_" + polygonUpload

	r := polygonRouter()
	send := func(user, url, body string) *httptest.ResponseRecorder {
		return polygonPost(r, user, url, "application/json", strings.NewReader(body))
	}
	upload := `"upload_id":"` + polygonUpload + `","chunks":3`
	create := func(code, name, langs string) string {
		return `{` + upload + `,"code":"` + code + `","name":"` + name + `","points":1.5,"group_id":` +
			strconv.Itoa(int(groupID)) + `,"allowed_lang_ids":` + langs + `}`
	}

	requireRefused(t, send("1", "/preview", `{`+upload+`}`), http.StatusBadRequest, "upload_missing")

	uploadPackage(t, r, packageFiles(
		`<test group="0"/><test group="1" points="30"/><test group="2" points="70"/>`,
		`<group name="0" points-policy="complete-group"/><group name="1" points-policy="complete-group"/>`+
			`<group name="2" points-policy="complete-group"><dependencies><dependency group="0"/><dependency group="1"/></dependencies></group>`,
		testlibChecker, nil))

	w := send("1", "/preview", `{`+upload+`}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.JSONEq(t, `{
		"short_name": "domino", "name": "Domino tiling", "time_limit": 1.5, "memory_limit": 262144, "tests": 3,
		"limits_ok": {"time": true, "memory": true}, "choose_scoring": false,
		"single_tests": {"count": 0, "points": 0, "each": null},
		"subtasks": [{"points": 30, "tests": 1, "needs": []}, {"points": 70, "tests": 1, "needs": [1]}],
		"checker": "testlib", "statement": {"kind": "pdf", "language": "english"},
		"notes": [
			{"code": "zero_points", "args": {"tests": "1"}, "text": "Test 1 is worth 0 points and left out"},
			{"code": "needs_left_out", "args": {"group": "2", "needs": "0"},
			 "text": "The group 2 needs the group 0, which is worth nothing or has no tests, so it is not waited for"}
		]}`, w.Body.String())
	requireNothing(t, root, "domino")
	require.NoDirExists(t, filepath.Join("data", "problems"))
	require.Equal(t, []string{slices}, uploads(t), "the slices stay, the unpacked package goes")

	for name, body := range map[string]string{
		"a slice too many": `{"upload_id":"` + polygonUpload + `","chunks":4}`,
		"no slices":        `{"upload_id":"` + polygonUpload + `","chunks":0}`,
		"too many slices":  `{"upload_id":"` + polygonUpload + `","chunks":129}`,
		"a bad id":         `{"upload_id":"../x","chunks":3}`,
	} {
		t.Run(name, func(t *testing.T) {
			requireRefused(t, send("1", "/preview", body), http.StatusBadRequest, "upload_missing")
		})
	}
	requireRefused(t, send("2", "/preview", `{`+upload+`}`), http.StatusBadRequest, "upload_missing")
	requireRefused(t, send("2", "/import", create("domino", "D", "[1]")), http.StatusBadRequest, "upload_missing")

	requireRefused(t, send("1", "/import", create("domino", "D", "[]")), http.StatusBadRequest, "no_language")
	requireRefused(t, send("1", "/import", create("domino", "D", "[4242]")), http.StatusBadRequest, "no_language")
	// A page with a dot in its address does not open, and the plagiarism check skips a code with a hyphen.
	for _, code := range []string{"a/b", "a.b", "a-b", strings.Repeat("a", 29), ""} {
		requireRefused(t, send("1", "/import", create(code, "D", "[1]")), http.StatusBadRequest, "bad_code")
	}
	requireRefused(t, send("1", "/import", create("domino", "", "[1]")), http.StatusBadRequest, "bad_options")
	requireRefused(t, send("1", "/import", strings.Replace(create("domino", "D", "[1]"), `"group_id":`, `"group_id":99`, 1)),
		http.StatusBadRequest, "bad_options")
	requireRefused(t, send("1", "/import", `{"chunks":"x"}`), http.StatusBadRequest, "bad_options")
	require.NoError(t, os.MkdirAll(filepath.Join("data", "problems", "old"), 0o755))
	requireRefused(t, send("1", "/import", create("old", "D", "[1]")), http.StatusConflict, "files_exist")

	// A panic half way, and an error of the server itself.
	fail := func(*gorm.DB) { panic("boom") }
	require.NoError(t, db.DB.Callback().Create().Before("gorm:create").Register("fail_create", func(tx *gorm.DB) { fail(tx) }))
	require.Panics(t, func() { send("1", "/import", create("domino", "D", "[1]")) })
	fail = func(tx *gorm.DB) { tx.AddError(errors.New("secret detail")) }
	w = send("1", "/import", create("domino", "D", "[1]"))
	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.NotContains(t, w.Body.String(), "secret detail")
	fail = func(*gorm.DB) {}
	requireNothing(t, root, "domino")
	require.Equal(t, []string{slices}, uploads(t), "a failed create keeps the slices")

	w = send("1", "/import", create("domino", "Domino", "[1]"))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var answer struct {
		Problem struct{ Code string }
		Notes   []polygon.Message
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &answer))
	require.Equal(t, "domino", answer.Problem.Code)
	require.Equal(t, "solution_left_out", answer.Notes[len(answer.Notes)-1].Code)
	made := loadProblem(t, "domino")
	require.Equal(t, "Domino", made.Name)
	require.InDelta(t, 1.5, made.Points, 1e-9)
	require.InDelta(t, 1.5, made.TimeLimit, 1e-9)
	require.EqualValues(t, 262144, made.MemoryLimit)
	var authorUser uint
	require.NoError(t, db.DB.Raw("SELECT p.user_id FROM judge_profile p JOIN judge_problem_authors a ON a.profile_id = p.id WHERE a.problem_id = ?", made.ID).Scan(&authorUser).Error)
	require.EqualValues(t, 1, authorUser, "the author is the caller's profile")
	require.Empty(t, uploads(t), "a create removes the slices")

	uploadPackage(t, r, packageFiles(`<test points="100"/>`, "", "", nil))
	requireRefused(t, send("1", "/import", create("Domino", "D", "[1]")), http.StatusConflict, "code_taken")

	standard := packageFiles(`<test points="100"/>`, "", "", nil)
	delete(standard, "tests/01.a")
	uploadPackage(t, r, standard)
	w = send("1", "/preview", `{`+upload+`}`)
	requireRefused(t, w, http.StatusBadRequest, "needs_full")
	require.Contains(t, w.Body.String(), `"args":{"tests":"1"}`)

	uploadPackage(t, r, map[string]string{"readme.txt": "hello"})
	requireRefused(t, send("1", "/preview", `{`+upload+`}`), http.StatusBadRequest, "not_polygon")
}

func TestPolygonPreviewKinds(t *testing.T) {
	setupPolygonTest(t)
	r := polygonRouter()
	for name, want := range map[string]struct{ assets, checker, drop, kind, language string }{
		"interactor, LaTeX only": {interactorCpp, "interactive", "problem.pdf", "latex", "english"},
		"standard, no statement": {"", "standard", "problem", "none", ""},
	} {
		t.Run(name, func(t *testing.T) {
			files := packageFiles(`<test points="100"/>`, "", want.assets, nil)
			for file := range files {
				if strings.HasPrefix(file, "statements/english/"+want.drop) {
					delete(files, file)
				}
			}
			uploadPackage(t, r, files)
			w := polygonPost(r, "1", "/preview", "application/json", strings.NewReader(`{"upload_id":"`+polygonUpload+`","chunks":3}`))
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			var got struct {
				Checker   string
				Statement struct{ Kind, Language string }
				Notes     []polygon.Message
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
			require.Equal(t, want.checker, got.Checker)
			require.Equal(t, want.kind, got.Statement.Kind)
			require.Equal(t, want.language, got.Statement.Language)
			require.NotNil(t, got.Notes, "notes is never null")
		})
	}
}

func polygonPreview(r http.Handler) *httptest.ResponseRecorder {
	return polygonPost(r, "1", "/preview", "application/json", strings.NewReader(`{"upload_id":"`+polygonUpload+`","chunks":3}`))
}

func TestPolygonPreviewNoteWithoutArgs(t *testing.T) {
	setupPolygonTest(t)
	r := polygonRouter()
	uploadPackage(t, r, packageFiles(twoTests, twoGroups, testlibChecker+interactorCpp, map[string]string{"problem.xml": strings.Replace(
		problemXML(twoTests, twoGroups, testlibChecker+interactorCpp), "<judging>", `<judging input-file="a.inp">`, 1)}))
	w := polygonPreview(r)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"code":"io_with_interactor","args":{}`)
	require.Contains(t, w.Body.String(), `"checker":"interactive_testlib"`)
}

// TestPolygonPreviewRefusesLikeCreate: what create refuses about the package is
// refused before the setter fills in the form.
func TestPolygonPreviewRefusesLikeCreate(t *testing.T) {
	long := strings.Repeat("c", 100) + ".cpp"
	for name, c := range map[string]struct {
		change func(files map[string]string)
		limit  int64
		want   string
	}{
		"a statement that is not a PDF": {func(f map[string]string) { f["statements/english/problem.pdf"] = "no" }, 1 << 20, "not a PDF"},
		"a checker with a long name": {func(f map[string]string) {
			f["files/"+long] = checkerSource
			f["problem.xml"] = strings.Replace(f["problem.xml"], "check.cpp", long, 1)
		}, 1 << 20, "too long"},
		"a statement that is too big": {func(f map[string]string) { delete(f, "statements/english/problem.pdf") }, 5, "larger than"},
	} {
		t.Run(name, func(t *testing.T) {
			setupPolygonTest(t)
			shrinkWholeFile(t, c.limit)
			r := polygonRouter()
			files := packageFiles(twoTests, twoGroups, testlibChecker, nil)
			c.change(files)
			uploadPackage(t, r, files)
			w := polygonPreview(r)
			requireRefused(t, w, http.StatusBadRequest, "bad_package")
			require.Contains(t, w.Body.String(), c.want)
		})
	}
}

func TestPolygonBusy(t *testing.T) {
	setupPolygonTest(t)
	r := polygonRouter()
	uploadPackage(t, r, packageFiles(twoTests, twoGroups, "", nil))
	for range cap(polygonPlaces) {
		polygonPlaces <- struct{}{}
	}
	requireRefused(t, polygonPreview(r), http.StatusServiceUnavailable, "busy")
	requireRefused(t, polygonPost(r, "1", "/import", "application/json",
		strings.NewReader(`{"upload_id":"`+polygonUpload+`","chunks":3}`)), http.StatusServiceUnavailable, "busy")
	for range cap(polygonPlaces) {
		<-polygonPlaces
	}
	require.Equal(t, 2, cap(polygonPlaces))
	require.Equal(t, http.StatusOK, polygonPreview(r).Code)
	require.Empty(t, polygonPlaces)
}

// TestWithPolygonPackage stops before every step in turn, and then not at all.
func TestWithPolygonPackage(t *testing.T) {
	setupPolygonTest(t)
	uploadPackage(t, polygonRouter(), packageFiles(twoTests, twoGroups, "", nil))
	unpacked := func() bool {
		found, err := filepath.Glob(filepath.Join(chunkRoot(), "polygon-*", "package"))
		require.NoError(t, err)
		return len(found) > 0
	}
	run := func(stopAt int, use func(string, *polygon.Package) error) error {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set("user_id", uint(1))
		c.Request = httptest.NewRequest(http.MethodPost, "/", nil).WithContext(&stepContext{
			Context: context.Background(), before: func(step int) error {
				require.Equal(t, step > 0, unpacked(), "step %d", step)
				if step == stopAt {
					return context.Canceled
				}
				return nil
			}})
		return withPolygonPackage(c, polygonUploadInput{UploadID: polygonUpload, Chunks: 3}, use)
	}
	steps := 0
	for ; ; steps++ {
		reached := false
		err := run(steps, func(string, *polygon.Package) error {
			reached = true
			return nil
		})
		require.Len(t, uploads(t), 1, "only the slices stay")
		if err == nil {
			require.True(t, reached)
			break
		}
		require.ErrorIs(t, err, context.Canceled)
		require.False(t, reached, "used after a cancel")
	}
	require.Greater(t, steps, len(packageFiles(twoTests, twoGroups, "", nil)), "unpacking looks before every entry")

	used := false
	require.NoError(t, run(-1, func(dir string, _ *polygon.Package) error {
		used = true
		require.NoFileExists(t, filepath.Join(filepath.Dir(dir), "package.zip"), "the zip goes once it is unpacked")
		require.Len(t, polygonPlaces, 1)
		return nil
	}))
	require.True(t, used)
	require.Panics(t, func() { _ = run(-1, func(string, *polygon.Package) error { panic("boom") }) })
	require.Empty(t, polygonPlaces, "every place is free again")
	require.Len(t, uploads(t), 1)
}

func TestPolygonImportAuthor(t *testing.T) {
	_, groupID, _ := setupPolygonTest(t)
	r := polygonRouter()
	uploadPackage(t, r, packageFiles(twoTests, twoGroups, "", nil))
	body := `{"upload_id":"` + polygonUpload + `","chunks":3,"code":"x","name":"X","points":1,"group_id":` +
		strconv.Itoa(int(groupID)) + `,"allowed_lang_ids":[1]}`

	failing := true
	require.NoError(t, db.DB.Callback().Query().Before("gorm:query").Register("fail_profile", func(tx *gorm.DB) {
		if _, ok := tx.Statement.Dest.(*models.Profile); ok && failing {
			tx.AddError(errors.New("secret detail"))
		}
	}))
	w := polygonPost(r, "1", "/import", "application/json", strings.NewReader(body))
	require.Equal(t, http.StatusInternalServerError, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "secret detail")

	failing = false
	require.NoError(t, db.DB.Exec("DELETE FROM judge_profile").Error)
	requireRefused(t, polygonPost(r, "1", "/import", "application/json", strings.NewReader(body)), http.StatusBadRequest, "bad_options")
}

func TestImportPolygon_MainSolution(t *testing.T) {
	_, groupID, authorID := setupPolygonTest(t)
	require.NoError(t, db.DB.Create(&models.Language{Key: "PY3", Name: "Python 3", CommonName: "Python", Ace: "python", Pygments: "python", Extension: "py"}).Error)
	tests := `<test points="100"/>`
	main := `<solutions><solution tag="wrong-answer"><source path="files/wa.cpp" type="cpp.g++17"/></solution>` +
		`<solution tag="main"><source path="files/main.cpp" type="cpp.g++17"/></solution></solutions>`

	for name, tc := range map[string]struct {
		assets, source string
		languages      []uint
		why            string // "" when it is taken over
	}{
		"taken":           {main, "int main(){}\r\n", []uint{1, 2}, ""},
		"language not in": {main, "int main(){}", []uint{2}, polygon.SolutionLanguage},
		"none in package": {"", "", []uint{1}, polygon.NoSolution},
		"too long":        {main, strings.Repeat("a", 65537), []uint{1}, polygon.SolutionSource},
		"not text":        {main, "int \xff\xfe", []uint{1}, polygon.SolutionSource},
		"file not in it":  {main, "", []uint{1}, polygon.NoSolution},
	} {
		t.Run(name, func(t *testing.T) {
			extra := map[string]string{}
			if tc.source != "" {
				extra["files/main.cpp"] = tc.source
			}
			dir, pkg := unpackPackage(t, packageFiles(tests, "", testlibChecker+tc.assets, extra))
			code := "p" + strconv.Itoa(len(name)) + strings.ReplaceAll(name, " ", "")
			notes, err := importPolygon(context.Background(), dir, pkg, options(code, groupID, authorID, tc.languages))
			require.NoError(t, err)
			var why []string
			for _, n := range notes {
				if n.Code == "solution_left_out" {
					why = append(why, n.Args["why"])
				}
			}
			var codes []models.ProblemSolution
			require.NoError(t, db.DB.Where("problem_id = ?", loadProblem(t, code).ID).Find(&codes).Error)
			if tc.why != "" {
				require.Equal(t, []string{tc.why}, why)
				require.Empty(t, codes)
				return
			}
			require.Empty(t, why)
			require.Len(t, codes, 1)
			require.True(t, codes[0].IsMain)
			require.Equal(t, "int main(){}\n", codes[0].Source)
			require.EqualValues(t, 1, codes[0].LanguageID)
			require.Equal(t, authorID, codes[0].SavedByID)
		})
	}
}
