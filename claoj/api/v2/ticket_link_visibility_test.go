package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/stretchr/testify/require"
)

// A raw content_type_id/object_id pair must not attach an object the creator
// cannot view, and the detail must not reveal one (audit finding
// ticket.go:resolveTicketLinkedItem/no-visibility-check).
func TestTicketCreate_RawLinkToHiddenProblemRejected(t *testing.T) {
	f := setupAdminTickets(t)
	p := f.problem(t, "secret", "Unreleased") // not public
	router := authedRouter(f.plain.ID, http.MethodPost, "/tickets", TicketCreate)

	body := fmt.Sprintf(`{"title":"x","body":"y","content_type_id":%d,"object_id":%d}`, f.problemCT.ID, p.ID)
	require.Equal(t, http.StatusBadRequest, doRequest(router, http.MethodPost, "/tickets", body).Code)
	var n int64
	db.DB.Model(&models.Ticket{}).Count(&n)
	require.Zero(t, n)
}

// A timed full mutes the account, but the ticket route is on its allowlist so
// the user can still open the ticket that appeals it.
func TestTicketCreate_TimedFullCanStillOpenTicket(t *testing.T) {
	f := setupAdminTickets(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Notification{}))
	p := f.problem(t, "p1", "Two Sum")
	require.NoError(t, db.DB.Model(&p).Update("is_public", true).Error)

	ends := time.Now().Add(24 * time.Hour)
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: f.plainProfile.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)

	w := doRequest(authedRouter(f.plain.ID, http.MethodPost, "/tickets", TicketCreate), http.MethodPost, "/tickets",
		`{"title":"Appeal","body":"Please review.","problem_code":"p1"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
}

func TestTicketDetail_HidesInvisibleLinkedContest(t *testing.T) {
	f := setupAdminTickets(t)
	ct := f.contest(t, "secret-round", "Unreleased Round") // not visible
	tk := f.ticket(t, "mine", f.contestCT.ID, ct.ID)
	tk.UserID = f.plainProfile.ID
	require.NoError(t, db.DB.Save(&tk).Error)

	router := authedRouter(f.plain.ID, http.MethodGet, "/ticket/:id", TicketDetail)
	w := doRequest(router, http.MethodGet, "/ticket/"+itoa(tk.ID), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		LinkedItem *json.RawMessage `json:"linked_item"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Nil(t, body.LinkedItem, w.Body.String())
	require.NotContains(t, w.Body.String(), "secret-round")
}

// v1 ticket rules: the problem's authors are assigned and may read and reply
// (also once it is closed); unrelated users get 404; muted users may not open
// tickets.
func TestTicket_V1AccessRules(t *testing.T) {
	f := setupAdminTickets(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Notification{}, &models.NotificationPreference{}))
	p := f.problem(t, "p1", "Two Sum")
	require.NoError(t, db.DB.Model(&p).Update("is_public", true).Error)
	authorUser, authorProf := seedAccount(t, "author", false, false)
	require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_authors (problem_id, profile_id) VALUES (?, ?)", p.ID, authorProf.ID).Error)
	outsider, _ := seedAccount(t, "outsider", false, false)

	w := doRequest(authedRouter(f.plain.ID, http.MethodPost, "/tickets", TicketCreate), http.MethodPost, "/tickets",
		`{"title":"Bug","body":"Sample is wrong.","problem_code":"p1"}`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var created struct{ ID uint }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))

	var assigned int64
	db.DB.Table("judge_ticket_assignees").Where("ticket_id = ? AND profile_id = ?", created.ID, authorProf.ID).Count(&assigned)
	require.EqualValues(t, 1, assigned, "problem authors are assigned")

	detail := func(uid uint) int {
		return doRequest(authedRouter(uid, http.MethodGet, "/ticket/:id", TicketDetail),
			http.MethodGet, fmt.Sprintf("/ticket/%d", created.ID), "").Code
	}
	reply := func(uid uint) int {
		return doRequest(authedRouter(uid, http.MethodPost, "/ticket/:id/message", TicketReply),
			http.MethodPost, fmt.Sprintf("/ticket/%d/message", created.ID), `{"body":"Fixed."}`).Code
	}
	require.Equal(t, http.StatusOK, detail(authorUser.ID))
	require.Equal(t, http.StatusNotFound, detail(outsider.ID))
	require.Equal(t, http.StatusNotFound, reply(outsider.ID))

	require.NoError(t, db.DB.Model(&models.Ticket{}).Where("id = ?", created.ID).Update("is_open", false).Error)
	require.Less(t, reply(authorUser.ID), 300, "v1 accepts replies on closed tickets")

	// The creator is notified of the assignee's reply (keyed by auth user id); the replier is not.
	notified := func(uid uint) (n int64) {
		db.DB.Model(&models.Notification{}).Where("user_id = ? AND type = ? AND link = ?",
			uid, "ticket", fmt.Sprintf("/ticket/%d", created.ID)).Count(&n)
		return
	}
	require.EqualValues(t, 1, notified(f.plain.ID))
	require.Zero(t, notified(authorUser.ID))

	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", f.plainProfile.ID).Update("mute", true).Error)
	require.Equal(t, http.StatusForbidden, doRequest(authedRouter(f.plain.ID, http.MethodPost, "/tickets", TicketCreate),
		http.MethodPost, "/tickets", `{"title":"Again","body":"More.","problem_code":"p1"}`).Code)
}
