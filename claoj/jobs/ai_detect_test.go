package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func readAI(t *testing.T, contestID uint) AIReport {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ContestReportDir(contestID), "ai.json"))
	require.NoError(t, err)
	var r AIReport
	require.NoError(t, json.Unmarshal(b, &r))
	return r
}

// aiFixture: contest with problem knap, C++, one admin reference.
func aiFixture(t *testing.T) (*gorm.DB, fixture, models.Language, models.PlagiarismAIReference) {
	t.Helper()
	useTempPlagiarismDir(t)
	database := setupMossDB(t)
	f := newContest(t, database)
	cpp := addLanguage(t, database, "CPP17", "C++17", "C++")
	ref := addRef(t, database, f.problem.ID, "C++", "int main(){}", "admin")
	return database, f, cpp, ref
}

func lines(tag string) string {
	s := ""
	for i := range 8 {
		s += fmt.Sprintf("%s_line_%d unique statement;\n", tag, i)
	}
	return s
}

// promptRecorder answers every review with a clean verdict and keeps each user prompt.
type promptRecorder struct {
	mu      sync.Mutex
	prompts []string
}

func (p *promptRecorder) Complete(_ context.Context, msgs []ChatMessage) (ChatReply, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.prompts = append(p.prompts, msgs[1].Content)
	return ChatReply{Content: `{"verdict":"clean","summary":"ok","evidence":[]}`}, nil
}

func (p *promptRecorder) Model() string { return "rec" }

func TestAIReview_EveryParticipantReviewed(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	at := f.contest.StartTime.Add(time.Minute)
	addAttempt(t, database, f, cpp, "alice", at, "AC", 100, "alice code")
	addAttempt(t, database, f, cpp, "bob", at, "WA", 0, "bob code")
	addAttempt(t, database, f, cpp, "carol", at, "CE", 0, "carol code")
	rv := &contestFake{}
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, nil, rv)
	require.NoError(t, err)

	r := readAI(t, f.contest.ID)
	require.Len(t, r.Rows, 3)
	require.Equal(t, "fake", r.Model)
	starts := 0
	for _, e := range rv.log {
		if strings.HasPrefix(e, "start:") {
			starts++
		}
	}
	require.Equal(t, 3, starts, "one review call per participant")
}

func TestAIReview_RowCarriesFacts(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	require.NoError(t, database.Model(&models.Problem{}).Where("id = ?", f.problem.ID).Update("points", 50).Error)
	old := models.Problem{Code: "old", Name: "Old", Points: 10}
	require.NoError(t, database.Omit("Types", "Groups").Create(&old).Error)
	start := f.contest.StartTime
	a1 := addAttempt(t, database, f, cpp, "alice", start.Add(time.Minute), "AC", 100, "alice code")
	res := "AC"
	pre := models.Submission{UserID: a1.UserID, ProblemID: old.ID, LanguageID: cpp.ID, Status: "D", Result: &res, Date: start.Add(-time.Hour)}
	require.NoError(t, database.Omit("User", "Problem", "Language").Create(&pre).Error)
	addAttempt(t, database, f, cpp, "alice", start.Add(2*time.Minute), "WA", 0, lines("a"))
	addAttempt(t, database, f, cpp, "alice", start.Add(3*time.Minute), "WA", 0, lines("b"))
	addAttempt(t, database, f, cpp, "alice", start.Add(4*time.Minute), "WA", 0, lines("c"))

	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, nil, &contestFake{})
	require.NoError(t, err)
	r := readAI(t, f.contest.ID)
	require.Len(t, r.Rows, 1)
	facts := r.Rows[0].Facts
	require.Equal(t, 2, facts.Rewrites)
	require.NotNil(t, facts.AboveHistory)
	require.True(t, *facts.AboveHistory)
	require.NotNil(t, facts.PrevMaxPoints)
	require.Equal(t, 10.0, *facts.PrevMaxPoints)
}

func TestAIReview_NoReviewerMarksNotReviewed(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	at := f.contest.StartTime.Add(time.Minute)
	addAttempt(t, database, f, cpp, "alice", at, "AC", 100, "alice code")
	addAttempt(t, database, f, cpp, "bob", at, "WA", 0, "bob code")

	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, nil, nil)
	require.NoError(t, err)
	r := readAI(t, f.contest.ID)
	require.Empty(t, r.Model)
	require.Len(t, r.Rows, 2)
	for _, row := range r.Rows {
		require.Equal(t, "not_reviewed", row.Verdict, row.Username)
		require.Equal(t, "no_llm", row.Note, row.Username)
	}
}

func TestAIReview_UsesOffAndMaxReferences(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	for _, r := range []struct{ src, model string }{{"REF_OFF", "fake/off"}, {"REF_LOW", "fake/low"}, {"REF_MAX", "fake/max"}} {
		m := r.model
		require.NoError(t, database.Create(&models.PlagiarismAIReference{ProblemID: f.problem.ID, Language: "C++",
			Source: r.src, Origin: "generated", Model: &m, CreatedAt: time.Now()}).Error)
	}
	addAttempt(t, database, f, cpp, "alice", f.contest.StartTime.Add(time.Minute), "AC", 100, "alice code")
	rv := &promptRecorder{}
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, nil, rv)
	require.NoError(t, err)
	require.NotEmpty(t, rv.prompts)
	for _, p := range rv.prompts {
		require.Contains(t, p, "REF_OFF")
		require.Contains(t, p, "REF_MAX")
		require.Contains(t, p, "int main(){}", "admin reference")
		require.NotContains(t, p, "REF_LOW")
	}
}

func TestAIReview_GeneratesOffAndMax(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	f.problem.Description = longStatement()
	require.NoError(t, database.Save(&f.problem).Error)
	addAttempt(t, database, f, cpp, "alice", f.contest.StartTime.Add(time.Minute), "AC", 100, "alice code")
	gen := &fakeGen{}
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, gen, nil)
	require.NoError(t, err)
	var efforts []string
	for _, in := range gen.inputs {
		efforts = append(efforts, in.Effort)
	}
	require.Equal(t, []string{"off", "max"}, efforts)
}

func TestAIDetect_FailedRunKeepsOldAIJSON(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	at := f.contest.StartTime.Add(time.Minute)
	addAttempt(t, database, f, cpp, "alice", at, "AC", 100, "a")
	addAttempt(t, database, f, cpp, "bob", at, "AC", 100, "b")
	require.NoError(t, os.MkdirAll(ContestReportDir(f.contest.ID), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(ContestReportDir(f.contest.ID), "ai.json"), []byte(`{"old":true}`), 0o644))
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{err: errors.New("boom")}, nil, nil)
	require.Error(t, err)
	b, err := os.ReadFile(filepath.Join(ContestReportDir(f.contest.ID), "ai.json"))
	require.NoError(t, err)
	require.Equal(t, `{"old":true}`, string(b))
}

func TestAIDetect_RewritesSumAcrossLanguages(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	py := addLanguage(t, database, "PY3", "Python 3", "Python")
	at := f.contest.StartTime.Add(time.Minute)
	addAttempt(t, database, f, cpp, "alice", at, "WA", 0, lines("a"))
	addAttempt(t, database, f, cpp, "alice", at.Add(time.Minute), "AC", 100, lines("b"))
	addAttempt(t, database, f, py, "alice", at.Add(2*time.Minute), "WA", 0, lines("c"))
	addAttempt(t, database, f, py, "alice", at.Add(3*time.Minute), "AC", 100, lines("d"))
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, &fakeChecker{}, nil, nil)
	require.NoError(t, err)
	r := readAI(t, f.contest.ID)
	require.Len(t, r.Rows, 1)
	require.Equal(t, "alice", r.Rows[0].Username)
	require.Equal(t, 2, r.Rows[0].Facts.Rewrites, "one rewrite per language, summed")
}

func TestAIDetect_NoReferencesNote(t *testing.T) {
	useTempPlagiarismDir(t)
	database := setupMossDB(t)
	f := newContest(t, database)
	cpp := addLanguage(t, database, "CPP17", "C++17", "C++")
	addAttempt(t, database, f, cpp, "alice", f.contest.StartTime.Add(time.Minute), "AC", 100, "x")
	chk := &fakeChecker{}
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, chk, nil, nil)
	require.NoError(t, err)
	require.Empty(t, chk.calls)
	require.Equal(t, "no_llm", readAI(t, f.contest.ID).Problems[0].Note)

	_, err = RunContestMoss(context.Background(), database, f.contest.ID, chk, &fakeGen{}, nil)
	require.NoError(t, err)
	require.Equal(t, "no_statement", readAI(t, f.contest.ID).Problems[0].Note)
	require.Empty(t, chk.calls)
}

func TestAIDetect_MissingReferenceTableDegrades(t *testing.T) {
	database, f, cpp, _ := aiFixture(t)
	at := f.contest.StartTime.Add(time.Minute)
	addAttempt(t, database, f, cpp, "alice", at, "AC", 100, lines("a"))
	addAttempt(t, database, f, cpp, "bob", at, "AC", 100, lines("b"))
	require.NoError(t, database.Migrator().DropTable(&models.PlagiarismAIReference{}))
	chk := &fakeChecker{}
	_, err := RunContestMoss(context.Background(), database, f.contest.ID, chk, &fakeGen{}, nil)
	require.NoError(t, err)
	r := readAI(t, f.contest.ID)
	require.Len(t, r.Problems, 1)
	require.Equal(t, "no_references_table", r.Problems[0].Note)
	require.FileExists(t, filepath.Join(ContestReportDir(f.contest.ID), "knap", "cpp", "index.html"), "code-copy report still produced")
}
