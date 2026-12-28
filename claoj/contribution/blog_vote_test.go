package contribution

import (
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func (f *fixture) score(postID uint) int {
	f.Helper()
	var p models.BlogPost
	require.NoError(f, f.db.First(&p, postID).Error)
	return p.Score
}

func TestVoteOnPost(t *testing.T) {
	f := onSQLite(t)
	author, voter := f.user(), f.user()
	post := f.post(0, nil, author)
	for _, step := range []struct{ delta, want int }{{1, 1}, {1, 0}, {1, 1}, {-1, -1}, {-1, 0}} {
		authors, err := VoteOnPost(f.db, post.ID, voter, step.delta)
		require.NoError(t, err)
		require.Equal(t, []uint{author}, authors)
		require.Equal(t, step.want, f.score(post.ID))
	}
	_, err := VoteOnPost(f.db, post.ID, author, 1)
	require.EqualError(t, err, "you cannot vote for your own blog post")
	_, err = VoteOnPost(f.db, 999, voter, 1)
	require.EqualError(t, err, "blog post not found")
}

// Readers who vote at the same moment are all counted.
func TestVoteOnPost_ParallelVotesOnMariaDB(t *testing.T) {
	f := onMariaDB(t)
	// Production has this key; it makes a vote lock the post it points at.
	require.NoError(t, f.db.Exec("ALTER TABLE judge_blogvote ADD FOREIGN KEY (blog_id) REFERENCES judge_blogpost (id)").Error)
	post := f.post(0, nil, f.user())
	voters := make([]uint, 20)
	for i := range voters {
		voters[i] = f.user()
	}
	errs := make([]error, len(voters))
	var wg sync.WaitGroup
	for i, voter := range voters {
		wg.Add(1)
		go func() { defer wg.Done(); _, errs[i] = VoteOnPost(f.db, post.ID, voter, 1) }()
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, len(voters), f.score(post.ID))
}
