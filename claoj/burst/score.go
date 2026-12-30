package burst

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/notice"
	"gorm.io/gorm"
)

// Score opens or extends the user's one open flag for the burst ending at `at`.
// Submission ids already on a dismissed or actioned flag are never reused.
func Score(db *gorm.DB, profileID uint, at time.Time) (*models.BurstFlag, error) {
	window := Window()
	firsts, err := FirstACsInWindow(db, profileID, at, window)
	if err != nil {
		return nil, err
	}
	if len(firsts) == 0 {
		return nil, nil
	}

	used, err := decidedIDs(db, profileID)
	if err != nil {
		return nil, err
	}
	var nonAC []struct {
		ID         uint
		ProblemID  uint
		Date       time.Time
		LanguageID uint
	}
	if err := db.Raw(`
SELECT s.id, s.problem_id, s.date, s.language_id
FROM judge_submission s
WHERE s.user_id = ? AND s.is_archived = 0 AND s.date > ? AND s.date <= ?
  AND (s.result IS NULL OR s.result <> 'AC')
  AND NOT EXISTS (
    SELECT 1 FROM judge_contestsubmission lcs
    JOIN judge_contestparticipation lcp ON lcp.id = lcs.participation_id
    WHERE lcs.submission_id = s.id AND lcp.virtual = 0)`,
		profileID, at.Add(-window), at).Scan(&nonAC).Error; err != nil {
		return nil, err
	}

	var newIDs []uint
	for _, f := range firsts {
		if !used[f.SubmissionID] {
			newIDs = append(newIDs, f.SubmissionID)
		}
	}
	for _, s := range nonAC {
		if !used[s.ID] {
			newIDs = append(newIDs, s.ID)
		}
	}

	var open models.BurstFlag
	if err := db.Where("user_id = ? AND status = ?", profileID, "open").
		Order("window_end DESC").Limit(1).Find(&open).Error; err != nil {
		return nil, err
	}

	var flag models.BurstFlag
	extending := open.ID != 0 && !open.WindowEnd.Before(firsts[0].Date.Add(-window))
	if extending {
		ids := decodeIDs(open.SubmissionIDs)
		seen := map[uint]bool{}
		for _, id := range ids {
			seen[id] = true
		}
		added := false
		for _, id := range newIDs {
			if !seen[id] {
				ids = append(ids, id)
				seen[id] = true
				added = true
			}
		}
		if !added {
			return &open, nil
		}
		flag = open
		flag.SubmissionIDs = encode(ids)
		if firsts[0].Date.Before(flag.WindowStart) {
			flag.WindowStart = firsts[0].Date
		}
		flag.WindowEnd = at
	} else {
		if len(newIDs) == 0 {
			return nil, nil
		}
		flag = models.BurstFlag{UserID: profileID, Status: "open",
			WindowStart: firsts[0].Date, WindowEnd: at, SubmissionIDs: encode(newIDs)}
	}

	sig, err := signalsFor(db, profileID, decodeIDs(flag.SubmissionIDs), flag.WindowStart)
	if err != nil {
		return nil, err
	}
	flag.Signals = encode(sig)
	flag.Score = ScoreOf(sig)
	if extending {
		err = db.Save(&flag).Error
	} else {
		err = db.Create(&flag).Error
	}
	if err != nil {
		return nil, err
	}
	if !extending {
		var username string
		db.Table("judge_profile p").Joins("JOIN auth_user u ON u.id = p.user_id").
			Where("p.id = ?", profileID).Pluck("u.username", &username) // the link is enough without it
		notice.Add(db, notice.Cheating, username, "hệ thống", fmt.Sprintf("/admin/burst-flags/%d", flag.ID))
	}
	return &flag, nil
}

func decidedIDs(db *gorm.DB, profileID uint) (map[uint]bool, error) {
	var decided []models.BurstFlag
	if err := db.Where("user_id = ? AND status <> ?", profileID, "open").Find(&decided).Error; err != nil {
		return nil, err
	}
	used := map[uint]bool{}
	for _, f := range decided {
		for _, id := range decodeIDs(f.SubmissionIDs) {
			used[id] = true
		}
	}
	return used, nil
}

func signalsFor(db *gorm.DB, profileID uint, ids []uint, windowStart time.Time) (Signals, error) {
	var s Signals
	var subs []models.Submission
	if err := db.Where("id IN ?", ids).Find(&subs).Error; err != nil {
		return s, err
	}
	var sources []models.SubmissionSource
	if err := db.Where("submission_id IN ?", ids).Find(&sources).Error; err != nil {
		return s, err
	}
	src := map[uint]string{}
	for _, row := range sources {
		src[row.SubmissionID] = row.Source
	}
	var langs []models.Language
	if err := db.Find(&langs).Error; err != nil {
		return s, err
	}
	template := map[uint]string{}
	for _, l := range langs {
		template[l.ID] = l.Template
	}

	problems := map[uint]bool{}
	acs := 0
	fingerprints := 0
	for _, sub := range subs {
		if sub.Result == nil || *sub.Result != "AC" {
			if IsBlankTemplate(src[sub.ID], template[sub.LanguageID]) {
				s.BlankTemplates++
			}
			continue
		}
		acs++
		problems[sub.ProblemID] = true
		source := src[sub.ID]
		if AIFingerprint(source) {
			fingerprints++
		}
		if CascadeIndent(source) {
			s.CascadeIndent++
		}
	}
	s.Problems = len(problems)
	if acs > 0 {
		s.FingerprintShare = float64(fingerprints) / float64(acs)
	}

	var solved int64
	if err := db.Raw(`SELECT COUNT(DISTINCT problem_id) FROM judge_submission
WHERE user_id = ? AND result = 'AC' AND is_archived = 0`, profileID).Scan(&solved).Error; err != nil {
		return s, err
	}
	if solved > 0 {
		s.LifetimeShare = float64(s.Problems) / float64(solved)
	}

	burstProblems := keys(problems)
	var prior []uint
	if err := db.Raw(`SELECT DISTINCT problem_id FROM judge_submission
WHERE user_id = ? AND result = 'AC' AND is_archived = 0 AND date < ?`, profileID, windowStart).
		Scan(&prior).Error; err != nil {
		return s, err
	}
	if len(prior) == 0 {
		s.HardnessJump = true
		return s, nil
	}
	burstMin, err := minSolvers(db, burstProblems)
	if err != nil {
		return s, err
	}
	priorMin, err := minSolvers(db, prior)
	if err != nil {
		return s, err
	}
	s.HardnessJump = burstMin < priorMin
	return s, nil
}

// minSolvers returns the fewest distinct solvers among the problems.
func minSolvers(db *gorm.DB, problemIDs []uint) (int, error) {
	var rows []struct {
		ProblemID uint
		N         int
	}
	if err := db.Raw(`SELECT problem_id, COUNT(DISTINCT user_id) AS n FROM judge_submission
WHERE problem_id IN ? AND result = 'AC' AND is_archived = 0 GROUP BY problem_id`, problemIDs).
		Scan(&rows).Error; err != nil {
		return 0, err
	}
	counts := map[uint]int{}
	for _, r := range rows {
		counts[r.ProblemID] = r.N
	}
	min := 0
	for _, id := range problemIDs {
		if n := counts[id]; min == 0 || n < min {
			min = n
		}
	}
	return min, nil
}

func keys(m map[uint]bool) []uint {
	out := make([]uint, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	return out
}

func decodeIDs(raw string) []uint {
	var ids []uint
	_ = json.Unmarshal([]byte(raw), &ids)
	return ids
}

func encode(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}
