package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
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

// BurstReviewer is LLMReviewerFromEnv, a var so tests can inject a fake.
var BurstReviewer = LLMReviewerFromEnv

// burstReviewDelay is how long a new flag waits before its automatic review, so a
// burst that is still growing is reviewed once it settles.
const burstReviewDelay = 10 * time.Minute

// EnqueueBurstReference is a var so tests can observe the chosen problems. A
// duplicate of a task still pending is not an error.
var EnqueueBurstReference = func(flagID uint, problemIDs []uint, delay time.Duration) error {
	if Client == nil {
		return nil
	}
	raw, err := json.Marshal(burstReferencePayload{FlagID: flagID, ProblemIDs: problemIDs})
	if err != nil {
		return err
	}
	opts := []asynq.Option{asynq.Queue("low"), asynq.MaxRetry(0), asynq.Timeout(mossJobTimeout),
		asynq.ProcessIn(delay)}
	// Only automatic (delayed) enqueues are unique: the key is queue+type+payload, so an
	// admin run with the same payload would otherwise be dropped against a pending auto review.
	if delay > 0 {
		opts = append(opts, asynq.Unique(delay+15*time.Minute))
	}
	_, err = Client.Enqueue(asynq.NewTask(TypeBurstReference, raw), opts...)
	if errors.Is(err, asynq.ErrDuplicateTask) {
		return nil
	}
	return err
}

// burstFailure is the stored report of a failed run: whatever review exists, plus the error.
type burstFailure struct {
	BurstReviewReport
	Error string `json:"error"`
}

// HandleBurstReferenceTask runs an admin-requested review. A failure is stored
// on the flag for the admin to see and retry; it is not retried automatically.
func HandleBurstReferenceTask(ctx context.Context, t *asynq.Task) error {
	var p burstReferencePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	// An auto review may have waited while the flag was dismissed or decided: keep the stored report.
	// Load the status instead of counting updated rows: MySQL reports 0 for running -> running
	// (the admin endpoint already set it), which would skip every admin review.
	var flag models.BurstFlag
	if err := db.DB.Select("status").First(&flag, p.FlagID).Error; err != nil {
		return err
	}
	if flag.Status != "open" {
		return nil
	}
	if err := db.DB.Model(&models.BurstFlag{}).Where("id = ?", p.FlagID).
		Update("reference_status", "running").Error; err != nil {
		return err
	}
	var report BurstReviewReport
	var runErr error
	if rv := BurstReviewer(); rv == nil {
		runErr = errors.New("llm not configured")
	} else {
		report, runErr = runBurstReview(ctx, db.DB, p.FlagID, p.ProblemIDs, BurstGenerator(), rv)
	}
	status := "done"
	var stored any = report
	if runErr != nil {
		status = "failed"
		stored = burstFailure{BurstReviewReport: report, Error: runErr.Error()}
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	return db.DB.Model(&models.BurstFlag{}).Where("id = ?", p.FlagID).Updates(map[string]any{
		"reference_status": status, "reference_report": string(raw),
	}).Error
}

// BurstReportDir is where one flag's report files live.
func BurstReportDir(flagID uint) string {
	return filepath.Join(PlagiarismDir, "burst", strconv.FormatUint(uint64(flagID), 10))
}

// BurstReviewReport is the stored result of one burst review.
type BurstReviewReport struct {
	Review     Review           `json:"review"`
	References []burstRefReport `json:"references,omitempty"`
	Chunks     int              `json:"chunks"`
}

type burstRefReport struct {
	Problem   string `json:"problem"`
	Language  string `json:"language"`
	Generated int    `json:"generated"`
	Admin     int    `json:"admin"`
	Note      string `json:"note"`
}

// burstSub is one submission of the flag's user inside the window.
type burstSub struct {
	ID, ProblemID uint
	Date          time.Time
	Result        string
	Language      string
	Username      string
	Source        string
}

// burstOther is an accepted submission of another user (or the baseline's own
// earlier code), compared against the window.
type burstOther struct {
	ID, ProblemID          uint
	Date                   time.Time
	Code, Username, Source string
}

// burstFact is one FACTS line, plus the other-user submission it matched (if any).
type burstFact struct {
	line    string
	matched *burstOther
}

// burstPair is one problem x language used in the window.
type burstPair struct {
	pid  uint
	lang string
}

// runBurstReview asks rv for one review of every submission the flag's user made
// in the flag's window, any verdict. problemIDs chooses problems to generate
// AI references for first. The returned error is also set when the review
// itself failed; the report is returned either way.
func runBurstReview(ctx context.Context, tx *gorm.DB, flagID uint, problemIDs []uint, gen Generator, rv Reviewer) (BurstReviewReport, error) {
	var flag models.BurstFlag
	if err := tx.First(&flag, flagID).Error; err != nil {
		return BurstReviewReport{}, err
	}
	subs, err := loadBurstWindow(tx, flag)
	if err != nil {
		return BurstReviewReport{}, err
	}
	if len(subs) == 0 {
		return BurstReviewReport{}, errors.New("flag has no submissions in its window")
	}
	var pids []uint
	allowed := map[uint]bool{}
	for _, s := range subs {
		pids = appendUnique(pids, s.ProblemID)
		allowed[s.ID] = true
	}
	probs, err := loadBurstProblems(tx, pids)
	if err != nil {
		return BurstReviewReport{}, err
	}
	refs, err := loadBurstRefs(tx, pids)
	if err != nil {
		return BurstReviewReport{}, err
	}

	var report BurstReviewReport
	var runErr error
	if len(problemIDs) > 0 {
		var targets []aiGenTarget
		var notes map[[2]string]string
		pairs := burstPairs(subs, problemIDs)
		for _, k := range pairs {
			if !hasRefFor(refs[k.pid], k.lang) {
				targets = append(targets, aiGenTarget{Problem: probs[k.pid], Lang: k.lang})
			}
		}
		if len(targets) > 0 {
			if gen == nil {
				return BurstReviewReport{}, errors.New("llm not configured")
			}
			if notes, err = EnsureAllReferences(ctx, tx, gen, targets, aiGenerateBudget, ReviewRefEfforts); err != nil {
				return BurstReviewReport{}, err
			}
			if refs, err = loadBurstRefs(tx, pids); err != nil {
				return BurstReviewReport{}, err
			}
		}
		for _, k := range pairs {
			code := probs[k.pid].Code
			note := notes[[2]string{code, k.lang}]
			if runErr == nil && (strings.HasPrefix(note, "generation_failed") ||
				strings.HasPrefix(note, "generation_incomplete")) {
				runErr = fmt.Errorf("%s: %s", code, note)
			}
			generated, admin := countRefsFor(refs[k.pid], k.lang)
			report.References = append(report.References, burstRefReport{Problem: code, Language: k.lang,
				Generated: generated, Admin: admin, Note: note})
		}
	}

	baseline, err := loadBurstBaseline(tx, flag)
	if err != nil {
		return BurstReviewReport{}, err
	}
	others := map[uint][]burstOther{}
	for _, pid := range pids {
		if others[pid], err = loadBurstOthers(tx, pid, flag.UserID, flag.WindowEnd); err != nil {
			return BurstReviewReport{}, err
		}
	}
	facts := burstFacts(subs, probs, refs, others)

	var username string
	if len(subs) > 0 {
		username = subs[0].Username
	}
	build := func(group []uint) string {
		return burstPrompt(flag, username, group, subs, probs, refs, baseline, facts)
	}
	chunks := burstChunks(pids, reviewMaxChars(), build)
	system := fmt.Sprintf(burstReviewSystem, reviewLanguage())
	reviews := make([]Review, 0, len(chunks))
	for _, group := range chunks {
		reviews = append(reviews, RunReview(ctx, rv, system, build(group), allowed))
	}
	report.Review = mergeBurstReviews(reviews)
	report.Chunks = len(chunks)
	failed := 0
	for _, r := range reviews {
		if r.Verdict == "error" {
			failed++
		}
	}
	// A failed chunk keeps the merged verdict of the others, but the admin must see that
	// part of the window was not reviewed, so the run is stored as failed.
	if failed > 0 {
		report.Review.Note = fmt.Sprintf("partial: %d of %d chunks failed; %s", failed, len(reviews), report.Review.Note)
	}
	if (failed > 0 || report.Review.Verdict == "error") && runErr == nil {
		runErr = fmt.Errorf("review: %s", report.Review.Note)
	}
	return report, runErr
}

func loadBurstWindow(tx *gorm.DB, flag models.BurstFlag) ([]burstSub, error) {
	var rows []struct {
		ID        uint
		ProblemID uint
		Date      time.Time
		Result    string
		Language  string
		Username  string
		Source    string
	}
	if err := tx.Raw(`
SELECT s.id, s.problem_id, s.date, COALESCE(s.result, '') AS result, COALESCE(l.common_name, '') AS language,
       COALESCE(au.username, '') AS username, COALESCE(src.source, '') AS source
FROM judge_submission s
LEFT JOIN judge_language l ON l.id = s.language_id
LEFT JOIN judge_submissionsource src ON src.submission_id = s.id
LEFT JOIN judge_profile pr ON pr.id = s.user_id
LEFT JOIN auth_user au ON au.id = pr.user_id
WHERE s.user_id = ? AND s.date BETWEEN ? AND ?
ORDER BY s.date ASC, s.id ASC`, flag.UserID, flag.WindowStart.UTC(), flag.WindowEnd.UTC()).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]burstSub, len(rows))
	for i, r := range rows {
		out[i] = burstSub{ID: r.ID, ProblemID: r.ProblemID, Date: r.Date, Result: r.Result,
			Language: r.Language, Username: r.Username, Source: r.Source}
	}
	return out, nil
}

// loadBurstBaseline is the user's last six accepted submissions before the window, newest first.
func loadBurstBaseline(tx *gorm.DB, flag models.BurstFlag) ([]burstOther, error) {
	var rows []struct {
		ID        uint
		ProblemID uint
		Date      time.Time
		Code      string
		Source    string
	}
	if err := tx.Raw(`
SELECT s.id, s.problem_id, s.date, p.code AS code, COALESCE(src.source, '') AS source
FROM judge_submission s
JOIN judge_problem p ON p.id = s.problem_id
LEFT JOIN judge_submissionsource src ON src.submission_id = s.id
WHERE s.user_id = ? AND s.result = 'AC' AND s.date < ?
ORDER BY s.date DESC, s.id DESC LIMIT 6`, flag.UserID, flag.WindowStart.UTC()).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]burstOther, len(rows))
	for i, r := range rows {
		out[i] = burstOther{ID: r.ID, ProblemID: r.ProblemID, Date: r.Date, Code: r.Code, Source: r.Source}
	}
	return out, nil
}

// loadBurstOthers is the latest 30 accepted submissions of other users on one
// problem, dated before the window ends.
func loadBurstOthers(tx *gorm.DB, pid, userID uint, windowEnd time.Time) ([]burstOther, error) {
	var rows []struct {
		ID       uint
		Date     time.Time
		Username string
		Source   string
	}
	if err := tx.Raw(`
SELECT s.id, s.date, COALESCE(au.username, '') AS username, COALESCE(src.source, '') AS source
FROM judge_submission s
LEFT JOIN judge_profile pr ON pr.id = s.user_id
LEFT JOIN auth_user au ON au.id = pr.user_id
LEFT JOIN judge_submissionsource src ON src.submission_id = s.id
WHERE s.problem_id = ? AND s.result = 'AC' AND s.user_id <> ? AND s.date < ?
ORDER BY s.date DESC, s.id DESC LIMIT 30`, pid, userID, windowEnd.UTC()).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]burstOther, len(rows))
	for i, r := range rows {
		out[i] = burstOther{ID: r.ID, ProblemID: pid, Date: r.Date, Code: "", Username: r.Username, Source: r.Source}
	}
	return out, nil
}

func loadBurstProblems(tx *gorm.DB, pids []uint) (map[uint]models.Problem, error) {
	var rows []models.Problem
	if err := tx.Where("id IN ?", pids).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]models.Problem, len(rows))
	for _, p := range rows {
		out[p.ID] = p
	}
	return out, nil
}

func loadBurstRefs(tx *gorm.DB, pids []uint) (map[uint][]models.PlagiarismAIReference, error) {
	var rows []models.PlagiarismAIReference
	if err := tx.Where("problem_id IN ?", pids).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uint][]models.PlagiarismAIReference{}
	for _, r := range rows {
		out[r.ProblemID] = append(out[r.ProblemID], r)
	}
	return out, nil
}

// burstPromptRefs are the references shown in the prompt: admin ones, and
// generated ones at the off or max thinking level.
func burstPromptRefs(rs []models.PlagiarismAIReference) []models.PlagiarismAIReference {
	var out []models.PlagiarismAIReference
	for _, r := range rs {
		if r.Origin == "admin" {
			out = append(out, r)
		} else if r.Model != nil {
			if suffix := (*r.Model)[strings.LastIndexByte(*r.Model, '/')+1:]; suffix == "off" || suffix == "max" {
				out = append(out, r)
			}
		}
	}
	return out
}

func hasRefFor(rs []models.PlagiarismAIReference, lang string) bool {
	generated, admin := countRefsFor(rs, lang)
	return generated+admin > 0
}

// countRefsFor counts the generated and admin references of one language.
func countRefsFor(rs []models.PlagiarismAIReference, lang string) (generated, admin int) {
	for _, r := range rs {
		if r.Language != lang {
			continue
		}
		switch r.Origin {
		case "generated":
			generated++
		case "admin":
			admin++
		}
	}
	return generated, admin
}

// burstPairs returns the chosen problem x language pairs used in the window, in first-submission order.
func burstPairs(subs []burstSub, chosen []uint) []burstPair {
	var out []burstPair
	seen := map[burstPair]bool{}
	for _, s := range subs {
		if !slices.Contains(chosen, s.ProblemID) || s.Language == "" {
			continue
		}
		k := burstPair{s.ProblemID, s.Language}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// burstFacts writes one timeline line per window submission. A SIMILAR fact
// compares with the other users' accepted submissions dated before it.
func burstFacts(subs []burstSub, probs map[uint]models.Problem, refs map[uint][]models.PlagiarismAIReference,
	others map[uint][]burstOther) []burstFact {
	shapes := map[uint]Shape{}
	shapeOf := func(id uint, src string) Shape {
		if sh, ok := shapes[id]; ok {
			return sh
		}
		sh := ShapeOf(src)
		shapes[id] = sh
		return sh
	}
	// Each prompt reference is shaped once, not once per submission.
	refShapes := map[uint]Shape{}
	for _, rs := range refs {
		for _, r := range burstPromptRefs(rs) {
			refShapes[r.ID] = ShapeOf(r.Source)
		}
	}
	out := make([]burstFact, 0, len(subs))
	var prev time.Time
	for i, s := range subs {
		p := probs[s.ProblemID]
		fp := FingerprintOf(s.Source)
		gap := "first"
		if i > 0 {
			gap = fmt.Sprintf("%.0fs after previous", s.Date.Sub(prev).Seconds())
		}
		prev = s.Date
		flags := fp.Flags()
		own := shapeOf(s.ID, s.Source)

		var matched *burstOther
		var cands []burstOther
		for _, o := range others[s.ProblemID] {
			if o.Date.Before(s.Date) {
				cands = append(cands, o)
			}
		}
		bestSmall, k := 0.0, 0
		var best burstOther
		for _, o := range cands {
			small, large := Overlap(own, shapeOf(o.ID, o.Source))
			if small >= simMinBurst {
				k++
			}
			if large >= simMinLarge && small > bestSmall {
				bestSmall, best = small, o
			}
		}
		if bestSmall >= simMinBurst {
			flags = append(flags, fmt.Sprintf("SIMILAR %s to %s #%d (earlier AC; %d/%d earlier ACs match >=%s)",
				pctStr(bestSmall), best.Username, best.ID, k, len(cands), pctStr(simMinBurst)))
			matched = &best
		}
		for _, r := range burstPromptRefs(refs[s.ProblemID]) {
			if small, _ := Overlap(own, refShapes[r.ID]); small >= simMinContest {
				flags = append(flags, fmt.Sprintf("AI_REF_SIMILAR %s to ref%d", pctStr(small), r.ID))
			}
		}

		line := fmt.Sprintf("- #%d %s (%gpts, %d solvers) %s @%s (%s) %s | %s",
			s.ID, p.Code, p.Points, p.UserCount, s.Language, s.Date.Format("15:04:05"), gap, s.Result,
			fingerprintText(fp))
		if len(flags) > 0 {
			line += " | " + strings.Join(flags, "; ")
		}
		out = append(out, burstFact{line: line, matched: matched})
	}
	return out
}

// fingerprintText is the style part of a FACTS line or a baseline heading.
func fingerprintText(fp Fingerprint) string {
	tmpl := fp.Template
	if tmpl == "" {
		tmpl = "none"
	}
	return fmt.Sprintf("%d lines, indent tab/2sp/4sp=%d/%d/%d, camel=%d, snake=%d, template=%s",
		fp.Lines, fp.Tab, fp.Sp2, fp.Sp4, fp.Camel, fp.Snake, tmpl)
}

// burstPrompt is the user message for the problems in group. Every chunk carries
// the baseline and the full FACTS block; the problems and sources are only its own.
func burstPrompt(flag models.BurstFlag, username string, group []uint, subs []burstSub,
	probs map[uint]models.Problem, refs map[uint][]models.PlagiarismAIReference,
	baseline []burstOther, facts []burstFact) string {
	var b strings.Builder
	b.WriteString("# PROBLEMS")
	for _, pid := range group {
		p := probs[pid]
		fmt.Fprintf(&b, "\n\n### %s — %s (%g pts, %d solvers)\n%s", p.Code, p.Name, p.Points, p.UserCount, p.Description)
		for _, r := range burstPromptRefs(refs[pid]) {
			b.WriteString("\n\n" + fenceSource(fmt.Sprintf("#### AI reference ref%d", r.ID), r.Source))
		}
	}

	fmt.Fprintf(&b, "\n\n# USER %s — OWN CODE BEFORE THE WINDOW\n\n", username)
	if len(baseline) == 0 {
		b.WriteString("(none)")
	}
	for i, o := range baseline {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(fenceSource(fmt.Sprintf("#### Earlier AC #%d — %s, fingerprint %s",
			o.ID, o.Code, fingerprintText(FingerprintOf(o.Source))), o.Source))
	}

	fmt.Fprintf(&b, "\n\n# FACTS\nWindow %s – %s, flag signals %s\n",
		flag.WindowStart.Format(time.RFC3339), flag.WindowEnd.Format(time.RFC3339), flag.Signals)
	lines := make([]string, len(facts))
	for i, f := range facts {
		lines[i] = f.line
	}
	b.WriteString(strings.Join(lines, "\n"))

	b.WriteString("\n\n# SUBMISSIONS IN THE WINDOW\n\n")
	inGroup := map[uint]bool{}
	for _, pid := range group {
		inGroup[pid] = true
	}
	var matched []burstOther
	seen := map[uint]bool{}
	first := true
	for i, s := range subs {
		if !inGroup[s.ProblemID] {
			continue
		}
		if !first {
			b.WriteString("\n\n")
		}
		first = false
		b.WriteString(fenceSource(fmt.Sprintf("#### Submission #%d — %s, %s, %s",
			s.ID, probs[s.ProblemID].Code, s.Language, s.Result), s.Source))
		if m := facts[i].matched; m != nil && !seen[m.ID] {
			seen[m.ID] = true
			matched = append(matched, *m)
		}
	}
	if len(matched) > 0 {
		b.WriteString("\n\n# OTHER USERS' MATCHED CODE (for comparison, do not cite)")
		for _, m := range matched {
			b.WriteString("\n\n" + fenceSource(fmt.Sprintf("#### %s #%d", m.Username, m.ID), m.Source))
		}
	}
	return b.String()
}

// burstChunks packs the problems, in order, into the fewest groups whose prompts
// fit maxChars. A single problem that does not fit on its own goes alone.
func burstChunks(pids []uint, maxChars int, build func([]uint) string) [][]uint {
	if len(build(pids)) <= maxChars {
		return [][]uint{pids}
	}
	var chunks [][]uint
	var cur []uint
	for _, pid := range pids {
		next := append(slices.Clone(cur), pid)
		if len(cur) == 0 || len(build(next)) <= maxChars {
			cur = next
			continue
		}
		chunks = append(chunks, cur)
		cur = []uint{pid}
	}
	return append(chunks, cur)
}

// mergeBurstReviews takes the most severe verdict (and its summary) and
// concatenates the evidence, problem calls, notes and token counts.
func mergeBurstReviews(revs []Review) Review {
	var out Review
	var notes []string
	for i, r := range revs {
		if i == 0 || verdictRank(r.Verdict) < verdictRank(out.Verdict) {
			out.Verdict, out.Summary = r.Verdict, r.Summary
		}
		out.Evidence = append(out.Evidence, r.Evidence...)
		out.Problems = append(out.Problems, r.Problems...)
		if r.Note != "" {
			notes = append(notes, r.Note)
		}
		out.ReasoningTokens += r.ReasoningTokens
	}
	out.Note = strings.Join(notes, "; ")
	return out
}

func appendUnique(ids []uint, id uint) []uint {
	for _, have := range ids {
		if have == id {
			return ids
		}
	}
	return append(ids, id)
}
