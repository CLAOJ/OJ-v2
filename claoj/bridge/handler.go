package bridge

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/announce"
	v2 "github.com/CLAOJ/claoj/api/v2"
	"github.com/CLAOJ/claoj/burst"
	"github.com/CLAOJ/claoj/contest_format"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/CLAOJ/claoj/streak"
	"gorm.io/gorm"
)

// ErrBadPacket marks a packet the judge sent malformed (HTTP 400).
var ErrBadPacket = errors.New("bad judge packet")

// maxFeedback is the width of judge_submissiontestcase.feedback.
const maxFeedback = 50

// HandleEvent applies one packet a judge agent forwarded from tiervnoj.
// judge is the authenticated judge_judge row and clientIP is where the request
// came from (dropped when empty). Every branch must be safe to replay: the
// agent re-POSTs a packet whose response it never received.
func HandleEvent(judge *models.Judge, pkt Packet, clientIP string) error {
	// judge-runtimes carries no submission-id: it reports the executors
	// tiervnoj announced in its handshake (v1's RuntimeVersion rewrite).
	if pkt.Name() == "judge-runtimes" {
		return onJudgeRuntimes(judge, pkt)
	}

	// judge-status also carries no submission-id: it reports the latency the
	// agent measured posting to this backend - v2's replacement for v1's
	// websocket ping, plus the machine load (online is jobs.MarkJudgeAlive's).
	if pkt.Name() == "judge-status" {
		return onJudgeStatus(judge, pkt, clientIP)
	}

	subID, ok := pkt.SubmissionID()
	if !ok {
		return fmt.Errorf("%w: %q has no submission-id", ErrBadPacket, pkt.Name())
	}

	if run, ok := jobs.RunOf(subID); ok {
		return onRun(run, subID, pkt)
	}

	switch pkt.Name() {
	case "submission-acknowledged":
		return onSubmissionAcknowledged(subID)
	case "grading-begin":
		return onGradingBegin(judge, subID)
	case "batch-begin":
		return onBatchBegin(subID)
	case "batch-end":
		return onBatchEnd(subID)
	case "test-case-status":
		return onTestCase(subID, pkt)
	case "grading-end":
		return onGradingEnd(subID)
	case "compile-error":
		return onCompileError(subID, pkt)
	case "compile-message":
		return onCompileMessage(subID, pkt)
	case "internal-error":
		return onInternalError(subID, pkt)
	case "submission-terminated":
		return onSubmissionTerminated(subID)
	default:
		return nil // anything new: ignored
	}
}

// RecordLastIP stores the address the judge connected from, the way v1 wrote
// judge_judge.last_ip when the daemon opened its websocket. Called only on the
// handshake; the periodic status beat carries last_ip in its own update.
func RecordLastIP(judgeID uint, ip string) error {
	if ip == "" {
		return nil
	}
	return db.DB.Model(&models.Judge{}).Where("id = ?", judgeID).Update("last_ip", ip).Error
}

// onJudgeStatus records the round trip and machine load the agent measured,
// which are v2's analog of v1's judge_judge.ping/load (v1's daemon reported
// both). Fields that are absent or negative - an older agent, or a failed
// read - are left untouched rather than zeroed. last_ip rides along in the same
// UPDATE (an empty client address never blanks it).
func onJudgeStatus(judge *models.Judge, pkt Packet, clientIP string) error {
	updates := map[string]interface{}{}
	if clientIP != "" {
		updates["last_ip"] = clientIP
	}
	if ping, ok := pkt["ping"].(float64); ok && ping >= 0 {
		updates["ping"] = ping / 1000 // agent sends ms; judge_judge.ping is seconds (v1)
	}
	if load, ok := pkt["load"].(float64); ok && load >= 0 {
		updates["load"] = load
	}
	if len(updates) == 0 {
		return nil
	}
	return db.DB.Model(&models.Judge{}).Where("id = ?", judge.ID).Updates(updates).Error
}

func onSubmissionAcknowledged(subID uint) error {
	if err := db.DB.Model(&models.Submission{}).Where("id = ?", subID).Update("status", "P").Error; err != nil {
		return err
	}
	PostSubmissionState(subID, "processing", nil)
	PostGlobalSubmissionUpdate(subID, "processing", false)
	return nil
}

func onGradingBegin(judge *models.Judge, subID uint) error {
	if err := resetBatch(subID); err != nil {
		return err
	}
	held, err := isHeld(subID)
	if err != nil {
		return err
	}
	changes := map[string]interface{}{
		"status":           "G",
		"current_testcase": 1,
		"batch":            false,
		"judged_date":      time.Now(),
		"judged_on_id":     judge.ID,
	}
	if held {
		// It compiled, and that is all to be seen of it until the attempt ends.
		for k, v := range map[string]interface{}{"status": models.StatusSubmitted, "result": nil,
			"points": nil, "time": nil, "memory": nil, "case_points": 0, "case_total": 0} {
			changes[k] = v
		}
	}
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if held {
			if err := tx.Model(&models.ExamHeldSubmission{}).Where("submission_id = ?", subID).Update("judged", false).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&models.Submission{}).Where("id = ?", subID).Updates(changes).Error; err != nil {
			return err
		}
		// a regrade after a judge crash starts clean
		return tx.Where("submission_id = ?", subID).Delete(&models.SubmissionTestCase{}).Error
	})
	if err != nil {
		return err
	}
	PostSubmissionState(subID, "grading-begin", nil)
	PostGlobalSubmissionUpdate(subID, "grading-begin", false)
	return nil
}

func onTestCase(subID uint, pkt Packet) error {
	rows, err := readCases(pkt)
	if err != nil || len(rows) == 0 {
		return err
	}
	batch, err := currentBatch(subID)
	if err != nil {
		return err
	}
	held, err := isHeld(subID)
	if err != nil {
		return err
	}
	var positions []int
	maxPos := 0
	for i := range rows {
		rows[i].SubmissionID, rows[i].Batch = subID, batch
		positions = append(positions, rows[i].Case)
		maxPos = max(maxPos, rows[i].Case)
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// delete-then-insert per case: a replayed packet never duplicates rows
		if err := tx.Where("submission_id = ? AND `case` IN ?", subID, positions).Delete(&models.SubmissionTestCase{}).Error; err != nil {
			return err
		}
		if err := tx.Create(&rows).Error; err != nil || held {
			return err
		}
		return tx.Model(&models.Submission{}).Where("id = ?", subID).Update("current_testcase", maxPos+1).Error
	})
	if err != nil || held {
		return err
	}
	PostSubmissionState(subID, "test-case", map[string]interface{}{"id": maxPos})
	return nil
}

// readCases reads the tests of a test-case-status packet, without the submission and
// the subtask they belong to.
func readCases(pkt Packet) ([]models.SubmissionTestCase, error) {
	casesRaw, ok := pkt["cases"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("%w: cases must be an array", ErrBadPacket)
	}
	var rows []models.SubmissionTestCase
	for _, raw := range casesRaw {
		c, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		pos, ok := c["position"].(float64)
		if !ok {
			continue
		}
		status, ok := c["status"].(float64)
		if !ok {
			continue
		}
		t, m, p, total := num(c["time"]), num(c["memory"]), num(c["points"]), num(c["total-points"])
		rows = append(rows, models.SubmissionTestCase{
			Case:             int(pos),
			Status:           caseStatus(int(status)),
			Time:             &t,
			Memory:           &m,
			Points:           &p,
			Total:            &total,
			Feedback:         truncate(str(c["feedback"]), maxFeedback),
			ExtendedFeedback: str(c["extended-feedback"]),
			Output:           str(c["output"]),
		})
	}
	return rows, nil
}

func onGradingEnd(subID uint) error {
	held, err := isHeld(subID)
	if err != nil {
		return err
	}
	if held {
		// ReleaseHeldResults finishes it once the attempt or contest has ended.
		return db.DB.Model(&models.ExamHeldSubmission{}).Where("submission_id = ?", subID).Update("judged", true).Error
	}
	return finishGrading(subID, false)
}

// finishGrading works out the result from the stored test cases and gives the
// submission everything it earns. released: it was held back, so what it earns
// is dated by when it was made.
func finishGrading(subID uint, released bool) error {
	var cases []models.SubmissionTestCase
	if err := db.DB.Where("submission_id = ?", subID).Find(&cases).Error; err != nil {
		return err
	}

	var maxMem, sumTime, pts, total float64
	worstStatus := "AC"
	// v1 on_grading_end: a subtask counts once, with its worst test's points.
	// Every test in it carries the whole subtask's total.
	type subtask struct{ pts, total float64 }
	subtasks := map[int]subtask{}
	for _, c := range cases {
		if c.Time != nil {
			sumTime += *c.Time
		}
		if c.Memory != nil && *c.Memory > maxMem {
			maxMem = *c.Memory
		}
		var casePts, caseTotal float64
		if c.Points != nil {
			casePts = *c.Points
		}
		if c.Total != nil {
			caseTotal = *c.Total
		}
		if c.Batch == nil {
			pts += casePts
			total += caseTotal
		} else if b, seen := subtasks[*c.Batch]; seen {
			subtasks[*c.Batch] = subtask{min(b.pts, casePts), max(b.total, caseTotal)}
		} else {
			subtasks[*c.Batch] = subtask{casePts, caseTotal}
		}
		if models.ResultOrder[c.Status] > models.ResultOrder[worstStatus] {
			worstStatus = c.Status
		}
	}
	for _, b := range subtasks {
		pts += b.pts
		total += b.total
	}

	var sub models.Submission
	if err := db.DB.Preload("Problem").Preload("User").Where("id = ?", subID).First(&sub).Error; err != nil {
		return err
	}

	finalPts := 0.0
	if total > 0 {
		finalPts = (pts / total) * sub.Problem.Points
	}
	if !sub.Problem.Partial && finalPts != sub.Problem.Points {
		finalPts = 0
	}

	if err := db.DB.Model(&sub).Updates(map[string]interface{}{
		"status":      "D",
		"result":      worstStatus,
		"time":        sumTime,
		"memory":      maxMem,
		"points":      finalPts,
		"case_points": pts,
		"case_total":  total,
	}).Error; err != nil {
		return err
	}

	PostSubmissionState(subID, "grading-end", map[string]interface{}{
		"time": sumTime, "memory": maxMem, "points": pts, "total": total, "result": worstStatus,
	})
	PostGlobalSubmissionUpdate(subID, "grading-end", true)

	// v1 refreshes the submitter's stored points on every grading end
	// (judge_handler.on_grading_end -> Profile.calculate_points).
	recalcProfilePoints(&sub)

	// v1 refreshes the problem's solver count and AC rate on every grading end
	// (judge_handler.on_grading_end -> Problem.update_stats).
	updateProblemStats(&sub)

	// Passing only the pretests is not a solve yet.
	if worstStatus == "AC" && !sub.IsPretested {
		at := time.Now()
		if released {
			at = sub.Date
		}
		afterAccepted(&sub, at)
	}

	// notification.user_id is keyed by auth_user.id; sub.UserID is a
	// judge_profile.id - pass the profile's owning auth user id.
	authUserID := sub.User.UserID
	go func() {
		_, _ = v2.CreateSubmissionResultNotification(authUserID, int(subID), sub.Problem.Code, sub.Problem.Name, worstStatus)
	}()

	// Recompute contest participation if this was a contest submission.
	var cSub models.ContestSubmission
	err := db.DB.Preload("Participation.Contest").Where("submission_id = ?", subID).First(&cSub).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err // the agent sends grading-end again; dropping it would lose the contest points
	}
	if err == nil {
		// Contest points scale to the contest problem's points/partial (DMOJ),
		// not the archive problem's - otherwise a 100-pt contest problem scores 1.5.
		// Loaded by id, not Preload("Problem"): ContestProblem has its own
		// problem_id column, so GORM resolves that association the wrong way
		// round and returns an empty row (points 0).
		var cp models.ContestProblem
		if err := db.DB.First(&cp, cSub.ProblemID).Error; err != nil {
			return fmt.Errorf("bridge: sub %d: load contest problem %d: %w", subID, cSub.ProblemID, err)
		}
		cSub.Points = contestPoints(pts, total, cp)
		if err := db.DB.Model(&models.ContestSubmission{}).Where("id = ?", cSub.ID).Update("points", cSub.Points).Error; err != nil {
			return err
		}
		cf := contest_format.GetFormat(cSub.Participation.Contest.FormatName, &cSub.Participation.Contest, cSub.Participation.Contest.FormatConfig)
		announce.NoteScore(db.DB, &cSub.Participation, subID)
		if err := cf.UpdateParticipation(&cSub.Participation); err != nil {
			log.Printf("bridge: sub %d: update contest participation: %v", subID, err)
		}
		PostEvent("contest_"+cSub.Participation.Contest.Key, map[string]interface{}{"type": "update"})
	}
	return nil
}

// updateProblemStats refreshes judge_problem.user_count and ac_rate after a
// grading end, the way v1 does (Problem.update_stats). Failures are logged and
// never returned - a stats problem must not fail grading.
func updateProblemStats(sub *models.Submission) {
	if err := scoring.UpdateProblemStats(db.DB, sub.ProblemID); err != nil {
		log.Printf("bridge: sub %d: update problem %d stats: %v", sub.ID, sub.ProblemID, err)
	}
}

// recalcProfilePoints refreshes the stored points columns after a grading end,
// the way v1 does (Profile.calculate_points also refreshes the user's
// organizations). It runs unconditionally: hiding a problem or archiving the
// submission AFTER it was graded only drops the points when a rejudge
// recalculates, which is exactly v1's behaviour. The calculation itself skips
// non-public, organization-private and archived rows. Failures are logged and
// never returned - a points problem must not fail grading.
func recalcProfilePoints(sub *models.Submission) {
	if err := scoring.CalculateProfilePoints(db.DB, sub.UserID); err != nil {
		log.Printf("bridge: sub %d: recalculate profile %d points: %v", sub.ID, sub.UserID, err)
		return
	}

	recalcOrganizations(sub.UserID)
}

// recalcOrganizations refreshes the points of every organization that one of
// the profiles belongs to.
func recalcOrganizations(profileIDs ...uint) {
	var orgIDs []uint
	if err := db.DB.Table("judge_profile_organizations").
		Where("profile_id IN ?", profileIDs).Distinct().Pluck("organization_id", &orgIDs).Error; err != nil {
		log.Printf("bridge: list organizations of profiles %v: %v", profileIDs, err)
		return
	}
	for _, orgID := range orgIDs {
		if err := scoring.CalculateOrganizationPoints(db.DB, orgID); err != nil {
			log.Printf("bridge: recalculate organization %d points: %v", orgID, err)
		}
	}
}

func onCompileError(subID uint, pkt Packet) error {
	logRaw := str(pkt["log"])
	if err := db.DB.Model(&models.Submission{}).Where("id = ?", subID).Updates(map[string]interface{}{
		"status": "CE", "result": "CE", "error": logRaw,
	}).Error; err != nil {
		return err
	}
	PostSubmissionState(subID, "compile-error", map[string]interface{}{"log": logRaw})
	PostGlobalSubmissionUpdate(subID, "compile-error", true)
	return nil
}

// onCompileMessage stores compiler warnings; grading continues (v1 parity).
func onCompileMessage(subID uint, pkt Packet) error {
	return db.DB.Model(&models.Submission{}).Where("id = ?", subID).Update("error", str(pkt["log"])).Error
}

func onInternalError(subID uint, pkt Packet) error {
	if err := db.DB.Model(&models.Submission{}).Where("id = ?", subID).Updates(map[string]interface{}{
		"status": "IE", "result": "IE", "error": str(pkt["message"]),
	}).Error; err != nil {
		return err
	}
	PostSubmissionState(subID, "internal-error", nil)
	PostGlobalSubmissionUpdate(subID, "internal-error", true)
	return nil
}

// onSubmissionTerminated: an aborted submission is AB, not IE (v1 parity).
func onSubmissionTerminated(subID uint) error {
	if err := db.DB.Model(&models.Submission{}).Where("id = ?", subID).Updates(map[string]interface{}{
		"status": "AB", "result": "AB",
	}).Error; err != nil {
		return err
	}
	PostSubmissionState(subID, "aborted-submission", nil)
	PostGlobalSubmissionUpdate(subID, "aborted-submission", true)
	return nil
}

// caseStatus maps the DMOJ result bitmask to a verdict code.
func caseStatus(n int) string {
	switch {
	case n&4 != 0:
		return "TLE"
	case n&8 != 0:
		return "MLE"
	case n&64 != 0:
		return "OLE"
	case n&2 != 0:
		return "RTE"
	case n&16 != 0:
		return "IR"
	case n&1 != 0:
		return "WA"
	case n&32 != 0:
		return "SC"
	default:
		return "AC"
	}
}

func num(v interface{}) float64 { f, _ := v.(float64); return f }
func str(v interface{}) string  { s, _ := v.(string); return s }

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// isPracticeSubmission reports whether the submission is outside a live
// contest: no contest submission row at all, or a virtual (or spectated)
// participation. Virtual participations count as practice.
func isPracticeSubmission(submissionID uint) bool {
	var rows []struct{ Virtual int }
	if err := db.DB.Table("judge_contestsubmission AS jcs").
		Select("cp.virtual").
		Joins("JOIN judge_contestparticipation AS cp ON cp.id = jcs.participation_id").
		Where("jcs.submission_id = ?", submissionID).Scan(&rows).Error; err != nil {
		return false // unknown: do not archive on a database error
	}
	for _, r := range rows {
		if r.Virtual == models.ParticipationLive {
			return false
		}
	}
	return true
}

// coveredByNoRewards reports whether any active no_rewards row covers the
// submission's date. Rows may overlap, so the newest one must not hide an
// older one that still applies.
func coveredByNoRewards(rows []models.UserRestriction, at time.Time) bool {
	for i := range rows {
		row := rows[i]
		if row.Kind != restriction.KindNoRewards {
			continue
		}
		if at.Before(row.StartsAt) {
			continue
		}
		if row.EndsAt == nil || at.Before(*row.EndsAt) {
			return true
		}
	}
	return false
}

// afterAccepted runs the AC hooks: the daily streak (public problems only)
// and achievements. Both are best-effort caches, so a failure is logged and
// never fails grading. Re-running them is harmless (idempotent, no repeat
// notifications), so the watcher calls this for v1-graded ACs too.
//
// at is when it was solved, for everything that gets a date.
func afterAccepted(sub *models.Submission, at time.Time) {
	// no_rewards: a practice AC (no contest participation, or a virtual one)
	// earns nothing, so it is archived before the hooks below look at it. Only
	// an AC made while a no_rewards row runs loses its rewards, and a rejudge
	// is not a new solve.
	if isPracticeSubmission(sub.ID) {
		rows, err := restriction.ActiveAt(db.DB, sub.UserID, at)
		if err != nil {
			log.Printf("bridge: no_rewards check for profile %d: %v", sub.UserID, err)
		} else if sub.RejudgedDate == nil && coveredByNoRewards(rows, sub.Date) {
			if err := db.DB.Model(&models.Submission{}).Where("id = ?", sub.ID).
				Update("is_archived", true).Error; err != nil {
				log.Printf("bridge: archive restricted submission %d: %v", sub.ID, err)
			} else if err := scoring.CalculateProfilePoints(db.DB, sub.UserID); err != nil {
				log.Printf("bridge: points after archiving %d: %v", sub.ID, err)
			}
		}
	}
	if sub.Problem.IsPublic && !sub.Problem.IsOrganizationPrivate {
		if _, err := streak.RefreshAfter(db.DB, sub.UserID, time.Now(), at); err != nil {
			log.Printf("bridge: streak refresh for profile %d: %v", sub.UserID, err)
		}
	}
	if err := achievement.CheckAt(db.DB, sub.UserID, achievement.EventAC{
		ProfileID: sub.UserID, ProblemID: sub.ProblemID,
	}, true, at); err != nil {
		log.Printf("bridge: achievement check for profile %d: %v", sub.UserID, err)
	}
	// Last: the burst flag only observes, and a failure must not affect grading.
	burst.MaybeEnqueue(db.DB, sub, at)
}

// contestPoints scales a graded submission to the contest problem's points;
// a non-partial contest problem gives all or nothing.
func contestPoints(casePts, caseTotal float64, cp models.ContestProblem) float64 {
	pts := 0.0
	if caseTotal > 0 {
		pts = casePts / caseTotal * float64(cp.Points)
	}
	if !cp.Partial && pts != float64(cp.Points) {
		return 0
	}
	return pts
}
