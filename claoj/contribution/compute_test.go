package contribution

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func (f *fixture) compute(ids ...uint) map[uint]Breakdown {
	f.Helper()
	got, err := Compute(f.db, ids, time.Now().UTC())
	require.NoError(f, err)
	return got
}

func TestCompute(t *testing.T) {
	f := onSQLite(t)
	user, other, nobody := f.user(), f.user(), f.user()

	f.comment(user, 5, false)
	f.comment(user, -2, false)
	f.comment(user, 100, true)

	org := uint(1)
	f.post(4, nil, user, other)
	f.post(100, func(p *models.BlogPost) { p.Visible = false }, user)
	f.post(100, func(p *models.BlogPost) { p.PublishOn = time.Now().UTC().Add(time.Hour) }, user)
	f.post(100, func(p *models.BlogPost) { p.OrganizationID = &org }, user)

	f.ticket(user, true)
	f.ticket(user, true)
	f.ticket(user, false)

	f.problem(&user, true, false)
	f.problem(&user, false, false)
	f.problem(&user, true, true)

	want := map[uint]Breakdown{
		user: {Comments: Part{2, 3}, Blogs: Part{1, 4}, Tickets: Part{2, 20}, Suggestions: Part{1, 20}},
		// Co-authors get the full score each.
		other: {Blogs: Part{1, 4}},
	}
	require.Equal(t, want, f.compute(), "everyone")
	require.Equal(t, want, f.compute(user, other, nobody))
	require.Equal(t, map[uint]Breakdown{other: want[other]}, f.compute(other))
	require.Equal(t, 47, want[user].Total())
	require.Equal(t, 255, Breakdown{Part{1, 1}, Part{1, 2}, Part{1, 4}, Part{1, 8}, Part{1, 16}, Part{1, 32}, Part{1, 64}, Part{1, 128}}.Total(), "every source is in the total")
	require.Zero(t, f.compute(nobody)[nobody].Total())
}

func TestCompute_NegativeAndConfiguredValues(t *testing.T) {
	f := onSQLite(t)
	user := f.user()
	f.comment(user, -3, false)
	f.ticket(user, true)
	f.config(`{"comment_vote":4,"ticket":0}`)
	got := f.compute(user)[user]
	require.Equal(t, Breakdown{Comments: Part{1, -12}, Tickets: Part{1, 0}}, got)
	require.Equal(t, -12, got.Total())
}
