package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type referenceFixture struct {
	flag    models.BurstFlag
	problem models.Problem
	lang    models.Language
	sub     models.Submission
}

func setupBurstReference(t *testing.T, withRef bool) (*gorm.DB, referenceFixture) {
	t.Helper()
	database := setupMossDB(t)
	useTempPlagiarismDir(t)
	require.NoError(t, database.AutoMigrate(&models.BurstFlag{}))

	u := models.AuthUser{Username: "alice", IsActive: true}
	require.NoError(t, database.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC"}
	require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
	problem := models.Problem{Code: "brst", Name: "Burst", Description: longStatement(),
		TimeLimit: 1, MemoryLimit: 262144}
	require.NoError(t, database.Omit(clause.Associations).Create(&problem).Error)
	lang := addLanguage(t, database, "CPP17", "C++17", "C++")

	ac := "AC"
	sub := models.Submission{UserID: p.ID, ProblemID: problem.ID, LanguageID: lang.ID,
		Date: time.Now(), Status: "D", Result: &ac}
	require.NoError(t, database.Omit(clause.Associations).Create(&sub).Error)
	require.NoError(t, database.Create(&models.SubmissionSource{SubmissionID: sub.ID,
		Source: "int main(){ return 0; }"}).Error)
	if withRef {
		addRef(t, database, problem.ID, "C++", "judge's solution", "admin")
	}
	ids, err := json.Marshal([]uint{sub.ID})
	require.NoError(t, err)
	flag := models.BurstFlag{UserID: p.ID, Status: "open", WindowStart: time.Now().Add(-time.Hour),
		WindowEnd: time.Now(), SubmissionIDs: string(ids), Signals: "{}", ReferenceStatus: "running"}
	require.NoError(t, database.Create(&flag).Error)
	return database, referenceFixture{flag: flag, problem: problem, lang: lang, sub: sub}
}

func TestBurstReference_SkipsCached(t *testing.T) {
	database, f := setupBurstReference(t, true)
	gen := &fakeGen{}
	_, err := runBurstReference(context.Background(), database, f.flag.ID,
		[]uint{f.problem.ID}, gen, &fakeChecker{})
	require.NoError(t, err)
	require.Zero(t, gen.calls.Load(), "a cached problem x language costs no LLM call")
}

func TestBurstReference_GeneratesOffAndMax(t *testing.T) {
	database, f := setupBurstReference(t, false)
	gen := &fakeGen{}
	_, err := runBurstReference(context.Background(), database, f.flag.ID,
		[]uint{f.problem.ID}, gen, &fakeChecker{})
	require.NoError(t, err)
	var efforts []string
	for _, in := range gen.inputs {
		efforts = append(efforts, in.Effort)
	}
	require.Equal(t, []string{"off", "max"}, efforts)
	require.Equal(t, int64(2), countRefs(t, database, f.problem.ID, "C++", "generated"))
}

func TestBurstReference_StoresMatch(t *testing.T) {
	database, f := setupBurstReference(t, false)
	chk := &fakeChecker{results: map[string]string{"brst/cpp/ai": pairJSON("alice", 1, 82)}}
	oldDB := db.DB
	db.DB = database
	t.Cleanup(func() { db.DB = oldDB })
	oldGen, oldChk := BurstGenerator, BurstChecker
	BurstGenerator = func() Generator { return &fakeGen{} }
	BurstChecker = func() Checker { return chk }
	t.Cleanup(func() { BurstGenerator, BurstChecker = oldGen, oldChk })

	payload, err := json.Marshal(burstReferencePayload{FlagID: f.flag.ID, ProblemIDs: []uint{f.problem.ID}})
	require.NoError(t, err)
	require.NoError(t, HandleBurstReferenceTask(context.Background(),
		asynq.NewTask(TypeBurstReference, payload)))

	var flag models.BurstFlag
	require.NoError(t, database.First(&flag, f.flag.ID).Error)
	require.Equal(t, "done", flag.ReferenceStatus)
	var report []struct {
		Problem  string `json:"problem"`
		Language string `json:"language"`
		Matched  int    `json:"match_pct"`
		Path     string `json:"report_path"`
	}
	require.NoError(t, json.Unmarshal([]byte(flag.ReferenceReport), &report))
	require.Len(t, report, 1)
	require.Equal(t, "brst", report[0].Problem)
	require.Equal(t, "C++", report[0].Language)
	require.Equal(t, 82, report[0].Matched)
	require.Equal(t, "brst/cpp/ai", report[0].Path)
	require.NotEmpty(t, chk.calls, "compare50 ran over the reference and the burst source")
	require.Contains(t, fmt.Sprint(chk.calls[0]), "main.cpp")
}

func TestBurstReference_GenerationFailureIsNotClean(t *testing.T) {
	database, f := setupBurstReference(t, false)
	_, err := runBurstReference(context.Background(), database, f.flag.ID,
		[]uint{f.problem.ID}, &fakeGen{failOn: 1}, &fakeChecker{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "generation_failed")
}
