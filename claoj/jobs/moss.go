package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const TypeContestMoss = "contest_moss"

var safeProblemCode = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

var ErrMossAlreadyRunning = errors.New("moss: a run for this contest is already queued or running")

// RunContestMoss runs compare50 for every contest problem × language that has
// submissions, and records one plagiarism_result row per problem × language.
// Each live/spectating contestant's best-scored source is used for the
// compare50 pairs. Every such contestant also gets one LLM review (rv; nil
// skips the review), and ai.json is written with them. Reports and rows are
// replaced only after every check succeeded, so a failed run keeps the
// previous results.
func RunContestMoss(ctx context.Context, tx *gorm.DB, contestID uint, chk Checker, gen Generator, rv Reviewer) (int, error) {
	runStart := time.Now()
	var problems []models.Problem
	if err := tx.Table("judge_problem").
		Select("judge_problem.*").
		Joins("JOIN judge_contestproblem cp ON cp.problem_id = judge_problem.id").
		Where("cp.contest_id = ?", contestID).
		Order("cp.`order` ASC").
		Find(&problems).Error; err != nil {
		return 0, err
	}

	if err := os.MkdirAll(PlagiarismDir, 0o755); err != nil {
		return 0, err
	}
	tmp := filepath.Join(PlagiarismDir, fmt.Sprintf(".tmp-%d-%d", contestID, time.Now().UnixNano()))
	defer os.RemoveAll(tmp)
	subsRoot := filepath.Join(tmp, "subs")
	reportRoot := filepath.Join(tmp, "report")
	// The deep pass shares one deadline of a quarter of the job timeout, so the
	// contestant review keeps most of the time (ReviewContest gets the rest).
	deepCtx, cancelDeep := context.WithDeadline(ctx, runStart.Add(mossJobTimeout/4))
	defer cancelDeep()

	now := time.Now()
	var rows []models.PlagiarismResult
	var targets []aiGenTarget // problem x language with any submission
	var reviewProblems []models.Problem
	aiUsers := map[string]uint{} // username -> profile id
	aiACs := map[uint]*aiUser{}  // profile id -> submissions and history
	for _, p := range problems {
		if !safeProblemCode.MatchString(p.Code) {
			log.Printf("jobs: plagiarism: skipping problem with unsafe code %q", p.Code)
			continue
		}
		reviewProblems = append(reviewProblems, p)
		var subs []struct {
			Language  string
			Username  string
			Source    string
			ID        uint
			Date      time.Time
			Result    *string
			Points    *float64
			ProfileID uint
			RealStart time.Time
		}
		if err := tx.Table("judge_submission s").
			Select("l.common_name AS language, u.username AS username, src.source AS source, s.id AS id, s.date AS date, s.result AS result, s.points AS points, pr.id AS profile_id, part.start AS real_start").
			Joins("JOIN judge_submissionsource src ON src.submission_id = s.id").
			Joins("JOIN judge_language l ON l.id = s.language_id").
			Joins("JOIN judge_profile pr ON pr.id = s.user_id").
			Joins("JOIN auth_user u ON u.id = pr.user_id").
			Joins("JOIN judge_contestsubmission cs ON cs.submission_id = s.id").
			Joins("JOIN judge_contestparticipation part ON part.id = cs.participation_id").
			Where("s.contest_object_id = ? AND s.problem_id = ?", contestID, p.ID).
			Where("part.virtual IN ?", []int{0, -1}). // LIVE, SPECTATE
			Order("s.points DESC, s.id ASC").
			Scan(&subs).Error; err != nil {
			return 0, err
		}

		// subs is ordered by points, so the first entry per (language, user) is the best one.
		type entry struct {
			user, source string
		}
		byLang := map[string][]entry{}
		attempts := map[string]map[string][]aiAttempt{} // language -> user -> attempts
		sides := map[string]map[string]PairSide{}       // language -> folder -> attempts, for DeepCheckPairs
		var langs []string
		seen := map[[2]string]bool{}
		for _, s := range subs {
			aiUsers[s.Username] = s.ProfileID
			u := aiACs[s.ProfileID]
			if u == nil {
				u = &aiUser{solved: map[uint]SolvedProblem{}}
				aiACs[s.ProfileID] = u
			}
			if u.start.IsZero() || s.RealStart.Before(u.start) {
				u.start = s.RealStart
			}
			var points float64
			if s.Points != nil {
				points = *s.Points
			}
			result := ""
			if s.Result != nil {
				result = *s.Result
			}
			rs := ReviewSubmission{ID: s.ID, ProblemID: p.ID, ProblemCode: p.Code,
				Language: s.Language, Result: result, Points: points, Date: s.Date, Source: s.Source}
			u.subs = append(u.subs, rs)
			if sides[s.Language] == nil {
				sides[s.Language] = map[string]PairSide{}
			}
			key := SubmissionFolder(s.Username)
			side := sides[s.Language][key]
			side.Username = s.Username
			side.Submissions = append(side.Submissions, rs)
			sides[s.Language][key] = side
			if result == "AC" {
				if cur, ok := u.solved[p.ID]; !ok || s.Date.Before(cur.ACAt) {
					u.solved[p.ID] = SolvedProblem{ProblemID: p.ID, Points: p.Points, ACAt: s.Date}
				}
			}
			if attempts[s.Language] == nil {
				attempts[s.Language] = map[string][]aiAttempt{}
			}
			attempts[s.Language][s.Username] = append(attempts[s.Language][s.Username], aiAttempt{ID: s.ID, Date: s.Date, Username: s.Username, Source: s.Source})
			k := [2]string{s.Language, s.Username}
			if seen[k] {
				continue
			}
			seen[k] = true
			if _, ok := byLang[s.Language]; !ok {
				langs = append(langs, s.Language)
			}
			byLang[s.Language] = append(byLang[s.Language], entry{s.Username, s.Source})
		}
		sort.Strings(langs)

		// Rewrites are counted in each language chain and summed per user over
		// all languages and problems; the review shows the total as a fact.
		for _, langChains := range attempts {
			for user, chain := range langChains {
				sort.SliceStable(chain, func(i, j int) bool {
					if !chain[i].Date.Equal(chain[j].Date) {
						return chain[i].Date.Before(chain[j].Date)
					}
					return chain[i].ID < chain[j].ID
				})
				n, _ := aiRewrites(chain)
				aiACs[aiUsers[user]].rewrites += n
			}
		}

		for _, lang := range langs {
			ents := byLang[lang]
			slug := LanguageSlug(lang)
			subsDir := filepath.Join(subsRoot, p.Code, slug)
			for _, e := range ents {
				dir := filepath.Join(subsDir, SubmissionFolder(e.user))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					return 0, err
				}
				if err := os.WriteFile(filepath.Join(dir, "main."+LanguageExt(lang)), []byte(e.source), 0o644); err != nil {
					return 0, err
				}
			}
			row := models.PlagiarismResult{ContestID: contestID, ProblemID: p.ID, Language: lang, SubmissionCount: uint(len(ents)), CreatedAt: now}
			if len(ents) >= 2 {
				if err := chk.Check(ctx, subsDir, "", filepath.Join(reportRoot, p.Code, slug)); err != nil {
					return 0, fmt.Errorf("plagiarism %s/%s: %w", p.Code, lang, err)
				}
				// compare50 exits 0 without creating -o when there are no similar pairs.
				if _, err := os.Stat(filepath.Join(reportRoot, p.Code, slug, "index.html")); err == nil {
					reportPath := p.Code + "/" + slug
					row.ReportPath = &reportPath
				}
				// Advisory: a failed deep check is logged and the run goes on.
				reportDir := filepath.Join(reportRoot, p.Code, slug)
				if _, err := os.Stat(filepath.Join(reportDir, "llm.json")); rv != nil && err == nil {
					if err := DeepCheckPairs(deepCtx, rv, reportDir, p, sides[lang]); err != nil {
						log.Printf("jobs: plagiarism %s/%s: deep check: %v", p.Code, lang, err)
					}
				}
			}
			rows = append(rows, row)
			targets = append(targets, aiGenTarget{p, lang})
		}
	}

	// References are generated up front through one shared pool, then the
	// review reads them. Without the table (v2_runtime_tables.sql not applied)
	// the AI part degrades to a note.
	haveRefTable := tx.Migrator().HasTable(&models.PlagiarismAIReference{})
	if !haveRefTable {
		log.Printf("jobs: plagiarism: plagiarism_ai_reference is missing; skipping AI references")
	}
	var notes map[[2]string]string
	var refs []models.PlagiarismAIReference
	if haveRefTable {
		var err error
		if genBudget := refGenBudget(time.Since(runStart)); genBudget <= 0 {
			// The deep pass used the time; keep the review's share and use only existing references.
			notes = map[[2]string]string{}
			for _, t := range targets {
				notes[[2]string{t.Problem.Code, t.Lang}] = "no_time"
			}
		} else if notes, err = EnsureAllReferences(ctx, tx, gen, targets, genBudget, ReviewRefEfforts); err != nil {
			return 0, err
		}
		if refs, err = reviewRefs(tx, reviewProblems); err != nil {
			return 0, err
		}
	}

	type refKey struct {
		problem uint
		lang    string
	}
	adminRefs, genRefs := map[refKey]int{}, map[refKey]int{}
	refsByProblem := map[uint][]models.PlagiarismAIReference{}
	for _, r := range refs {
		k := refKey{r.ProblemID, r.Language}
		if r.Origin == "admin" {
			adminRefs[k]++
		} else {
			genRefs[k]++
		}
		refsByProblem[r.ProblemID] = append(refsByProblem[r.ProblemID], r)
	}
	aiProbs := make([]AIProblem, 0, len(targets))
	for _, t := range targets {
		k := refKey{t.Problem.ID, t.Lang}
		prob := AIProblem{ProblemCode: t.Problem.Code, Language: t.Lang, Generated: genRefs[k], Admin: adminRefs[k],
			Note: notes[[2]string{t.Problem.Code, t.Lang}]}
		if !haveRefTable {
			prob.Note = "no_references_table"
		}
		if prob.Generated == 0 && prob.Admin == 0 && prob.Note == "" {
			prob.Note = "no_references"
		}
		aiProbs = append(aiProbs, prob)
	}

	var contest models.Contest
	if err := tx.First(&contest, contestID).Error; err != nil {
		return 0, err
	}
	facts, err := contestFacts(tx, contest, aiUsers, aiACs)
	if err != nil {
		return 0, err
	}
	in := ContestReviewInput{Problems: reviewProblems, Refs: refsByProblem}
	for name, pid := range aiUsers {
		u := aiACs[pid]
		in.Users = append(in.Users, ContestUser{Username: name, Start: u.start, Subs: u.subs, Facts: facts[name]})
	}

	report := AIReport{GeneratedAt: time.Now(), Problems: aiProbs}
	if rv == nil {
		report.Rows = noReviewRows(in)
	} else {
		report.Model = rv.Model()
		budget := mossJobTimeout - time.Since(runStart) - 2*time.Minute
		if budget <= 0 {
			budget = time.Millisecond // out of time: every contestant comes out not_reviewed
		}
		report.Rows = ReviewContest(ctx, rv, in, budget)
	}
	aiJSON, err := json.Marshal(report)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(reportRoot, 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(filepath.Join(reportRoot, "ai.json"), aiJSON, 0o644); err != nil {
		return 0, err
	}

	// Swap the new report dir in. The old one is moved aside first because
	// Windows cannot rename onto an existing directory.
	final := ContestReportDir(contestID)
	var oldDir string
	if _, err := os.Stat(final); err == nil {
		oldDir = filepath.Join(PlagiarismDir, fmt.Sprintf(".old-%d-%d", contestID, time.Now().UnixNano()))
		if err := os.Rename(final, oldDir); err != nil {
			return 0, err
		}
	}
	movedIn := false
	rollback := func(err error) (int, error) {
		if movedIn {
			_ = os.Rename(final, reportRoot)
		}
		if oldDir != "" {
			_ = os.Rename(oldDir, final)
		}
		return 0, err
	}
	if _, err := os.Stat(reportRoot); err == nil {
		if err := os.Rename(reportRoot, final); err != nil {
			return rollback(err)
		}
		movedIn = true
	}

	err = tx.Transaction(func(t *gorm.DB) error {
		if err := t.Where("contest_id = ?", contestID).Delete(&models.PlagiarismResult{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return t.Create(&rows).Error
	})
	if err != nil {
		return rollback(err)
	}
	if oldDir != "" {
		_ = os.RemoveAll(oldDir)
	}
	return len(rows), nil
}

// noReviewRows is the result without an LLM: every contestant not_reviewed,
// with their facts and similarity matches.
func noReviewRows(in ContestReviewInput) []AIReviewRow {
	idx := newShapeIndex(in)
	users := slices.Clone(in.Users)
	slices.SortFunc(users, func(a, b ContestUser) int { return strings.Compare(a.Username, b.Username) })
	rows := make([]AIReviewRow, 0, len(users))
	for _, u := range users {
		_, matches, _ := userFacts(idx, u, sortedSubs(u.Subs))
		rows = append(rows, AIReviewRow{Username: u.Username, Review: Review{Verdict: "not_reviewed", Note: "no_llm"},
			Facts: u.Facts, Matches: matches})
	}
	return rows
}

type contestMossPayload struct {
	ContestID uint `json:"contest_id"`
}

func mossRunningKey(contestID uint) string { return fmt.Sprintf("claoj:moss:running:%d", contestID) }

func mossErrorKey(contestID uint) string { return fmt.Sprintf("claoj:moss:error:%d", contestID) }

// MossRunError returns the last failed run's error message ("" if none).
func MossRunError(contestID uint) string {
	if cache.Client == nil {
		return ""
	}
	s, err := cache.Client.Get(cache.Ctx, mossErrorKey(contestID)).Result()
	if err != nil {
		return ""
	}
	return s
}

// setMossRunError records a failed run so the admin list endpoint can show it.
func setMossRunError(contestID uint, msg string) {
	if cache.Client != nil {
		cache.Client.Set(cache.Ctx, mossErrorKey(contestID), msg, 24*time.Hour)
	}
}

// clearMossRunError forgets a previous failure (called when a new run starts).
func clearMossRunError(contestID uint) {
	if cache.Client != nil {
		cache.Client.Del(cache.Ctx, mossErrorKey(contestID))
	}
}

// IsContestMossRunning reports whether a run is queued or in progress.
func IsContestMossRunning(contestID uint) bool {
	if cache.Client == nil {
		return false
	}
	n, err := cache.Client.Exists(cache.Ctx, mossRunningKey(contestID)).Result()
	return err == nil && n > 0
}

// mossJobTimeout is the whole job: compare50 and the deep pass, then reference
// generation (at most aiGenerateBudget, and never into reviewReserve), then the review.
const mossJobTimeout = 90 * time.Minute

// reviewReserve is the part of the job reference generation may not use.
const reviewReserve = 30 * time.Minute

// refGenBudget is how long reference generation may run after elapsed time of the job;
// zero or less means skip it.
func refGenBudget(elapsed time.Duration) time.Duration {
	return min(aiGenerateBudget, mossJobTimeout-elapsed-reviewReserve)
}

// EnqueueContestMoss queues one run per contest; a second request while one
// is pending returns ErrMossAlreadyRunning.
func EnqueueContestMoss(contestID uint) error {
	payload, err := json.Marshal(contestMossPayload{ContestID: contestID})
	if err != nil {
		return err
	}
	taskID := fmt.Sprintf("contest_moss:%d", contestID)
	task := asynq.NewTask(TypeContestMoss, payload,
		asynq.MaxRetry(0),
		asynq.Timeout(mossJobTimeout),
		asynq.TaskID(taskID),
	)
	// A run that failed stays archived/completed under the fixed TaskID, which
	// would make every later Enqueue collide (409 "already running") even
	// though IsContestMossRunning is false. Drop the stale entry first.
	if Inspector != nil {
		for _, q := range []string{"archived", "completed"} {
			_ = Inspector.DeleteTask(q, taskID) // ignore not-found
		}
	}
	// Set the running key BEFORE enqueueing so a very fast worker cannot
	// finish (and clear the key) before we set it; clear it again on failure.
	if cache.Client != nil {
		cache.Client.Set(cache.Ctx, mossRunningKey(contestID), "1", 30*time.Minute)
	}
	if _, err := Client.Enqueue(task, asynq.Queue("low")); err != nil {
		if errors.Is(err, asynq.ErrTaskIDConflict) {
			// A real run is already queued or in progress, so the running key
			// belongs to that run - keep it.
			return ErrMossAlreadyRunning
		}
		if cache.Client != nil {
			cache.Client.Del(cache.Ctx, mossRunningKey(contestID))
		}
		return err
	}
	return nil
}

// HandleContestMossTask runs a queued contest plagiarism job.
func HandleContestMossTask(ctx context.Context, t *asynq.Task) error {
	var p contestMossPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	defer func() {
		if cache.Client != nil {
			cache.Client.Del(cache.Ctx, mossRunningKey(p.ContestID))
		}
	}()
	clearMossRunError(p.ContestID)
	n, err := RunContestMoss(ctx, db.DB, p.ContestID, Compare50{}, LLMGeneratorFromEnv(), LLMReviewerFromEnv())
	if err != nil {
		log.Printf("jobs: plagiarism check for contest %d failed: %v", p.ContestID, err)
		setMossRunError(p.ContestID, err.Error())
		return err
	}
	log.Printf("jobs: plagiarism check for contest %d wrote %d rows", p.ContestID, n)
	return nil
}
