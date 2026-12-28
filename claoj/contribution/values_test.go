package contribution

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadValues(t *testing.T) {
	with := func(change map[string]int) Values {
		v := DefaultValues()
		for k, n := range change {
			v[k] = n
		}
		return v
	}
	for name, tc := range map[string]struct {
		stored string
		want   Values
	}{
		"no row":        {"", DefaultValues()},
		"valid":         {`{"ticket":7,"comment_vote":0,"contest_author":1000}`, with(map[string]int{Ticket: 7, CommentVote: 0, ContestAuthor: 1000})},
		"damaged":       {`{"ticket":7`, DefaultValues()},
		"not an object": {`[1]`, DefaultValues()},
		"bad entries":   {`{"ticket":-1,"suggestion":1001,"blog_vote":1.5,"comment_vote":"3","editorial_author":null,"problem_author":8}`, with(map[string]int{ProblemAuthor: 8})},
		"unknown key":   {`{"other":5,"ticket":7}`, with(map[string]int{Ticket: 7})},
	} {
		t.Run(name, func(t *testing.T) {
			f := onSQLite(t)
			if tc.stored != "" {
				f.config(tc.stored)
			}
			got, err := LoadValues(f.db)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			require.Len(t, got, 11)
		})
	}
}

// A database error is not "no values set": using the defaults then would
// rewrite everyone's total.
func TestLoadValues_ReportsDatabaseErrors(t *testing.T) {
	f := onSQLite(t)
	require.NoError(t, f.db.Exec("DROP TABLE judge_miscconfig").Error)
	_, err := LoadValues(f.db)
	require.Error(t, err)
}
