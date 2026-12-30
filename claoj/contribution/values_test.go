package contribution

import (
	"testing"

	"github.com/CLAOJ/claoj/models"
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
			require.Len(t, got, 12)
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

// The key has no unique index, so saving must not leave a second row behind.
func TestSaveValues_Again(t *testing.T) {
	for name, open := range map[string]func(*testing.T) *fixture{"sqlite": onSQLite, "mariadb": onMariaDB} {
		t.Run(name, func(t *testing.T) {
			f := open(t)
			want := DefaultValues()
			for _, n := range []int{7, 8, 8} {
				want[Ticket] = n
				require.NoError(t, SaveValues(f.db, want))
				got, err := LoadValues(f.db)
				require.NoError(t, err)
				require.Equal(t, want, got)
			}
			var rows int64
			require.NoError(t, f.db.Model(&models.MiscConfig{}).Count(&rows).Error)
			require.EqualValues(t, 1, rows)
		})
	}
}

func TestSaveValues_FirstSavesTogetherOnMariaDB(t *testing.T) {
	f := onMariaDB(t)
	errs := make(chan error)
	for range 6 {
		go func() { errs <- SaveValues(f.db, DefaultValues()) }()
	}
	for range 6 {
		require.NoError(t, <-errs)
	}
	var rows int64
	require.NoError(t, f.db.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.EqualValues(t, 1, rows)
}
