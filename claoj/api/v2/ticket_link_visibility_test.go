package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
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
