package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// statusFixture is setupAdminTickets with the achievement catalogue, so the
// bug_hunter row Check looks for exists.
func statusFixture(t *testing.T) ticketFixture {
	t.Helper()
	f := setupAdminTickets(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Achievement{}, &models.UserAchievement{}))
	require.NoError(t, achievement.Seed(db.DB))
	return f
}

// setStatus posts {"status": s} with a superuser access on the context, so the
// permission gate is passed and the response shape can be asserted.
func setStatus(t *testing.T, userID, ticketID uint, status string) *httptest.ResponseRecorder {
	t.Helper()
	r := superRouter(userID, http.MethodPost, "/admin/ticket/:id/status", AdminTicketSetStatus)
	return doRequest(r, http.MethodPost, "/admin/ticket/"+strconv.Itoa(int(ticketID))+"/status",
		`{"status":`+strconv.Quote(status)+`}`)
}

// body decodes a response body into a plain map, so a test can pin the exact
// set of keys and values the endpoint sends (an unknown field would show up as
// an extra key).
func body(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var got map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got), w.Body.String())
	return got
}

func (f ticketFixture) creatorPoints(t *testing.T) int {
	t.Helper()
	var p models.Profile
	require.NoError(t, db.DB.First(&p, f.creator.ID).Error)
	return p.ContributionPoints
}

func (f ticketFixture) loadTicket(t *testing.T, id uint) models.Ticket {
	t.Helper()
	var tk models.Ticket
	require.NoError(t, db.DB.First(&tk, id).Error)
	return tk
}

func (f ticketFixture) bugHunterRow(t *testing.T) (models.UserAchievement, bool) {
	t.Helper()
	var a models.Achievement
	require.NoError(t, db.DB.Where("`key` = ?", achievement.BugHunterKey).First(&a).Error)
	var ua models.UserAchievement
	require.NoError(t, db.DB.Where("user_id = ? AND achievement_id = ?", f.creator.ID, a.ID).
		Limit(1).Find(&ua).Error)
	return ua, ua.ID != 0
}

// "resolved" = closed + contributive, and a contributive ticket is worth
// CLAOJ_CP_TICKET to its creator - once, however often it is resolved.
func TestTicketStatus_ResolveAwardsPointsOnce(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)
	require.Equal(t, 0, f.creatorPoints(t))

	w := setStatus(t, f.root.ID, tk.ID, "resolved")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, map[string]any{
		"message":         "ticket status updated",
		"status":          "resolved",
		"is_open":         false,
		"is_contributive": true,
	}, body(t, w))
	got := f.loadTicket(t, tk.ID)
	require.False(t, got.IsOpen)
	require.True(t, got.IsContributive)
	require.Equal(t, 10, f.creatorPoints(t))

	w = setStatus(t, f.root.ID, tk.ID, "resolved")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "resolved", body(t, w)["status"])
	require.Equal(t, 10, f.creatorPoints(t), "resolving twice pays once")
}

// Reopening a resolved ticket drops the contributive flag and takes the points
// back.
func TestTicketStatus_ReopenTakesPointsBack(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)

	require.Equal(t, http.StatusOK, setStatus(t, f.root.ID, tk.ID, "resolved").Code)
	require.Equal(t, 10, f.creatorPoints(t))

	w := setStatus(t, f.root.ID, tk.ID, "open")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, map[string]any{
		"message":         "ticket status updated",
		"status":          "open",
		"is_open":         true,
		"is_contributive": false,
	}, body(t, w))
	got := f.loadTicket(t, tk.ID)
	require.True(t, got.IsOpen)
	require.False(t, got.IsContributive)
	require.Equal(t, 0, f.creatorPoints(t))
}

// "closed" is a plain close: it keeps is_open=false but drops the contributive
// flag, and the points the resolve handed out go back.
func TestTicketStatus_ClosedUnmarksContributive(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)
	start := f.creatorPoints(t)

	require.Equal(t, http.StatusOK, setStatus(t, f.root.ID, tk.ID, "resolved").Code)
	require.Equal(t, 10, f.creatorPoints(t))

	w := setStatus(t, f.root.ID, tk.ID, "closed")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, map[string]any{
		"message":         "ticket status updated",
		"status":          "closed",
		"is_open":         false,
		"is_contributive": false,
	}, body(t, w))

	got := f.loadTicket(t, tk.ID)
	require.False(t, got.IsOpen)
	require.False(t, got.IsContributive, "closing does not leave the bug bounty on")
	require.Equal(t, start, f.creatorPoints(t), "closing takes the points back")
}

// An unknown status is a 400 and changes nothing.
func TestTicketStatus_InvalidStatus400(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)

	w := setStatus(t, f.root.ID, tk.ID, "fixed")
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	require.Equal(t, map[string]any{"error": "invalid status"}, body(t, w))
	got := f.loadTicket(t, tk.ID)
	require.True(t, got.IsOpen)
	require.False(t, got.IsContributive)
	require.Equal(t, 0, f.creatorPoints(t))
}

// v1 TicketStatusChange: the creator cannot resolve their own ticket - that
// would be a self-awarded bug bounty.
func TestTicketStatus_CreatorCannotResolveOwn(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)

	r := authedRouter(f.creator.UserID, http.MethodPost, "/admin/ticket/:id/status", AdminTicketSetStatus)
	w := doRequest(r, http.MethodPost, "/admin/ticket/"+strconv.Itoa(int(tk.ID))+"/status", `{"status":"resolved"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, map[string]any{"error": "you cannot vote your own ticket"}, body(t, w))

	got := f.loadTicket(t, tk.ID)
	require.True(t, got.IsOpen)
	require.False(t, got.IsContributive)
	require.Equal(t, 0, f.creatorPoints(t))
}

// Resolving is the bug_hunter event: the creator gets the badge row.
func TestTicketStatus_ResolveGrantsBugHunter(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)

	_, had := f.bugHunterRow(t)
	require.False(t, had, "no badge before the ticket is resolved")

	w := setStatus(t, f.root.ID, tk.ID, "resolved")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, true, body(t, w)["is_contributive"])
	ua, has := f.bugHunterRow(t)
	require.True(t, has, "resolving must unlock bug_hunter")
	require.Greater(t, ua.Level, 0)
}

// The old toggle path goes through the same helper, so closing an
// already-contributive ticket also awards the badge.
func TestTicketToggle_ClosingContributiveChecksBadge(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)
	require.NoError(t, db.DB.Model(&models.Ticket{}).Where("id = ?", tk.ID).
		Update("is_contributive", true).Error)
	require.NoError(t, db.DB.Model(&models.Ticket{}).Where("id = ?", tk.ID).
		Update("is_open", true).Error)
	tk = f.loadTicket(t, tk.ID)
	require.True(t, tk.IsOpen)
	require.True(t, tk.IsContributive)

	r := authedRouter(f.root.ID, http.MethodPost, "/admin/ticket/:id/toggle", AdminTicketToggleOpen)
	w := doRequest(r, http.MethodPost, "/admin/ticket/"+strconv.Itoa(int(tk.ID))+"/toggle", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	// The refactored toggle must keep the response the UI already reads.
	require.Equal(t, map[string]any{
		"message": "ticket status updated",
		"is_open": false,
	}, body(t, w))

	got := f.loadTicket(t, tk.ID)
	require.False(t, got.IsOpen, "toggle closes the ticket")
	require.True(t, got.IsContributive, "toggle leaves the flag alone")
	_, has := f.bugHunterRow(t)
	require.True(t, has, "a closed contributive ticket is a bug")
}

// Both legacy endpoints keep their exact previous response bodies, so routing
// them through applyTicketState changed no client-visible shape.
func TestTicketStatus_LegacyEndpointsKeepShapes(t *testing.T) {
	f := statusFixture(t)
	p := f.problem(t, "p1", "Two Sum")
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)
	route := "/admin/ticket/:id"
	target := "/admin/ticket/" + strconv.Itoa(int(tk.ID))

	toggle := doRequest(authedRouter(f.root.ID, http.MethodPost, route+"/toggle", AdminTicketToggleOpen),
		http.MethodPost, target+"/toggle", "")
	require.Equal(t, http.StatusOK, toggle.Code, toggle.Body.String())
	require.Equal(t, map[string]any{
		"message": "ticket status updated",
		"is_open": false,
	}, body(t, toggle), "toggle body")

	set := func(on bool) *httptest.ResponseRecorder {
		r := superRouter(f.root.ID, http.MethodPost, route+"/set-contributive", AdminTicketSetContributive)
		flag := "false"
		if on {
			flag = "true"
		}
		return doRequest(r, http.MethodPost, target+"/set-contributive", `{"is_contributive":`+flag+`}`)
	}

	spec := set(true)
	require.Equal(t, http.StatusOK, spec.Code, spec.Body.String())
	require.Equal(t, map[string]any{
		"message":         "ticket contributive status updated",
		"is_contributive": true,
	}, body(t, spec), "set-contributive body")

	spec = set(false)
	require.Equal(t, http.StatusOK, spec.Code, spec.Body.String())
	require.Equal(t, map[string]any{
		"message":         "ticket contributive status updated",
		"is_contributive": false,
	}, body(t, spec), "set-contributive unmark body")
}
// A vote after the ticket was marked must not change what the ticket is worth.
func TestTicketPoints_SurviveACommentVote(t *testing.T) {
	f := statusFixture(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Comment{}, &models.CommentVote{}, &models.BlogPost{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}, &models.MiscConfig{}))
	p := f.problem(t, "p1", "Two Sum")
	require.NoError(t, db.DB.Model(&p).Update("is_public", true).Error)
	tk := f.ticket(t, "crash", f.problemCT.ID, p.ID)
	comment := models.Comment{AuthorID: f.creator.ID, Page: "p:p1", Body: "hi", Time: time.Now()}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&comment).Error)

	require.Equal(t, http.StatusOK, setStatus(t, f.root.ID, tk.ID, "resolved").Code)
	require.Equal(t, 10, f.creatorPoints(t))

	r := authedRouter(f.plainProfile.UserID, http.MethodPost, "/comment/:id/vote", CommentVote)
	w := doRequest(r, http.MethodPost, "/comment/"+strconv.Itoa(int(comment.ID))+"/vote", `{"score":1}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, 11, f.creatorPoints(t))

	require.Equal(t, http.StatusOK, setStatus(t, f.root.ID, tk.ID, "closed").Code)
	require.Equal(t, 1, f.creatorPoints(t))
}
