package jobs

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/announce"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/contest_format"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const (
	TypeJudgeSubmission = "judge_submission"
	// QueueJudge is consumed only by judge agents (claoj-judge), never by
	// the backend's own asynq worker.
	QueueJudge = "judge"
	// judgeMaxRetry: how often a grade may be cut off by its judge dying (crash,
	// power loss) before the submission is an internal error. Orderly restarts
	// and backend outages don't count (claoj-judge countsAsFailure).
	judgeMaxRetry = 5
)

// enqueueFunc and the inspector funcs below are seams overridden in tests.
var enqueueFunc = defaultEnqueue

var (
	getTaskInfo      = func(queue, id string) (*asynq.TaskInfo, error) { return Inspector.GetTaskInfo(queue, id) }
	deleteTask       = func(queue, id string) error { return Inspector.DeleteTask(queue, id) }
	cancelProcessing = func(id string) error { return Inspector.CancelProcessing(id) }
)

func defaultEnqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return Client.Enqueue(task, opts...)
}

// SetMockEnqueue sets a mock enqueue function for testing.
func SetMockEnqueue(fn func(*asynq.Task, ...asynq.Option) (*asynq.TaskInfo, error)) {
	enqueueFunc = fn
}

func judgeTaskID(subID uint) string { return fmt.Sprintf("sub-%d", subID) }

// signJudgeTask wraps a submission-request packet in the envelope judge agents
// accept: {"packet": <raw>, "sigs": [hex(HMAC-SHA256(auth_key, raw)), ...]},
// one signature per enabled judge_judge row, plus one with the enroll key so
// that a judge that registers later can still grade a queued task. An agent grades only if one
// signature matches its own key, so anyone else who can write the queue can't
// forge a grading job. Every judge signs (not just the queue's), so a task
// survives a change of a contest's judges. No enabled judge: no signature,
// and agents refuse it (fails closed).
func signJudgeTask(raw []byte) ([]byte, error) {
	var keys []string
	if err := db.DB.Model(&models.Judge{}).
		Where("auth_key <> '' AND is_blocked = ? AND is_disabled = ?", false, false).
		Pluck("auth_key", &keys).Error; err != nil {
		return nil, err
	}
	if k := judgeEnrollKey(); k != "" {
		keys = append(keys, k)
	}
	sigs := []string{}
	for _, k := range keys {
		m := hmac.New(sha256.New, []byte(k))
		m.Write(raw)
		sigs = append(sigs, hex.EncodeToString(m.Sum(nil)))
	}
	if len(sigs) == 0 {
		log.Printf("jobs: no enabled judge has an auth key; judge task left unsigned and will be refused")
	}
	return json.Marshal(struct {
		Packet json.RawMessage `json:"packet"`
		Sigs   []string        `json:"sigs"`
	}{raw, sigs})
}

// judgeEnrollKey is JUDGE_ENROLL_KEY, or "" when it is unset or too short to
// be a secret.
func judgeEnrollKey() string {
	if k := config.C.App.JudgeEnrollKey; len(k) >= 32 {
		return k
	}
	return ""
}

// EnrolledJudgeKey is the auth key of a self-registering judge: agents compute
// the same from the enroll key and their name, so no key is ever sent back to
// one. ok is false when enrolling is off.
func EnrolledJudgeKey(name string) (key string, ok bool) {
	k := judgeEnrollKey()
	if k == "" {
		return "", false
	}
	m := hmac.New(sha256.New, []byte(k))
	m.Write([]byte(name))
	return hex.EncodeToString(m.Sum(nil)), true
}

// BuildSubmissionRequest builds the DMOJ "submission-request" packet a judge
// grades from. Ported from the old bridge.Server.Submit.
func BuildSubmissionRequest(subID uint) (map[string]interface{}, error) {
	var sub models.Submission
	if err := db.DB.Preload("Problem").Preload("Language").First(&sub, subID).Error; err != nil {
		return nil, fmt.Errorf("submission %d not found: %w", subID, err)
	}

	var source models.SubmissionSource
	if err := db.DB.Where("submission_id = ?", subID).First(&source).Error; err != nil && !sub.Language.FileOnly {
		return nil, fmt.Errorf("submission %d source missing: %w", subID, err)
	}

	timeLimit, memLimit := sub.Problem.TimeLimit, sub.Problem.MemoryLimit
	var override models.LanguageLimit
	if err := db.DB.Where("problem_id = ? AND language_id = ?", sub.ProblemID, sub.LanguageID).First(&override).Error; err == nil {
		timeLimit, memLimit = override.TimeLimit, uint(override.MemoryLimit)
	}

	src := source.Source
	if sub.Language.FileOnly {
		// e.g. /api/submission-file/<hex>.zip -> https://site/api/submission-file/...
		src = joinSiteURL(config.C.App.SiteFullURL, src)
	}

	return map[string]interface{}{
		"name":          "submission-request",
		"submission-id": subID,
		"problem-id":    sub.Problem.Code,
		"language":      sub.Language.Key,
		"source":        src,
		"time-limit":    timeLimit,
		"memory-limit":  memLimit,
		"short-circuit": sub.Problem.ShortCircuit,
		"meta": map[string]interface{}{
			"pretests-only":   sub.IsPretested,
			"in-contest":      0, // stub, as before
			"attempt-no":      1, // stub, as before
			"user":            sub.UserID,
			"file-only":       sub.Language.FileOnly,
			"file-size-limit": sub.Language.FileSizeLimit,
		},
	}, nil
}

// joinSiteURL appends a site-relative path to the configured site URL with
// exactly one slash between them: SITE_URL may or may not end in "/", and a
// doubled slash (https://site//api/...) is not matched by the public nginx
// prefix rule for /api/.
func joinSiteURL(site, path string) string {
	return strings.TrimRight(site, "/") + "/" + strings.TrimLeft(path, "/")
}

// EnqueueJudgeSubmission queues a submission for any judge agent to grade.
// The task ID makes it idempotent: re-enqueueing a submission that is
// still queued or being graded is a no-op.
//
// Every submit and rejudge comes through here, so this is also where the
// contest's pretest setting is applied (v1 judge_submission).
func EnqueueJudgeSubmission(subID uint) error {
	grade, err := applyPretestMode(subID)
	if err != nil || !grade {
		return err
	}
	pkt, err := BuildSubmissionRequest(subID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(pkt)
	if err != nil {
		return err
	}
	payload, err := signJudgeTask(raw)
	if err != nil {
		return err
	}

	task := asynq.NewTask(TypeJudgeSubmission, payload)
	id := judgeTaskID(subID)
	queue := judgeQueue(subID)
	opts := []asynq.Option{
		asynq.Queue(queue),
		asynq.TaskID(id),
		asynq.MaxRetry(judgeMaxRetry),
		asynq.Timeout(30 * time.Minute),
	}

	_, err = enqueueFunc(task, opts...)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		info, ierr := getTaskInfo(queue, id)
		switch {
		case errors.Is(ierr, asynq.ErrTaskNotFound):
			// finished between the two calls: just enqueue again
		case ierr != nil:
			return ierr
		case info.State != asynq.TaskStateArchived && info.State != asynq.TaskStateCompleted:
			return nil // already queued or being graded
		default:
			if err := deleteTask(queue, id); err != nil {
				return err
			}
		}
		_, err = enqueueFunc(task, opts...)
	}
	if err != nil {
		return err
	}

	log.Printf("jobs: queued judge task %s on %s", id, queue)
	return nil
}

// applyPretestMode sets is_pretested from the submission's contest problem. It
// returns false when the problem is pretest-only but has no pretests: the
// submission is then left as "submitted" and nothing is graded. A contest with
// delayed results has no pretests, whatever its other settings say.
func applyPretestMode(subID uint) (grade bool, err error) {
	var rows []struct {
		ParticipationID uint
		HasPretests     bool
	}
	if err := db.DB.Table("judge_contestsubmission cs").
		Select("cs.participation_id, EXISTS (SELECT 1 FROM judge_problemtestcase tc WHERE tc.dataset_id = cp.problem_id AND tc.is_pretest = ?) AS has_pretests", true).
		Joins("JOIN judge_contestproblem cp ON cp.id = cs.problem_id").
		Joins("JOIN judge_contest c ON c.id = cp.contest_id").
		Where("cs.submission_id = ? AND cp.is_pretested = ? AND c.run_pretests_only = ?", subID, true, true).
		Where("NOT EXISTS (SELECT 1 FROM contest_mode m WHERE m.contest_id = c.id AND m.delayed_results = ?)", true).
		Scan(&rows).Error; err != nil {
		return false, err
	}
	pretested := len(rows) > 0
	if !pretested || rows[0].HasPretests {
		return true, db.DB.Model(&models.Submission{}).Where("id = ?", subID).
			UpdateColumn("is_pretested", pretested).Error
	}

	// A rescored submission may carry an old grade, so everything it earned goes.
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Submission{}).Where("id = ?", subID).Updates(map[string]interface{}{
			"status": models.StatusSubmitted, "result": nil, "is_pretested": true,
			"points": nil, "time": nil, "memory": nil, "case_points": 0, "case_total": 0,
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("submission_id = ?", subID).Delete(&models.SubmissionTestCase{}).Error; err != nil {
			return err
		}
		return tx.Model(&models.ContestSubmission{}).Where("submission_id = ?", subID).Update("points", 0).Error
	})
	if err != nil {
		return false, err
	}
	var part models.ContestParticipation
	if err := db.DB.Preload("Contest").First(&part, rows[0].ParticipationID).Error; err != nil {
		return false, err
	}
	// Logged like the bridge does: the submission itself is already saved.
	cf := contest_format.GetFormat(part.Contest.FormatName, &part.Contest, part.Contest.FormatConfig)
	announce.NoteScore(db.DB, &part, subID)
	if err := cf.UpdateParticipation(&part); err != nil {
		log.Printf("jobs: sub %d: update contest participation: %v", subID, err)
	}
	return false, nil
}

// AbortJudgeSubmission drops a queued judge task, or cancels the one a
// judge is grading (the agent then sends terminate-submission to tiervnoj).
func AbortJudgeSubmission(subID uint) error {
	id := judgeTaskID(subID)
	for _, queue := range candidateQueues(subID) {
		info, err := getTaskInfo(queue, id)
		if errors.Is(err, asynq.ErrTaskNotFound) || errors.Is(err, asynq.ErrQueueNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if info.State == asynq.TaskStateActive {
			return cancelProcessing(id)
		}
		if err := deleteTask(queue, id); err != nil {
			// A judge picked the task up between the lookup and the delete (or
			// it just finished): cancel whatever is running; a no-op otherwise.
			return cancelProcessing(id)
		}
		return nil
	}
	return nil
}

// JudgeAborter satisfies submission.BridgeServer / v2.SetBridgeServer.
type JudgeAborter struct{}

func (JudgeAborter) Abort(subID uint) error { return AbortJudgeSubmission(subID) }
