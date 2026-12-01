package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	status, report := "done", ""
	if err := runBurstReference(ctx, db.DB, p.FlagID, p.ProblemIDs, BurstGenerator(), Compare50{}); err != nil {
		status = "failed"
		raw, _ := json.Marshal(map[string]string{"error": err.Error()})
		report = string(raw)
	}
	return db.DB.Model(&models.BurstFlag{}).Where("id = ?", p.FlagID).Updates(map[string]any{
		"reference_status": status, "reference_report": report,
	}).Error
}

type burstRefReport struct {
	Problem    string `json:"problem"`
	Language   string `json:"language"`
	Generated  int    `json:"generated"`
	Admin      int    `json:"admin"`
	MatchPct   int    `json:"match_pct"`
	ReportPath string `json:"report_path"`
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

func runBurstReference(ctx context.Context, tx *gorm.DB, flagID uint, problemIDs []uint, gen Generator, chk Checker) error {
	var flag models.BurstFlag
	if err := tx.First(&flag, flagID).Error; err != nil {
		return err
	}
	var ids []uint
	if err := json.Unmarshal([]byte(flag.SubmissionIDs), &ids); err != nil || len(ids) == 0 {
		return errors.New("flag has no submissions")
	}
	if len(problemIDs) == 0 {
		return errors.New("no problems to check")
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
		return err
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
		return errors.New("no matching submissions")
	}
	var probRows []models.Problem
	if err := tx.Where("id IN ?", problemOrder).Find(&probRows).Error; err != nil {
		return err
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
			return err
		}
		if n == 0 {
			targets = append(targets, aiGenTarget{Problem: problems[byProblemLang[key][0].ProblemID], Lang: key[1]})
		}
	}
	if len(targets) > 0 {
		if gen == nil {
			return errors.New("llm not configured")
		}
		if _, err := EnsureAllReferences(ctx, tx, gen, targets, aiGenerateBudget, BurstEfforts); err != nil {
			return err
		}
	}

	tmp, err := os.MkdirTemp("", "burst-reference-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	reportRoot := filepath.Join(PlagiarismDir, "burst", strconv.Itoa(int(flag.ID)))

	report := []burstRefReport{}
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
			return err
		}
		match := 0
		for _, r := range cands {
			if r.Match != nil && r.Match.Pct > match {
				match = r.Match.Pct
			}
		}
		report = append(report, burstRefReport{Problem: prob.ProblemCode, Language: key[1],
			Generated: prob.Generated, Admin: prob.Admin, MatchPct: match,
			ReportPath: filepath.Join(reportRoot, prob.ProblemCode, l.Slug, "ai")})
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return err
	}
	return tx.Model(&models.BurstFlag{}).Where("id = ?", flag.ID).Updates(map[string]any{
		"reference_status": "done", "reference_report": string(raw),
	}).Error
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