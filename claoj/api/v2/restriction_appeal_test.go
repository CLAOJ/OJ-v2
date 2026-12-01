package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func setupAppealDB(t *testing.T) (models.Profile, models.AuthUser) {
	t.Helper()
	fx := setupSubmitDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.Ticket{}, &models.TicketMessage{}, &models.DjangoContentType{},
	))
	profile := restrictionProfileOf(t, fx.userID)
	var user models.AuthUser
	require.NoError(t, db.DB.First(&user, fx.userID).Error)
	return profile, user
}

func issueAppealRestriction(t *testing.T, profileID uint, kind string, ends *time.Time) models.UserRestriction {
	t.Helper()
	row, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: profileID, Kind: kind, Reason: "AI pastes", EndsAt: ends,
	}, time.Now())
	require.NoError(t, err)
	return row
}

func TestMe_IncludesActiveRestrictions(t *testing.T) {
	profile, user := setupAppealDB(t)
	ends := time.Now().Add(24 * time.Hour)
	issueAppealRestriction(t, profile.ID, restriction.KindSubmit, &ends)
	issueAppealRestriction(t, profile.ID, restriction.KindWarning, nil)

	// A lifted restriction must not appear.
	lifted := issueAppealRestriction(t, profile.ID, restriction.KindPost, nil)
	require.NoError(t, restriction.Lift(db.DB, lifted.ID, nil, time.Now()))

	w := doRequest(authedRouter(user.ID, http.MethodGet, "/user/me", CurrentUser), http.MethodGet, "/user/me", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Restrictions []struct {
			ID     uint   `json:"id"`
			Kind   string `json:"kind"`
			Reason string `json:"reason"`
			EndsAt string `json:"ends_at"`
		} `json:"restrictions"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Restrictions, 1, "only active restrictions, warning excluded")
	require.Equal(t, restriction.KindSubmit, body.Restrictions[0].Kind)
	require.Equal(t, "AI pastes", body.Restrictions[0].Reason)
	require.NotEmpty(t, body.Restrictions[0].EndsAt)
}

func appealRouter(userID uint) *gin.Engine {
	return authedRouter(userID, http.MethodPost, "/me/restrictions/:id/appeal", RestrictionAppeal)
}

func TestAppeal_CreatesTicketOnce(t *testing.T) {
	profile, user := setupAppealDB(t)
	row := issueAppealRestriction(t, profile.ID, restriction.KindSubmit, nil)
	path := "/me/restrictions/" + strconv.Itoa(int(row.ID)) + "/appeal"

	w := doRequest(appealRouter(user.ID), http.MethodPost, path, `{"body":"I did not paste AI."}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var first struct {
		TicketID uint `json:"ticket_id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &first))
	require.NotZero(t, first.TicketID)

	var ticket models.Ticket
	require.NoError(t, db.DB.First(&ticket, first.TicketID).Error)
	require.Contains(t, ticket.Title, "Appeal")
	require.Equal(t, profile.ID, ticket.UserID)

	w = doRequest(appealRouter(user.ID), http.MethodPost, path, `{"body":"again"}`)
	var second struct {
		TicketID uint `json:"ticket_id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &second))
	require.Equal(t, first.TicketID, second.TicketID, "a second appeal returns the existing ticket")

	var n int64
	require.NoError(t, db.DB.Model(&models.Ticket{}).Count(&n).Error)
	require.Equal(t, int64(1), n)
}

func TestAppeal_OthersRow404(t *testing.T) {
	_, user := setupAppealDB(t)
	other := models.AuthUser{Username: "other", Password: "x", IsActive: true}
	require.NoError(t, db.DB.Create(&other).Error)
	otherProfile := models.Profile{UserID: other.ID, Timezone: "UTC", LanguageID: 1}
	require.NoError(t, db.DB.Create(&otherProfile).Error)
	row := issueAppealRestriction(t, otherProfile.ID, restriction.KindSubmit, nil)

	w := doRequest(appealRouter(user.ID), http.MethodPost,
		"/me/restrictions/"+strconv.Itoa(int(row.ID))+"/appeal", `{"body":"not mine"}`)
	require.Equal(t, http.StatusNotFound, w.Code)
	var n int64
	require.NoError(t, db.DB.Model(&models.Ticket{}).Count(&n).Error)
	require.Zero(t, n)
}

// A timed full blocks writes but must never block the appeal that lifts it.
func TestAppeal_AllowedUnderTimedFull(t *testing.T) {
	profile, user := setupAppealDB(t)
	ends := time.Now().Add(48 * time.Hour)
	row := issueAppealRestriction(t, profile.ID, restriction.KindFull, &ends)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Handle(http.MethodPost, "/api/me/restrictions/:id/appeal", func(c *gin.Context) {
		c.Set("user_id", user.ID)
	}, auth.BlockTimedFull(), RestrictionAppeal)

	req := httptest.NewRequest(http.MethodPost,
		"/api/me/restrictions/"+strconv.Itoa(int(row.ID))+"/appeal", strings.NewReader(`{"body":"please"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}