package v2

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The names of these tests start with TestExam, so that they run on MariaDB too.

func (fx suggestionFixture) administers(t *testing.T, name string, orgID uint) {
	t.Helper()
	require.NoError(t, db.DB.Table("judge_organization_admins").Create(obj{"organization_id": orgID, "profile_id": fx.profiles[name].ID}).Error)
}

func rightRequest(orgID uint) obj {
	return obj{"kind": "org_problems", "content": obj{"right": obj{"organization_id": orgID, "name": "Tên khác", "reason": strings.Repeat("dạy đội tuyển ", 4)}}}
}

func orgHasRight(t *testing.T, orgID uint) bool {
	t.Helper()
	may, err := models.OrganizationMayCreateProblems(db.DB, orgID)
	require.NoError(t, err)
	return may
}

func withoutProblems(body obj) obj {
	body["content"].(obj)["organization"].(obj)["problems"] = false
	return body
}

func TestExamOrganizationCreatedAtOnce(t *testing.T) {
	fx := setupSuggestionDB(t)
	// A proof always waits for somebody to look at it.
	photo := fx.upload(t, "editor", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	require.Equal(t, "proof_required", fx.do(t, "editor", http.MethodPost, "/suggestions", withoutProblems(organizationRequest("lop-c", "")), http.StatusBadRequest)["code"])
	require.Nil(t, fx.do(t, "editor", http.MethodGet, "/suggestions/eligibility", nil, http.StatusOK)["organization"].(obj)["at_once"])
	proven := fx.do(t, "editor", http.MethodPost, "/suggestions", withoutProblems(organizationRequest("lop-c", photo)), http.StatusCreated)
	require.NotContains(t, proven, "organization_id")
	fx.do(t, "publisher", http.MethodGet, "/suggestions/file/"+photo, nil, http.StatusOK)
	require.NoError(t, db.DB.Where("1 = 1").Delete(&models.AdminNotice{}).Error)
	require.NoError(t, db.DB.Where("1 = 1").Delete(&models.Notification{}).Error)

	fx.rate(t, "member", 1600)
	out := fx.do(t, "member", http.MethodPost, "/suggestions", withoutProblems(organizationRequest("lop-a", "")), http.StatusCreated)
	orgID := uint(out["organization_id"].(float64))
	id := fmt.Sprintf("%.0f", out["id"])
	s := suggestionState(t, id)
	require.Equal(t, models.SuggestionAccepted, s.State)
	require.Nil(t, s.DecidedBy)
	require.True(t, isOrgAdmin(db.DB, orgID, fx.profiles["member"].ID))
	require.False(t, orgHasRight(t, orgID))
	var notices int64
	require.NoError(t, db.DB.Model(&models.AdminNotice{}).Count(&notices).Error)
	require.Zero(t, notices, "nothing waits, so no mail")
	var told int64
	require.NoError(t, db.DB.Model(&models.Notification{}).Where("user_id = ?", fx.users["admin"].ID).Count(&told).Error)
	require.EqualValues(t, 1, told)
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1}, http.StatusConflict)

	// Contests need nothing more, problems the right.
	rights := fx.do(t, "member", http.MethodGet, fmt.Sprintf("/organization/%d", orgID), nil, http.StatusOK)["viewer_rights"].(obj)
	require.Equal(t, true, rights["contests"])
	require.Equal(t, false, rights["problems"])

	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profiles["student"].ID).Update("rating", 1600).Error)
	atOnce := func() any {
		return fx.do(t, "student", http.MethodGet, "/suggestions/eligibility", nil, http.StatusOK)["organization"].(obj)["at_once"]
	}
	require.Equal(t, true, atOnce())
	// Who was declined once waits for a reviewer.
	require.NoError(t, db.DB.Create(&models.Suggestion{Kind: "organization", Title: "x", AuthorID: fx.profiles["student"].ID, State: models.SuggestionDeclined, DecidedAt: &time.Time{}, SentAt: time.Now(), Notes: "[]", Content: "{}", Contacts: "[]"}).Error)
	require.Nil(t, atOnce())
	require.NotContains(t, fx.do(t, "student", http.MethodPost, "/suggestions", withoutProblems(organizationRequest("lop-b", "")), http.StatusCreated), "organization_id")
}

func TestExamOrganizationRequestChanged(t *testing.T) {
	fx := setupSuggestionDB(t)
	fx.rate(t, "member", 1600)
	id := fx.suggest(t, "member", organizationRequest("lop-a", ""))
	body := withoutProblems(organizationRequest("lop-a", ""))
	body["version"] = 1
	require.Contains(t, fx.do(t, "member", http.MethodPatch, "/suggestion/"+id, body, http.StatusOK), "organization_id")
	require.Equal(t, models.SuggestionAccepted, suggestionState(t, id).State)

	// After it was sent back, a reviewer looks at it again.
	fx.rate(t, "tester", 1600)
	photo := fx.upload(t, "tester", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	id = fx.suggest(t, "tester", organizationRequest("lop-b", photo))
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"version": 1, "action": "changes", "comment": "ảnh mờ quá"}, http.StatusOK)
	body = withoutProblems(organizationRequest("lop-b", photo))
	body["version"] = 1
	require.NotContains(t, fx.do(t, "tester", http.MethodPatch, "/suggestion/"+id, body, http.StatusOK), "organization_id")
	require.Equal(t, models.SuggestionWaiting, suggestionState(t, id).State)

	// Nor does withdrawing it and sending another one pass the reviewer.
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"version": 2, "action": "changes", "comment": "vẫn mờ quá"}, http.StatusOK)
	fx.do(t, "tester", http.MethodPost, "/suggestion/"+id+"/withdraw", nil, http.StatusOK)
	photo = fx.upload(t, "tester", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	require.NotContains(t, fx.do(t, "tester", http.MethodPost, "/suggestions", withoutProblems(organizationRequest("lop-d", photo)), http.StatusCreated), "organization_id")

	// The reviewer may accept it without the right that was asked for.
	photo = fx.upload(t, "editor", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	id = fx.suggest(t, "editor", organizationRequest("lop-c", photo))
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "allow_problems": false}, http.StatusOK)
	require.False(t, orgHasRight(t, *suggestionState(t, id).ResultID))
}

func TestExamOrganizationRightRequest(t *testing.T) {
	fx := setupSuggestionDB(t)
	code := func(as string, orgID uint, status int) any {
		t.Helper()
		return fx.do(t, as, http.MethodPost, "/suggestions", rightRequest(orgID), status)["code"]
	}
	require.Equal(t, "not_org_admin", code("member", 1, http.StatusForbidden))
	code("member", 99, http.StatusNotFound)
	fx.administers(t, "member", 1)
	fx.administers(t, "tester", 1)
	short := rightRequest(1)
	short["content"].(obj)["right"].(obj)["reason"] = "cho em"
	require.Equal(t, "too_short", fx.do(t, "member", http.MethodPost, "/suggestions", short, http.StatusBadRequest)["code"])
	id := fx.suggest(t, "member", rightRequest(1))
	require.Equal(t, "Org", suggestionState(t, id).Title, "the server names the organization")
	require.Equal(t, "right_waiting", code("tester", 1, http.StatusTooManyRequests))
	rights := fx.do(t, "tester", http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_rights"].(obj)
	require.Equal(t, id, fmt.Sprintf("%.0f", rights["request"]))
	require.Equal(t, false, rights["request_mine"])
	require.Nil(t, fx.do(t, "student", http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_rights"].(obj)["request"])

	// Changed by its author, who cannot turn it into one of another organization.
	other := models.Organization{Name: "Khác", Slug: "khac", ShortName: "khac"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	fx.administers(t, "member", other.ID)
	changed := rightRequest(other.ID)
	changed["version"] = 1
	fx.do(t, "member", http.MethodPatch, "/suggestion/"+id, changed, http.StatusOK)
	require.EqualValues(t, 1, *suggestionState(t, id).ResultID)
	require.Contains(t, suggestionState(t, id).Content, `"organization_id":1`)

	fx.do(t, "staff", http.MethodGet, "/suggestion/"+id, nil, http.StatusNotFound)
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"version": 2, "action": "decline", "comment": "chưa cần thiết"}, http.StatusOK)
	require.Equal(t, "right_again", code("member", 1, http.StatusTooManyRequests))
	require.NoError(t, db.DB.Exec("UPDATE suggestion SET decided_at = ? WHERE id = ?", time.Now().AddDate(0, 0, -8), id).Error)

	id = fx.suggest(t, "member", rightRequest(1))
	require.NoError(t, db.DB.Exec("DELETE FROM judge_organization_admins WHERE organization_id = 1 AND profile_id = ?", fx.profiles["member"].ID).Error)
	require.Equal(t, "left_organization", fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1}, http.StatusBadRequest)["code"])
	require.False(t, orgHasRight(t, 1))
	fx.administers(t, "member", 1)
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1}, http.StatusOK)
	require.True(t, orgHasRight(t, 1))
	require.Equal(t, "right_held", code("member", 1, http.StatusConflict))

	// Site staff takes it away; administrators of the organization do not decide it.
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("username = ?", "member").Update("is_active", true).Error)
	fx.do(t, "member", http.MethodPatch, "/admin/organization/1", obj{"can_create_problems": false}, http.StatusForbidden)
	require.Equal(t, false, fx.do(t, "admin", http.MethodPatch, "/admin/organization/1", obj{"can_create_problems": false}, http.StatusOK)["can_create_problems"])
	require.False(t, orgHasRight(t, 1))
	fx.suggest(t, "member", rightRequest(1))
}

func (fx suggestionFixture) orgContest(key string, problems ...string) obj {
	ids := []uint{}
	for _, code := range problems {
		ids = append(ids, fx.problems[code].ID)
	}
	return obj{"key": key, "name": "Kiểm tra", "description": "x", "start_time": "2026-01-01T00:00:00Z", "end_time": "2026-01-02T00:00:00Z",
		"format_name": "default", "problem_ids": ids, "is_rated": true, "is_visible": true, "access_code": "abc"}
}

func TestExamOrganizationContestWithoutPermission(t *testing.T) {
	fx := setupSuggestionDB(t)
	fx.do(t, "member", http.MethodPost, "/organization/1/contests", fx.orgContest("org_9", "a1"), http.StatusForbidden)
	fx.administers(t, "member", 1)
	require.Equal(t, "problem_not_allowed", fx.do(t, "member", http.MethodPost, "/organization/1/contests", fx.orgContest("org_9", "a1", "hid"), http.StatusForbidden)["code"])
	// Keys are shared by the whole site, so theirs start like the organization.
	for _, key := range []string{"olp2027", "org_", "ORG_9", "org_a/b", "org_" + strings.Repeat("a", 25)} {
		out := fx.do(t, "member", http.MethodPost, "/organization/1/contests", fx.orgContest(key, "a1"), http.StatusBadRequest)
		require.Equal(t, "code_prefix", out["code"], key)
		require.Equal(t, "org_", out["prefix"])
	}
	fx.do(t, "member", http.MethodPost, "/organization/1/contests", fx.orgContest("org_9", "a1", "org"), http.StatusOK)
	read := func() models.Contest {
		var c models.Contest
		require.NoError(t, db.DB.Where("`key` = ?", "org_9").First(&c).Error)
		return c
	}
	// Its picker reads the problems of the organization, also for an administrator who did not join.
	require.NoError(t, db.DB.Exec("DELETE FROM judge_profile_organizations WHERE profile_id = ?", fx.profiles["member"].ID).Error)
	fx.do(t, "member", http.MethodGet, "/organization/1/problems", nil, http.StatusOK)
	c := read()
	require.True(t, c.IsOrganizationPrivate)
	require.False(t, c.IsRated)

	path := "/admin/contest/org_9"
	require.Equal(t, true, fx.do(t, "member", http.MethodGet, path, nil, http.StatusOK)["organization_only"])
	fx.do(t, "member", http.MethodPatch, path, obj{"name": "Mới", "is_rated": true, "is_organization_private": false, "organization_ids": []uint{}, "is_visible": true}, http.StatusOK)
	c = read()
	require.Equal(t, "Mới", c.Name)
	require.True(t, c.IsOrganizationPrivate, "it stays in the organization")
	require.False(t, c.IsRated)
	require.True(t, c.IsVisible)
	require.NoError(t, db.DB.Model(&c).Update("is_rated", true).Error)
	fx.do(t, "member", http.MethodPatch, path, obj{"name": "Khác"}, http.StatusForbidden)
	require.NoError(t, db.DB.Model(&c).Update("is_rated", false).Error)
	require.Equal(t, "code_prefix", fx.do(t, "member", http.MethodPatch, path, obj{"key": "olp2027"}, http.StatusBadRequest)["code"])
	fx.do(t, "member", http.MethodPatch, path, obj{"key": "org_9"}, http.StatusOK)
	fx.do(t, "member", http.MethodPatch, path, obj{"key": "org_10"}, http.StatusOK)
	fx.do(t, "member", http.MethodPatch, "/admin/contest/org_10", obj{"key": "org_9"}, http.StatusOK)
	hidden := []obj{{"problem_id": fx.problems["a1"].ID, "points": 100}, {"problem_id": fx.problems["hid"].ID, "points": 100}}
	require.Equal(t, "problem_not_allowed", fx.do(t, "member", http.MethodPatch, path, obj{"problems": hidden}, http.StatusForbidden)["code"])
	fx.do(t, "member", http.MethodPatch, path, obj{"add_problem_ids": []uint{fx.problems["hid"].ID}}, http.StatusForbidden)
	// One that staff put into it may stay.
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ContestID: c.ID, ProblemID: fx.problems["hid"].ID, Points: 100, Order: 3}).Error)
	fx.do(t, "member", http.MethodPatch, path, obj{"problems": hidden}, http.StatusOK)

	// Another administrator does not edit it, nor does the author after leaving.
	fx.administers(t, "tester", 1)
	fx.do(t, "tester", http.MethodGet, path, nil, http.StatusForbidden)
	require.NoError(t, db.DB.Exec("DELETE FROM judge_organization_admins WHERE profile_id = ?", fx.profiles["member"].ID).Error)
	fx.do(t, "member", http.MethodGet, path, nil, http.StatusForbidden)
}

func TestOrganizationPrefix(t *testing.T) {
	for slug, want := range map[string]string{"lop-10a": "lopa_", "CLB-Tin": "clbtin_", "clb-tin-hoc-luong-the-vinh": "clbtinhocluongth_", "2027": "_"} {
		require.Equal(t, want, organizationPrefix(slug))
	}
}

// A request for the right has no files, so it does not open large uploads.
func TestExamOrganizationRightAllowsNoArchive(t *testing.T) {
	fx := setupSuggestionDB(t)
	fx.administers(t, "member", 1)
	second := func() int {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		require.NoError(t, form.WriteField("upload_id", fmt.Sprintf("%032x", 7)))
		require.NoError(t, form.WriteField("index", "1"))
		part, err := form.CreateFormFile("chunk", "blob")
		require.NoError(t, err)
		_, _ = part.Write([]byte("x"))
		require.NoError(t, form.Close())
		req := httptest.NewRequest(http.MethodPost, "/suggestions/files/chunk", &buf)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("X-As", "member")
		w := httptest.NewRecorder()
		fx.router.ServeHTTP(w, req)
		return w.Code
	}
	require.Equal(t, http.StatusRequestEntityTooLarge, second())
	fx.suggest(t, "member", rightRequest(1))
	require.Equal(t, http.StatusRequestEntityTooLarge, second())
}

func TestExamOrganizationProblemWithRight(t *testing.T) {
	fx := setupSuggestionDB(t)
	var group models.ProblemGroup
	require.NoError(t, db.DB.First(&group).Error)
	body := func(code string, more obj) obj {
		b := obj{"code": code, "name": "Tổng", "description": "x", "points": 100, "time_limit": 1, "memory_limit": 262144, "group_id": group.ID, "is_manually_managed": true, "is_full_markup": true}
		for k, v := range more {
			b[k] = v
		}
		return b
	}
	fx.administers(t, "member", 1)
	fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("org_tong", nil), http.StatusForbidden)
	require.NoError(t, models.SetOrganizationRight(db.DB, 1, fx.profiles["admin"].ID, true))
	require.Equal(t, true, fx.do(t, "member", http.MethodGet, "/organization/1", nil, http.StatusOK)["viewer_rights"].(obj)["problems"])
	fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("org_tong", obj{"time_limit": 11}), http.StatusBadRequest)
	fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("..", nil), http.StatusBadRequest)
	out := fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("tong", nil), http.StatusBadRequest)
	require.Equal(t, []any{"code_prefix", "code"}, []any{out["code"], out["field"]})
	// The tests of a deleted problem are not for whoever takes its code next.
	for _, root := range []string{filepath.Join("data", "problems"), config.C.App.ProblemDataRoot} {
		left := filepath.Join(root, "org_tong")
		require.NoError(t, os.MkdirAll(left, 0o755))
		fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("org_tong", nil), http.StatusConflict)
		require.NoError(t, os.Remove(left))
	}
	fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("org_tong", nil), http.StatusOK)
	require.Contains(t, fx.do(t, "member", http.MethodPost, "/organization/1/problems", body("org_tong", nil), http.StatusBadRequest)["error"], "already exists")
	read := func() models.Problem {
		var p models.Problem
		require.NoError(t, db.DB.Preload("Organizations").Where("code = ?", "org_tong").First(&p).Error)
		return p
	}
	p := read()
	require.True(t, p.IsOrganizationPrivate)
	require.False(t, p.IsManuallyManaged)
	require.False(t, p.IsFullMarkup)

	path := "/admin/problem/org_tong"
	out = fx.do(t, "member", http.MethodGet, path, nil, http.StatusOK)
	require.Equal(t, true, out["organization_only"])
	require.NotContains(t, out, "draft_only")
	fx.do(t, "member", http.MethodPatch, path, obj{"memory_limit": 2 << 20}, http.StatusBadRequest)
	fx.do(t, "member", http.MethodPatch, path, obj{"name": "Tổng hai số", "is_public": true, "allowed_lang_ids": []uint{1}, "is_organization_private": false, "organization_ids": []uint{}, "is_full_markup": true, "is_manually_managed": true}, http.StatusOK)
	p = read()
	require.Equal(t, "Tổng hai số", p.Name)
	require.True(t, p.IsPublic)
	require.True(t, p.IsOrganizationPrivate)
	require.Len(t, p.Organizations, 1)
	require.False(t, p.IsFullMarkup)
	require.False(t, p.IsManuallyManaged)

	out = fx.do(t, "member", http.MethodPatch, path, obj{"code": "tong"}, http.StatusBadRequest)
	require.Equal(t, []any{"code_prefix", "code"}, []any{out["code"], out["field"]})

	// They set the grading and manage its files, but nothing that runs without a sandbox.
	grading := func(as string, fields map[string]string, field, file string) int {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		require.NoError(t, form.WriteField("type", "config"))
		for _, k := range []string{"checker", "grader"} {
			if fields[k] == "" {
				require.NoError(t, form.WriteField(k, "standard"))
			}
		}
		for k, v := range fields {
			require.NoError(t, form.WriteField(k, v))
		}
		if file != "" {
			part, err := form.CreateFormFile(field, file)
			require.NoError(t, err)
			_, _ = part.Write([]byte("x"))
		}
		require.NoError(t, form.Close())
		req := httptest.NewRequest(http.MethodPost, path+"/data", &buf)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("X-As", as)
		w := httptest.NewRecorder()
		fx.router.ServeHTTP(w, req)
		return w.Code
	}
	data := func() models.ProblemData {
		var pd models.ProblemData
		require.NoError(t, db.DB.Where("problem_id = ?", p.ID).First(&pd).Error)
		return pd
	}
	bridged := map[string]string{"checker": "bridged", "checker_args": `{"lang": "CPP17", "type": "testlib"}`}
	require.Equal(t, http.StatusOK, grading("member", bridged, "custom_checker", "check.cpp"))
	require.Equal(t, "org_tong/check.cpp", data().CustomChecker)
	require.FileExists(t, filepath.Join(config.C.App.ProblemDataRoot, "org_tong", "check.cpp"))
	require.Equal(t, http.StatusOK, grading("member", map[string]string{"checker": "bridged", "checker_args": "null"}, "", ""))
	require.Equal(t, http.StatusOK, grading("member", map[string]string{"grader": "interactive", "grader_args": `{"lang": "CPP17"}`}, "custom_grader", "inter.cpp"))
	require.Equal(t, "interactive", data().Grader)
	for name, run := range map[string]func() int{
		"python checker": func() int { return grading("member", bridged, "custom_checker", "check.PY") },
		"custom judge": func() int {
			return grading("member", map[string]string{"grader": "custom_judge"}, "custom_grader", "judge.cpp")
		},
		"python header": func() int { return grading("member", nil, "custom_header", "x.py") },
		"compiler flags": func() int {
			return grading("member", map[string]string{"checker": "bridged", "checker_args": `{"flags": ["-x"]}`}, "", "")
		},
		"judge limits": func() int {
			return grading("member", map[string]string{"grader": "interactive", "grader_args": `{"time_limit": 900}`}, "", "")
		},
		"tester": func() int { return grading("tester", bridged, "custom_checker", "check.cpp") },
	} {
		require.Equal(t, http.StatusForbidden, run(), name)
	}
	require.Equal(t, "interactive", data().Grader)

	// A file goes away when it is replaced or removed, unless grading needs it.
	stored := func(name string) string { return filepath.Join(config.C.App.ProblemDataRoot, "org_tong", name) }
	require.Equal(t, http.StatusOK, grading("member", map[string]string{"grader": "interactive"}, "custom_grader", "inter2.cpp"))
	require.NoFileExists(t, stored("inter.cpp"))
	require.FileExists(t, stored("inter2.cpp"))
	require.Equal(t, http.StatusBadRequest, grading("member", map[string]string{"grader": "interactive", "remove": "custom_grader"}, "", ""))
	require.FileExists(t, stored("inter2.cpp"))
	require.Equal(t, http.StatusBadRequest, grading("member", map[string]string{"remove": "init"}, "", ""))
	require.Equal(t, http.StatusOK, grading("member", map[string]string{"remove": "custom_grader"}, "", ""))
	require.Empty(t, data().CustomGrader)
	require.NoFileExists(t, stored("inter2.cpp"))
	require.FileExists(t, stored("check.cpp"), "the other file stays")
	require.Equal(t, http.StatusOK, grading("admin", nil, "custom_checker", "staff.py"))
	require.NoFileExists(t, stored("check.cpp"))
	require.Equal(t, http.StatusForbidden, grading("member", map[string]string{"remove": "custom_checker"}, "", ""))
	require.Equal(t, http.StatusForbidden, grading("member", nil, "custom_checker", "mine.cpp"))
	require.Equal(t, http.StatusForbidden, grading("member", bridged, "custom_checker", "mine.cpp"))
	require.FileExists(t, stored("staff.py"))
	require.Equal(t, "org_tong/staff.py", data().CustomChecker)
	require.Equal(t, http.StatusOK, grading("member", map[string]string{"checker": "sorted"}, "", ""), "built-in checkers stay free")

	// Staff's own Python file cannot be replaced through another field.
	require.Equal(t, http.StatusOK, grading("admin", map[string]string{"grader": "custom_judge"}, "custom_grader", "judge.cpp"))
	require.Equal(t, http.StatusForbidden, grading("member", nil, "custom_header", "judge.cpp"))
	require.Equal(t, http.StatusOK, grading("admin", nil, "", ""))

	checker := filepath.Join("data", "problems", "org_tong", "checker.cpp")
	require.NoError(t, os.MkdirAll(filepath.Dir(checker), 0o755))
	require.NoError(t, os.WriteFile(checker, nil, 0o600))
	fx.do(t, "tester", http.MethodDelete, path+"/data/file/checker.cpp", nil, http.StatusForbidden)
	fx.do(t, "member", http.MethodDelete, path+"/data/file/checker.cpp", nil, http.StatusOK)

	// Editing a test does not pass the limit on all tests together.
	dir := filepath.Join("data", "problems", "org_tong", "testcase")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "77.in"), nil, 0o600))
	require.NoError(t, os.Truncate(filepath.Join(dir, "77.in"), 512<<20))
	tc := models.ProblemTestCase{DatasetID: p.ID, Type: "C", InputFile: "1.in", OutputFile: "1.out"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&tc).Error)
	fx.do(t, "member", http.MethodPatch, fmt.Sprintf("%s/data/testcase/%d", path, tc.ID), obj{"input_data": strings.Repeat("2", 100)}, http.StatusRequestEntityTooLarge)

	require.NoError(t, models.SetOrganizationRight(db.DB, 1, 0, false))
	fx.do(t, "member", http.MethodGet, path, nil, http.StatusForbidden)
}
