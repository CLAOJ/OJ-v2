package jobs

import (
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Thresholds for the plagiarism check's history signals.
const (
	aiStatementMinChars  = 300 // shorter statements are too thin to generate references from
	rewriteMaxSimilarity = 0.3 // max similarity to the original for a rewrite to count
	rewriteMinLines      = 5   // min lines a rewritten solution needs to be judged
	rewritesToFlag       = 2   // rewrites needed before a submission is flagged
	historyMargin        = 1.5 // margin over the contestant's own history
)

// AIReport is ai.json: the LLM review of every contestant plus the reference
// status of each problem x language. Advisory only.
type AIReport struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Model       string        `json:"model"`
	Rows        []AIReviewRow `json:"rows"`
	Problems    []AIProblem   `json:"problems"`
}

// AIProblem is the reference status of one problem x language. Generated and
// Admin count the references the review shows (levels in ReviewRefEfforts).
type AIProblem struct {
	ProblemCode string `json:"problem_code"`
	Language    string `json:"language"`
	Generated   int    `json:"generated"`
	Admin       int    `json:"admin"`
	Note        string `json:"note"`
}

// aiAttempt is one contest submission of a participant.
type aiAttempt struct {
	ID       uint
	Date     time.Time
	Username string
	Source   string
}

// aiUser is one participant: the participation start, every contest submission,
// the rewrites summed over the problems, and the first contest AC per problem.
type aiUser struct {
	start    time.Time
	subs     []ReviewSubmission
	rewrites int
	solved   map[uint]SolvedProblem
}

// aiRewrites counts rewrites in one language chain and returns the later
// attempt's id of each.
func aiRewrites(chain []aiAttempt) (n int, ids []uint) {
	for i := 1; i < len(chain); i++ {
		if CountRewrites([]string{chain[i-1].Source, chain[i].Source}) == 1 {
			n++
			ids = append(ids, chain[i].ID)
		}
	}
	return n, ids
}

// contestFacts computes the program-side facts of every participant: rewrites
// (from acs), and the history signals (S4) from the points and rating before
// the contest, plus speed inversions among the problems solved in it. users maps
// username -> profile id; acs is keyed by profile id.
func contestFacts(tx *gorm.DB, contest models.Contest, users map[string]uint, acs map[uint]*aiUser) (map[string]UserFacts, error) {
	ids := make([]uint, 0, len(acs))
	for id := range acs {
		ids = append(ids, id)
	}
	prevMax := map[uint]float64{}
	ratingBefore := map[uint]int{}
	if len(ids) > 0 {
		var pm []struct {
			UserID uint
			Max    float64
		}
		if err := tx.Table("judge_submission s").Select("s.user_id AS user_id, MAX(p.points) AS max").
			Joins("JOIN judge_problem p ON p.id = s.problem_id").
			Where("s.result = 'AC' AND s.date < ? AND s.user_id IN ?", contest.StartTime, ids).
			Group("s.user_id").Scan(&pm).Error; err != nil {
			return nil, err
		}
		for _, r := range pm {
			prevMax[r.UserID] = r.Max
		}
		var rs []models.Rating
		if err := tx.Where("user_id IN ? AND last_rated < ?", ids, contest.StartTime).
			Order("last_rated ASC, id ASC").Find(&rs).Error; err != nil {
			return nil, err
		}
		for _, r := range rs { // ascending, so the latest wins
			ratingBefore[r.UserID] = r.RatingVal
		}
	}

	facts := make(map[string]UserFacts, len(users))
	for name, pid := range users {
		u := acs[pid]
		f := UserFacts{Rewrites: u.rewrites}
		solved := make([]SolvedProblem, 0, len(u.solved))
		for _, s := range u.solved {
			solved = append(solved, s)
		}
		f.SpeedInversion = len(SpeedInversions(u.start, solved)) > 0
		if m, ok := prevMax[pid]; ok {
			f.PrevMaxPoints = &m
			above := false
			for _, s := range solved {
				if a := AboveHistory(s.Points, &m); a != nil && *a {
					above = true
				}
			}
			f.AboveHistory = &above
		}
		if r, ok := ratingBefore[pid]; ok {
			f.RatingBefore = &r
		}
		facts[name] = f
	}
	return facts, nil
}

// reviewRefs loads the references the review shows for the problems: admin
// references, and generated ones at the levels in ReviewRefEfforts.
func reviewRefs(tx *gorm.DB, problems []models.Problem) ([]models.PlagiarismAIReference, error) {
	if len(problems) == 0 {
		return nil, nil
	}
	ids := make([]uint, len(problems))
	for i, p := range problems {
		ids[i] = p.ID
	}
	var all []models.PlagiarismAIReference
	if err := tx.Where("problem_id IN ?", ids).Order("id ASC").Find(&all).Error; err != nil {
		return nil, err
	}
	var out []models.PlagiarismAIReference
	for _, r := range all {
		if r.Origin == "admin" {
			out = append(out, r)
			continue
		}
		if r.Model != nil {
			level := (*r.Model)[strings.LastIndexByte(*r.Model, '/')+1:]
			if slices.Contains(ReviewRefEfforts, level) {
				out = append(out, r)
			}
		}
	}
	return out, nil
}
