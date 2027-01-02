package v2

import (
	"errors"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	problemsvc "github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// apiTokenSubmitBlocked is the message an API-token submit gets while a live
// contest runs. The MCP client is unattended, so its submits are practice only.
const apiTokenSubmitBlocked = "submissions with an API token are not allowed during a live contest"

// maxSourceBytes is Django's hard per-submission source limit.
const maxSourceBytes = solution.MaxSource

// maxSubmissionUploadBytes caps the whole multipart body of a file submission.
// The real limit is the language's file_size_limit (MB) applied to the file
// itself; this ceiling only stops an unlimited upload from being buffered
// before the language (and therefore its limit) is known.
const maxSubmissionUploadBytes = 32 << 20

// maxPendingSubmissions is v1's DMOJ_SUBMISSION_LIMIT default.
const maxPendingSubmissions = 2 // v1 DMOJ_SUBMISSION_LIMIT

type SubmitRequest struct {
	Language   string `json:"language" binding:"required"`
	Source     string `json:"source" binding:"required"`
	ContestKey string `json:"contest_key"` // Optional
}

// Submit – POST /api/v2/problem/:code/submit
// @Description Submit a solution for a problem. Requires authentication. Text
// @Description languages post JSON {language, source}; file-only languages
// @Description post multipart/form-data with fields language, contest_key and
// @Description one submission_file whose extension matches the language.
// @Tags Problems
// @Summary Submit solution
// @Accept json
// @Accept mpfd
// @Produce json
// @Param code path string true "Problem code"
// @Param request body SubmitRequest false "Submission details (JSON)"
// @Param language formData string false "Language key (multipart)"
// @Param contest_key formData string false "Contest key (multipart)"
// @Param contest query string false "Contest key (query param, as the web client sends it)"
// @Param submission_file formData file false "Source file (file-only languages)"
// @Success 200 {object} map[string]interface{} "Submission queued"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Problem not accessible"
// @Failure 404 {object} map[string]string "Problem not found"
// @Router /problem/{code}/submit [post]
func Submit(c *gin.Context) {
	code := c.Param("code")

	uid, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := uid.(uint)

	var req SubmitRequest
	var form *multipart.Form
	// file_only languages submit an uploaded file (v1 ProblemSubmitForm), all
	// other languages keep the JSON {language, source} path.
	isUpload := strings.HasPrefix(c.ContentType(), "multipart/form-data")
	if isUpload {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSubmissionUploadBytes)
		parsed, err := c.MultipartForm()
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the uploaded file is too large"})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid multipart body"})
			}
			return
		}
		form = parsed
		req.Language = firstFormValue(form, "language")
		req.ContestKey = firstFormValue(form, "contest_key")
	} else if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// The web client opens the problem page with ?contest=<key> and submits
	// there, so the key arrives as a query param rather than a form/JSON field.
	// Without this fallback those submissions were never linked to the contest.
	if req.ContestKey == "" {
		req.ContestKey = c.Query("contest")
	}

	// 1. Fetch Problem (editor/tester associations loaded for the access check)
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").
		Where("code = ?", code).First(&problem).Error; err != nil {
		// v1 ProblemSubmit answers a missing problem with the same 403 as a
		// hidden one, so private problem codes cannot be probed by submitting.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusForbidden, gin.H{"error": "you do not have access to this problem"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Only allow submitting to a problem the user may access (Django parity:
	// Problem.is_accessible_by). This blocks organization-private problems for
	// non-members, not just non-public ones.
	if !auth.CanViewProblem(c, &problem) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you do not have access to this problem"})
		return
	}
	// v1 parity: users on the problem's ban list may not submit (superusers exempt).
	if access := auth.GetAccess(c); access == nil || !access.IsActive || !access.IsSuperuser {
		if profileID, ok := auth.CurrentProfileID(c); ok {
			var banned int64
			db.DB.Table("judge_problem_banned_users").Where("problem_id = ? AND profile_id = ?", problem.ID, profileID).Count(&banned)
			if banned > 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "you are banned from submitting to this problem"})
				return
			}
		}
	}

	// v1 parity (DMOJ_SUBMISSION_LIMIT): cap the submissions a user has waiting
	// for the judge, so one account can't monopolise the shared queue.
	if !auth.HasPerm(c, "judge.spam_submission") {
		if profileID, ok := auth.CurrentProfileID(c); ok {
			var pending int64
			db.DB.Model(&models.Submission{}).
				Where("user_id = ? AND rejudged_date IS NULL AND status NOT IN ?", profileID, []string{"D", "IE", "CE", "AB", models.StatusSubmitted}).
				Count(&pending)
			if pending >= maxPendingSubmissions {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "you have too many submissions waiting to be judged"})
				return
			}
		}
	}

	// 2. Fetch Language
	var lang models.Language
	if err := db.DB.Where("`key` = ?", req.Language).First(&lang).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid language"})
		return
	}
	// v1 ProblemSubmit.form_valid: only the problem's allowed languages.
	var allowed int64
	db.DB.Table("judge_problem_allowed_languages").
		Where("problem_id = ? AND language_id = ?", problem.ID, lang.ID).Count(&allowed)
	if allowed == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "this language is not allowed for this problem"})
		return
	}

	// v1 links a submission to a contest through profile.current_contest:
	// the viewer's live participation, when the problem is in that contest.
	// A client key naming any other contest is stale (upsolving an ended
	// contest from its ?contest= link): the problem passed CanViewProblem, so
	// it is a practice submit.
	liveContest, livePart, inLive := auth.CurrentLiveParticipation(c)
	if req.ContestKey != "" && (!inLive || liveContest.Key != req.ContestKey) {
		req.ContestKey = ""
	}

	// The live contest's link to this problem decides both the API-token refusal
	// below and the restriction kind, so it is counted once here.
	var inContest int64
	if inLive && livePart.Virtual == 0 {
		if err := db.DB.Model(&models.ContestProblem{}).
			Where("contest_id = ? AND problem_id = ?", liveContest.ID, problem.ID).
			Count(&inContest).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
	}

	// A user submitting with an API token is a script, not a contestant at the
	// keyboard: while a live contest runs it may not score on its problems.
	if c.GetBool("via_api_token") && inContest > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": apiTokenSubmitBlocked})
		return
	}

	// A restricted user cannot submit: a live contest submission is governed by
	// `contest`, everything else - practice, and virtual participations of an
	// ended contest - by `submit`.
	if profileID, ok := auth.CurrentProfileID(c); ok {
		kind := restriction.KindSubmit
		if inContest > 0 {
			kind = restriction.KindContest
		}
		row, err := restriction.Active(db.DB, profileID, kind, time.Now())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if row != nil {
			auth.RestrictedJSON(c, row)
			return
		}
	}

	holdFor, err := contestHold(c, problem.ID, time.Now())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Without tests every submission would only end as an internal error.
	if problemsvc.LacksTests(&problem) {
		c.JSON(http.StatusConflict, gin.H{"error": "this problem has no tests yet, so it cannot be judged", "code": "no_tests"})
		return
	}

	// 3. Validate the source for the language's submission mode
	sourceValue := req.Source
	storedPath := ""
	if isUpload {
		if !lang.FileOnly {
			c.JSON(http.StatusBadRequest, gin.H{"error": "this language does not accept file submissions"})
			return
		}
		files := form.File["submission_file"]
		if len(files) != 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "exactly one submission_file is required"})
			return
		}
		publicPath, err := saveSubmissionFile(c, files[0], &lang)
		if err != nil {
			var userErr submissionFileError
			if errors.As(err, &userErr) {
				c.JSON(http.StatusBadRequest, gin.H{"error": userErr.Error()})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to store the submitted file"})
			}
			return
		}
		sourceValue = publicPath
		storedPath = filepath.Join(submissionFileDir, filepath.Base(publicPath))
	} else {
		if lang.FileOnly {
			c.JSON(http.StatusBadRequest, gin.H{"error": "this language requires a file submission"})
			return
		}
		if len(req.Source) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "source cannot be empty"})
			return
		}
		// Note: normally there's a 65536 byte hard limit from Django, or custom per language
		if len(req.Source) > maxSourceBytes {
			c.JSON(http.StatusBadRequest, gin.H{"error": "source code too long"})
			return
		}
	}

	// The stored file is only kept once its source row is committed; every
	// failure before that point removes the orphan.
	fileKept := false
	if storedPath != "" {
		defer func() {
			if !fileKept {
				os.Remove(storedPath)
			}
		}()
	}

	// 4. Create the Submission record within a transaction. Every check that
	// can reject the submit runs before the insert: a rolled-back insert still
	// burns an auto-increment id, leaving gaps that look like deleted rows.
	var sub models.Submission
	var held models.ExamHeldSubmission
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		statusStr := "QU"
		zeroFloat := 0.0

		// judge_submission.user_id is a FK to judge_profile.id, NOT
		// auth_user.id - the two id sequences diverge on real data, so
		// resolve the profile first.
		var submitter models.Profile
		if err := tx.Where("user_id = ?", userID).First(&submitter).Error; err != nil {
			return errors.New("user profile not found")
		}

		// 4a. Contest checks
		var cprob models.ContestProblem
		inContestProblem := false
		if inLive {
			if err := tx.Where("contest_id = ? AND problem_id = ?", liveContest.ID, problem.ID).First(&cprob).Error; err == nil {
				inContestProblem = true
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if req.ContestKey != "" && !inContestProblem {
			return submitRejection("problem is not in this contest")
		}
		if inContestProblem {
			// contest.locked_after is v1's "contest lock": it only stops rejudges
			// (copied onto the submission below), it never refuses a submit.
			// v1 remaining_submission_count: submissions of this participation.
			if cprob.MaxSubmissions != nil {
				var problemSubmissionCount int64
				if err := tx.Table("judge_contestsubmission").
					Where("participation_id = ? AND problem_id = ?", livePart.ID, cprob.ID).
					Count(&problemSubmissionCount).Error; err != nil {
					return err
				}
				if problemSubmissionCount >= int64(*cprob.MaxSubmissions) {
					return submitRejection("problem submission limit reached")
				}
			}
		}

		// 4b. Insert
		sub = models.Submission{
			UserID:      submitter.ID,
			ProblemID:   problem.ID,
			LanguageID:  lang.ID,
			Date:        now,
			Status:      "QU",
			Result:      &statusStr,
			JudgedOnID:  nil,
			IsPretested: false,
			Time:        &zeroFloat,
			Memory:      &zeroFloat,
			Points:      &zeroFloat,
		}
		// v1 ProblemSubmit: a live contest submission inherits the contest lock.
		if inContestProblem && livePart.Virtual == 0 {
			sub.LockedAfter = liveContest.LockedAfter
		}
		if err := tx.Create(&sub).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.SubmissionSource{SubmissionID: sub.ID, Source: sourceValue}).Error; err != nil {
			return err
		}
		attempt, err := exam.Running(tx, submitter.ID, now)
		if err != nil {
			return err
		}
		held = models.ExamHeldSubmission{SubmissionID: sub.ID, ParticipationID: holdFor}
		if attempt != nil && attempt.Mode == models.ExamModeExam &&
			slices.ContainsFunc(attempt.Problems, func(p models.ExamAttemptProblem) bool { return p.ProblemID == problem.ID }) {
			held.AttemptID = attempt.ID
		}
		if held.AttemptID != 0 || held.ParticipationID != 0 {
			if err := tx.Create(&held).Error; err != nil {
				return err
			}
		}
		if inContestProblem {
			csub := models.ContestSubmission{
				SubmissionID:    sub.ID,
				ParticipationID: livePart.ID,
				ProblemID:       cprob.ID,
				Points:          0, // will be updated by Go bridge on_grading_end
				IsPretest:       false,
			}
			if err := tx.Create(&csub).Error; err != nil {
				return err
			}
			if err := tx.Model(&sub).UpdateColumn("contest_object_id", liveContest.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		var rej submitRejection
		if errors.As(err, &rej) {
			c.JSON(http.StatusBadRequest, gin.H{"error": string(rej)})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	fileKept = true

	// 5. Enqueue the asynchronous grading task
	if err := jobs.EnqueueJudgeSubmission(sub.ID); err != nil {
		// It is saved: jobs.RunLostSubmissionLoop queues it once Redis is back.
		log.Printf("submit: queue submission %d: %v", sub.ID, err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "submitted successfully",
		"submission_id": sub.ID,
		"held":          held.AttemptID != 0 || held.ParticipationID != 0,
		"held_for":      heldFor(held),
	})
}

// contestHold is the participation whose end a new submission's result waits
// for, 0 for none: the active one in a contest with delayed results, or the
// user's live entry in such a contest that still runs. The second covers those
// who left or only spectate after their own time: their results would tell what
// their earlier submissions got. Editors and testers have no live entry.
func contestHold(c *gin.Context, problemID uint, now time.Time) (uint, error) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		return 0, nil
	}
	if a := auth.CurrentContest(c); a != nil {
		if a.Err != nil { // it may delay results
			return 0, a.Err
		}
		if a.Participation.Virtual >= 0 && slices.Contains(a.ProblemIDs, problemID) && a.Mode.DelayedResults {
			return a.Participation.ID, nil
		}
	}
	var ids []uint
	err := db.DB.Table("judge_contestparticipation cp").
		Joins("JOIN contest_mode m ON m.contest_id = cp.contest_id AND m.delayed_results = ?", true).
		Joins("JOIN judge_contest ct ON ct.id = cp.contest_id").
		Joins("JOIN judge_contestproblem q ON q.contest_id = cp.contest_id").
		Where("cp.user_id = ? AND cp.virtual = ? AND q.problem_id = ? AND ct.end_time > ?", profileID, models.ParticipationLive, problemID, now).
		Order("ct.end_time DESC").Limit(1).Pluck("cp.id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return ids[0], nil
}

// heldFor names what the result waits for: exam, contest, or nil.
func heldFor(held models.ExamHeldSubmission) *string {
	what := "exam"
	switch {
	case held.AttemptID != 0:
	case held.ParticipationID != 0:
		what = "contest"
	default:
		return nil
	}
	return &what
}

// firstFormValue reads the first value of a multipart form field.
func firstFormValue(form *multipart.Form, key string) string {
	if values := form.Value[key]; len(values) > 0 {
		return values[0]
	}
	return ""
}

// submitRejection is a submit refused for a reason the user can act on (400).
type submitRejection string

func (e submitRejection) Error() string { return string(e) }
