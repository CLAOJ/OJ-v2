package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	valuesPath      = "/api/admin/contribution-values"
	recalculatePath = valuesPath + "/recalculate"
)

type contributionAPI struct {
	*testing.T
	router http.Handler
	users  map[string]models.AuthUser
	tester uint // profile with 5 points for testing a problem
	other  uint // profile without contributions
}

// The whole router runs, so the permission gates and the audit log are tested too.
func setupContributionAPI(t *testing.T) *contributionAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)
	oldDB, oldCfg, oldAudit := db.DB, config.C, auditlog.Default
	t.Cleanup(func() { db.DB, config.C, auditlog.Default = oldDB, oldCfg, oldAudit })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.AuthGroup{},
		&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{},
		&models.AuthUserPermission{}, &models.MiscConfig{}, &models.Comment{}, &models.BlogPost{}, &models.Ticket{},
		&models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Contest{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}))
	db.DB = database
	config.C.App.JwtSecretKey = "router-contribution-secret"
	config.C.App.SiteFullURL = "http://localhost:3000"
	auditlog.Default = auditlog.NewMemoryStore()

	f := &contributionAPI{T: t, users: map[string]models.AuthUser{}}
	ct := models.DjangoContentType{AppLabel: "judge", Model: "miscconfig"}
	require.NoError(t, database.Create(&ct).Error)
	for _, name := range []string{"plain", "view", "change"} {
		u := models.AuthUser{Username: name, IsActive: true, IsStaff: true}
		require.NoError(t, database.Create(&u).Error)
		f.users[name] = u
		if name == "plain" {
			continue
		}
		perm := models.AuthPermission{Name: name, ContentTypeID: ct.ID, Codename: name + "_miscconfig"}
		require.NoError(t, database.Create(&perm).Error)
		require.NoError(t, database.Create(&models.AuthUserPermission{UserID: u.ID, PermissionID: perm.ID}).Error)
	}
	for _, id := range []*uint{&f.tester, &f.other} {
		p := models.Profile{UserID: f.users["plain"].ID + 100 + f.tester}
		require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
		*id = p.ID
	}
	problem := models.Problem{Code: "p", Name: "p", IsPublic: true}
	require.NoError(t, database.Omit(clause.Associations).Create(&problem).Error)
	require.NoError(t, database.Exec("INSERT INTO judge_problem_testers (problem_id, profile_id) VALUES (?, ?)", problem.ID, f.tester).Error)
	f.store(f.tester, 5)
	f.router = NewRouter()
	return f
}

func (f *contributionAPI) store(id uint, points int) {
	f.Helper()
	require.NoError(f, db.DB.Model(&models.Profile{}).Where("id = ?", id).UpdateColumn("contribution_points", points).Error)
}

func (f *contributionAPI) stored() []int {
	f.Helper()
	var points []int
	require.NoError(f, db.DB.Model(&models.Profile{}).Order("id").Pluck("contribution_points", &points).Error)
	return points
}

func (f *contributionAPI) call(user, method, path, body string) (int, string) {
	f.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if u, ok := f.users[user]; ok {
		token, _, _, err := auth.GenerateTokens(u.ID, u.Username, false, "", false)
		require.NoError(f, err)
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	}
	if method != http.MethodGet {
		adminCSRF(req)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

// valuesBody is a full set of values; an override of nil leaves the key out.
func valuesBody(t *testing.T, overrides map[string]any) string {
	t.Helper()
	values := map[string]any{}
	for k, v := range contribution.DefaultValues() {
		values[k] = v
	}
	for k, v := range overrides {
		if values[k] = v; v == nil {
			delete(values, k)
		}
	}
	raw, err := json.Marshal(map[string]any{"values": values})
	require.NoError(t, err)
	return string(raw)
}

func (f *contributionAPI) requireLogged(action, path string) {
	f.Helper()
	require.Eventually(f, func() bool {
		entries, _, err := auditlog.Default.List(auditlog.Filters{}, 1, 50)
		require.NoError(f, err)
		for _, e := range entries {
			if e.Username == "change" && e.Action == action && strings.Contains(e.Details, path) {
				return true
			}
		}
		return false
	}, 2*time.Second, 10*time.Millisecond)
}

func TestContributionValues_ReadAndSave(t *testing.T) {
	f := setupContributionAPI(t)
	code, body := f.call("view", http.MethodGet, valuesPath, "")
	require.Equal(t, http.StatusOK, code, body)
	var got struct{ Values, Defaults contribution.Values }
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Equal(t, contribution.DefaultValues(), got.Values)
	require.Equal(t, contribution.DefaultValues(), got.Defaults)

	code, body = f.call("change", http.MethodPut, valuesPath, valuesBody(t, map[string]any{"problem_tester": 8}))
	require.Equal(t, http.StatusOK, code, body)
	var saved struct {
		Values  contribution.Values
		Updated int
		Pending bool
	}
	require.NoError(t, json.Unmarshal([]byte(body), &saved))
	require.Equal(t, 8, saved.Values["problem_tester"])
	require.Equal(t, 1, saved.Updated)
	require.False(t, saved.Pending)
	require.Equal(t, []int{8, 0}, f.stored())
	f.requireLogged("UPDATE", valuesPath)

	_, body = f.call("change", http.MethodGet, valuesPath, "")
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Equal(t, 8, got.Values["problem_tester"])
	require.Equal(t, 5, got.Defaults["problem_tester"])

	// Saving again rewrites the one row and changes nobody.
	_, body = f.call("change", http.MethodPut, valuesPath, valuesBody(t, map[string]any{"problem_tester": 8}))
	require.Contains(t, body, `"updated":0`)
	var rows int64
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.EqualValues(t, 1, rows)
}

func TestContributionValues_InvalidValuesSaveNothing(t *testing.T) {
	f := setupContributionAPI(t)
	for name, bad := range map[string]any{
		"negative": -1, "too large": 1001, "fraction": 1.5, "text": "5", "missing": nil, "null": json.RawMessage("null"),
	} {
		code, body := f.call("change", http.MethodPut, valuesPath, valuesBody(t, map[string]any{"problem_tester": 8, "contest_tester": bad}))
		require.Equal(t, http.StatusBadRequest, code, name)
		require.JSONEq(t, `{"error":"contest_tester must be a whole number from 0 to 1000"}`, body, name)
	}
	code, body := f.call("change", http.MethodPut, valuesPath, valuesBody(t, map[string]any{"extra": 1}))
	require.Equal(t, http.StatusBadRequest, code)
	require.Contains(t, body, "extra")
	for _, raw := range []string{"", "[]", "{}", `{"values":null}`, `{"values":[]}`} {
		code, _ := f.call("change", http.MethodPut, valuesPath, raw)
		require.Equal(t, http.StatusBadRequest, code, raw)
	}
	var rows int64
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.Zero(t, rows)
	require.Equal(t, []int{5, 0}, f.stored())
}

// The values are saved even when the totals cannot follow at once; the
// 12-hour check brings them up to date.
func TestContributionValues_PendingWhenRecalculatingFails(t *testing.T) {
	f := setupContributionAPI(t)
	require.NoError(t, db.DB.Migrator().DropTable("judge_ticket"))
	code, body := f.call("change", http.MethodPut, valuesPath, valuesBody(t, map[string]any{"problem_tester": 8}))
	require.Equal(t, http.StatusOK, code, body)
	require.Contains(t, body, `"pending":true`)
	values, err := contribution.LoadValues(db.DB)
	require.NoError(t, err)
	require.Equal(t, 8, values["problem_tester"])

	code, body = f.call("change", http.MethodPost, recalculatePath, "")
	require.Equal(t, http.StatusInternalServerError, code)
	require.Contains(t, body, `"error"`)
}

func TestContributionRecalculate(t *testing.T) {
	f := setupContributionAPI(t)
	f.store(f.tester, 77)
	f.store(f.other, -3)
	for _, want := range []int{2, 0} {
		code, body := f.call("change", http.MethodPost, recalculatePath, "")
		require.Equal(t, http.StatusOK, code, body)
		require.JSONEq(t, fmt.Sprintf(`{"updated":%d}`, want), body)
		require.Equal(t, []int{5, 0}, f.stored())
	}
	var rows int64
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.Zero(t, rows, "no value is touched")
	f.requireLogged("CREATE", recalculatePath)
}

func TestContributionValues_Permissions(t *testing.T) {
	f := setupContributionAPI(t)
	body := valuesBody(t, map[string]any{"problem_tester": 8})
	for _, tc := range []struct {
		user, method, path string
		want               int
	}{
		{"", http.MethodGet, valuesPath, 401}, {"", http.MethodPut, valuesPath, 401}, {"", http.MethodPost, recalculatePath, 401},
		{"plain", http.MethodGet, valuesPath, 403}, {"plain", http.MethodPut, valuesPath, 403}, {"plain", http.MethodPost, recalculatePath, 403},
		{"view", http.MethodPut, valuesPath, 403}, {"view", http.MethodPost, recalculatePath, 403},
	} {
		code, got := f.call(tc.user, tc.method, tc.path, body)
		require.Equal(t, tc.want, code, "%+v: %s", tc, got)
	}
	require.Equal(t, []int{5, 0}, f.stored())
}
