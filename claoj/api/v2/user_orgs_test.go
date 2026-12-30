package v2

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// The profile lists every organization by name, like v1's "From A, B".
// Unlisted ones only show to the owner, whose "Your organizations" shortcut
// on /organizations reads the same endpoint.
func TestUserDetail_OrganizationsByNameHidingUnlisted(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, db.DB.AutoMigrate(&models.Organization{}))
	viewer, _ := seedAccount(t, "viewer", false, false)

	org := func(name string, unlisted bool) models.Organization {
		o := models.Organization{Name: name, Slug: name, ShortName: name, CreationDate: time.Now()}
		require.NoError(t, db.DB.Create(&o).Error)
		// is_unlisted defaults to 1, which Create keeps for a false field.
		require.NoError(t, db.DB.Model(&o).Update("is_unlisted", unlisted).Error)
		return o
	}
	// Created out of name order, so id order and name order differ.
	zeta := org("Zeta", false)
	hidden := org("Hidden", true)
	alpha := org("Alpha", false)
	for _, o := range []models.Organization{zeta, hidden, alpha} {
		require.NoError(t, db.DB.Table("judge_profile_organizations").
			Create(map[string]any{"profile_id": fx.profile.ID, "organization_id": o.ID}).Error)
	}

	names := func(viewerID uint) []string {
		t.Helper()
		w, body := profileGet(t, viewerID, "/user/solver", "/user/:user", UserDetail)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		out := []string{}
		for _, o := range body["organizations"].([]any) {
			out = append(out, o.(map[string]any)["name"].(string))
		}
		return out
	}

	require.Equal(t, []string{"Alpha", "Zeta"}, names(0), "guest")
	require.Equal(t, []string{"Alpha", "Zeta"}, names(viewer.ID), "another user")
	require.Equal(t, []string{"Alpha", "Hidden", "Zeta"}, names(fx.user.ID), "the owner")
}
