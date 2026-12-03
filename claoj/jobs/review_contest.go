package jobs

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CLAOJ/claoj/models"
)

// ReviewSubmission is one submission in the contest, as the review sees it.
type ReviewSubmission struct {
	ID, ProblemID                 uint
	ProblemCode, Language, Result string
	Points                        float64
	Date                          time.Time
	Source                        string
}

// UserFacts are the program-computed facts about one contestant.
type UserFacts struct {
	Rewrites       int      `json:"rewrites"`
	AboveHistory   *bool    `json:"above_history"`
	PrevMaxPoints  *float64 `json:"prev_max_points"`
	RatingBefore   *int     `json:"rating_before"`
	SpeedInversion bool     `json:"speed_inversion"`
}

// ReviewMatch is one SIMILAR or AI_REF_SIMILAR fact, for the admin page.
type ReviewMatch struct {
	Submission      uint   `json:"submission_id"`
	Other           string `json:"other_user"`
	OtherSubmission uint   `json:"other_submission_id"`
	Pct             int    `json:"pct"`
	Earlier         bool   `json:"earlier"`
	AIRef           bool   `json:"ai_ref"`
}

// ContestUser is one contestant: start time, submissions and facts.
type ContestUser struct {
	Username string
	Start    time.Time
	Subs     []ReviewSubmission
	Facts    UserFacts
}

// ContestReviewInput is everything one contest review reads.
type ContestReviewInput struct {
	Problems []models.Problem
	Refs     map[uint][]models.PlagiarismAIReference
	Users    []ContestUser
}

// AIReviewRow is one contestant's stored review.
type AIReviewRow struct {
	Username string `json:"username"`
	Review
	Facts   UserFacts     `json:"facts"`
	Matches []ReviewMatch `json:"matches"`
}

// shapeIndex is the similarity work shared by all contestants, computed once per contest.
type shapeIndex struct {
	shapes map[uint]Shape      // by submission ID
	best   map[uint]shapeMatch // best other-user match with large >= simMinLarge
	med    map[uint]float64    // per problem: median of each submission's raw best match
	ai     map[uint]refMatch   // best AI reference of each submission
	aiMed  map[uint]float64    // per problem: median of the AI match over its submissions
}

type shapeMatch struct {
	small float64
	user  string
	sub   ReviewSubmission
}

type refMatch struct {
	small float64
	ref   uint
}

type refShape struct {
	id    uint
	shape Shape
}

type indexedSub struct {
	user string
	sub  ReviewSubmission
}

// newShapeIndex shapes every submission and reference, then finds the best matches.
// ponytail: all-pairs scan within each problem; fine at contest size, bucket by shingle if it grows.
func newShapeIndex(in ContestReviewInput) *shapeIndex {
	idx := &shapeIndex{shapes: map[uint]Shape{}, best: map[uint]shapeMatch{}, med: map[uint]float64{},
		ai: map[uint]refMatch{}, aiMed: map[uint]float64{}}
	byProblem := map[uint][]indexedSub{}
	for _, u := range in.Users {
		for _, s := range u.Subs {
			idx.shapes[s.ID] = ShapeOf(s.Source)
			byProblem[s.ProblemID] = append(byProblem[s.ProblemID], indexedSub{u.Username, s})
		}
	}
	refs := map[uint][]refShape{}
	for pid, rs := range in.Refs {
		for _, r := range rs {
			refs[pid] = append(refs[pid], refShape{r.ID, ShapeOf(r.Source)})
		}
	}
	for pid, xs := range byProblem {
		raws := make([]float64, 0, len(xs))
		aiScores := make([]float64, 0, len(xs))
		for _, a := range xs {
			A := idx.shapes[a.sub.ID]
			var best shapeMatch
			raw := 0.0
			for _, b := range xs {
				if b.user == a.user {
					continue
				}
				small, large := Overlap(A, idx.shapes[b.sub.ID])
				raw = max(raw, small) // the median uses every pair, before the large filter
				if large >= simMinLarge && small > best.small {
					best = shapeMatch{small, b.user, b.sub}
				}
			}
			idx.best[a.sub.ID] = best
			raws = append(raws, raw)

			var am refMatch
			for _, r := range refs[pid] {
				if small, _ := Overlap(A, r.shape); small > am.small {
					am = refMatch{small, r.id}
				}
			}
			idx.ai[a.sub.ID] = am
			aiScores = append(aiScores, am.small)
		}
		idx.med[pid] = median(raws)
		idx.aiMed[pid] = median(aiScores)
	}
	return idx
}

// median is the element at len/2 of the sorted values, as in the tuned spike.
func median(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	slices.Sort(vals)
	return vals[len(vals)/2]
}

// refLabel is the reference's level as shown in the prefix: admin, the model's
// tag after its last "/", or generated.
func refLabel(r models.PlagiarismAIReference) string {
	if r.Origin == "admin" {
		return "admin"
	}
	if r.Model == nil {
		return "generated"
	}
	return (*r.Model)[strings.LastIndexByte(*r.Model, '/')+1:]
}

// ContestPrefix is the problems part of every contestant's prompt. It is identical
// for all contestants, so the provider's prefix cache is reused.
func ContestPrefix(in ContestReviewInput) string {
	var b strings.Builder
	b.WriteString("# CONTEST PROBLEMS")
	for _, p := range in.Problems {
		fmt.Fprintf(&b, "\n\n### Problem %s — %s (%g pts, %g s, %d KB)\n\n%s",
			p.Code, p.Name, p.Points, p.TimeLimit, p.MemoryLimit, p.Description)
		for _, r := range in.Refs[p.ID] {
			b.WriteString("\n\n" + fenceSource(fmt.Sprintf("#### AI reference ref%d (%s)", r.ID, refLabel(r)), r.Source))
		}
	}
	return b.String()
}

// ContestUserPrompt is the full user message for one contestant: ContestPrefix, then
// the contestant's facts and sources. When that exceeds maxChars, the sources of
// rejected attempts are dropped (keeping AC, first and last attempts) and truncated is true.
func ContestUserPrompt(in ContestReviewInput, idx *shapeIndex, u ContestUser, maxChars int) (prompt string, matches []ReviewMatch, truncated bool) {
	subs := sortedSubs(u.Subs)
	lines, matches, others := userFacts(idx, u, subs)
	prefix := ContestPrefix(in) + "\n\n"
	full := prefix + userPart(u, subs, lines, others, nil)
	if len(full) <= maxChars {
		return full, matches, false
	}
	return prefix + userPart(u, subs, lines, others, keepSources(subs)), matches, true
}

// sortedSubs returns a copy of subs in (date, id) order.
func sortedSubs(subs []ReviewSubmission) []ReviewSubmission {
	out := slices.Clone(subs)
	slices.SortFunc(out, func(a, b ReviewSubmission) int {
		return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// userFacts writes one timeline line per submission and collects the similarity matches.
func userFacts(idx *shapeIndex, u ContestUser, subs []ReviewSubmission) (lines []string, matches []ReviewMatch, others []shapeMatch) {
	fps := make([]Fingerprint, len(subs))
	for i, s := range subs {
		fps[i] = FingerprintOf(s.Source)
	}
	seenNames := map[string]bool{}
	seenOther := map[uint]bool{}
	for i, s := range subs {
		fp := fps[i]
		flags := fp.Flags()
		names := TemplateNames(s.Source)
		when := "first"
		if i > 0 {
			when = fmt.Sprintf("%.0fs after previous", s.Date.Sub(subs[i-1].Date).Seconds())
		}
		// As the spike's `if seen_t:`: only once an earlier submission has named a template.
		if i > 0 && len(seenNames) > 0 {
			var added []string
			for n := range names {
				if !seenNames[n] {
					added = append(added, n)
				}
			}
			if len(added) >= 3 {
				sort.Strings(added)
				flags = append(flags, "TEMPLATE_CHANGED: macros/aliases never used in their earlier submissions: "+strings.Join(added, ", "))
			}
		}
		for n := range names {
			seenNames[n] = true
		}

		if j := nextSameProblem(subs, i); j >= 0 {
			gap := subs[j].Date.Sub(s.Date)
			if gap <= skeletonWindow && fps[j].Lines >= 2*max(1, fp.Lines) {
				flags = append(flags, fmt.Sprintf("SKELETON? next #%d %.0fs later has %d lines", subs[j].ID, gap.Seconds(), fps[j].Lines))
			}
		}

		pid := s.ProblemID
		if m := idx.best[s.ID]; m.small >= simMinContest && m.small >= idx.med[pid]+simMargin {
			earlier := m.sub.Date.Before(s.Date)
			verdict := "which was submitted LATER: the other contestant may have copied this one, so this match is weak evidence against THIS contestant"
			if earlier {
				verdict = "which was submitted EARLIER: this contestant may have copied it"
			}
			flags = append(flags, fmt.Sprintf("SIMILAR %s to %s #%d, %s (typical best match on this problem %s)",
				pctStr(m.small), m.user, m.sub.ID, verdict, pctStr(idx.med[pid])))
			matches = append(matches, ReviewMatch{Submission: s.ID, Other: m.user, OtherSubmission: m.sub.ID,
				Pct: pctInt(m.small), Earlier: earlier})
			if !seenOther[m.sub.ID] {
				seenOther[m.sub.ID] = true
				others = append(others, m)
			}
		}
		if m := idx.ai[s.ID]; m.small >= simMinContest && m.small >= idx.aiMed[pid]+simMargin {
			flags = append(flags, fmt.Sprintf("AI_REF_SIMILAR %s to an AI reference (typical contestant on this problem %s)",
				pctStr(m.small), pctStr(idx.aiMed[pid])))
			matches = append(matches, ReviewMatch{Submission: s.ID, Other: fmt.Sprintf("AI ref %d", m.ref),
				Pct: pctInt(m.small), AIRef: true})
		}

		tmpl := fp.Template
		if tmpl == "" {
			tmpl = "none"
		}
		line := fmt.Sprintf("- #%d %s %s @%.1fmin (%s) %s %.2fpts | %d lines, indent tab/2sp/4sp=%d/%d/%d, camelCase ids=%d, snake_case ids=%d, template=%s",
			s.ID, s.ProblemCode, s.Language, s.Date.Sub(u.Start).Minutes(), when, s.Result, s.Points,
			fp.Lines, fp.Tab, fp.Sp2, fp.Sp4, fp.Camel, fp.Snake, tmpl)
		if len(flags) > 0 {
			line += " | " + strings.Join(flags, "; ")
		}
		lines = append(lines, line)
	}
	return lines, matches, others
}

func nextSameProblem(subs []ReviewSubmission, i int) int {
	for j := i + 1; j < len(subs); j++ {
		if subs[j].ProblemID == subs[i].ProblemID {
			return j
		}
	}
	return -1
}

// userPart renders one contestant's section. keep == nil keeps every source.
func userPart(u ContestUser, subs []ReviewSubmission, lines []string, others []shapeMatch, keep map[uint]bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# CONTESTANT %s\n\n## FACTS\n%s\n", u.Username, historyLine(u.Facts))
	if u.Facts.Rewrites > 0 {
		fmt.Fprintf(&b, "Rewrites before AC: %d.\n", u.Facts.Rewrites)
	}
	if u.Facts.SpeedInversion {
		b.WriteString("Speed inversion: solved harder problems faster than easier ones.\n")
	}
	b.WriteString("Timeline (minutes since their start):\n")
	b.WriteString(strings.Join(lines, "\n"))
	b.WriteString("\n\n## SUBMISSIONS\n\n")
	for i, s := range subs {
		if i > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "#### Submission #%d — %s, %s, %s\n", s.ID, s.ProblemCode, s.Language, s.Result)
		if keep != nil && !keep[s.ID] {
			b.WriteString("(source omitted; see facts)")
			continue
		}
		b.WriteString(fenceSource("", s.Source))
	}
	if len(others) > 0 {
		b.WriteString("\n\n## OTHER CONTESTANTS' MATCHED CODE (for comparison, do not cite)")
		for _, o := range others {
			b.WriteString("\n\n" + fenceSource(fmt.Sprintf("#### %s #%d — %s, %s, %s",
				o.user, o.sub.ID, o.sub.ProblemCode, o.sub.Language, o.sub.Result), o.sub.Source))
		}
	}
	return b.String()
}

func historyLine(f UserFacts) string {
	if f.PrevMaxPoints == nil && f.RatingBefore == nil {
		return "Contest history: unknown."
	}
	prev, rating := "unknown", "unknown"
	if f.PrevMaxPoints != nil {
		prev = fmt.Sprintf("%g", *f.PrevMaxPoints)
	}
	if f.RatingBefore != nil {
		rating = strconv.Itoa(*f.RatingBefore)
	}
	return fmt.Sprintf("Before this contest: max AC problem points = %s, rating = %s.", prev, rating)
}

// keepSources keeps the AC submissions and the first and last attempt of each problem.
func keepSources(subs []ReviewSubmission) map[uint]bool {
	keep := map[uint]bool{}
	first := map[uint]bool{}
	last := map[uint]uint{}
	for _, s := range subs {
		if s.Result == "AC" {
			keep[s.ID] = true
		}
		if !first[s.ProblemID] {
			first[s.ProblemID] = true
			keep[s.ID] = true
		}
		last[s.ProblemID] = s.ID
	}
	for _, id := range last {
		keep[id] = true
	}
	return keep
}

func pctStr(x float64) string { return fmt.Sprintf("%.0f%%", x*100) }

func pctInt(x float64) int { return int(math.Round(x * 100)) }

// contestVerdictOrder is the order of rows in a contest review: most suspicious first.
var contestVerdictOrder = []string{"likely_cheat", "suspicious", "error", "not_reviewed", "clean"}

func verdictRank(v string) int {
	if i := slices.Index(contestVerdictOrder, v); i >= 0 {
		return i
	}
	return len(contestVerdictOrder)
}

// reviewMaxChars is the size limit of one contestant's whole prompt.
func reviewMaxChars() int {
	if n, err := strconv.Atoi(os.Getenv("COMPARE50_LLM_REVIEW_MAX_CHARS")); err == nil && n > 0 {
		return n
	}
	return 400000
}

// ReviewContest reviews every contestant within budget. The first contestant (by
// username) is reviewed alone so the provider caches the shared prefix; the rest run
// through aiGenWorkers. A contestant whose call starts after the deadline, or is cut
// off by it, gets "not_reviewed".
func ReviewContest(ctx context.Context, rv Reviewer, in ContestReviewInput, budget time.Duration) []AIReviewRow {
	idx := newShapeIndex(in)
	users := slices.Clone(in.Users)
	slices.SortFunc(users, func(a, b ContestUser) int { return strings.Compare(a.Username, b.Username) })
	bctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	system := fmt.Sprintf(contestReviewSystem, reviewLanguage())
	maxChars := reviewMaxChars()
	rows := make([]AIReviewRow, len(users))
	review := func(i int) {
		u := users[i]
		row := AIReviewRow{Username: u.Username, Facts: u.Facts, Review: Review{Verdict: "not_reviewed"}}
		if bctx.Err() != nil {
			// Past the deadline: only the matches are needed, so skip building the prompt.
			_, row.Matches, _ = userFacts(idx, u, sortedSubs(u.Subs))
			rows[i] = row
			return
		}
		prompt, matches, truncated := ContestUserPrompt(in, idx, u, maxChars)
		row.Matches = matches
		allowed := map[uint]bool{}
		for _, s := range u.Subs {
			allowed[s.ID] = true
		}
		row.Review = RunReview(bctx, rv, system, prompt, allowed)
		if row.Review.Verdict == "error" && bctx.Err() != nil {
			// Cut off by the budget: not reviewed, rather than a failure.
			row.Review = Review{Verdict: "not_reviewed"}
		} else if truncated && row.Review.Note == "" {
			row.Review.Note = "truncated"
		}
		rows[i] = row
	}

	if len(users) > 0 {
		review(0)
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for range aiGenWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				review(i)
			}
		}()
	}
	for i := 1; i < len(users); i++ {
		next <- i
	}
	close(next)
	wg.Wait()

	slices.SortStableFunc(rows, func(a, b AIReviewRow) int {
		return cmp.Or(
			cmp.Compare(verdictRank(a.Verdict), verdictRank(b.Verdict)),
			cmp.Compare(len(b.Evidence), len(a.Evidence)),
			strings.Compare(a.Username, b.Username))
	})
	return rows
}

// fenceSource returns label (if any) followed by src in a backtick fence longer than any
// backtick run inside src, so contestant code cannot close the fence and add its own text.
func fenceSource(label, src string) string {
	longest, run := 0, 0
	for _, r := range src {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	if label != "" {
		label += "\n"
	}
	return label + fence + "\n" + src + "\n" + fence
}
