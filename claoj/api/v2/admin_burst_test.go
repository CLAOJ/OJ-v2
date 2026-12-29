package v2

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func setupAdminBurstDB(t *testing.T) (admin, target models.Profile) {
	t.Helper()
	setupAdminSubmissionDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.Notification{}, &models.ProblemType{}, &models.UserStreak{}, &models.StreakFreezeGrant{}, &models.MiscConfig{},
		&models.Achievement{}, &models.UserAchievement{}, &models.FeaturedAchievement{},
		&models.BurstFlag{}, &models.PlagiarismAIReference{},
		&models.Ticket{}, // the bug_hunter rule reads judge_ticket
		&models.ExamAttempt{}, &models.ExamAttemptProblem{},
	))
	admin = seedRestrictionUser(t, "burst-admin", true)
	target = seedRestrictionUser(t, "burst-target", false)
	return admin, target
}

func burstProblem(t *testing.T, code string) models.Problem {
	t.Helper()
	p := models.Problem{Code: code, Name: code, Points: 100, IsPublic: true}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	return p
}

func burstAC(t *testing.T, profileID, problemID, languageID uint, at time.Time) models.Submission {
	t.Helper()
	ac, points := "AC", 100.0
	s := models.Submission{UserID: profileID, ProblemID: problemID, LanguageID: languageID,
		Date: at, Status: "D", Result: &ac, Points: &points}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	return s
}

func createBurstFlag(t *testing.T, userID uint, score float64, status string, ids []uint) models.BurstFlag {
	t.Helper()
	now := time.Now()
	raw, err := json.Marshal(ids)
	require.NoError(t, err)
	if ids == nil {
		raw = []byte("[]")
	}
	f := models.BurstFlag{UserID: userID, Status: status, WindowStart: now.Add(-time.Hour),
		WindowEnd: now, SubmissionIDs: string(raw), Signals: `{"problems":3}`, Score: score}
	require.NoError(t, db.DB.Create(&f).Error)
	return f
}

func TestAdminBurst_ListSortedByScore(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	other := seedRestrictionUser(t, "burst-other", false)
	createBurstFlag(t, target.ID, 1.5, "open", nil)
	createBurstFlag(t, other.ID, 4, "open", nil)
	createBurstFlag(t, target.ID, 9, "dismissed", nil)

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/burst-flags", AdminBurstFlagList),
		http.MethodGet, "/admin/burst-flags", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp struct {
		Data []struct {
			ID       uint    `json:"id"`
			Score    float64 `json:"score"`
			Problems int     `json:"problems"`
			Username string  `json:"username"`
		} `json:"data"`
		OpenCount int64 `json:"open_count"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Data, 2)
	require.Equal(t, 4.0, resp.Data[0].Score)
	require.Equal(t, 1.5, resp.Data[1].Score)
	require.Equal(t, 3, resp.Data[0].Problems)
	require.Equal(t, "burst-other", resp.Data[0].Username)
	require.Equal(t, int64(2), resp.OpenCount)
}

// The web reads data.length: an empty list must serialize as [], never null.
func TestAdminBurst_EmptyListIsArray(t *testing.T) {
	admin, _ := setupAdminBurstDB(t)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/burst-flags", AdminBurstFlagList),
		http.MethodGet, "/admin/burst-flags", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"data":[]`)
}

func TestAdminBurst_RequiresPerm(t *testing.T) {
	setupAdminBurstDB(t)
	plain := seedRestrictionUser(t, "burst-nobody", false)
	w := callAdmin(t, adminRouter(userIDOf(t, plain.ID), http.MethodGet, "/admin/burst-flags", AdminBurstFlagList),
		http.MethodGet, "/admin/burst-flags", "")
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestAdminBurst_DetailReferencePlan(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp",
		Pygments: "cpp", Template: "int main(){}", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	p1 := burstProblem(t, "burstdet1")
	p2 := burstProblem(t, "burstdet2")
	now := time.Now()
	s1 := burstAC(t, target.ID, p1.ID, lang.ID, now.Add(-time.Minute))
	s2 := burstAC(t, target.ID, p2.ID, lang.ID, now)
	require.NoError(t, db.DB.Create(&models.PlagiarismAIReference{ProblemID: p2.ID, Language: "C++",
		Source: "judge's solution", Origin: "admin", CreatedAt: now}).Error)
	flag := createBurstFlag(t, target.ID, 2.5, "open", []uint{s1.ID, s2.ID})

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/burst-flag/:id", AdminBurstFlagDetail),
		http.MethodGet, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID)), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp struct {
		Submissions []struct {
			ID uint `json:"id"`
		} `json:"submissions"`
		ReferencePlan []struct {
			ProblemID uint   `json:"problem_id"`
			Language  string `json:"language"`
			Cached    bool   `json:"cached"`
		} `json:"reference_plan"`
		LLMCalls int `json:"llm_calls"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Len(t, resp.Submissions, 2)
	require.Len(t, resp.ReferencePlan, 2)
	cached := 0
	for _, r := range resp.ReferencePlan {
		require.Equal(t, "C++", r.Language)
		if r.Cached {
			cached++
			require.Equal(t, p2.ID, r.ProblemID)
		}
	}
	require.Equal(t, 1, cached)
	require.Equal(t, 2, resp.LLMCalls, "only the uncached problem costs two calls")
}

func TestBurstRefPlan_LowestACRateFirst(t *testing.T) {
	_, target := setupAdminBurstDB(t)
	other := seedRestrictionUser(t, "burst-rate-other", false)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp",
		Pygments: "cpp", Template: "int main(){}", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	now := time.Now()
	var ids []uint
	waOf := map[uint]int{}
	// One AC each plus n WAs: AC rate 1/(n+1). The stored ac_rate stays 0
	// everywhere, so only the live rate can order these.
	for i, n := range []int{0, 5, 1, 4, 3, 9} {
		p := burstProblem(t, fmt.Sprintf("burstrate%d", i))
		waOf[p.ID] = n
		ids = append(ids, burstAC(t, target.ID, p.ID, lang.ID, now.Add(time.Duration(i)*time.Second)).ID)
		for k := 0; k < n; k++ {
			wa := "WA"
			require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{UserID: other.ID,
				ProblemID: p.ID, LanguageID: lang.ID, Date: now, Status: "D", Result: &wa}).Error)
		}
	}
	plan, err := burstRefPlan(db.DB, ids, 5)
	require.NoError(t, err)
	var got []int
	for _, r := range plan {
		got = append(got, waOf[r.ProblemID])
	}
	require.Equal(t, []int{9, 5, 4, 3, 1}, got)
}

func TestAdminBurst_Decision(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	flag := createBurstFlag(t, target.ID, 2, "open", nil)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/decision", AdminBurstFlagDecision),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/decision",
		`{"status":"dismissed","note":"looks like homework"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got models.BurstFlag
	require.NoError(t, db.DB.First(&got, flag.ID).Error)
	require.Equal(t, "dismissed", got.Status)
	require.Equal(t, "looks like homework", got.DecisionNote)
	require.NotNil(t, got.DecidedBy)
	require.Equal(t, admin.ID, *got.DecidedBy)
	require.NotNil(t, got.DecidedAt)
}

func TestAdminBurst_ArchiveRefusesDismissed(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	p := burstProblem(t, "burstdismissed")
	sub := burstAC(t, target.ID, p.ID, 0, time.Now())
	flag := createBurstFlag(t, target.ID, 1, "dismissed", []uint{sub.ID})

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/archive", AdminBurstFlagArchive),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/archive", "")
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())

	var got models.Submission
	require.NoError(t, db.DB.First(&got, sub.ID).Error)
	require.False(t, got.IsArchived, "a dismissed flag must not strip points")
	var after models.BurstFlag
	require.NoError(t, db.DB.First(&after, flag.ID).Error)
	require.Equal(t, "dismissed", after.Status)
}

func TestAdminBurst_ReportServesFile(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	flag := createBurstFlag(t, target.ID, 1, "open", nil)
	old := jobs.PlagiarismDir
	jobs.PlagiarismDir = t.TempDir()
	t.Cleanup(func() { jobs.PlagiarismDir = old })
	dir := filepath.Join(jobs.BurstReportDir(flag.ID), "burstreport", "cpp", "ai")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>match</html>"), 0o644))

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/burst-flag/:id/report/*path", AdminBurstFlagReport),
		http.MethodGet, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/report/burstreport/cpp/ai/index.html", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "match")
	require.Contains(t, w.Header().Get("Content-Security-Policy"), "sandbox")
}

func TestAdminBurst_ArchiveStripsPointsAndBadges(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	require.NoError(t, achievement.Seed(db.DB))
	rival := seedRestrictionUser(t, "burst-next-solver", false)
	base := time.Now().Add(-2 * time.Hour)

	var ids []uint
	for i := 0; i < 12; i++ {
		p := burstProblem(t, fmt.Sprintf("burstarc%d", i))
		ids = append(ids, burstAC(t, target.ID, p.ID, 0, base.Add(time.Duration(i)*time.Minute)).ID)
		if i == 0 {
			burstAC(t, rival.ID, p.ID, 0, base.Add(time.Hour))
		}
	}
	for i := 0; i < 10; i++ {
		p := burstProblem(t, fmt.Sprintf("burstkeep%d", i))
		burstAC(t, target.ID, p.ID, 0, base.Add(time.Duration(13+i)*time.Minute))
	}
	require.NoError(t, achievement.Check(db.DB, target.ID, achievement.EventBackfill{}, false))
	solverLevel := func(profileID uint) int {
		var ua models.UserAchievement
		require.NoError(t, db.DB.Model(&models.UserAchievement{}).
			Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
			Where("user_achievement.user_id = ? AND achievement.`key` = ?", profileID, "solver").
			First(&ua).Error)
		return ua.Level
	}
	require.Equal(t, 2, solverLevel(target.ID))

	flag := createBurstFlag(t, target.ID, 6, "open", ids)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/archive", AdminBurstFlagArchive),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/archive", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got models.BurstFlag
	require.NoError(t, db.DB.First(&got, flag.ID).Error)
	require.Equal(t, "actioned", got.Status)
	require.Equal(t, "archived", got.DecisionNote)

	var archived int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id IN ? AND is_archived = ?", ids, true).
		Count(&archived).Error)
	require.Equal(t, int64(len(ids)), archived)
	require.Equal(t, 1, solverLevel(target.ID), "22 solves minus the 12 archived drops solver 2 -> 1")

	var pioneer int64
	require.NoError(t, db.DB.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("user_achievement.user_id = ? AND achievement.`key` = ?", rival.ID, "pioneer").
		Count(&pioneer).Error)
	require.Equal(t, int64(1), pioneer, "the next real solver gets pioneer")
}

type noopGen struct{}

func (noopGen) Generate(context.Context, jobs.GenerateInput) (string, error) {
	return "int main(){}", nil
}
func (noopGen) Model() string { return "fake-model" }

func TestAdminBurstReferenceCheck_NoLLM(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	flag := createBurstFlag(t, target.ID, 1, "open", nil)
	oldRev := jobs.BurstReviewer
	jobs.BurstReviewer = func() jobs.Reviewer { return nil }
	t.Cleanup(func() { jobs.BurstReviewer = oldRev })

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/reference-check", AdminBurstFlagReferenceCheck),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/reference-check", "")
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	var body struct {
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "llm_not_configured", body.Error)
	var got models.BurstFlag
	require.NoError(t, db.DB.First(&got, flag.ID).Error)
	require.Equal(t, "none", got.ReferenceStatus)
}

// burstTestReviewer stands in for the LLM reviewer; the enqueue hook is stubbed, so it is never called.
type burstTestReviewer struct{}

func (burstTestReviewer) Complete(context.Context, []jobs.ChatMessage) (jobs.ChatReply, error) {
	return jobs.ChatReply{}, nil
}
func (burstTestReviewer) Model() string { return "fake-reviewer" }

func stubBurstLLM(t *testing.T) {
	t.Helper()
	oldRev, oldGen := jobs.BurstReviewer, jobs.BurstGenerator
	jobs.BurstReviewer = func() jobs.Reviewer { return burstTestReviewer{} }
	jobs.BurstGenerator = func() jobs.Generator { return noopGen{} }
	t.Cleanup(func() { jobs.BurstReviewer, jobs.BurstGenerator = oldRev, oldGen })
}

type burstRefEnqueue struct {
	calls  int
	chosen []uint
	delay  time.Duration
}

func stubEnqueueBurstRef(t *testing.T) *burstRefEnqueue {
	rec := &burstRefEnqueue{}
	old := jobs.EnqueueBurstReference
	jobs.EnqueueBurstReference = func(_ uint, chosen []uint, delay time.Duration) error {
		rec.calls++
		rec.chosen, rec.delay = chosen, delay
		return nil
	}
	t.Cleanup(func() { jobs.EnqueueBurstReference = old })
	return rec
}

func TestAdminBurstReferenceCheck_EmptyMeansReviewOnly(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp",
		Pygments: "cpp", Template: "int main(){}", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	p := burstProblem(t, "burstreviewonly")
	ac := burstAC(t, target.ID, p.ID, lang.ID, time.Now())
	flag := createBurstFlag(t, target.ID, 1, "open", []uint{ac.ID})
	stubBurstLLM(t)
	rec := stubEnqueueBurstRef(t)

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/reference-check", AdminBurstFlagReferenceCheck),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/reference-check", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, 1, rec.calls)
	require.Empty(t, rec.chosen, "no problems chosen means review only")
	require.Zero(t, rec.delay)
	var got models.BurstFlag
	require.NoError(t, db.DB.First(&got, flag.ID).Error)
	require.Equal(t, "running", got.ReferenceStatus)
}

func TestAdminBurstReferenceCheck_ChosenNeedsGenerator(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp",
		Pygments: "cpp", Template: "int main(){}", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	p := burstProblem(t, "burstnogen")
	ac := burstAC(t, target.ID, p.ID, lang.ID, time.Now())
	flag := createBurstFlag(t, target.ID, 1, "open", []uint{ac.ID})
	stubBurstLLM(t)
	oldGen := jobs.BurstGenerator
	jobs.BurstGenerator = func() jobs.Generator { return nil }
	t.Cleanup(func() { jobs.BurstGenerator = oldGen })
	rec := stubEnqueueBurstRef(t)

	body, err := json.Marshal(map[string]any{"problem_ids": []uint{p.ID}})
	require.NoError(t, err)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/reference-check", AdminBurstFlagReferenceCheck),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/reference-check", string(body))
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "llm_not_configured")
	require.Zero(t, rec.calls)
}

func TestAdminBurstReferenceCheck_CapsChosenProblems(t *testing.T) {
	admin, target := setupAdminBurstDB(t)
	lang := models.Language{Key: "CPP17", Name: "C++17", CommonName: "C++", Ace: "c_cpp",
		Pygments: "cpp", Template: "int main(){}", Extension: "cpp"}
	require.NoError(t, db.DB.Create(&lang).Error)
	now := time.Now()
	var ids []uint
	var problemIDs []uint
	for i := 0; i < 7; i++ {
		p := burstProblem(t, fmt.Sprintf("burstcap%d", i))
		ids = append(ids, burstAC(t, target.ID, p.ID, lang.ID, now.Add(time.Duration(i)*time.Second)).ID)
		problemIDs = append(problemIDs, p.ID)
	}
	flag := createBurstFlag(t, target.ID, 1, "open", ids)
	stubBurstLLM(t)
	rec := stubEnqueueBurstRef(t)

	body, err := json.Marshal(map[string]any{"problem_ids": problemIDs})
	require.NoError(t, err)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/burst-flag/:id/reference-check", AdminBurstFlagReferenceCheck),
		http.MethodPost, "/admin/burst-flag/"+strconv.Itoa(int(flag.ID))+"/reference-check", string(body))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Len(t, rec.chosen, 5, "at most BURST_REF_MAX_PROBLEMS chosen problems are accepted")
	require.Zero(t, rec.delay)

	var got models.BurstFlag
	require.NoError(t, db.DB.First(&got, flag.ID).Error)
	require.Equal(t, "running", got.ReferenceStatus)
}
