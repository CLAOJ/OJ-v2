package contribution

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestRoles_EachPersonEarnsTheFullValue(t *testing.T) {
	f := onSQLite(t)
	a1, a2, curator, tester := f.user(), f.user(), f.user(), f.user()
	p, c := f.problem(nil, true, false), f.contest(nil)
	for kind, id := range map[string]uint{"problem": p.ID, "contest": c.ID} {
		f.give(kind, "authors", id, a1, a2)
		f.give(kind, "curators", id, curator)
		f.give(kind, "testers", id, tester)
	}
	require.Equal(t, map[uint]Breakdown{
		a1:      {Problems: Part{1, 20}, Contests: Part{1, 30}},
		a2:      {Problems: Part{1, 20}, Contests: Part{1, 30}},
		curator: {Problems: Part{1, 10}, Contests: Part{1, 15}},
		tester:  {Problems: Part{1, 5}, Contests: Part{1, 10}},
	}, f.compute())
}

func TestRoles_OneAwardPerItem(t *testing.T) {
	f := onSQLite(t)
	user := f.user()
	p, c := f.problem(&user, true, false), f.contest(nil)
	for _, role := range []string{"authors", "curators", "testers"} {
		f.give("problem", role, p.ID, user)
		f.give("contest", role, c.ID, user)
	}
	// Author and suggestion are both worth 20: the author role comes first.
	require.Equal(t, Breakdown{Problems: Part{1, 20}, Contests: Part{1, 30}}, f.compute(user)[user])

	// A second problem, where the suggestion beats testing.
	p2 := f.problem(&user, true, false)
	f.give("problem", "testers", p2.ID, user)
	require.Equal(t, Breakdown{Problems: Part{1, 20}, Contests: Part{1, 30}, Suggestions: Part{1, 20}}, f.compute(user)[user])

	// The highest value wins, whatever the role.
	f.config(`{"problem_tester":50,"suggestion":0}`)
	require.Equal(t, Breakdown{Problems: Part{2, 100}, Contests: Part{1, 30}}, f.compute(user)[user])
}

func TestRoles_ZeroValueStillCounts(t *testing.T) {
	f := onSQLite(t)
	user := f.user()
	f.give("problem", "testers", f.problem(nil, true, false).ID, user)
	f.config(`{"problem_tester":0}`)
	require.Equal(t, Breakdown{Problems: Part{1, 0}}, f.compute(user)[user])
}

func TestEditorials(t *testing.T) {
	f := onSQLite(t)
	user, other := f.user(), f.user()
	past, future := time.Now().UTC().Add(-time.Hour), time.Now().UTC().Add(time.Hour)
	public := func() uint { return f.problem(nil, true, false).ID }

	// The author of a problem and of its editorial earns both.
	p := public()
	f.give("problem", "authors", p, user)
	f.editorial(p, nil, user, other)
	f.editorial(public(), func(s *models.Solution) { s.PublishOn = &past }, user)
	f.editorial(public(), func(s *models.Solution) { s.ValidUntil = &past }, user)
	// These do not count.
	f.editorial(public(), func(s *models.Solution) { s.IsPublic = false }, user)
	f.editorial(public(), func(s *models.Solution) { s.PublishOn = &future }, user)
	f.editorial(f.problem(nil, false, false).ID, nil, user)
	f.editorial(f.problem(nil, true, true).ID, nil, user)

	require.Equal(t, map[uint]Breakdown{
		user:  {Problems: Part{1, 20}, Editorials: Part{3, 30}},
		other: {Editorials: Part{1, 10}},
	}, f.compute())
}
