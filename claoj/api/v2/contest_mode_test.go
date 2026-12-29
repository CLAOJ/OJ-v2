package v2

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/api/v2/contest"
	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// modeContest adds a contest that runs now, or ended yesterday, with a1 and a2.
func (fx examFixture) modeContest(t *testing.T, key string, ended bool, rated bool, mode models.ContestMode) models.Contest {
	t.Helper()
	ct := models.Contest{Key: key, Name: "Contest " + key, IsVisible: true, IsRated: rated, FormatName: "default", ScoreboardVisibility: "V",
		StartTime: time.Now().Add(-time.Hour), EndTime: time.Now().Add(time.Hour)}
	if ended {
		ct.StartTime, ct.EndTime = ct.StartTime.Add(-24*time.Hour), ct.EndTime.Add(-24*time.Hour)
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&ct).Error)
	for i, code := range []string{"a1", "a2"} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ContestID: ct.ID, ProblemID: fx.problems[code].ID, Points: 100, Order: uint(i)}).Error)
	}
	mode.ContestID = ct.ID
	if mode.Counted == "" {
		mode.Counted = models.CountedBest
	}
	require.NoError(t, db.DB.Create(&mode).Error)
	return ct
}

func (fx examFixture) join(t *testing.T, as, key string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return fx.call(t, as, http.MethodPost, "/contest/:key/join", "/contest/"+key+"/join", body, ContestJoin)
}

func (fx examFixture) leave(t *testing.T, as, key string) int {
	t.Helper()
	return fx.call(t, as, http.MethodPost, "/contest/:key/leave", "/contest/"+key+"/leave", nil, ContestLeave).Code
}

type activeBody struct {
	Contest *struct {
		Key                         string
		Virtual, Spectating, Strict bool
		EndsAt                      time.Time `json:"ends_at"`
		Problems                    []string
	}
}

func (fx examFixture) active(t *testing.T, as string) activeBody {
	t.Helper()
	w := fx.call(t, as, http.MethodGet, "/me/contest", "/me/contest", nil, MyContest)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	return decode[activeBody](t, w)
}

type conflictBody struct {
	Code    string
	Contest struct{ Key, Name string }
	Exam    struct{ Name string }
}

func entries(t *testing.T, contestID uint) (n int64) {
	t.Helper()
	require.NoError(t, db.DB.Model(&models.ContestParticipation{}).Where("contest_id = ?", contestID).Count(&n).Error)
	return n
}

// joinTables are what the join gates read besides the fixture's tables.
func joinTables(t *testing.T) {
	t.Helper()
	for table, column := range map[string]string{"banned_users": "profile_id", "join_organizations": "organization_id", "private_contestants": "profile_id", "organizations": "organization_id"} {
		if !db.DB.Migrator().HasTable("judge_contest_" + table) {
			require.NoError(t, db.DB.Exec("CREATE TABLE judge_contest_"+table+" (contest_id INT, "+column+" INT)").Error)
		}
	}
}

func TestOnlyOneContestOrExam(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	one, two := fx.modeContest(t, "one", false, false, models.ContestMode{}), fx.modeContest(t, "two", false, false, models.ContestMode{})
	old := fx.modeContest(t, "old", true, false, models.ContestMode{})
	require.Nil(t, fx.active(t, "student").Contest)

	require.Equal(t, http.StatusOK, fx.join(t, "student", "one", nil).Code)
	got := fx.active(t, "student").Contest
	require.Equal(t, "one", got.Key)
	require.Equal(t, []string{"a1", "a2"}, got.Problems)
	require.False(t, got.Strict)
	require.Equal(t, http.StatusOK, fx.join(t, "student", "one", nil).Code, "again")
	require.EqualValues(t, 1, entries(t, one.ID))

	for key, id := range map[string]uint{"two": two.ID, "old": old.ID} {
		w := fx.join(t, "student", key, nil)
		require.Equal(t, http.StatusConflict, w.Code, key)
		conflict := decode[conflictBody](t, w)
		require.Equal(t, "contest_running", conflict.Code)
		require.Equal(t, "one", conflict.Contest.Key)
		require.Zero(t, entries(t, id), "a refused join leaves nothing behind")
	}
	w := fx.start(t, "student", "tn", gin.H{"mode": "exam", "minutes": 60})
	require.Equal(t, http.StatusConflict, w.Code)
	require.Equal(t, "Contest one", decode[conflictBody](t, w).Contest.Name)

	require.Equal(t, http.StatusOK, fx.leave(t, "student", "one"))
	require.Equal(t, http.StatusOK, fx.join(t, "student", "one", nil).Code, "not strict, so they may come back")
	require.Equal(t, http.StatusOK, fx.leave(t, "student", "one"))

	id := fx.started(t, "student", "tn", gin.H{"mode": "exam", "minutes": 60})
	w = fx.join(t, "student", "two", nil)
	require.Equal(t, http.StatusConflict, w.Code)
	conflict := decode[conflictBody](t, w)
	require.Equal(t, "attempt_running", conflict.Code)
	require.Equal(t, "HSG9 Tây Ninh 2025", conflict.Exam.Name)
	require.Zero(t, entries(t, two.ID))
	fx.finish(t, "student", id)

	// A virtual run ends when they leave it; the next one is new.
	require.Equal(t, http.StatusOK, fx.join(t, "student", "old", nil).Code)
	require.True(t, fx.active(t, "student").Contest.Virtual)
	require.Equal(t, http.StatusOK, fx.join(t, "student", "old", nil).Code)
	require.EqualValues(t, 1, entries(t, old.ID))
	require.Equal(t, http.StatusOK, fx.leave(t, "student", "old"))
	var state models.ContestParticipationState
	require.NoError(t, db.DB.First(&state).Error)
	require.NotNil(t, state.LeftAt)
	require.Equal(t, http.StatusOK, fx.join(t, "student", "old", nil).Code)
	require.EqualValues(t, 2, entries(t, old.ID))
}

func TestStrictContests(t *testing.T) {
	for name, c := range map[string]struct{ rated, strict bool }{"rated": {true, false}, "strict": {false, true}} {
		fx := setupExamDB(t)
		joinTables(t)
		fx.modeContest(t, "c", false, c.rated, models.ContestMode{Strict: c.strict})
		require.Equal(t, http.StatusOK, fx.join(t, "student", "c", nil).Code)
		require.True(t, fx.active(t, "student").Contest.Strict, name)
		require.Equal(t, http.StatusOK, fx.leave(t, "student", "c"))
		require.Nil(t, fx.active(t, "student").Contest)
		w := fx.join(t, "student", "c", nil)
		require.Equal(t, http.StatusForbidden, w.Code)
		require.Equal(t, "contest_left", decode[conflictBody](t, w).Code)
		require.Equal(t, http.StatusOK, fx.join(t, "member", "c", nil).Code, "only the one who left")
		// The end opens it again, as a virtual run.
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("`key` = ?", "c").Update("end_time", time.Now().Add(-time.Second)).Error)
		require.Equal(t, http.StatusOK, fx.join(t, "student", "c", nil).Code)
		require.True(t, fx.active(t, "student").Contest.Virtual)
	}
}

func TestStrictVirtualRuns(t *testing.T) {
	for _, c := range []struct{ rated, strict, ask, want bool }{
		{true, false, false, false}, {true, false, true, true}, {true, true, false, false}, {false, true, false, false}, {false, true, true, true}, {false, false, true, false},
	} {
		fx := setupExamDB(t)
		joinTables(t)
		ct := fx.modeContest(t, "c", true, c.rated, models.ContestMode{Strict: c.strict})
		require.Equal(t, http.StatusOK, fx.join(t, "student", "c", gin.H{"strict": c.ask}).Code)
		require.Equal(t, c.want, fx.active(t, "student").Contest.Strict, "%+v", c)
		// Decided at the start of the run.
		require.NoError(t, db.DB.Model(&models.ContestMode{}).Where("contest_id = ?", ct.ID).Update("strict", !c.strict).Error)
		require.Equal(t, c.want, fx.active(t, "student").Contest.Strict, "%+v", c)
	}
}

// What a strict contest closes: the same as a mock exam, for its problems only.
func TestStrictContestClosesHelp(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	fx.modeContest(t, "loose", false, false, models.ContestMode{})
	fx.modeContest(t, "strict", false, false, models.ContestMode{Strict: true})
	hint := func(code string) bool {
		page := "p:" + code
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Comment{AuthorID: fx.profiles["member"].ID, Page: page, Body: "hint", Time: time.Now()}).Error)
		return len(decode[struct{ Data []any }](t, fx.call(t, "student", http.MethodGet, "/comments", "/comments?page="+page, nil, CommentList)).Data) > 0
	}
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("1 = 1").Update("is_active", true).Error)
	closed := func(code string) (out bool) {
		fx.call(t, "student", http.MethodGet, "/x", "/x", nil, func(c *gin.Context) { out = auth.ProblemClosed(c, fx.problems[code].ID) })
		return out
	}
	require.True(t, hint("a1"))
	fx.join(t, "student", "loose", nil)
	require.False(t, closed("a1"))
	fx.leave(t, "student", "loose")
	fx.join(t, "student", "strict", nil)
	require.True(t, closed("a1"))
	require.False(t, closed("a5"))
	require.False(t, hint("a1"))
	require.True(t, hint("a5"))
	fx.leave(t, "student", "strict")
	require.False(t, closed("a1"))
}

func TestContestDetailMode(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	require.NoError(t, db.DB.AutoMigrate(&models.ContestRegistration{}, &models.ContestTag{}, &models.ContestAnnouncement{}))
	ct := fx.modeContest(t, "c", false, true, models.ContestMode{DelayedResults: true, Counted: "last"})
	type body struct {
		Strict, Left bool
		StrictRun    bool `json:"strict_run"`
		Delayed      bool `json:"delayed_results"`
		Counted      *string
		ResultsAt    *time.Time `json:"results_at"`
	}
	detail := func() body {
		w := fx.call(t, "student", http.MethodGet, "/contest/:key", "/contest/c", nil, contest.ContestDetail)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		return decode[body](t, w)
	}
	got := detail()
	require.True(t, got.Strict)
	require.False(t, got.StrictRun)
	require.True(t, got.Delayed)
	require.Equal(t, "last", *got.Counted)
	require.WithinDuration(t, ct.EndTime, *got.ResultsAt, time.Second)
	fx.join(t, "student", "c", nil)
	require.True(t, detail().StrictRun)
	inList := func() string {
		return fx.call(t, "student", http.MethodGet, "/contests", "/contests", nil, contest.ContestList).Body.String()
	}
	require.Contains(t, inList(), `"left":false`)
	fx.leave(t, "student", "c")
	require.True(t, detail().Left)
	require.Contains(t, inList(), `"left":true`)

	w := fx.call(t, "", http.MethodGet, "/contests", "/contests", nil, contest.ContestList)
	require.Contains(t, w.Body.String(), `"strict":true,"delayed_results":true,"counted":"last"`)
	require.NoError(t, db.DB.Model(&ct).Update("end_time", time.Now().Add(-time.Second)).Error)
	got = detail()
	require.False(t, got.Left)
	require.Nil(t, got.ResultsAt)
}

// Which submissions wait, and for whom.
func TestContestHold(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	ct := fx.modeContest(t, "c", false, false, models.ContestMode{DelayedResults: true, Counted: "last"})
	old := fx.modeContest(t, "old", true, false, models.ContestMode{DelayedResults: true, Counted: "last"})
	require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_testers (contest_id, profile_id) VALUES (?, ?)", ct.ID, fx.profiles["tester"].ID).Error)
	holds := func(as, code string) (id uint) {
		fx.call(t, as, http.MethodPost, "/x", "/x", nil, func(c *gin.Context) {
			var err error
			id, err = contestHold(c, fx.problems[code].ID, time.Now())
			require.NoError(t, err)
		})
		return id
	}
	partOf := func(as string, contestID uint) uint {
		var p models.ContestParticipation
		require.NoError(t, db.DB.Where("contest_id = ? AND user_id = ?", contestID, fx.profiles[as].ID).Order("id DESC").First(&p).Error)
		return p.ID
	}
	require.Zero(t, holds("student", "a1"), "not in it")
	for _, as := range []string{"student", "tester"} {
		require.Equal(t, http.StatusOK, fx.join(t, as, "c", nil).Code)
	}
	require.Equal(t, partOf("student", ct.ID), holds("student", "a1"))
	require.Zero(t, holds("student", "a5"), "not in the contest")
	require.Zero(t, holds("tester", "a1"), "testers see results at once")
	fx.leave(t, "student", "c")
	require.Equal(t, partOf("student", ct.ID), holds("student", "a1"), "leaving does not open results")
	require.Zero(t, holds("member", "a1"))

	require.Equal(t, http.StatusOK, fx.join(t, "member", "old", nil).Code)
	require.Equal(t, partOf("member", old.ID), holds("member", "a1"))
	fx.leave(t, "member", "old")
	require.Zero(t, holds("member", "a1"), "the run is over")
}

// A held submission looks the same whatever its result, for the scoreboard too.
func TestDelayedResultsAreAlike(t *testing.T) {
	answers := func(result string, points float64) (out []string) {
		fx := setupExamDB(t)
		joinTables(t)
		require.NoError(t, db.DB.AutoMigrate(&models.ContestRegistration{}, &models.Rating{}, &models.ProfileAvatar{}))
		ct := fx.modeContest(t, "c", false, false, models.ContestMode{DelayedResults: true, Counted: "last"})
		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		require.NoError(t, db.DB.Model(&ct).Updates(map[string]any{"start_time": at, "end_time": at.AddDate(90, 0, 0)}).Error)
		language := models.Language{Key: "CPP17", Name: "C++17"}
		require.NoError(t, db.DB.Create(&language).Error)
		require.Equal(t, http.StatusOK, fx.join(t, "student", "c", nil).Code)
		var part models.ContestParticipation
		require.NoError(t, db.DB.First(&part).Error)
		require.NoError(t, db.DB.Model(&part).Update("start", at).Error)
		var cp models.ContestProblem
		require.NoError(t, db.DB.Where("contest_id = ?", ct.ID).First(&cp).Error)
		sub := models.Submission{UserID: fx.profiles["student"].ID, ProblemID: cp.ProblemID, LanguageID: language.ID, Date: at, Status: models.StatusSubmitted, ContestObjectID: &ct.ID}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)
		require.NoError(t, db.DB.Create(&models.SubmissionTestCase{SubmissionID: sub.ID, Case: 1, Status: result, Points: &points}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: sub.ID, ProblemID: cp.ID, ParticipationID: part.ID}).Error)
		require.NoError(t, db.DB.Create(&models.ExamHeldSubmission{SubmissionID: sub.ID, ParticipationID: part.ID, Judged: true}).Error)
		for _, as := range []string{"student", "member", "staff", "admin", ""} {
			for _, r := range []struct {
				route, target string
				h             gin.HandlerFunc
			}{
				{"/submission/:id", fmt.Sprint("/submission/", sub.ID), SubmissionDetail},
				{"/submissions", "/submissions?problem=a1", SubmissionList},
				{"/contest/:key/ranking", "/contest/c/ranking", ContestRanking},
				{"/admin/submission/:id", fmt.Sprint("/admin/submission/", sub.ID), AdminSubmissionDetail},
			} {
				w := fx.call(t, as, http.MethodGet, r.route, r.target, nil, r.h)
				out = append(out, fmt.Sprintf("%s as %q: %d %s", r.target, as, w.Code, w.Body.String()))
			}
		}
		require.Contains(t, out[0], `"held_for":"contest"`)
		require.Contains(t, out[2], `"results_hidden":true`)
		require.Contains(t, out[2], `"submitted":true`)

		// Over, but the result is not out: the scoreboard says so and nobody can rate it.
		require.NoError(t, db.DB.Model(&ct).Updates(map[string]any{"is_rated": true, "end_time": at.Add(time.Hour)}).Error)
		w := fx.call(t, "", http.MethodGet, "/contest/:key/ranking", "/contest/c/ranking", nil, ContestRanking)
		require.Contains(t, w.Body.String(), `"results_pending":true`)
		w = fx.call(t, "admin", http.MethodPost, "/contest/:key/rate", "/contest/c/rate", nil, AdminContestRate)
		require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
		return out
	}
	right, wrong := answers("AC", 10), answers("WA", 0)
	require.Equal(t, right, wrong)
}

// Two requests at once must not put someone in two contests, or in a contest
// and an exam. The lock needs a real server.
func TestOnlyOneContestOrExamAtOnce(t *testing.T) {
	if os.Getenv("EXAM_TEST_DSN") == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	fx := setupExamDB(t)
	joinTables(t)
	one, two := fx.modeContest(t, "one", false, false, models.ContestMode{}), fx.modeContest(t, "two", false, false, models.ContestMode{})
	for round := range 15 {
		require.NoError(t, db.DB.Exec("DELETE FROM judge_contestparticipation").Error)
		require.NoError(t, db.DB.Exec("DELETE FROM exam_attempt").Error)
		require.NoError(t, db.DB.Exec("UPDATE judge_profile SET current_contest_id = NULL").Error)
		codes := make([]int, 3)
		var wg sync.WaitGroup
		for i, do := range []func() int{
			func() int { return fx.join(t, "student", "one", nil).Code },
			func() int { return fx.join(t, "student", "two", nil).Code },
			func() int { return fx.start(t, "student", "tn", gin.H{"mode": "practice", "minutes": 60}).Code },
		} {
			wg.Add(1)
			go func() { defer wg.Done(); codes[i] = do() }()
		}
		wg.Wait()
		ok, refused := 0, 0
		for _, code := range codes {
			switch code {
			case http.StatusOK, http.StatusCreated:
				ok++
			case http.StatusConflict:
				refused++
			}
		}
		require.Equal(t, []int{1, 2}, []int{ok, refused}, "round %d: %v", round, codes)
		var attempts int64
		require.NoError(t, db.DB.Model(&models.ExamAttempt{}).Count(&attempts).Error)
		require.EqualValues(t, 1, entries(t, one.ID)+entries(t, two.ID)+attempts)
	}
}

func TestUnlistedContests(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	fx.modeContest(t, "open", false, false, models.ContestMode{})
	secret := fx.modeContest(t, "secret", false, false, models.ContestMode{Unlisted: true})
	require.NoError(t, db.DB.Model(&secret).Update("access_code", "pw").Error)

	type item struct {
		Key           string
		HasAccessCode bool `json:"has_access_code"`
		IsPrivate     bool `json:"is_private"`
		Unlisted      bool
	}
	list := func(as, query string) (keys string, items []item) {
		w := fx.call(t, as, http.MethodGet, "/contests", "/contests"+query, nil, contest.ContestList)
		body := decode[struct {
			Results []item
			Total   int
		}](t, w)
		require.Len(t, body.Results, body.Total)
		for _, i := range body.Results {
			keys += i.Key + " "
		}
		return keys, body.Results
	}
	in := func(as string) []bool {
		month := time.Now().Local().Format("?year=2006&month=1")
		calendar := fx.call(t, as, http.MethodGet, "/contests/calendar", "/contests/calendar"+month, nil, ContestCalendar)
		require.Equal(t, http.StatusOK, calendar.Code)
		keys, _ := list(as, "")
		return []bool{strings.Contains(keys, "secret"), strings.Contains(calendar.Body.String(), "secret")}
	}
	for _, as := range []string{"", "student"} {
		require.Equal(t, []bool{false, false}, in(as), as)
		require.Equal(t, http.StatusOK, fx.call(t, as, http.MethodGet, "/contest/:key", "/contest/secret", nil, contest.ContestDetail).Code, "its address works")
	}
	require.NotContains(t, fx.call(t, "", http.MethodGet, "/s.xml", "/s.xml", nil, SitemapContests).Body.String(), "secret")

	require.Equal(t, http.StatusForbidden, fx.join(t, "student", "secret", nil).Code)
	require.Equal(t, []bool{false, false}, in("student"), "a refused join shows nothing")
	require.Equal(t, http.StatusOK, fx.join(t, "student", "secret", gin.H{"access_code": "pw"}).Code)
	require.Equal(t, []bool{true, true}, in("student"))
	require.Equal(t, []bool{false, false}, in(""))
	_, items := list("student", "?search=secret")
	require.Equal(t, []item{{"secret", true, false, true}}, items)

	// Without the restricted ones.
	private := fx.modeContest(t, "private", false, false, models.ContestMode{})
	require.NoError(t, db.DB.Model(&private).Update("is_private", true).Error)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_contest_private_contestants (contest_id, profile_id) VALUES (?, ?)", private.ID, fx.profiles["student"].ID).Error)
	keys, _ := list("student", "")
	require.Contains(t, keys, "private")
	keys, _ = list("student", "?restricted=0")
	require.Equal(t, "open ", keys)
}

func TestUnlistedContestOfRegistered(t *testing.T) {
	fx := setupExamDB(t)
	joinTables(t)
	ct := fx.modeContest(t, "secret", false, false, models.ContestMode{Unlisted: true})
	require.NoError(t, db.DB.Create(&models.ContestRegistration{ContestID: ct.ID, ProfileID: fx.profiles["student"].ID}).Error)
	require.Contains(t, fx.call(t, "student", http.MethodGet, "/contests", "/contests", nil, contest.ContestList).Body.String(), "secret")
}
