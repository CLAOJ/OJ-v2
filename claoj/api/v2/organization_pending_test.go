package v2

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// The names start with TestExam, so that the tests run on MariaDB too.

func (fx suggestionFixture) pending(t *testing.T, as string) map[string][]any {
	t.Helper()
	out := map[string][]any{}
	for list, rows := range fx.do(t, as, http.MethodGet, "/me/organizations/pending", nil, http.StatusOK) {
		out[list] = rows.([]any) // never null
	}
	return out
}

func (fx suggestionFixture) badge(t *testing.T, as, key string) int {
	t.Helper()
	return int(fx.do(t, as, http.MethodGet, "/me/badges", nil, http.StatusOK)[key].(float64))
}

func TestExamOrganizationPending_Invitations(t *testing.T) {
	fx := setupRoles(t)
	other := models.Organization{Name: "Khác", Slug: "khac", ShortName: "K", CreationDate: time.Now(), IsUnlisted: true}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&other).Error)
	invite := func(org uint, state string, left time.Duration) {
		t.Helper()
		require.NoError(t, db.DB.Create(&models.OrganizationInvitation{OrganizationID: org, ProfileID: fx.profiles["student"].ID, InvitedBy: fx.profiles["tester"].ID,
			State: state, SentAt: time.Now(), ExpiresAt: time.Now().Add(left)}).Error)
	}
	names := func(as string) []string {
		out := []string{}
		for _, i := range fx.pending(t, as)["invitations"] {
			out = append(out, i.(obj)["organization"].(obj)["name"].(string))
		}
		return out
	}
	invite(1, models.InvitationWaiting, -time.Minute)
	invite(1, models.InvitationWithdrawn, time.Hour)
	require.Empty(t, names("student"))
	require.Equal(t, 0, fx.badge(t, "student", "total"))

	invite(1, models.InvitationWaiting, 48*time.Hour)
	invite(other.ID, models.InvitationWaiting, 24*time.Hour)
	require.Equal(t, []string{"Khác", "Org"}, names("student"), "the first to expire first, unlisted ones too")
	require.Equal(t, "tester", fx.pending(t, "student")["invitations"][0].(obj)["invited_by"])
	require.Equal(t, 2, fx.badge(t, "student", "invitations"))
	require.Equal(t, 2, fx.badge(t, "student", "total"))
	require.Empty(t, names("tester"), "of another person")
	readNotifications(fx.users["student"].ID, "1 = 1")
	require.Equal(t, 2, fx.badge(t, "student", "invitations"), "reading the notification does not answer it")

	require.NoError(t, db.DB.Create(&models.OrganizationDissolution{OrganizationID: other.ID, DissolvedAt: time.Now(), EraseAt: time.Now().Add(time.Hour)}).Error)
	require.Equal(t, []string{"Org"}, names("student"))
	require.Equal(t, 1, fx.badge(t, "student", "invitations"))
	require.NoError(t, db.DB.Where("1 = 1").Delete(&models.OrganizationDissolution{}).Error)

	fx.do(t, "student", http.MethodPost, "/organization/1/invitation", obj{"accept": true}, http.StatusOK)
	fx.do(t, "student", http.MethodPost, fmt.Sprintf("/organization/%d/invitation", other.ID), obj{"accept": false}, http.StatusOK)
	require.Empty(t, names("student"))
	require.Equal(t, 0, fx.badge(t, "student", "total"))
}

// The sender of a request to join cannot tell that it was ignored.
func TestExamOrganizationPending_JoinRequests(t *testing.T) {
	fx := setupRoles(t)
	waiting := func() []any { return fx.pending(t, "student")["join_requests"] }
	id := fx.ask(t, "student")
	before := waiting()
	require.Len(t, before, 1)
	require.Len(t, before[0], 2, "the organization and the time, nothing else")
	require.Equal(t, 0, fx.badge(t, "student", "total"), "there is nothing for its sender to do")
	handle := func(action string) {
		t.Helper()
		fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", id), obj{"action": action}, http.StatusOK)
	}
	handle("ignore")
	require.Equal(t, before, waiting())
	require.Empty(t, fx.pending(t, "tester")["join_requests"])

	require.NoError(t, db.DB.Create(&models.OrganizationDissolution{OrganizationID: 1, DissolvedAt: time.Now(), EraseAt: time.Now().Add(time.Hour)}).Error)
	require.Empty(t, waiting())
	require.NoError(t, db.DB.Where("1 = 1").Delete(&models.OrganizationDissolution{}).Error)

	fx.do(t, "student", http.MethodDelete, "/organization/1/request", nil, http.StatusOK)
	require.Empty(t, waiting())
	id = fx.ask(t, "student")
	handle("reject")
	require.Empty(t, waiting())
	id = fx.ask(t, "student")
	require.Len(t, waiting(), 1)
	handle("approve")
	require.Empty(t, waiting())
}

func TestExamOrganizationPending_Requests(t *testing.T) {
	fx := setupRoles(t)
	states := func(as, list string) []string {
		out := []string{}
		for _, r := range fx.pending(t, as)[list] {
			out = append(out, fmt.Sprint(r.(obj)["kind"], " ", r.(obj)["state"], " ", r.(obj)["unseen"] == true))
		}
		return out
	}
	decide := func(id, action string, status int) {
		t.Helper()
		fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/decision", obj{"action": action, "version": suggestionState(t, id).Version, "comment": "Thiếu ảnh"}, status)
	}
	photo := fx.upload(t, "member", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nxxxxxxxx"), http.StatusCreated)
	id := fx.suggest(t, "member", organizationRequest("truong-a", photo))
	fx.rate(t, "member", 1450)
	problem := fx.suggest(t, "member", problemSuggestion("A", nil))
	require.Equal(t, []string{"organization waiting false"}, states("member", "requests"))
	require.Empty(t, states("student", "requests"))

	listed := func(query string) []any {
		return fx.do(t, "member", http.MethodGet, "/suggestions"+query, nil, http.StatusOK)["data"].([]any)
	}
	require.Len(t, listed(""), 2, "other clients still get all")
	mine := listed("?organizations=false")
	require.Len(t, mine, 1)
	require.Equal(t, "problem", mine[0].(obj)["kind"])

	decide(id, "changes", http.StatusOK)
	require.Equal(t, []string{"organization changes true"}, states("member", "requests"))
	require.Equal(t, 1, fx.badge(t, "member", "organization_requests"))
	require.Equal(t, 0, fx.badge(t, "member", "suggestions"))
	require.Equal(t, 1, fx.badge(t, "member", "total"))
	fx.do(t, "staff", http.MethodPost, "/admin/suggestion/"+problem+"/decision", obj{"action": "changes", "version": 1, "comment": "Thêm ví dụ"}, http.StatusOK)
	require.Equal(t, 1, fx.badge(t, "member", "organization_requests"))
	require.Equal(t, 1, fx.badge(t, "member", "suggestions"))

	fx.do(t, "member", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)
	require.Equal(t, []string{"organization changes false"}, states("member", "requests"), "it still needs work")
	require.Equal(t, 0, fx.badge(t, "member", "organization_requests"))
	decide(id, "decline", http.StatusOK)
	require.Equal(t, []string{"organization declined true"}, states("member", "requests"), "until it was seen")
	fx.do(t, "member", http.MethodGet, "/suggestion/"+id, nil, http.StatusOK)
	require.Empty(t, states("member", "requests"))
	require.Equal(t, []string{"organization declined false"}, states("member", "earlier"))
	require.Equal(t, "Thiếu ảnh", fx.pending(t, "member")["earlier"][0].(obj)["comment"])

	require.NoError(t, db.DB.Model(&models.Suggestion{}).Where("id = ?", id).UpdateColumns(map[string]any{"created_at": time.Now().Add(-8 * 24 * time.Hour), "decided_at": time.Now().Add(-8 * 24 * time.Hour)}).Error, "a declined request may be repeated after a week")
	photo = fx.upload(t, "member", "proof", "the.png", []byte("\x89PNG\r\n\x1a\nyyyyyyyy"), http.StatusCreated)
	id = fx.suggest(t, "member", organizationRequest("truong-b", photo))
	fx.do(t, "publisher", http.MethodPost, "/admin/suggestion/"+id+"/accept", obj{"version": 1, "slug": "truong-b"}, http.StatusOK)
	require.Equal(t, 1, fx.badge(t, "member", "organization_requests"), "its notification leads to the organization")
	require.Equal(t, []string{"organization accepted true"}, states("member", "requests"), "not the declined one of the same name")
	fx.do(t, "member", http.MethodGet, fmt.Sprint("/suggestion/", fx.pending(t, "member")["earlier"][0].(obj)["id"]), nil, http.StatusOK)
	require.Equal(t, 1, fx.badge(t, "member", "organization_requests"), "looking at that one is not looking at this one")

	// The decision on a right counts at the organization, for every administrator.
	right := fx.suggest(t, "publisher", rightRequest(1))
	require.Equal(t, []string{"org_problems waiting false"}, states("publisher", "requests"))
	fx.do(t, "admin", http.MethodPost, "/admin/suggestion/"+right+"/decision", obj{"action": "decline", "version": 1, "comment": "chưa đủ"}, http.StatusOK)
	require.Equal(t, []string{"org_problems declined true"}, states("publisher", "requests"))
	require.Equal(t, 0, fx.badge(t, "publisher", "organization_requests"))
	require.Equal(t, 1, fx.badge(t, "publisher", "total"), "once")
	older := suggestionState(t, right)
	older.ID, older.SentAt = 0, older.SentAt.Add(-time.Hour)
	require.NoError(t, db.DB.Create(&older).Error)
	require.NoError(t, db.DB.Exec("UPDATE suggestion SET id = id + 100 WHERE id = ?", right).Error)
	right = fmt.Sprint(older.ID + 99)
	require.Equal(t, []string{"org_problems declined true"}, states("publisher", "requests"), "not an earlier one with the same answer")
	fx.do(t, "publisher", http.MethodGet, "/suggestion/"+right, nil, http.StatusOK)
	require.Empty(t, states("publisher", "requests"))
	require.Equal(t, 0, fx.badge(t, "publisher", "total"))
}

// What needs its author comes first, also from a later page.
func TestExamOrganizationPending_SuggestionOrder(t *testing.T) {
	fx := setupRoles(t)
	for i, state := range []string{"changes", "waiting", "accepted", "declined"} {
		require.NoError(t, db.DB.Create(&models.Suggestion{Kind: "problem", AuthorID: fx.profiles["student"].ID, State: state, Title: state, SentAt: time.Now().Add(time.Duration(i) * time.Hour)}).Error)
	}
	titles := func(page int) (out []string) {
		for _, s := range fx.do(t, "student", http.MethodGet, fmt.Sprintf("/suggestions?organizations=false&page_size=2&page=%d", page), nil, http.StatusOK)["data"].([]any) {
			out = append(out, s.(obj)["title"].(string))
		}
		return out
	}
	require.Equal(t, []string{"changes", "declined"}, titles(1))
	require.Equal(t, []string{"accepted", "waiting"}, titles(2))
}

func TestExamOrganizationRequestCounts(t *testing.T) {
	fx := setupRoles(t)
	list := func(state string) obj {
		return fx.do(t, "tester", http.MethodGet, "/organization/1/requests?state="+state, nil, http.StatusOK)
	}
	numbers := func() []int {
		counts := list("P")["counts"].(obj)
		out := []int{}
		for _, state := range []string{"P", "ignored", "A", "R", "log"} {
			require.Len(t, list(state)["data"], int(counts[state].(float64)), state)
			out = append(out, int(counts[state].(float64)))
		}
		return out
	}
	require.Equal(t, []int{0, 0, 0, 0, 0}, numbers())
	handle := func(as, action string) {
		t.Helper()
		fx.do(t, "tester", http.MethodPost, fmt.Sprintf("/organization/request/%d/handle", fx.ask(t, as)), obj{"action": action}, http.StatusOK)
	}
	handle("student", "reject")
	handle("student", "ignore")
	handle("editor", "approve")
	handle("staff", "reject")
	fx.ask(t, "staff")
	fx.ask(t, "admin")
	fx.do(t, "admin", http.MethodDelete, "/organization/1/request", nil, http.StatusOK)
	require.Equal(t, []int{1, 1, 1, 2, 3}, numbers(), "a withdrawn request is in no list")
	fx.do(t, "student", http.MethodGet, "/organization/1/requests", nil, http.StatusForbidden)
}
