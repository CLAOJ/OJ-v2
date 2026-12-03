package jobs

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// burstBase is the window start; the window is one hour long. Times are UTC so
// SQL date comparisons on SQLite match the stored strings.
var burstBase = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

type burstEnv struct {
	db    *gorm.DB
	alice models.Profile // the flagged user
	brst  models.Problem
	wide  models.Problem
	lang  models.Language
}

func setupBurstReview(t *testing.T) burstEnv {
	t.Helper()
	database := setupMossDB(t)
	useTempPlagiarismDir(t)
	require.NoError(t, database.AutoMigrate(&models.BurstFlag{}))
	env := burstEnv{db: database, lang: addLanguage(t, database, "CPP17", "C++17", "C++")}
	env.alice = burstProfile(t, database, "alice")
	env.brst = models.Problem{Code: "brst", Name: "Burst", Description: longStatement(), Points: 100,
		TimeLimit: 1, MemoryLimit: 262144, UserCount: 5}
	require.NoError(t, database.Omit(clause.Associations).Create(&env.brst).Error)
	env.wide = models.Problem{Code: "wide", Name: "Wide", Description: longStatement() + " Wide.", Points: 200,
		TimeLimit: 1, MemoryLimit: 262144, UserCount: 2}
	require.NoError(t, database.Omit(clause.Associations).Create(&env.wide).Error)
	return env
}

func burstProfile(t *testing.T, database *gorm.DB, name string) models.Profile {
	t.Helper()
	u := models.AuthUser{Username: name, IsActive: true}
	require.NoError(t, database.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	return p
}

func burstSubmit(t *testing.T, database *gorm.DB, p models.Profile, prob models.Problem, lang models.Language,
	result string, at time.Time, src string) models.Submission {
	t.Helper()
	res := result
	sub := models.Submission{UserID: p.ID, ProblemID: prob.ID, LanguageID: lang.ID,
		Date: at, Status: "D", Result: &res}
	require.NoError(t, database.Omit(clause.Associations).Create(&sub).Error)
	require.NoError(t, database.Create(&models.SubmissionSource{SubmissionID: sub.ID, Source: src}).Error)
	return sub
}

// burstFlag opens alice's flag over [burstBase, burstBase+1h].
func burstFlag(t *testing.T, env burstEnv, ids ...uint) models.BurstFlag {
	t.Helper()
	raw, err := json.Marshal(ids)
	require.NoError(t, err)
	flag := models.BurstFlag{UserID: env.alice.ID, Status: "open", WindowStart: burstBase,
		WindowEnd: burstBase.Add(time.Hour), SubmissionIDs: string(raw), Signals: `{"solved":2}`,
		ReferenceStatus: "running"}
	require.NoError(t, env.db.Create(&flag).Error)
	return flag
}

func TestBurstReview_CoversWholeWindow(t *testing.T) {
	env := setupBurstReview(t)
	ac1 := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	wa := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "WA", burstBase.Add(10*time.Minute), cppBfs)
	ac3 := burstSubmit(t, env.db, env.alice, env.wide, env.lang, "AC", burstBase.Add(15*time.Minute), cppStrings)
	ac4 := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(20*time.Minute), cppBrute)
	flag := burstFlag(t, env, ac1.ID, ac3.ID) // the flag lists only two of them

	ids := []uint{ac1.ID, wa.ID, ac3.ID, ac4.ID}
	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"suspicious","summary":"s",
"evidence":[{"kind":"other","text":"all","submissions":[` + joinIDs(ids) + `]}]}`}}}
	report, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, rv)
	require.NoError(t, err)

	prompt := rv.calls[0][1].Content
	for _, id := range ids {
		require.Contains(t, prompt, "#### Submission #"+uitoa(id))
	}
	// An evidence item citing all four is kept only if every ID is allowed.
	require.Len(t, report.Review.Evidence, 1)
}

func TestBurstReview_NoProblemsNoGeneration(t *testing.T) {
	env := setupBurstReview(t)
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	addRef(t, env.db, env.brst.ID, "C++", "judge's solution", "admin")
	flag := burstFlag(t, env, ac.ID)

	gen := &fakeGen{}
	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	report, err := runBurstReview(context.Background(), env.db, flag.ID, nil, gen, rv)
	require.NoError(t, err)
	require.Zero(t, gen.calls.Load(), "no problems chosen, so no generation")
	require.Empty(t, report.References)
	require.Contains(t, rv.calls[0][1].Content, "judge's solution", "the stored admin reference is in the prompt")
}

func TestBurstReview_ChosenProblemsGenerateOffAndMax(t *testing.T) {
	env := setupBurstReview(t)
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	flag := burstFlag(t, env, ac.ID)

	gen := &fakeGen{}
	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	report, err := runBurstReview(context.Background(), env.db, flag.ID, []uint{env.brst.ID}, gen, rv)
	require.NoError(t, err)
	var efforts []string
	for _, in := range gen.inputs {
		efforts = append(efforts, in.Effort)
	}
	require.Equal(t, []string{"off", "max"}, efforts)
	require.Equal(t, int64(2), countRefs(t, env.db, env.brst.ID, "C++", "generated"))
	require.Len(t, report.References, 1)
	require.Equal(t, 2, report.References[0].Generated)
}

func TestBurstReview_BaselineIncluded(t *testing.T) {
	env := setupBurstReview(t)
	var ids []uint
	for i := 7; i >= 1; i-- { // ids[0] is the newest of the seven ACs before the window
		sub := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC",
			burstBase.Add(-time.Duration(i)*time.Hour), cppCopy)
		ids = append([]uint{sub.ID}, ids...)
	}
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppBfs)
	flag := burstFlag(t, env, ac.ID)

	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	_, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, rv)
	require.NoError(t, err)

	prompt := rv.calls[0][1].Content
	_, rest, found := strings.Cut(prompt, "# USER alice — OWN CODE BEFORE THE WINDOW")
	require.True(t, found)
	baseline, _, _ := strings.Cut(rest, "# FACTS")
	require.Equal(t, 6, strings.Count(baseline, "#### Earlier AC #"), "at most 6 earlier ACs")
	require.NotContains(t, baseline, "#### Earlier AC #"+uitoa(ids[6]), "the seventh-newest is left out")
	require.Less(t, strings.Index(baseline, "#### Earlier AC #"+uitoa(ids[0])),
		strings.Index(baseline, "#### Earlier AC #"+uitoa(ids[5])), "newest first")
}

func TestBurstReview_SimilarToEarlierAC(t *testing.T) {
	env := setupBurstReview(t)
	bob := burstProfile(t, env.db, "bob")
	earlier := burstSubmit(t, env.db, bob, env.brst, env.lang, "AC", burstBase.Add(-10*time.Minute), cppCopy)
	renamedSrc := renamed(cppCopy, map[string]string{"best": "lonNhat", "cur": "dong", "arr": "day"})
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), renamedSrc)
	flag := burstFlag(t, env, ac.ID)

	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	_, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, rv)
	require.NoError(t, err)

	prompt := rv.calls[0][1].Content
	require.Contains(t, prompt, "SIMILAR 100% to bob #"+uitoa(earlier.ID)+" (earlier AC; 1/1 earlier ACs match >=70%)")
	require.Contains(t, prompt, "# OTHER USERS' MATCHED CODE (for comparison, do not cite)")
}

func TestBurstReview_ChunksWhenOverBudget(t *testing.T) {
	env := setupBurstReview(t)
	ac1 := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	ac2 := burstSubmit(t, env.db, env.alice, env.wide, env.lang, "AC", burstBase.Add(10*time.Minute), cppBfs)
	flag := burstFlag(t, env, ac1.ID, ac2.ID)

	// One chunk first, to learn the size of the whole prompt.
	t.Setenv("COMPARE50_LLM_REVIEW_MAX_CHARS", "1000000")
	whole := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	_, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, whole)
	require.NoError(t, err)
	require.Len(t, whole.calls, 1)
	full := whole.calls[0][1].Content
	require.Equal(t, 1, countWithPrefix(full, "- #"+uitoa(ac1.ID)+" "))
	require.Equal(t, 1, countWithPrefix(full, "- #"+uitoa(ac2.ID)+" "))

	// Just under the whole prompt: each problem alone fits, both together do not.
	t.Setenv("COMPARE50_LLM_REVIEW_MAX_CHARS", uitoa(uint(len(full)-1)))
	rv := &scriptedReviewer{replies: []ChatReply{
		{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`},
		{Content: `{"verdict":"likely_cheat","summary":"bad","evidence":[` +
			`{"kind":"copy","text":"a","submissions":[` + uitoa(ac2.ID) + `]},` +
			`{"kind":"copy","text":"b","submissions":[` + uitoa(ac2.ID) + `]}]}`},
	}}
	report, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, rv)
	require.NoError(t, err)
	require.Len(t, rv.calls, 2)
	require.Equal(t, 2, report.Chunks)
	require.Equal(t, "likely_cheat", report.Review.Verdict, "the worse chunk verdict wins")
	require.Len(t, report.Review.Evidence, 2)

	for _, call := range rv.calls {
		prompt := call[1].Content
		for _, line := range strings.Split(full, "\n") {
			if strings.HasPrefix(line, "- #") {
				require.Contains(t, prompt, line, "every chunk carries the full FACTS block")
			}
		}
	}
}

func TestBurstReview_HandlerStoresReport(t *testing.T) {
	env := setupBurstReview(t)
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	flag := burstFlag(t, env, ac.ID)

	oldDB := db.DB
	db.DB = env.db
	t.Cleanup(func() { db.DB = oldDB })
	oldGen, oldRev := BurstGenerator, BurstReviewer
	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	BurstGenerator = func() Generator { return &fakeGen{} }
	BurstReviewer = func() Reviewer { return rv }
	t.Cleanup(func() { BurstGenerator, BurstReviewer = oldGen, oldRev })

	payload, err := json.Marshal(burstReferencePayload{FlagID: flag.ID})
	require.NoError(t, err)
	require.NoError(t, HandleBurstReferenceTask(context.Background(),
		asynq.NewTask(TypeBurstReference, payload)))

	var stored models.BurstFlag
	require.NoError(t, env.db.First(&stored, flag.ID).Error)
	require.Equal(t, "done", stored.ReferenceStatus)
	var report BurstReviewReport
	require.NoError(t, json.Unmarshal([]byte(stored.ReferenceReport), &report))
	require.Equal(t, "clean", report.Review.Verdict)
	require.Equal(t, 1, report.Chunks)
}

func TestBurstReview_PartialChunkFailureFailsRun(t *testing.T) {
	env := setupBurstReview(t)
	ac1 := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	ac2 := burstSubmit(t, env.db, env.alice, env.wide, env.lang, "AC", burstBase.Add(10*time.Minute), cppBfs)
	flag := burstFlag(t, env, ac1.ID, ac2.ID)

	// Measure the whole prompt, then cap just under it so the window splits into two chunks.
	t.Setenv("COMPARE50_LLM_REVIEW_MAX_CHARS", "1000000")
	whole := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	_, err := runBurstReview(context.Background(), env.db, flag.ID, nil, nil, whole)
	require.NoError(t, err)
	t.Setenv("COMPARE50_LLM_REVIEW_MAX_CHARS", uitoa(uint(len(whole.calls[0][1].Content)-1)))

	// Chunk 1: invalid JSON, then invalid again on the retry, so its verdict is error.
	// Chunk 2: suspicious.
	oldDB := db.DB
	db.DB = env.db
	t.Cleanup(func() { db.DB = oldDB })
	oldGen, oldRev := BurstGenerator, BurstReviewer
	rv := &scriptedReviewer{replies: []ChatReply{
		{Content: "not json"},
		{Content: "still not json"},
		{Content: `{"verdict":"suspicious","summary":"odd style","evidence":[]}`},
	}}
	BurstGenerator = func() Generator { return nil }
	BurstReviewer = func() Reviewer { return rv }
	t.Cleanup(func() { BurstGenerator, BurstReviewer = oldGen, oldRev })

	payload, err := json.Marshal(burstReferencePayload{FlagID: flag.ID})
	require.NoError(t, err)
	require.NoError(t, HandleBurstReferenceTask(context.Background(),
		asynq.NewTask(TypeBurstReference, payload)))

	var stored models.BurstFlag
	require.NoError(t, env.db.First(&stored, flag.ID).Error)
	require.Equal(t, "failed", stored.ReferenceStatus)
	var report struct {
		BurstReviewReport
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(stored.ReferenceReport), &report))
	require.Equal(t, "suspicious", report.Review.Verdict)
	require.Equal(t, 2, report.Chunks)
	require.True(t, strings.HasPrefix(report.Review.Note, "partial: 1 of 2"), report.Review.Note)
	require.NotEmpty(t, report.Error)
}

func joinIDs(ids []uint) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = uitoa(id)
	}
	return strings.Join(parts, ",")
}

func countWithPrefix(s, prefix string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, prefix) {
			n++
		}
	}
	return n
}

func uitoa(n uint) string { return strconv.FormatUint(uint64(n), 10) }

func TestBurstReview_HandlerSkipsDecidedFlag(t *testing.T) {
	env := setupBurstReview(t)
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	flag := burstFlag(t, env, ac.ID)
	require.NoError(t, env.db.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
		"status": "dismissed", "reference_status": "done", "reference_report": `{"keep":true}`}).Error)

	oldDB := db.DB
	db.DB = env.db
	t.Cleanup(func() { db.DB = oldDB })
	oldRev := BurstReviewer
	BurstReviewer = func() Reviewer { t.Fatal("must not review a decided flag"); return nil }
	t.Cleanup(func() { BurstReviewer = oldRev })

	payload, err := json.Marshal(burstReferencePayload{FlagID: flag.ID})
	require.NoError(t, err)
	require.NoError(t, HandleBurstReferenceTask(context.Background(), asynq.NewTask(TypeBurstReference, payload)))

	var stored models.BurstFlag
	require.NoError(t, env.db.First(&stored, flag.ID).Error)
	require.Equal(t, "done", stored.ReferenceStatus)
	require.Equal(t, `{"keep":true}`, stored.ReferenceReport)
}

// The admin endpoint sets "running" before enqueueing, so the handler must run on an open, running flag.
func TestBurstReview_HandlerRunsAlreadyRunningFlag(t *testing.T) {
	env := setupBurstReview(t)
	ac := burstSubmit(t, env.db, env.alice, env.brst, env.lang, "AC", burstBase.Add(5*time.Minute), cppCopy)
	flag := burstFlag(t, env, ac.ID) // open, reference_status "running"

	oldDB := db.DB
	db.DB = env.db
	t.Cleanup(func() { db.DB = oldDB })
	oldGen, oldRev := BurstGenerator, BurstReviewer
	rv := &scriptedReviewer{replies: []ChatReply{{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}}}
	BurstGenerator = func() Generator { return &fakeGen{} }
	BurstReviewer = func() Reviewer { return rv }
	t.Cleanup(func() { BurstGenerator, BurstReviewer = oldGen, oldRev })

	payload, err := json.Marshal(burstReferencePayload{FlagID: flag.ID})
	require.NoError(t, err)
	require.NoError(t, HandleBurstReferenceTask(context.Background(), asynq.NewTask(TypeBurstReference, payload)))

	var stored models.BurstFlag
	require.NoError(t, env.db.First(&stored, flag.ID).Error)
	require.Equal(t, "done", stored.ReferenceStatus)
	require.NotEmpty(t, rv.calls, "the review must actually run")
}
