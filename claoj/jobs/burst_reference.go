package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const TypeBurstReference = "burst:reference"

type burstReferencePayload struct {
	FlagID     uint   `json:"flag_id"`
	ProblemIDs []uint `json:"problem_ids"`
}

// BurstGenerator is LLMGeneratorFromEnv, a var so tests can inject a fake.
var BurstGenerator = LLMGeneratorFromEnv

// BurstChecker is the compare50 runner, a var so tests can inject a fake.
var BurstChecker = func() Checker { return Compare50{} }

// EnqueueBurstReference is a var so tests can observe the chosen problems.
var EnqueueBurstReference = func(flagID uint, problemIDs []uint) error {
	if Client == nil {
		return nil
	}
	raw, err := json.Marshal(burstReferencePayload{FlagID: flagID, ProblemIDs: problemIDs})
	if err != nil {
		return err
	}
	_, err = Client.Enqueue(asynq.NewTask(TypeBurstReference, raw),
		asynq.Queue("low"), asynq.MaxRetry(0), asynq.Timeout(mossJobTimeout))
	return err
}

// HandleBurstReferenceTask runs an admin-requested check. A failure is stored
// on the flag for the admin to see and retry; it is not retried automatically.
func HandleBurstReferenceTask(ctx context.Context, t *asynq.Task) error {
	var p burstReferencePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	report, runErr := runBurstReference(ctx, db.DB, p.FlagID, p.ProblemIDs, BurstGenerator(), BurstChecker())
	status := "done"
	stored, err := json.Marshal(report)
	if err != nil {
		return err
	}
	if runErr != nil {
		status = "failed"
		stored, err = json.Marshal(map[string]any{"error": runErr.Error(), "rows": report})
		if err != nil {
			return err
		}
	}
	return db.DB.Model(&models.BurstFlag{}).Where("id = ?", p.FlagID).Updates(map[string]any{
		"reference_status": status, "reference_report": string(stored),
	}).Error
}

// BurstReportDir is where one flag's compare50 report files live.
func BurstReportDir(flagID uint) string {
	return filepath.Join(PlagiarismDir, "burst", strconv.FormatUint(uint64(flagID), 10))
}

type burstRefReport struct {
	Problem    string `json:"problem"`
	Language   string `json:"language"`
	Generated  int    `json:"generated"`
	Admin      int    `json:"admin"`
	MatchPct   int    `json:"match_pct"`
	ReportPath string `json:"report_path"`
	Note       string `json:"note"`
}

type burstRefRow struct {
	ID        uint
	ProblemID uint
	Problem   string
	Language  string
	Source    string
	Username  string
	Date      time.Time
}

func runBurstReference(ctx context.Context, tx *gorm.DB, flagID uint, problemIDs []uint, gen Generator, chk Checker) ([]burstRefReport, error) {
	var flag models.BurstFlag
	if err := tx.First(&flag, flagID).Error; err != nil {
		return nil, err
	}
	var ids []uint
	if err := json.Unmarshal([]byte(flag.SubmissionIDs), &ids); err != nil || len(ids) == 0 {
		return nil, errors.New("flag has no submissions")
	}
	if len(problemIDs) == 0 {
		return nil, errors.New("no problems to check")
	}

	var rows []burstRefRow
	if err := tx.Raw(`
SELECT s.id, s.problem_id, p.code AS problem, COALESCE(l.common_name, '') AS language,
       COALESCE(src.source, '') AS source, COALESCE(au.username, '') AS username, s.date
FROM judge_submission s
JOIN judge_problem p ON p.id = s.problem_id
LEFT JOIN judge_language l ON l.id = s.language_id
LEFT JOIN judge_submissionsource src ON src.submission_id = s.id
LEFT JOIN judge_profile pr ON pr.id = s.user_id
LEFT JOIN auth_user au ON au.id = pr.user_id
WHERE s.id IN ? AND s.result = 'AC'
ORDER BY s.date ASC, s.id ASC`, ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	chosen := map[uint]bool{}
	for _, id := range problemIDs {
		chosen[id] = true
	}
	byProblemLang := map[[2]string][]burstRefRow{}
	problems := map[uint]models.Problem{}
	var problemOrder []uint
	for _, r := range rows {
		if !chosen[r.ProblemID] || r.Language == "" {
			continue
		}
		key := [2]string{r.Problem, r.Language}
		if _, ok := byProblemLang[key]; !ok {
			problemOrder = appendUnique(problemOrder, r.ProblemID)
		}
		byProblemLang[key] = append(byProblemLang[key], r)
	}
	if len(problemOrder) == 0 {
		return nil, errors.New("no matching submissions")
	}
	var probRows []models.Problem
	if err := tx.Where("id IN ?", problemOrder).Find(&probRows).Error; err != nil {
		return nil, err
	}
	for _, p := range probRows {
		problems[p.ID] = p
	}

	var targets []aiGenTarget
	for _, key := range orderedLangKeys(byProblemLang, problemOrder) {
		var n int64
		if err := tx.Model(&models.PlagiarismAIReference{}).
			Where("problem_id = ? AND language = ?", byProblemLang[key][0].ProblemID, key[1]).
			Count(&n).Error; err != nil {
			return nil, err
		}
		if n == 0 {
			targets = append(targets, aiGenTarget{Problem: problems[byProblemLang[key][0].ProblemID], Lang: key[1]})
		}
	}
	notes := map[[2]string]string{}
	if len(targets) > 0 {
		if gen == nil {
			return nil, errors.New("llm not configured")
		}
		var err error
		if notes, err = EnsureAllReferences(ctx, tx, gen, targets, aiGenerateBudget, BurstEfforts); err != nil {
			return nil, err
		}
	}

	tmp, err := os.MkdirTemp("", "burst-reference-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	reportRoot := BurstReportDir(flag.ID)

	report := []burstRefReport{}
	var runErr error
	for _, key := range orderedLangKeys(byProblemLang, problemOrder) {
		subs := byProblemLang[key]
		l := aiLang{Problem: problems[subs[0].ProblemID], Lang: key[1], Slug: LanguageSlug(key[1]),
			Attempts: map[string][]aiAttempt{}, Rewrites: map[string]int{},
			RewriteSubs: map[string][]uint{}, RewriteLang: map[string]string{}}
		for _, s := range subs {
			name := s.Username
			if name == "" {
				name = fmt.Sprintf("user-%d", s.ID)
			}
			a := aiAttempt{ID: s.ID, Date: s.Date, Username: name, Source: s.Source}
			l.Best = append(l.Best, a)
			l.Attempts[name] = append(l.Attempts[name], a)
		}
		prob, cands, err := aiCheck(ctx, tx, chk, tmp, reportRoot, l, "")
		if err != nil {
			return report, err
		}
		match := 0
		for _, r := range cands {
			if r.Match != nil && r.Match.Pct > match {
				match = r.Match.Pct
			}
		}
		note := notes[key]
		if runErr == nil && (strings.HasPrefix(note, "generation_failed") ||
			strings.HasPrefix(note, "generation_incomplete")) {
			runErr = fmt.Errorf("%s: %s", key[0], note)
		}
		report = append(report, burstRefReport{Problem: prob.ProblemCode, Language: key[1],
			Generated: prob.Generated, Admin: prob.Admin, MatchPct: match,
			ReportPath: filepath.ToSlash(filepath.Join(prob.ProblemCode, l.Slug, "ai")), Note: note})
	}
	return report, runErr
}

func appendUnique(ids []uint, id uint) []uint {
	for _, have := range ids {
		if have == id {
			return ids
		}
	}
	return append(ids, id)
}

// orderedLangKeys returns the problem x language keys, problems in the order
// the handler chose them (hardest first).
func orderedLangKeys(groups map[[2]string][]burstRefRow, problemOrder []uint) [][2]string {
	var keys [][2]string
	for _, pid := range problemOrder {
		for key, rows := range groups {
			if rows[0].ProblemID == pid {
				keys = append(keys, key)
			}
		}
	}
	return keys
}
