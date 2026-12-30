package v2

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// MOCK EXAMS
//
// An attempt is a start, an end and a list of problems; everything else comes
// from the submissions made in between (exam.Results). How results stay hidden
// in exam mode is explained in bridge/exam_release.go. Someone else's attempt
// answers 404, like one that does not exist.
// ============================================================

const (
	minOwnMinutes = 15
	maxOwnMinutes = 300
)

var errAttemptConflict = errors.New("another attempt or a contest is running")

// ExamAttemptStart - POST /api/exam/:slug/attempts
func ExamAttemptStart(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("sign in to sit an exam"))
		return
	}
	var req struct {
		Mode    string `json:"mode"`
		Day     int    `json:"day"`
		Minutes int    `json:"minutes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	e, rows, ok := visibleExam(c)
	if !ok {
		return
	}
	problems := []models.ExamAttemptProblem{}
	for _, p := range rows {
		if p.Day != req.Day {
			continue
		}
		maxScore := float64(exam.DefaultMaxScore)
		if p.MaxScore != nil {
			maxScore = *p.MaxScore
		}
		problems = append(problems, models.ExamAttemptProblem{ProblemID: p.ID, Position: len(problems) + 1, MaxScore: maxScore})
	}
	minutes := req.Minutes
	msg := ""
	switch {
	case req.Mode != models.ExamModePractice && req.Mode != models.ExamModeExam:
		msg = "mode must be practice or exam"
	case len(problems) == 0:
		msg = "choose a day of this exam"
	case e.Duration != nil && req.Minutes != 0:
		msg = "this exam has a duration of its own"
	case e.Duration != nil:
		minutes = *e.Duration
	case minutes < minOwnMinutes || minutes > maxOwnMinutes:
		msg = "choose from 15 to 300 minutes"
	}
	if msg != "" {
		c.JSON(http.StatusBadRequest, apiUserError(msg))
		return
	}

	inContest := func(ct *models.Contest) gin.H {
		return contestRunningError("in_contest", "leave the contest before you start an exam", ct)
	}
	var profile models.Profile
	if err := db.DB.Select("id", "current_contest_id").Take(&profile, profileID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if ct, live := auth.CurrentLiveContest(c); live {
		c.JSON(http.StatusConflict, inContest(ct))
		return
	}
	var attempt models.ExamAttempt
	var conflict gin.H
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		// Joining a contest takes the same lock (ContestJoin).
		var locked models.Profile
		if err := tx.Clauses(forUpdate).Select("id", "current_contest_id").Take(&locked, profileID).Error; err != nil {
			return err
		}
		now := time.Now().Truncate(time.Microsecond)
		if !sameID(locked.CurrentContestID, profile.CurrentContestID) { // joined or left since the check above
			ct, _, err := auth.RunningParticipation(tx, profileID, now)
			if err != nil {
				return err
			}
			if ct != nil {
				conflict = inContest(ct)
				return errAttemptConflict
			}
		}
		running, err := exam.Running(tx, profileID, now)
		if err != nil {
			return err
		}
		if running != nil {
			conflict = apiUserError("finish your running attempt first")
			conflict["code"], conflict["id"] = "attempt_running", running.ID
			return errAttemptConflict
		}
		attempt = models.ExamAttempt{UserID: profileID, ExamID: e.ID, ExamName: e.Name, Day: req.Day, Mode: req.Mode,
			Minutes: minutes, OwnMinutes: e.Duration == nil, StartedAt: now, EndsAt: now.Add(time.Duration(minutes) * time.Minute)}
		if err := tx.Create(&attempt).Error; err != nil {
			return err
		}
		for i := range problems {
			problems[i].AttemptID = attempt.ID
		}
		return tx.Create(&problems).Error
	})
	switch {
	case errors.Is(err, errAttemptConflict):
		c.JSON(http.StatusConflict, conflict)
	case err != nil:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	default:
		c.JSON(http.StatusCreated, gin.H{"id": attempt.ID})
	}
}

type attemptExamOut struct {
	Slug *string `json:"slug"` // null when the exam is no longer public
	Name string  `json:"name"`
}

type attemptProblemInfo struct {
	ID           uint
	Code, Name   string
	HasEditorial bool
}

// attemptProblemInfos are the problems that the viewer may still see, by id.
func attemptProblemInfos(c *gin.Context, a models.ExamAttempt) (map[uint]attemptProblemInfo, error) {
	ids := make([]uint, len(a.Problems))
	for i, p := range a.Problems {
		ids[i] = p.ProblemID
	}
	visSQL, visArgs := auth.VisibleProblemFilter(c)
	var rows []attemptProblemInfo
	now := time.Now()
	if err := db.DB.Table("judge_problem").
		Select("judge_problem.id, judge_problem.code, judge_problem.name, "+openEditorialSQL+" AS has_editorial", now, now).
		Where("judge_problem.id IN ?", ids).Where(visSQL, visArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := map[uint]attemptProblemInfo{}
	for _, r := range rows {
		out[r.ID] = r
	}
	return out, nil
}

// publicExams are the exams that can still be opened, by id.
func publicExams(attempts []models.ExamAttempt) (map[uint]models.Exam, error) {
	ids := make([]uint, len(attempts))
	for i, a := range attempts {
		ids[i] = a.ExamID
	}
	var exams []models.Exam
	if err := db.DB.Omit("note").Where("id IN ? AND is_public = ?", ids, true).Find(&exams).Error; err != nil {
		return nil, err
	}
	out := map[uint]models.Exam{}
	for _, e := range exams {
		out[e.ID] = e
	}
	return out, nil
}

func newAttemptExam(a models.ExamAttempt, exams map[uint]models.Exam) attemptExamOut {
	out := attemptExamOut{Name: a.ExamName}
	if e, ok := exams[a.ExamID]; ok {
		out.Slug, out.Name = &e.Slug, e.Name
	}
	return out
}

// MyExamAttempt - GET /api/me/exam-attempt, for the clock: the running attempt
// and what has been submitted, never how it went.
func MyExamAttempt(c *gin.Context) {
	now := time.Now()
	a := auth.CurrentAttempt(c)
	if a == nil {
		c.JSON(http.StatusOK, gin.H{"now": now, "attempt": nil})
		return
	}
	one := []models.ExamAttempt{*a}
	results, err := exam.Results(db.DB, a.UserID, one)
	var infos map[uint]attemptProblemInfo
	if err == nil {
		infos, err = attemptProblemInfos(c, *a)
	}
	var exams map[uint]models.Exam
	if err == nil {
		exams, err = publicExams(one)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	type problemOut struct {
		Code        string `json:"code"`
		Name        string `json:"name"`
		Submissions int    `json:"submissions"`
	}
	problems := []problemOut{}
	for _, r := range results[0].Problems {
		if p, ok := infos[r.ProblemID]; ok {
			problems = append(problems, problemOut{p.Code, p.Name, r.Submissions})
		}
	}
	c.JSON(http.StatusOK, gin.H{"now": now, "attempt": gin.H{
		"id": a.ID, "exam": newAttemptExam(*a, exams), "day": a.Day, "mode": a.Mode,
		"started_at": a.StartedAt, "ends_at": a.EndsAt, "problems": problems,
	}})
}

// ExamAttemptFinish - POST /api/me/exam-attempt/:id/finish
func ExamAttemptFinish(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	profileID, _ := auth.CurrentProfileID(c)
	mine := func() *gorm.DB {
		return db.DB.Model(&models.ExamAttempt{}).Where("id = ? AND user_id = ?", id, profileID)
	}
	var n int64
	err := mine().Count(&n).Error
	if err == nil && n > 0 {
		now := time.Now().Truncate(time.Microsecond)
		ended := mine().Where("ends_at > ?", now).UpdateColumn("ends_at", now)
		err = ended.Error
		if ended.RowsAffected > 0 {
			// Held results earn theirs once released (bridge.releaseAttempt).
			if err := achievement.Check(db.DB, profileID, achievement.EventExam{ProfileID: profileID}, true); err != nil {
				log.Printf("exam: achievements of profile %d: %v", profileID, err)
			}
		}
	}
	switch {
	case err != nil:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	case n == 0:
		c.JSON(http.StatusNotFound, apiUserError("attempt not found"))
	default:
		c.JSON(http.StatusOK, gin.H{"id": id})
	}
}

type attemptOut struct {
	ID         uint           `json:"id"`
	Exam       attemptExamOut `json:"exam"`
	Day        int            `json:"day"`
	Mode       string         `json:"mode"`
	Minutes    int            `json:"minutes"`
	OwnMinutes bool           `json:"own_minutes"`
	StartedAt  time.Time      `json:"started_at"`
	Seconds    int            `json:"seconds"`
	Score      *float64       `json:"score"`
	MaxScore   float64        `json:"max_score"`
	Pending    bool           `json:"pending"`
	Best       bool           `json:"best"`
}

func newAttemptOut(a models.ExamAttempt, r exam.Result, exams map[uint]models.Exam) attemptOut {
	out := attemptOut{ID: a.ID, Exam: newAttemptExam(a, exams), Day: a.Day, Mode: a.Mode, Minutes: a.Minutes, OwnMinutes: a.OwnMinutes,
		StartedAt: a.StartedAt, Seconds: int(exam.Length(a).Seconds()), MaxScore: r.MaxScore, Pending: r.Pending}
	if !r.Pending {
		out.Score = &r.Score
	}
	return out
}

func examProblems(examID uint) ([]models.ExamProblem, error) {
	var rows []models.ExamProblem
	err := db.DB.Where("exam_id = ?", examID).Order("position").Find(&rows).Error
	return rows, err
}

// MyExamAttempts - GET /api/me/exam-attempts. With ?exam=<slug>, also which
// attempts are the best, the total of the best of each day, and how they
// compare with the cutoffs.
func MyExamAttempts(c *gin.Context) {
	profileID, _ := auth.CurrentProfileID(c)
	page, pageSize := parsePagination(c)
	q := db.DB.Model(&models.ExamAttempt{}).Where("user_id = ? AND ends_at <= ?", profileID, time.Now())
	var one *models.Exam
	if slug := c.Query("exam"); slug != "" {
		c.Params = append(c.Params, gin.Param{Key: "slug", Value: slug})
		e, _, ok := visibleExam(c)
		if !ok {
			return
		}
		one = &e
		q = q.Where("exam_id = ?", e.ID)
	}
	fail := func(err error) { c.JSON(http.StatusInternalServerError, apiError(err.Error())) }
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		fail(err)
		return
	}
	list := q.Session(&gorm.Session{}).Order("started_at DESC, id DESC")
	if one == nil {
		list = list.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	var attempts []models.ExamAttempt
	err := list.Find(&attempts).Error
	if err == nil {
		err = exam.LoadAttemptProblems(db.DB, attempts)
	}
	var results []exam.Result
	if err == nil {
		results, err = exam.Results(db.DB, profileID, attempts)
	}
	var exams map[uint]models.Exam
	if err == nil {
		exams, err = publicExams(attempts)
	}
	if err != nil {
		fail(err)
		return
	}
	out := make([]attemptOut, len(attempts))
	days := []int{}
	for i, a := range attempts {
		out[i] = newAttemptOut(a, results[i], exams)
		days = append(days, a.Day)
	}
	type dayBest struct {
		Day      int     `json:"day"`
		Score    float64 `json:"score"`
		MaxScore float64 `json:"max_score"`
	}
	body := gin.H{"total": total, "comparison": nil}
	if one != nil {
		slices.Sort(days)
		bests := []dayBest{}
		for _, day := range slices.Compact(days) {
			if best := exam.Best(attempts, results, day); best >= 0 {
				out[best].Best = true
				bests = append(bests, dayBest{day, results[best].Score, results[best].MaxScore})
			}
		}
		body["best"] = bests
		problems, err := examProblems(one.ID)
		if err != nil {
			fail(err)
			return
		}
		if cmp := exam.Compare(*one, problems, attempts, results); cmp != nil {
			body["comparison"] = cmp
		}
		from := min(min(page-1, len(out))*pageSize, len(out)) // no overflow for a huge page
		out = out[from:min(from+pageSize, len(out))]
	}
	body["data"] = out
	c.JSON(http.StatusOK, body)
}

type attemptProblemOut struct {
	Code         *string  `json:"code"` // null when the viewer may not see the problem now
	Name         *string  `json:"name"`
	MaxScore     float64  `json:"max_score"`
	Score        *float64 `json:"score"`
	Pending      bool     `json:"pending"`
	Submissions  int      `json:"submissions"`
	SubmissionID *uint    `json:"submission_id"`
	// Everything submitted in the attempt, oldest first, compile errors too.
	SubmissionIDs []uint `json:"submission_ids"`
	Seconds       *int   `json:"seconds"`
	SolvedBefore  bool   `json:"solved_before"`
	HasEditorial  bool   `json:"has_editorial"`
}

// ExamAttemptDetail - GET /api/exam-attempt/:id, for the student and for
// view_all_submission holders.
func ExamAttemptDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	fail := func(err error) { c.JSON(http.StatusInternalServerError, apiError(err.Error())) }
	profileID, _ := auth.CurrentProfileID(c)
	q := db.DB.Where("id = ?", id)
	if !auth.HasPerm(c, "judge.view_all_submission") {
		q = q.Where("user_id = ?", profileID)
	}
	var found []models.ExamAttempt
	if err := q.Limit(1).Find(&found).Error; err != nil {
		fail(err)
		return
	}
	if len(found) == 0 {
		c.JSON(http.StatusNotFound, apiUserError("attempt not found"))
		return
	}
	err := exam.LoadAttemptProblems(db.DB, found)
	a := found[0]
	now := time.Now()
	running := now.Before(a.EndsAt)
	var results []exam.Result
	if err == nil {
		results, err = exam.Results(db.DB, a.UserID, found)
	}
	var infos map[uint]attemptProblemInfo
	if err == nil {
		infos, err = attemptProblemInfos(c, a)
	}
	var exams map[uint]models.Exam
	if err == nil {
		exams, err = publicExams(found)
	}
	var solvedBefore []uint
	if err == nil {
		ids := make([]uint, len(a.Problems))
		for i, p := range a.Problems {
			ids[i] = p.ProblemID
		}
		err = db.DB.Model(&models.Submission{}).Where(solvedSubmissionSQL, a.UserID).Where("date < ? AND problem_id IN ?", a.StartedAt, ids).
			Distinct().Pluck("problem_id", &solvedBefore).Error
	}
	var comparison *exam.Comparison
	if e, ok := exams[a.ExamID]; ok && err == nil && !running {
		var problems []models.ExamProblem
		if problems, err = examProblems(e.ID); err == nil {
			comparison, err = attemptComparison(e, problems, found, results)
		}
	}
	var standing *exam.Standing
	if err == nil && !running && !results[0].Pending {
		standing, err = attemptStanding(a, results[0])
	}
	if err != nil {
		fail(err)
		return
	}
	problems := make([]attemptProblemOut, len(results[0].Problems))
	for i, r := range results[0].Problems {
		p := attemptProblemOut{MaxScore: r.MaxScore, Pending: r.Pending, Submissions: r.Submissions, SubmissionIDs: append([]uint{}, r.SubmissionIDs...),
			SolvedBefore: slices.Contains(solvedBefore, r.ProblemID)}
		if info, ok := infos[r.ProblemID]; ok {
			p.Code, p.Name = &info.Code, &info.Name
			p.HasEditorial = info.HasEditorial && !auth.ProblemClosed(c, r.ProblemID)
		}
		if !r.Pending {
			p.Score = &r.Score
		}
		if r.SubmissionID != 0 {
			seconds := int(r.At.Sub(a.StartedAt).Seconds())
			p.SubmissionID, p.Seconds = &r.SubmissionID, &seconds
		}
		problems[i] = p
	}
	c.JSON(http.StatusOK, struct {
		attemptOut
		Now        time.Time           `json:"now"`
		EndsAt     time.Time           `json:"ends_at"`
		Running    bool                `json:"running"`
		Comparison *exam.Comparison    `json:"comparison"`
		Standing   *exam.Standing      `json:"standing"`
		Problems   []attemptProblemOut `json:"problems"`
	}{newAttemptOut(a, results[0], exams), now, a.EndsAt, running, comparison, standing, problems})
}

// attemptStanding compares the attempt with everyone's at the same exam and day,
// in either mode. Their scores are read again at most once a minute.
func attemptStanding(a models.ExamAttempt, r exam.Result) (*exam.Standing, error) {
	body, err := cache.Shared("exam-shares", fmt.Sprintf("%d:%d", a.ExamID, a.Day), time.Minute, func() ([]byte, error) {
		shares, err := exam.Shares(db.DB, a.ExamID, a.Day, time.Now())
		if err != nil {
			return nil, err
		}
		return json.Marshal(shares)
	})
	var shares []exam.AttemptShare
	if err == nil {
		err = json.Unmarshal(body, &shares)
	}
	return exam.Stand(a.ID, r, shares), err
}

// attemptComparison is about this attempt; for an exam of several days, about
// the student's best attempt of each day.
func attemptComparison(e models.Exam, problems []models.ExamProblem, one []models.ExamAttempt, results []exam.Result) (*exam.Comparison, error) {
	if one[0].Day == 0 || len(e.Cutoffs) == 0 {
		return exam.Compare(e, problems, one, results), nil
	}
	var all []models.ExamAttempt
	err := db.DB.Where("user_id = ? AND exam_id = ? AND ends_at <= ?", one[0].UserID, e.ID, time.Now()).Find(&all).Error
	if err == nil {
		err = exam.LoadAttemptProblems(db.DB, all)
	}
	if err == nil {
		results, err = exam.Results(db.DB, one[0].UserID, all)
	}
	if err != nil {
		return nil, err
	}
	return exam.Compare(e, problems, all, results), nil
}
