package v2

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/api/v2/admin"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// suggestionFixture is the exam fixture with the routes of suggestions. student
// has a rating of 1450, member none, and staff reviews suggestions.
type suggestionFixture struct {
	examFixture
	router *gin.Engine
}

var suggestionPerms = map[string][]string{
	"staff":     {auth.PermManageSuggestions, "judge.edit_exam"},
	"publisher": {auth.PermManageSuggestions, "judge.publish_exam", "judge.add_organization"},
	"editor":    {"judge.suggest_new_problem"},
}

func setupSuggestionDB(t *testing.T) suggestionFixture {
	t.Helper()
	fx := suggestionFixture{examFixture: setupExamDB(t)}
	require.NoError(t, db.DB.AutoMigrate(&models.JudgeRole{}, &models.ContestJudge{}, &models.ContestTag{}, &models.OrganizationRequest{}, &models.Rating{}, &models.License{}, &models.ProblemData{}, &models.Notification{},
		&models.Suggestion{}, &models.SuggestionFile{}, &models.SuggestionEvent{}, &models.AdminNotice{}, &models.BurstFlag{}, &models.Ticket{},
		&models.ContestClarification{}, &models.ContestMoss{}, &models.PlagiarismResult{}, models.ContestMoss{}, &models.PlagiarismResult{}, &models.CommentLock{}, &models.ProblemTranslation{}, &models.ProblemClarification{}, &models.PlagiarismAIReference{}, &models.CommentVote{}, &models.CommentRevision{}, &models.MiscConfig{}, &models.LessonProblem{},

		&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserPermission{}, &models.AuthGroup{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{}))
	require.NoError(t, db.DB.AutoMigrate(&models.ProfileOrganization{}))
	if !db.DB.Migrator().HasTable("judge_problempointsvote") {
		require.NoError(t, db.DB.Exec("CREATE TABLE judge_problempointsvote (id INT, problem_id INT, voter_id INT, points INT)").Error)
	}
	require.NoError(t, auth.SeedSuggestionPermission(db.DB))

	t.Chdir(t.TempDir())
	dataRoot, err := filepath.Abs(filepath.Join("problems", "data"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(dataRoot, 0o755))
	old := config.C
	t.Cleanup(func() { config.C = old })
	config.C.App.ProblemDataRoot = dataRoot

	require.NoError(t, db.DB.Create(&models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp", Pygments: "cpp", Extension: "cpp", IncludeInProblem: true}).Error)
	require.NoError(t, db.DB.Create(&models.ProblemGroup{Name: problem.DefaultGroupName, FullName: "Luyện tập"}).Error)
	fx.rate(t, "student", 1450)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username IN ?", []string{"admin", "publisher"}).Update("is_active", true).Error)
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username = ?", "admin").Update("is_superuser", true).Error)

	gin.SetMode(gin.TestMode)
	fx.router = gin.New()
	fx.router.Use(func(c *gin.Context) {
		name := c.GetHeader("X-As")
		if name == "" {
			return
		}
		access := &auth.UserAccess{UserID: fx.users[name].ID, IsActive: true, IsSuperuser: name == "admin", Perms: auth.PermSet{}}
		for _, p := range suggestionPerms[name] {
			access.Perms[p] = struct{}{}
		}
		c.Set("user_id", fx.users[name].ID)
		c.Set("django_access", access)
	})
	r := fx.router
	r.GET("/suggestions/eligibility", SuggestionEligibility)
	r.GET("/suggestions", SuggestionMine)
	r.POST("/suggestions", SuggestionCreate)
	r.POST("/suggestions/files", SuggestionFileCreate)
	r.POST("/suggestions/files/chunk", SuggestionFileChunk)
	r.GET("/suggestions/file/:id", SuggestionFileGet)
	r.GET("/suggestions/slug/:slug", SuggestionSlug)
	r.GET("/suggestion/:id", SuggestionDetail)
	r.PATCH("/suggestion/:id", SuggestionUpdate)
	r.POST("/suggestion/:id/withdraw", SuggestionWithdraw)
	r.GET("/admin/suggestions", AdminSuggestionList)
	r.POST("/admin/suggestion/:id/decision", AdminSuggestionDecide)
	r.POST("/admin/suggestion/:id/accept", AdminSuggestionAccept)
	r.GET("/admin/overview", AdminOverview)
	r.GET("/organization/:id/overview", auth.RequireOrgStaff(), OrganizationOverview)
	r.GET("/organization/:id", OrganizationDetail)
	r.GET("/organization/:id/problems", OrganizationProblemList)
	r.POST("/organization/:id/problems", OrganizationProblemCreate)
	r.POST("/organization/:id/contests", OrganizationContestCreate)
	r.PATCH("/admin/organization/:id", auth.RequireOrgEdit(), AdminOrganizationUpdate)
	r.GET("/admin/contest/:key", auth.RequireContestEdit(), AdminContestDetail)
	r.PATCH("/admin/contest/:key", auth.RequireContestEdit(), AdminContestUpdate)
	r.GET("/problems/suggest", SuggestProblemList)
	r.GET("/admin/problem/:code", auth.RequireProblemDraftEdit(), AdminProblemDetail)
	r.PATCH("/admin/problem/:code", auth.RequireProblemDraftEdit(), AdminProblemUpdate)
	r.POST("/admin/problem/:code/data", auth.RequireProblemDraftEdit(), admin.AdminProblemDataUpload)
	r.PATCH("/admin/problem/:code/data/testcase/:id", auth.RequireProblemDraftEdit(), admin.AdminProblemDataTestCaseUpdate)
	r.POST("/admin/problem/:code/data/chunk", auth.RequireProblemDraftEdit(), admin.AdminProblemDataChunk)
	r.DELETE("/admin/problem/:code/data/file/*path", auth.RequireProblemEdit(), admin.AdminProblemDataFileDelete)
	r.GET("/admin/exam/:id", auth.RequireExamEdit(), AdminExamDetail)
	r.PATCH("/admin/exam/:id", auth.RequireExamEdit(), AdminExamUpdate)
	r.DELETE("/admin/exam/:id", AdminExamDelete)
	return fx
}

func (fx suggestionFixture) rate(t *testing.T, name string, rating int) {
	t.Helper()
	id := fx.profiles[name].ID
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", id).Update("rating", rating).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Rating{UserID: id, ContestID: 1, ParticipationID: id, Rank: 1, RatingVal: rating, LastRated: time.Now()}).Error)
}

func doRequestAs(fx suggestionFixture, as, method, target, raw string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-As", as)
	w := httptest.NewRecorder()
	fx.router.ServeHTTP(w, req)
	return w
}

// do sends a request and requires its status; the body comes back decoded.
func (fx suggestionFixture) do(t *testing.T, as, method, target string, body any, status int) map[string]any {
	t.Helper()
	raw := ""
	if body != nil {
		raw = toJSON(t, body)
	}
	w := doRequestAs(fx, as, method, target, raw)
	require.Equal(t, status, w.Code, "%s %s as %s: %s", method, target, as, w.Body.String())
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func (fx suggestionFixture) upload(t *testing.T, as, kind, name string, content []byte, status int) string {
	t.Helper()
	id := fmt.Sprintf("%032x", time.Now().UnixNano())
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	require.NoError(t, form.WriteField("upload_id", id))
	require.NoError(t, form.WriteField("index", "0"))
	part, err := form.CreateFormFile("chunk", "blob")
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, form.Close())
	req := httptest.NewRequest(http.MethodPost, "/suggestions/files/chunk", &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-As", as)
	w := httptest.NewRecorder()
	fx.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	out := fx.do(t, as, http.MethodPost, "/suggestions/files", map[string]any{"upload_id": id, "chunks": 1, "name": name, "kind": kind}, status)
	got, _ := out["id"].(string)
	return got
}

func testZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, _ = w.Write([]byte(content))
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

var onePDF = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")

type obj = map[string]any

func problemSuggestion(name string, more obj) obj {
	p := obj{"name": name, "statement": "Tính tổng"}
	for k, v := range more {
		p[k] = v
	}
	return obj{"kind": "problem", "content": obj{"problem": p}, "contacts": []obj{{"type": "email", "value": "a@example.com"}}}
}

func (fx suggestionFixture) suggest(t *testing.T, as string, body obj) string {
	t.Helper()
	return fmt.Sprintf("%.0f", fx.do(t, as, http.MethodPost, "/suggestions", body, http.StatusCreated)["id"])
}

func suggestionState(t *testing.T, id string) models.Suggestion {
	t.Helper()
	var s models.Suggestion
	require.NoError(t, db.DB.First(&s, id).Error)
	return s
}

func TestExamSuggestion_Eligibility(t *testing.T) {
	fx := setupSuggestionDB(t)
	reason := func(as, kind string) string {
		return fx.do(t, as, http.MethodGet, "/suggestions/eligibility", nil, http.StatusOK)[kind].(obj)["reason"].(string)
	}
	require.Equal(t, "sign_in", reason("", "problem"))
	require.Equal(t, "not_eligible", reason("member", "problem"))
	require.Equal(t, "", reason("student", "exam"))
	require.Equal(t, "", reason("editor", "problem"), "today's permission is enough")
	require.Equal(t, "", reason("member", "organization"), "with a proof")
	body := fx.do(t, "member", http.MethodPost, "/suggestions", problemSuggestion("A", nil), http.StatusForbidden)
	require.Equal(t, "not_eligible", body["code"])

	// A rating from before, but no rated contest.
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["member"].ID).Update("rating", 2000).Error)
	require.Equal(t, "not_eligible", reason("member", "problem"))
	require.NoError(t, db.DB.Create(&models.UserRestriction{UserID: fx.profiles["student"].ID, Kind: "post", Reason: "x", CreatedAt: time.Now()}).Error)
	require.Equal(t, "restricted", reason("student", "problem"))
}

func TestExamSuggestion_ProblemLife(t *testing.T) {
	fx := setupSuggestionDB(t)
	tests := fx.upload(t, "student", "archive", "tests.zip", testZip(t, map[string]string{"1.in": "1 2\n", "1.out": "3\n", "2.in": "2 2\n", "2.out": "4\n"}), http.StatusCreated)
	body := problemSuggestion("Tổng hai số", obj{"archive": obj{"file": tests}, "solution": "Cộng lại.", "code": "int main(){}", "language": "CPP17"})
	id := fx.suggest(t, "student", body)
	require.Equal(t, "duplicate", fx.do(t, "student", http.MethodPost, "/suggestions", body, http.StatusConflict)["code"], "sent twice after a lost answer")

	// Reviewers hear of it, on the site and outside; the author and others do not.
	var told []uint
	require.NoError(t, db.DB.Model(&models.Notification{}).Order("user_id").Pluck("user_id", &told).Error)
	require.Equal(t, []uint{fx.users["admin"].ID}, told)
	var notice models.AdminNotice
	require.NoError(t, db.DB.First(&notice).Error)
	require.Equal(t, "Tổng hai số", notice.Title)
	require.Equal(t, "student", notice.Sender)

	// Nobody else learns that it exists.
	for _, as := range []string{"", "member", "editor"} {
		fx.do(t, as, http.MethodGet, "/suggestion/"+id, nil, http.StatusNotFound)
		fx.do(t, as, http.MethodGet, "/suggestions/file/"+tests, nil, http.StatusNotFound)
		fx.do(t, as, http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "x"}, http.StatusNotFound)
	}
	fx.do(t, "member", http.MethodPatch, "/suggestion/"+id, body, http.StatusNotFound)
	fx.do(t, "staff", http.MethodPatch, "/suggestion/"+id, body, http.StatusForbidden)
	fx.do(t, "student", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "x"}, http.StatusNotFound)
	fx.do(t, "member", http.MethodGet, "/admin/suggestions", nil, http.StatusForbidden)
	fx.do(t, "staff", http.MethodGet, "/suggestions/file/"+tests, nil, http.StatusOK)
	require.NotContains(t, fx.do(t, "student", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK), "notes")

	// Changes are asked for, and it is sent again.
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"action": "changes", "version": 1}, http.StatusBadRequest)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"action": "changes", "version": 1, "comment": "Thêm ví dụ"}, http.StatusOK)
	body["version"] = 1
	fx.do(t, "student", http.MethodPatch, "/suggestion/"+id, body, http.StatusOK)
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)
	fx.do(t, "student", http.MethodPatch, "/suggestion/"+id, body, http.StatusConflict)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "tong"}, http.StatusConflict)

	// A code that cannot be used leaves it waiting and nothing behind.
	require.Equal(t, "code_taken", fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 2, "code": "a1"}, http.StatusConflict)["code"])
	require.Equal(t, "bad_code", fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 2, "code": "a b"}, http.StatusBadRequest)["code"])
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)

	refused := fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 2, "code": "tong", "group_id": 999}, http.StatusBadRequest)
	require.Equal(t, []any{"bad_group", "group_id"}, []any{refused["code"], refused["field"]})

	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 2, "code": "tong"}, http.StatusOK)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 2, "code": "tong2"}, http.StatusConflict)
	var p models.Problem
	require.NoError(t, db.DB.Preload("Authors").Preload("AllowedLangs").Where("code = ?", "tong").First(&p).Error)
	require.False(t, p.IsPublic)
	require.Equal(t, "Tổng hai số", p.Name)
	require.Equal(t, fx.profiles["student"].ID, *p.SuggesterID)
	require.Empty(t, p.Authors)
	require.Empty(t, p.Source)
	require.Len(t, p.AllowedLangs, 1)
	var cases int64
	require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ?", p.ID).Count(&cases).Error)
	require.EqualValues(t, 2, cases)
	require.FileExists(t, filepath.Join(config.C.App.ProblemDataRoot, "tong", "init.yml"))
	var editorial models.Solution
	require.NoError(t, db.DB.Where("problem_id = ?", p.ID).First(&editorial).Error)
	require.False(t, editorial.IsPublic)
	require.Contains(t, editorial.Content, "```cpp\nint main(){}\n```")
	accepted := suggestionState(t, id)
	require.Equal(t, models.SuggestionAccepted, accepted.State)
	require.Equal(t, fx.profiles["staff"].ID, *accepted.DecidedBy, "a profile id")

	// The suggester edits the draft, but not all of it, until it is published.
	require.Equal(t, true, fx.do(t, "student", http.MethodGet, "/admin/problem/tong", nil, http.StatusOK)["draft_only"])
	require.NotContains(t, fx.do(t, "staff", http.MethodGet, "/admin/problem/tong", nil, http.StatusOK), "draft_only")
	fx.do(t, "member", http.MethodGet, "/admin/problem/tong", nil, http.StatusForbidden)
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"name": "Tổng"}, http.StatusOK)
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"is_public": true, "author_ids": []uint{fx.profiles["student"].ID}}, http.StatusOK)
	require.NoError(t, db.DB.Preload("Authors").First(&p, p.ID).Error)
	require.False(t, p.IsPublic, "fields a suggester does not decide on are left alone, as for others without the permission")
	require.Empty(t, p.Authors)

	// But not what others did with it, nor once a contest uses it.
	as := func(name string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set("user_id", fx.users[name].ID)
		access := &auth.UserAccess{UserID: fx.users[name].ID, IsActive: true, Perms: auth.PermSet{}}
		for _, perm := range suggestionPerms[name] {
			access.Perms[perm] = struct{}{}
		}
		c.Set("django_access", access)
		return c
	}
	theirs := models.Submission{UserID: fx.profiles["member"].ID, ProblemID: p.ID, Problem: p}
	require.False(t, auth.CanEditProblem(as("student"), &p))
	require.False(t, auth.CanSeeSubmissionDetail(as("student"), &theirs))
	require.True(t, auth.CanSeeSubmissionDetail(as("staff"), &theirs))
	require.True(t, auth.CanViewProblem(as("student"), &p))
	entry := models.ContestProblem{ProblemID: p.ID, ContestID: 1, Points: 1}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&entry).Error)
	fx.do(t, "student", http.MethodGet, "/admin/problem/tong", nil, http.StatusForbidden)
	fx.do(t, "staff", http.MethodGet, "/admin/problem/tong", nil, http.StatusOK)
	sees := func(name string) bool {
		where, args := auth.VisibleProblemFilter(as(name))
		var n int64
		require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = ?", p.ID).Where(where, args...).Count(&n).Error)
		require.Equal(t, n == 1, auth.CanViewProblem(as(name), &p), "the list and the page agree")
		return n == 1
	}
	require.False(t, sees("student"), "they may take part in the contest")
	require.True(t, sees("staff"))
	require.False(t, fx.do(t, "student", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)["suggestion"].(obj)["editable"].(bool))
	// Without a draft row it was published once, and is now hidden for the contest.
	var draft models.SuggestionDraft
	require.NoError(t, db.DB.Where("object_id = ? AND kind = ?", p.ID, models.SuggestProblem).First(&draft).Error)
	require.NoError(t, db.DB.Where("object_id = ? AND kind = ?", p.ID, models.SuggestProblem).Delete(&models.SuggestionDraft{}).Error)
	require.False(t, sees("staff"))
	queued := func() any { return fx.do(t, "staff", http.MethodGet, "/problems/suggest", nil, http.StatusOK)["total"] }
	before := queued()
	require.False(t, auth.CanSeeSubmissionDetail(as("staff"), &theirs))
	require.NoError(t, db.DB.Delete(&entry).Error)
	require.True(t, sees("staff"), "suggested the old way")
	require.Equal(t, before.(float64)+1, queued())
	require.NoError(t, db.DB.Create(&draft).Error)
	require.True(t, sees("student"))
	fx.do(t, "student", http.MethodGet, "/admin/problem/tong", nil, http.StatusOK)

	result := func() (editable, public bool) {
		row := fx.do(t, "student", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)["suggestion"].(obj)
		return row["editable"].(bool), row["public"].(bool)
	}
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/tong", obj{"is_public": true}, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/admin/problem/tong", nil, http.StatusForbidden)
	editable, public := result()
	require.True(t, !editable && public)
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/tong", obj{"is_public": false}, http.StatusOK)
	editable, public = result()
	require.False(t, editable || public, "hidden again: neither a draft nor on the site")
}

func TestExamSuggestion_ProblemMaterial(t *testing.T) {
	fx := setupSuggestionDB(t)
	statement := fx.upload(t, "student", "pdf", "de.pdf", onePDF, http.StatusCreated)
	broken := fx.upload(t, "student", "archive", "x.zip", testZip(t, map[string]string{"readme.txt": "?"}), http.StatusCreated)
	fx.upload(t, "student", "pdf", "x.pdf", []byte("<script>"), http.StatusBadRequest)
	fx.upload(t, "student", "pdf", "cut.pdf", []byte("%PDF-1.4\nnothing here"), http.StatusBadRequest)
	fx.upload(t, "member", "pdf", "x.pdf", onePDF, http.StatusForbidden)

	id := fx.suggest(t, "student", problemSuggestion("PDF", obj{"statement": "", "statement_file": obj{"file": statement}, "archive": obj{"file": broken}}))
	again := fx.upload(t, "student", "pdf", "copy.pdf", onePDF, http.StatusCreated)
	require.Equal(t, "duplicate", fx.do(t, "student", http.MethodPost, "/suggestions",
		problemSuggestion("Again", obj{"statement_file": obj{"file": again}}), http.StatusConflict)["code"])

	out := fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "frompdf", "points": 2}, http.StatusOK)
	codes := []string{}
	for _, n := range out["notes"].([]any) {
		codes = append(codes, n.(obj)["code"].(string))
	}
	require.Equal(t, []string{"statement_unread", "tests_unread", "default_limits"}, codes)
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "frompdf").First(&p).Error)
	require.NotEmpty(t, p.PdfURL)
	require.Equal(t, 2.0, p.Points)
}

// A package whose limits the site does not take is still accepted, with the default ones.
func TestExamSuggestion_PackageLimits(t *testing.T) {
	fx := setupSuggestionDB(t)
	file := fx.upload(t, "student", "archive", "p.zip", testZip(t, map[string]string{
		"problem.xml": `<?xml version="1.0"?><problem revision="1" short-name="slow"><names><name language="english" value="Slow"/></names>` +
			`<statements><statement language="english" path="statements/english/problem.pdf" type="application/pdf"/></statements>` +
			`<judging><testset name="tests"><time-limit>90000</time-limit><memory-limit>268435456</memory-limit><test-count>1</test-count>` +
			`<input-path-pattern>tests/%02d</input-path-pattern><answer-path-pattern>tests/%02d.a</answer-path-pattern>` +
			`<tests><test method="manual" points="100"/></tests></testset></judging>` +
			`<assets><checker name="c" type="testlib"><source path="files/check.cpp" type="cpp.g++17"/></checker></assets></problem>`,
		"statements/english/problem.pdf": string(onePDF), "files/check.cpp": "int main() { return 0; }",
		"tests/01": "1\n", "tests/01.a": "1\n",
	}), http.StatusCreated)
	id := fx.suggest(t, "student", problemSuggestion("Slow", obj{"archive": obj{"file": file}}))

	out := fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "slow"}, http.StatusOK)
	codes := []string{}
	for _, n := range out["notes"].([]any) {
		codes = append(codes, n.(obj)["code"].(string))
	}
	require.Equal(t, []string{"package_note", "default_limits"}, codes)
	first := out["notes"].([]any)[0].(obj)
	require.Equal(t, "slow", first["problem"])
	require.Equal(t, "solution_left_out", first["message"].(obj)["code"])
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "slow").First(&p).Error)
	require.Equal(t, draftTimeLimit, p.TimeLimit)
	require.EqualValues(t, draftMemoryLimit, p.MemoryLimit)
	var tests int64
	require.NoError(t, db.DB.Model(&models.ProblemTestCase{}).Where("dataset_id = ? AND type = ?", p.ID, "C").Count(&tests).Error)
	require.EqualValues(t, 1, tests)
}

func TestExamSuggestion_LimitsAndSpam(t *testing.T) {
	fx := setupSuggestionDB(t)
	ids := []string{}
	for i := range 5 {
		ids = append(ids, fx.suggest(t, "student", problemSuggestion(fmt.Sprint("P", i), nil)))
	}
	require.Equal(t, "limit_waiting", fx.do(t, "student", http.MethodPost, "/suggestions", problemSuggestion("P6", nil), http.StatusTooManyRequests)["code"])
	fx.do(t, "student", http.MethodPost, "/suggestion/"+ids[0]+"/withdraw", nil, http.StatusOK)
	fx.do(t, "student", http.MethodPost, "/suggestion/"+ids[0]+"/withdraw", nil, http.StatusConflict)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+ids[1]+"/decision", obj{"action": "spam", "version": 1}, http.StatusOK)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+ids[2]+"/decision", obj{"action": "spam", "version": 1}, http.StatusOK)
	require.Equal(t, "blocked", fx.do(t, "student", http.MethodPost, "/suggestions", problemSuggestion("P7", nil), http.StatusTooManyRequests)["code"])
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+ids[2]+"/decision", obj{"action": "undo_spam"}, http.StatusOK)
	fx.suggest(t, "student", problemSuggestion("P8", nil))
	mine := fx.do(t, "student", http.MethodGet, "/suggestions", nil, http.StatusOK)
	require.EqualValues(t, 6, mine["total"])
	require.EqualValues(t, 0, fx.do(t, "member", http.MethodGet, "/suggestions", nil, http.StatusOK)["total"])
}

func examSuggestion(paper string, problems ...obj) obj {
	return obj{"kind": "exam", "contacts": []obj{{"type": "zalo", "value": "0900"}}, "content": obj{"exam": obj{
		"name": "HSG Huế 2026", "date": "2026-03-05", "category_name": "HSG Huế", "paper": obj{"file": paper}, "problems": problems}}}
}

func TestExamSuggestion_Exam(t *testing.T) {
	fx := setupSuggestionDB(t)
	paper := fx.upload(t, "student", "pdf", "de.pdf", onePDF, http.StatusCreated)
	tests := fx.upload(t, "student", "archive", "all.zip", testZip(t, map[string]string{
		"b1/1.in": "1", "b1/1.out": "1", "b1/2.in": "1", "b1/2.out": "1", "b2/1.in": "1", "b2/1.out": "1"}), http.StatusCreated)
	body := examSuggestion(paper, obj{"name": "Bài 1", "points": 6, "folder": "b1/"}, obj{"existing": "a1", "points": 4}, obj{"name": "Bài 3", "statement": "Riêng", "points": 5.5, "folder": "b2/"})
	body["content"].(obj)["exam"].(obj)["tests"] = obj{"file": tests}
	id := fx.suggest(t, "student", body)
	bad := examSuggestion(paper, obj{"existing": "hid", "points": 1})
	require.Equal(t, "unknown_problem", fx.do(t, "student", http.MethodPost, "/suggestions", bad, http.StatusBadRequest)["code"], "a hidden problem does not exist")

	accept := obj{"version": 1, "slug": "hsg-hue-2026", "category_id": fx.cats["hsg9"],
		"problems": []obj{{"code": "hue1", "pages": "1"}, {}, {"code": "a2"}}}
	url := "/admin/suggestion/" + id + "/accept"
	refused := fx.do(t, "staff", http.MethodPost, url, accept, http.StatusConflict)
	require.Equal(t, "problems.2.code", refused["field"])
	require.NoDirExists(t, filepath.Join("data", "problems", "hue1"), "the first draft is taken back")
	var left int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "hue1").Count(&left).Error)
	require.Zero(t, left)
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)

	accept["problems"].([]obj)[2]["code"] = "hue3"
	accept["new_category"] = "HSG Huế"
	fx.do(t, "staff", http.MethodPost, url, accept, http.StatusForbidden)
	accept["slug"] = "la"
	fx.do(t, "publisher", http.MethodPost, url, accept, http.StatusConflict)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code LIKE ?", "hue%").Count(&left).Error)
	require.Zero(t, left, "a failure of the last step undoes the drafts too")
	accept["slug"] = "hsg-hue-2026"
	fx.do(t, "publisher", http.MethodPost, url, accept, http.StatusOK)

	var e models.Exam
	require.NoError(t, db.DB.Where("slug = ?", "hsg-hue-2026").First(&e).Error)
	require.False(t, e.IsPublic)
	require.Equal(t, 2026, e.Year)
	var category models.ExamCategory
	require.NoError(t, db.DB.First(&category, e.CategoryID).Error)
	require.Equal(t, "hsg-hue", category.Slug)
	var rows []struct {
		Code     string
		MaxScore float64
		PdfURL   string
	}
	require.NoError(t, db.DB.Table("exam_problem ep").Select("p.code, ep.max_score, p.pdf_url").Joins("JOIN judge_problem p ON p.id = ep.problem_id").
		Where("ep.exam_id = ?", e.ID).Order("ep.position").Scan(&rows).Error)
	require.Len(t, rows, 3)
	require.Equal(t, []string{"hue1", "a1", "hue3"}, []string{rows[0].Code, rows[1].Code, rows[2].Code})
	require.Equal(t, 5.5, rows[2].MaxScore)
	require.NotEmpty(t, rows[0].PdfURL, "without a statement of its own it shows the paper")
	require.Empty(t, rows[2].PdfURL)

	exam := fmt.Sprint("/admin/exam/", e.ID)
	fx.do(t, "student", http.MethodGet, exam, nil, http.StatusOK)
	fx.do(t, "member", http.MethodGet, exam, nil, http.StatusForbidden)
	fx.do(t, "student", http.MethodGet, "/admin/problem/hue1", nil, http.StatusOK)
	fx.do(t, "student", http.MethodGet, "/admin/problem/a1", nil, http.StatusForbidden)
	fx.do(t, "student", http.MethodGet, fmt.Sprint("/admin/exam/", fx.exams["draft"]), nil, http.StatusForbidden)

	// Points: 5 for the exam and 20 for each new problem, once they are public.
	// a1 was already on the site.
	points := func() int {
		t.Helper()
		var p models.Profile
		require.NoError(t, db.DB.Select("id", "contribution_points").First(&p, fx.profiles["student"].ID).Error)
		return p.ContributionPoints
	}
	require.Zero(t, points())
	var problems []obj
	require.NoError(t, db.DB.Table("exam_problem").Select("problem_id, max_score").Where("exam_id = ?", e.ID).Order("position").Find(&problems).Error)
	save := func(version int, public bool) {
		t.Helper()
		fx.do(t, "publisher", http.MethodPatch, exam, obj{"slug": e.Slug, "name": e.Name, "category_id": e.CategoryID, "year": e.Year, "is_public": public, "version": version, "problems": problems}, http.StatusOK)
	}
	save(1, true)
	require.Equal(t, 5, points())
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code IN ?", []string{"hue1", "a1", "hue3"}).Update("is_public", true).Error)
	save(2, true)
	require.Equal(t, 45, points())
	save(3, false)
	require.Equal(t, 40, points())
	save(4, true)
	fx.do(t, "publisher", http.MethodDelete, exam, nil, http.StatusOK)
	require.Equal(t, 40, points(), "its problems stay")
}

func TestExamSuggestion_AcceptOnce(t *testing.T) {
	fx := setupSuggestionDB(t)
	id := fx.suggest(t, "student", problemSuggestion("Race", nil))
	codes := make([]int, 4)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() {
			req := httptest.NewRequest(http.MethodPost, "/admin/suggestion/"+id+"/accept", strings.NewReader(fmt.Sprintf(`{"version":1,"code":"race%d"}`, i)))
			req.Header.Set("X-As", "staff")
			w := httptest.NewRecorder()
			fx.router.ServeHTTP(w, req)
			codes[i] = w.Code
		})
	}
	wg.Wait()
	require.ElementsMatch(t, []int{200, 409, 409, 409}, codes)
	var made int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code LIKE ?", "race%").Count(&made).Error)
	require.EqualValues(t, 1, made)

	// A server that stopped while accepting does not block it for ever.
	id = fx.suggest(t, "student", problemSuggestion("Stopped", nil))
	stuck := func(ago time.Duration) {
		require.NoError(t, db.DB.Model(&models.Suggestion{}).Where("id = ?", id).
			UpdateColumns(map[string]any{"state": models.SuggestionAccepting, "claimed_at": time.Now().Add(-ago)}).Error)
	}
	stuck(time.Minute)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "stopped"}, http.StatusConflict)
	stuck(acceptingFor + time.Minute)
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "stopped"}, http.StatusOK)
}

func TestExamSuggestion_LimitCountsAtOnce(t *testing.T) {
	fx := setupSuggestionDB(t)
	var wg sync.WaitGroup
	codes := make([]int, 12)
	for i := range codes {
		wg.Go(func() {
			raw, _ := json.Marshal(problemSuggestion(fmt.Sprint("P", i), nil))
			req := httptest.NewRequest(http.MethodPost, "/suggestions", bytes.NewReader(raw))
			req.Header.Set("X-As", "student")
			w := httptest.NewRecorder()
			fx.router.ServeHTTP(w, req)
			codes[i] = w.Code
		})
	}
	wg.Wait()
	sent := 0
	for _, code := range codes {
		if code == http.StatusCreated {
			sent++
		}
	}
	require.Equal(t, 5, sent, "%v", codes)
}

func organizationRequest(slug, proof string) obj {
	return obj{"kind": "organization", "content": obj{"organization": obj{"name": "Trường A", "slug": slug, "proof": proof, "logo": "/org-icons/school.svg",
		"about": strings.Repeat("mô tả ", 12), "purpose": strings.Repeat("dạy học ", 6), "problems": true}}}
}

func TestExamSuggestion_Organization(t *testing.T) {
	fx := setupSuggestionDB(t)
	require.Equal(t, "proof_required", fx.do(t, "member", http.MethodPost, "/suggestions", organizationRequest("truong-a", ""), http.StatusBadRequest)["code"])
	photo := fx.upload(t, "member", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	require.Equal(t, "slug_taken", fx.do(t, "member", http.MethodPost, "/suggestions", organizationRequest("org", photo), http.StatusConflict)["code"])
	id := fx.suggest(t, "member", organizationRequest("truong-a", photo))
	require.Equal(t, "organization_waiting", fx.do(t, "member", http.MethodPost, "/suggestions", organizationRequest("truong-b", photo), http.StatusTooManyRequests)["code"])

	// The permission for problems and exams does not open it, nor the proof.
	// Withdrawing lets go of the photo, but does not allow asking without end.
	for range 2 {
		fx.do(t, "member", http.MethodPost, "/suggestion/"+id+"/withdraw", nil, http.StatusOK)
		var left int64
		require.NoError(t, db.DB.Model(&models.SuggestionFile{}).Where("suggestion_id = ?", id).Count(&left).Error)
		require.Zero(t, left)
		id = fx.suggest(t, "member", organizationRequest("truong-a", photo))
	}
	fx.do(t, "member", http.MethodPost, "/suggestion/"+id+"/withdraw", nil, http.StatusOK)
	require.Equal(t, "organization_again", fx.do(t, "member", http.MethodPost, "/suggestions", organizationRequest("truong-a", photo), http.StatusTooManyRequests)["code"])
	require.NoError(t, db.DB.Model(&models.Suggestion{}).Where("kind = 'organization'").UpdateColumn("created_at", time.Now().Add(-25*time.Hour)).Error)
	id = fx.suggest(t, "member", organizationRequest("truong-a", photo))

	fx.do(t, "staff", http.MethodGet, "/suggestion/"+id, nil, http.StatusNotFound)
	fx.do(t, "staff", http.MethodGet, "/suggestions/file/"+photo, nil, http.StatusNotFound)
	fx.do(t, "publisher", http.MethodGet, "/suggestions/file/"+photo, nil, http.StatusOK)

	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "slug": "org"}, http.StatusConflict)
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "slug": "truong-a"}, http.StatusOK)
	var org models.Organization
	require.NoError(t, db.DB.Preload("Admins").Where("slug = ?", "truong-a").First(&org).Error)
	require.True(t, org.IsUnlisted)
	require.False(t, org.IsOpen)
	require.Len(t, org.Admins, 1)
	may, err := models.OrganizationMayCreateProblems(db.DB, org.ID)
	require.NoError(t, err)
	require.True(t, may, "accepted as requested")
	require.Equal(t, fx.profiles["member"].ID, org.Admins[0].ID)

	join := models.OrganizationRequest{UserID: fx.profiles["student"].ID, OrganizationID: org.ID, Time: time.Now(), State: "P", Reason: "lớp 9A"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&join).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.OrganizationRequest{UserID: join.UserID, OrganizationID: org.ID + 1, Time: time.Now(), State: "P"}).Error)
	waits := fx.do(t, "member", http.MethodGet, fmt.Sprintf("/organization/%d/overview", org.ID), nil, http.StatusOK)["waiting"].([]any)[0].(obj)
	require.Equal(t, "join_request", waits["kind"])
	require.EqualValues(t, 1, waits["count"])
	require.Equal(t, "student", waits["items"].([]any)[0].(obj)["title"])
	fx.do(t, "student", http.MethodGet, fmt.Sprintf("/organization/%d/overview", org.ID), nil, http.StatusForbidden)
	require.False(t, fx.do(t, "member", http.MethodGet, "/suggestions/slug/TRUONG", nil, http.StatusOK)["valid"].(bool))
	require.False(t, fx.do(t, "member", http.MethodGet, "/suggestions/slug/truong-a", nil, http.StatusOK)["free"].(bool))
}

func TestExamSuggestion_OldList(t *testing.T) {
	fx := setupSuggestionDB(t)
	for code, by := range map[string]string{"old1": "editor", "old2": "tester"} {
		pid := fx.profiles[by].ID
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: code, Name: code, GroupID: 1, SuggesterID: &pid}).Error)
	}
	require.EqualValues(t, 1, fx.do(t, "editor", http.MethodGet, "/problems/suggest", nil, http.StatusOK)["total"])
	require.EqualValues(t, 2, fx.do(t, "staff", http.MethodGet, "/problems/suggest", nil, http.StatusOK)["total"])
	fx.do(t, "student", http.MethodGet, "/problems/suggest", nil, http.StatusForbidden)
	fx.do(t, "editor", http.MethodGet, "/admin/problem/old2", nil, http.StatusForbidden)
	fx.do(t, "staff", http.MethodGet, "/admin/problem/old2", nil, http.StatusOK)
}

func TestExamSuggestion_Overview(t *testing.T) {
	fx := setupSuggestionDB(t)
	now := time.Now()
	contest := func(key string, change func(*models.Contest)) models.Contest {
		c := models.Contest{Key: key, Name: key, StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour), IsRated: true, FormatConfig: models.JSONField{}}
		change(&c)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
		return c
	}
	ask := func(c models.Contest, answered bool) {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestClarification{ContestID: c.ID, Question: "?", CreateTime: now, IsAnswered: answered, AuthorID: fx.profiles["student"].ID}).Error)
	}
	rated := contest("rated", func(*models.Contest) {})
	ask(rated, false)
	ask(rated, true)
	ask(contest("unrated", func(c *models.Contest) { c.IsRated = false }), false)
	ofOrg := contest("oforg", func(c *models.Contest) { c.IsOrganizationPrivate, c.IsVisible = true, true })
	ask(ofOrg, false)
	ask(contest("over", func(c *models.Contest) { c.EndTime = now.Add(-time.Minute) }), false)
	checked := contest("checked", func(c *models.Contest) { c.EndTime = now.Add(-time.Minute) })
	require.NoError(t, db.DB.Create(&models.ContestMoss{ContestID: checked.ID, ProblemID: 1, Language: "C"}).Error)
	contest("longago", func(c *models.Contest) { c.EndTime = now.AddDate(0, 0, -31) })
	require.NoError(t, db.DB.Table("judge_contest_organizations").Create(obj{"contest_id": ofOrg.ID, "organization_id": 1}).Error)
	require.NoError(t, db.DB.Create(&models.BurstFlag{UserID: fx.profiles["tester"].ID, Status: "open", CreatedAt: now}).Error)
	require.NoError(t, db.DB.Create(&models.BurstFlag{UserID: fx.profiles["tester"].ID, Status: "dismissed", CreatedAt: now}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Ticket{Title: "Lỗi", UserID: fx.profiles["student"].ID, Time: now, IsOpen: true}).Error)
	id := fx.suggest(t, "student", problemSuggestion("A", nil))
	fx.submit(t, "student", "a1", "AC", 100, false)
	fx.submit(t, "student", "a1", "WA", 0, false)
	fx.submit(t, "tester", "a1", "AC", 100, false)
	require.NoError(t, db.DB.Exec("UPDATE judge_submission SET date = ? WHERE user_id = ?", now.AddDate(0, 0, -10), fx.profiles["tester"].ID).Error)

	waiting := func(body obj) map[string]float64 {
		out := map[string]float64{}
		for _, g := range body["waiting"].([]any) {
			out[g.(obj)["kind"].(string)] = g.(obj)["count"].(float64)
		}
		return out
	}
	all := fx.do(t, "admin", http.MethodGet, "/admin/overview", nil, http.StatusOK)
	require.Equal(t, map[string]float64{"ticket": 1, "cheating": 1, "clarification": 1, "problem": 1, "exam": 0, "organization": 0, "org_problems": 0}, waiting(all))
	reminder := all["reminders"].([]any)[0].(obj)
	require.EqualValues(t, 1, reminder["count"])
	require.Equal(t, "/admin/contests/over/edit", reminder["items"].([]any)[0].(obj)["link"])
	for _, g := range all["waiting"].([]any) {
		if g.(obj)["kind"] == "problem" {
			item := g.(obj)["items"].([]any)[0].(obj)
			require.Equal(t, "/admin/suggestions/"+id, item["link"])
			require.Equal(t, "student", item["sender"])
		}
	}
	trends := all["trends"].(obj)
	require.Equal(t, obj{"now": 2.0, "before": 1.0}, trends["submissions"])
	require.Equal(t, obj{"now": 1.0, "before": 1.0}, trends["active"])

	some := fx.do(t, "staff", http.MethodGet, "/admin/overview", nil, http.StatusOK)
	require.Equal(t, map[string]float64{"problem": 1, "exam": 0}, waiting(some))
	require.NotContains(t, some, "trends")
	require.NotContains(t, some, "failed_notices")
	require.Empty(t, waiting(fx.do(t, "member", http.MethodGet, "/admin/overview", nil, http.StatusOK)))

	require.NoError(t, db.DB.Table("judge_organization_admins").Create(obj{"organization_id": 1, "profile_id": fx.profiles["member"].ID}).Error)
	ofTheOrg := fx.do(t, "member", http.MethodGet, "/organization/1/overview", nil, http.StatusOK)
	require.Equal(t, map[string]float64{"join_request": 0, "clarification": 1}, waiting(ofTheOrg))
	require.EqualValues(t, 0, ofTheOrg["trends"].(obj)["submissions"].(obj)["now"], "only its members count")
}

// A failure after the problem was made must not leave it behind.
func TestExamSuggestion_AcceptUndoesOnFailure(t *testing.T) {
	fx := setupSuggestionDB(t)
	id := fx.suggest(t, "student", problemSuggestion("Undo", obj{"solution": "x"}))
	name := "test:fail"
	require.NoError(t, db.DB.Callback().Create().Before("gorm:create").Register(name, func(tx *gorm.DB) {
		if tx.Statement.Table == "suggestion_draft" {
			_ = tx.AddError(errors.New("no"))
		}
	}))
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "undo"}, http.StatusInternalServerError)
	require.NoError(t, db.DB.Callback().Create().Remove(name))
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)
	require.NoDirExists(t, filepath.Join("data", "problems", "undo"))
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "undo"}, http.StatusOK)
}

// A checker runs on the judges, so the suggester of a draft fills in tests only.
func TestExamSuggestion_DraftGradingIsForReviewers(t *testing.T) {
	fx := setupSuggestionDB(t)
	id := fx.suggest(t, "student", problemSuggestion("Tổng", nil))
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "code": "tong"}, http.StatusOK)
	send := func(as, path string, fields map[string]string, file string, content []byte) int {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		for k, v := range fields {
			require.NoError(t, form.WriteField(k, v))
		}
		if file != "" {
			part, err := form.CreateFormFile(fields["field"], file)
			require.NoError(t, err)
			_, err = part.Write(content)
			require.NoError(t, err)
		}
		require.NoError(t, form.Close())
		req := httptest.NewRequest(http.MethodPost, "/admin/problem/tong"+path, &buf)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("X-As", as)
		w := httptest.NewRecorder()
		fx.router.ServeHTTP(w, req)
		return w.Code
	}
	grading := func() models.ProblemData {
		var p models.Problem
		require.NoError(t, db.DB.Where("code = ?", "tong").First(&p).Error)
		var pd models.ProblemData
		require.NoError(t, db.DB.Where("problem_id = ?", p.ID).Limit(1).Find(&pd).Error)
		return pd
	}
	judged := func() string {
		content, err := os.ReadFile(filepath.Join(config.C.App.ProblemDataRoot, "tong", "init.yml"))
		require.NoError(t, err)
		return string(content)
	}

	batch := map[string]string{"type": "batch", "field": "file"}
	evil := testZip(t, map[string]string{"1.in": "1", "1.out": "1", "checker.cpp": "int main(){}", "grader.cpp": "x", "header.h": "x",
		"init.yml": "checker: evil.py\n"})
	require.Equal(t, http.StatusOK, send("student", "/data", batch, "t.zip", evil))
	before := grading()
	require.NotContains(t, judged(), "evil")
	require.NotContains(t, judged(), "checker.cpp")
	for _, name := range []string{"checker.cpp", "grader.cpp", "header.h"} {
		require.NoFileExists(t, filepath.Join("data", "problems", "tong", name))
	}
	own, err := os.ReadFile(filepath.Join("data", "problems", "tong", "init.yml"))
	require.NoError(t, err)
	require.NotContains(t, string(own), "evil")

	custom := map[string]string{"type": "config", "checker": "bridged", "grader": "standard", "field": "custom_checker"}
	require.Equal(t, http.StatusForbidden, send("student", "/data", custom, "evil.py", []byte("import os")))
	fx.do(t, "student", http.MethodPost, "/admin/problem/tong/data", obj{"checker": "evil", "custom_checker_data": "aW1wb3J0IG9z"}, http.StatusForbidden)
	require.Equal(t, before, grading())
	require.NoFileExists(t, filepath.Join("data", "problems", "tong", "custom_checker.cpp"))
	require.Equal(t, http.StatusOK, send("staff", "/data", custom, "ok.py", []byte("def check(): pass")))

	// Uploads of a suggester are smaller, and few at a time.
	slice := func(as string, upload, index int) int {
		return send(as, "/data/chunk", map[string]string{"upload_id": fmt.Sprintf("%032x", upload), "index": fmt.Sprint(index), "field": "chunk"}, "blob", []byte("x"))
	}
	require.Equal(t, http.StatusRequestEntityTooLarge, slice("student", 1, 64))
	require.Equal(t, http.StatusOK, slice("student", 1, 63))
	require.Equal(t, http.StatusOK, slice("student", 2, 0))
	require.Equal(t, http.StatusTooManyRequests, slice("student", 3, 0))
	require.Equal(t, http.StatusOK, slice("staff", 3, 64))
	big := func(size int64, path ...string) string {
		name := filepath.Join(append([]string{"data"}, path...)...)
		require.NoError(t, os.WriteFile(name, nil, 0o600))
		require.NoError(t, os.Truncate(name, size))
		return name
	}
	big(256<<20, "uploads", "tong_"+fmt.Sprintf("%032x", 1), "0")
	require.Equal(t, http.StatusRequestEntityTooLarge, send("student", "/data",
		map[string]string{"type": "batch", "upload_id": fmt.Sprintf("%032x", 1), "chunks": "64", "filename": "t.zip"}, "", nil))

	// All tests together have a limit, but new ones may take the place of the old.
	old := big(512<<20, "problems", "tong", "testcase", "77.in")
	single := map[string]string{"type": "single", "input": "1", "output": "1"}
	require.Equal(t, http.StatusRequestEntityTooLarge, send("student", "/data", single, "", nil))
	var tc models.ProblemTestCase
	require.NoError(t, db.DB.First(&tc).Error)
	fx.do(t, "student", http.MethodPatch, fmt.Sprintf("/admin/problem/tong/data/testcase/%d", tc.ID), obj{"input_data": strings.Repeat("2", 100)}, http.StatusRequestEntityTooLarge)
	fx.do(t, "student", http.MethodPatch, fmt.Sprintf("/admin/problem/tong/data/testcase/%d", tc.ID), obj{"output_data": "1"}, http.StatusOK)
	require.Equal(t, http.StatusRequestEntityTooLarge, send("student", "/data", map[string]string{"type": "batch", "field": "file", "subtask_points": "5"}, "t.zip", evil))
	require.Equal(t, http.StatusOK, send("student", "/data", batch, "t.zip", evil))
	require.NoFileExists(t, old)
	require.Equal(t, http.StatusOK, send("student", "/data", single, "", nil))

	// The limits of the problem do not let them keep a judge busy.
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"time_limit": 100}, http.StatusBadRequest)
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"memory_limit": 8 << 20}, http.StatusBadRequest)
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"time_limit": 5, "memory_limit": 1 << 20}, http.StatusOK)
	fx.do(t, "admin", http.MethodPatch, "/admin/problem/tong", obj{"time_limit": 20}, http.StatusOK)
	fx.do(t, "student", http.MethodPatch, "/admin/problem/tong", obj{"time_limit": 20, "name": "Tổng"}, http.StatusOK)
}
