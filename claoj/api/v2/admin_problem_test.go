package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func itoa(id uint) string { return strconv.Itoa(int(id)) }

// setupAdminProblemDB seeds the tables the admin problem create/update/detail
// handlers touch, including the v1 fields Task 1 exposes.
func setupAdminProblemDB(t *testing.T) models.ProblemGroup {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{}, &models.LanguageLimit{}, &models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{},
		&models.License{}, &models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{},
		&models.DjangoContentType{}, &models.AuthPermission{}, &models.AuthUserPermission{},
		&models.AuthGroup{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{},
	))
	db.DB = database

	// User 1 is the superuser caller of these tests; the privileged-field gates
	// (v1 get_readonly_fields) would otherwise drop what they set.
	require.NoError(t, db.DB.Create(&models.AuthUser{Username: "root", IsActive: true, IsStaff: true, IsSuperuser: true}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: 1, Timezone: "UTC"}).Error)

	group := models.ProblemGroup{Name: "g1"}
	require.NoError(t, db.DB.Create(&group).Error)
	return group
}

func createAdminProblemTestUser(t *testing.T, username string) models.Profile {
	t.Helper()
	user := models.AuthUser{Username: username, IsActive: true}
	require.NoError(t, db.DB.Create(&user).Error)
	profile := models.Profile{UserID: user.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&profile).Error)
	return profile
}

func TestAdminProblemCreate_V1Fields(t *testing.T) {
	group := setupAdminProblemDB(t)
	author := createAdminProblemTestUser(t, "author")
	curator := createAdminProblemTestUser(t, "curator")
	tester := createAdminProblemTestUser(t, "tester")
	banned := createAdminProblemTestUser(t, "banned")
	suggester := createAdminProblemTestUser(t, "suggester")

	org := models.Organization{Name: "org", Slug: "org", ShortName: "org", CreationDate: time.Now()}
	require.NoError(t, db.DB.Omit("Admins", "Members").Create(&org).Error)
	license := models.License{Key: "cc", Link: "https://example.com/cc", Name: "CC"}
	require.NoError(t, db.DB.Create(&license).Error)

	body := `{
		"code":"full1","name":"Full Problem","description":"<p>body</p>",
		"points":100,"time_limit":1.5,"memory_limit":262144,"group_id":` + itoa(group.ID) + `,
		"source":"VOI 2026","date":"2026-03-04T05:06:07Z","license_id":` + itoa(license.ID) + `,
		"og_image":"https://example.com/og.png","summary":"short summary",
		"short_circuit":false,"is_full_markup":true,
		"submission_source_visibility_mode":"S","testcase_visibility_mode":"O",
		"is_organization_private":true,
		"organization_ids":[` + itoa(org.ID) + `],"banned_user_ids":[` + itoa(banned.ID) + `],
		"suggester_id":` + itoa(suggester.ID) + `,
		"author_ids":[` + itoa(author.ID) + `],"curator_ids":[` + itoa(curator.ID) + `],
		"tester_ids":[` + itoa(tester.ID) + `]
	}`

	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	w = doRequest(authedRouter(1, http.MethodGet, "/admin/problem/:code", AdminProblemDetail),
		http.MethodGet, "/admin/problem/full1", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Equal(t, "VOI 2026", got["source"])
	require.Equal(t, "https://example.com/og.png", got["og_image"])
	require.Equal(t, "short summary", got["summary"])
	require.EqualValues(t, license.ID, got["license_id"])
	require.Equal(t, true, got["short_circuit"], "derived from partial=false; the client's false is ignored")
	require.Equal(t, true, got["is_full_markup"])
	require.Equal(t, "S", got["submission_source_visibility_mode"])
	require.Equal(t, "O", got["testcase_visibility_mode"])
	require.Equal(t, true, got["is_organization_private"])
	require.Equal(t, []any{float64(org.ID)}, got["organization_ids"])
	require.Equal(t, []any{float64(banned.ID)}, got["banned_user_ids"])
	require.EqualValues(t, suggester.ID, got["suggester_id"])
	// v1 ProblemCreate: the creator (profile 1, the caller) is always added.
	require.ElementsMatch(t, []any{float64(1), float64(author.ID)}, got["author_ids"])
	require.Equal(t, []any{float64(curator.ID)}, got["curator_ids"])
	require.Equal(t, []any{float64(tester.ID)}, got["tester_ids"])

	bannedUsers, ok := got["banned_users"].([]any)
	require.True(t, ok)
	require.Len(t, bannedUsers, 1)
	require.Equal(t, "banned", bannedUsers[0].(map[string]any)["username"])
}

func TestAdminProblemCreate_InvalidVisibilityMode(t *testing.T) {
	group := setupAdminProblemDB(t)

	body := `{"code":"bad1","name":"Bad","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `,"testcase_visibility_mode":"B"}`
	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var count int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Count(&count).Error)
	require.Equal(t, int64(0), count)
}

func TestAdminProblemUpdate_V1FieldsAndRelations(t *testing.T) {
	group := setupAdminProblemDB(t)
	problem := models.Problem{Code: "upd1", Name: "Before", GroupID: group.ID}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	banned := createAdminProblemTestUser(t, "troll")
	org := models.Organization{Name: "org", Slug: "org", ShortName: "org", CreationDate: time.Now()}
	require.NoError(t, db.DB.Omit("Admins", "Members").Create(&org).Error)

	body := `{"source":"ICPC","og_image":"https://example.com/og.png","summary":"one line",
		"short_circuit":true,"is_full_markup":true,
		"submission_source_visibility_mode":"A","testcase_visibility_mode":"C",
		"is_organization_private":true,
		"organization_ids":[` + itoa(org.ID) + `],"banned_user_ids":[` + itoa(banned.ID) + `]}`

	w := doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
		http.MethodPatch, "/admin/problem/upd1", body)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got models.Problem
	require.NoError(t, db.DB.First(&got, problem.ID).Error)
	require.Equal(t, "ICPC", got.Source)
	require.Equal(t, "https://example.com/og.png", got.OgImage)
	require.Equal(t, "one line", got.Summary)
	require.False(t, got.ShortCircuit, "short_circuit is derived from partial server-side; the client's true was ignored")
	require.True(t, got.IsFullMarkup)
	require.Equal(t, "A", got.SubmissionSourceVisibilityMode)
	require.Equal(t, "C", got.TestcaseVisibilityMode)
	require.True(t, got.IsOrganizationPrivate)

	var orgIDs, bannedIDs []uint
	require.NoError(t, db.DB.Table("judge_problem_organizations").Where("problem_id = ?", problem.ID).Pluck("organization_id", &orgIDs).Error)
	require.NoError(t, db.DB.Table("judge_problem_banned_users").Where("problem_id = ?", problem.ID).Pluck("profile_id", &bannedIDs).Error)
	require.Equal(t, []uint{org.ID}, orgIDs)
	require.Equal(t, []uint{banned.ID}, bannedIDs)

	w = doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
		http.MethodPatch, "/admin/problem/upd1", `{"submission_source_visibility_mode":"Q"}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	require.NoError(t, db.DB.First(&got, problem.ID).Error)
	require.Equal(t, "A", got.SubmissionSourceVisibilityMode, "a rejected update must not change the stored mode")
}

func TestAdminProblemShortCircuitIsDerivedFromPartial(t *testing.T) {
	group := setupAdminProblemDB(t)
	problem := models.Problem{Code: "sc1", Name: "SC", GroupID: group.ID}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)

	patch := func(body string) models.Problem {
		w := doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
			http.MethodPatch, "/admin/problem/sc1", body)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var got models.Problem
		require.NoError(t, db.DB.First(&got, problem.ID).Error)
		return got
	}

	got := patch(`{"partial":true,"short_circuit":true}`)
	require.False(t, got.ShortCircuit, "partial=true forces short_circuit=false")

	got = patch(`{"partial":false,"short_circuit":false}`)
	require.True(t, got.ShortCircuit, "partial=false forces short_circuit=true")
}

func TestAdminProblemCreate_UnknownOrganizationIs400AndAtomic(t *testing.T) {
	group := setupAdminProblemDB(t)

	body := `{"code":"orphan1","name":"Orphan","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `,"organization_ids":[424242]}`
	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var count int64
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", "orphan1").Count(&count).Error)
	require.Equal(t, int64(0), count, "the rejected relation must not leave an orphan row")
}

func TestAdminProblemCreate_DuplicateCodeIs400(t *testing.T) {
	group := setupAdminProblemDB(t)
	body := `{"code":"dup1","name":"D","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `}`
	r := authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate)
	require.Equal(t, http.StatusOK, doRequest(r, http.MethodPost, "/admin/problems", body).Code)
	w := doRequest(r, http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "already exists")
}

func TestAdminProblemCreate_UnknownLicenseIs400(t *testing.T) {
	group := setupAdminProblemDB(t)

	body := `{"code":"lica","name":"L","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `,"license_id":424242}`
	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
}

func TestAdminProblem_UnknownSuggesterIs400(t *testing.T) {
	group := setupAdminProblemDB(t)

	body := `{"code":"sug1","name":"S","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `,"suggester_id":424242}`
	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	problem := models.Problem{Code: "sug2", Name: "S", GroupID: group.ID}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	w = doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
		http.MethodPatch, "/admin/problem/sug2", `{"suggester_id":424242}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var got models.Problem
	require.NoError(t, db.DB.First(&got, problem.ID).Error)
	require.Nil(t, got.SuggesterID)
}

func TestAdminProblem_SourceAndOgImageLengthIs400(t *testing.T) {
	group := setupAdminProblemDB(t)

	longSource := strings.Repeat("s", 201)
	longOgImage := strings.Repeat("o", 151)
	body := `{"code":"len1","name":"L","description":"d","points":100,"time_limit":1,
		"memory_limit":262144,"group_id":` + itoa(group.ID) + `,"source":"` + longSource + `"}`
	w := doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate),
		http.MethodPost, "/admin/problems", body)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	problem := models.Problem{Code: "len2", Name: "L", GroupID: group.ID}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)
	w = doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
		http.MethodPatch, "/admin/problem/len2", `{"og_image":"`+longOgImage+`"}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var got models.Problem
	require.NoError(t, db.DB.First(&got, problem.ID).Error)
	require.Empty(t, got.OgImage)
}

func TestAdminProblemUpdate_ClearNullableFields(t *testing.T) {
	group := setupAdminProblemDB(t)
	date := time.Date(2026, 7, 8, 9, 10, 11, 0, time.UTC)
	license := models.License{Key: "mit", Link: "https://example.com/mit", Name: "MIT"}
	require.NoError(t, db.DB.Create(&license).Error)
	suggester := createAdminProblemTestUser(t, "suggester")
	problem := models.Problem{
		Code: "clr1", Name: "Clear", GroupID: group.ID,
		Date: &date, LicenseID: &license.ID, SuggesterID: &suggester.ID,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&problem).Error)

	w := doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate),
		http.MethodPatch, "/admin/problem/clr1",
		`{"clear_date":true,"clear_license_id":true,"clear_suggester_id":true}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got models.Problem
	require.NoError(t, db.DB.First(&got, problem.ID).Error)
	require.Nil(t, got.Date)
	require.Nil(t, got.LicenseID)
	require.Nil(t, got.SuggesterID)
}

func TestAdminProblemList_SortFilterCreatorAndAuthors(t *testing.T) {
	group := setupAdminProblemDB(t)
	alice := createAdminProblemTestUser(t, "alice")
	d2025 := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	d2026 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	mk := func(code string, date *time.Time) models.Problem {
		p := models.Problem{Code: code, Name: code, GroupID: group.ID, Date: date}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		return p
	}
	mk("bbb", &d2026)
	aaa := mk("aaa", &d2026)
	mk("ccc", &d2025)
	require.NoError(t, db.DB.Model(&aaa).Association("Authors").Append(&alice))

	w := doRequest(authedRouter(1, http.MethodGet, "/admin/problems", AdminProblemList),
		http.MethodGet, "/admin/problems?sort=code&order=asc&year=2026&creator=alice", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Data []struct {
			Code    string `json:"code"`
			Authors []struct {
				ID       uint   `json:"id"`
				Username string `json:"username"`
			} `json:"authors"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Data, 1)
	require.Equal(t, "aaa", body.Data[0].Code)
	require.Len(t, body.Data[0].Authors, 1)
	require.Equal(t, alice.ID, body.Data[0].Authors[0].ID)
	require.Equal(t, "alice", body.Data[0].Authors[0].Username)
}

// 0 points are a value; limits that no solution can meet are refused with the reason.
func TestAdminProblem_Limits(t *testing.T) {
	group := setupAdminProblemDB(t)
	create := func(code, points, seconds, kb string) *httptest.ResponseRecorder {
		return doRequest(authedRouter(1, http.MethodPost, "/admin/problems", AdminProblemCreate), http.MethodPost, "/admin/problems",
			`{"code":"`+code+`","name":"P","description":"x","points":`+points+`,"time_limit":`+seconds+`,"memory_limit":`+kb+`,"group_id":`+itoa(group.ID)+`}`)
	}
	w := create("zero", "0", "0.25", "64000")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var p models.Problem
	require.NoError(t, db.DB.Where("code = ?", "zero").First(&p).Error)
	require.Equal(t, []float64{0, 0.25, 64000}, []float64{p.Points, p.TimeLimit, float64(p.MemoryLimit)})

	for name, v := range map[string][4]string{
		"points": {"-5", "1", "262144", "points"}, "time": {"1", "60.5", "262144", "time limit"},
		"fine": {"1", "0.0005", "262144", "time limit"}, "memory": {"1", "1", "1000", "memory limit"},
	} {
		w := create("bad", v[0], v[1], v[2])
		require.Equal(t, http.StatusBadRequest, w.Code, name)
		require.Contains(t, w.Body.String(), v[3], name)
	}
	var n int64
	db.DB.Model(&models.Problem{}).Where("code = ?", "bad").Count(&n)
	require.Zero(t, n)

	for body, code := range map[string]int{
		`{"time_limit":-1}`: 400, `{"points":-1}`: 400, `{"memory_limit":0}`: 400, `{"points":0,"time_limit":0.125}`: 200,
	} {
		w := doRequest(authedRouter(1, http.MethodPatch, "/admin/problem/:code", AdminProblemUpdate), http.MethodPatch, "/admin/problem/zero", body)
		require.Equal(t, code, w.Code, body+w.Body.String())
	}
}
