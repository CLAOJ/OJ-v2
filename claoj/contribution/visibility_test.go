package contribution

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// What a guest cannot see must not show, neither in points nor in counts.
func TestHiddenWorkDoesNotShow(t *testing.T) {
	later := time.Now().UTC().Add(time.Hour)
	for name, change := range map[string]func(*models.Contest){
		"running":           func(c *models.Contest) { c.EndTime = later },
		"upcoming":          func(c *models.Contest) { c.StartTime, c.EndTime = later, later.Add(time.Hour) },
		"hidden":            func(c *models.Contest) { c.IsVisible = false },
		"private":           func(c *models.Contest) { c.IsPrivate = true },
		"organization only": func(c *models.Contest) { c.IsOrganizationPrivate = true },
	} {
		t.Run(name, func(t *testing.T) {
			f := onSQLite(t)
			user := f.user()
			c := f.contest(change)
			for _, role := range []string{"authors", "curators", "testers"} {
				f.give("contest", role, c.ID, user)
			}
			require.Empty(t, f.compute())
			require.Empty(t, f.compute(user))
		})
	}
	for name, p := range map[string][2]bool{"hidden problem": {false, false}, "organization-only problem": {true, true}} {
		t.Run(name, func(t *testing.T) {
			f := onSQLite(t)
			user := f.user()
			f.give("problem", "authors", f.problem(&user, p[0], p[1]).ID, user)
			require.Empty(t, f.compute())
		})
	}
}

func TestContest_AccessCodeCountsAndExtensionTakesPointsBack(t *testing.T) {
	f := onSQLite(t)
	user := f.user()
	c := f.contest(func(c *models.Contest) { c.AccessCode = "secret" })
	f.give("contest", "authors", c.ID, user)
	require.Equal(t, 30, f.compute(user)[user].Total())
	require.NoError(t, f.db.Model(&c).Update("end_time", time.Now().UTC().Add(time.Hour)).Error)
	require.Zero(t, f.compute(user)[user].Total())
}
