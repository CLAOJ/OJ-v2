package contribution

import (
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRecalculate(t *testing.T) {
	f := onSQLite(t)
	user, other, stale := f.user(), f.user(), f.user()
	f.ticket(user, true)
	f.comment(other, -4, false)
	f.setStored(stale, 99)

	changed, err := Recalculate(f.db, user, other, user, 999)
	require.NoError(t, err)
	require.Equal(t, 2, changed)
	require.Equal(t, []int{10, -4, 99}, []int{f.stored(user), f.stored(other), f.stored(stale)}, "only the given users")

	changed, err = Recalculate(f.db, user, other)
	require.NoError(t, err)
	require.Zero(t, changed)

	changed, err = Recalculate(f.db)
	require.NoError(t, err)
	require.Zero(t, changed, "no ids means nobody, not everyone")
}

func TestFixDrift(t *testing.T) {
	f := onSQLite(t)
	right, wrong, leftover := f.user(), f.user(), f.user()
	f.ticket(right, true)
	f.setStored(right, 10)
	f.ticket(wrong, true)
	f.setStored(leftover, 5)

	changed, err := FixDrift(f.db)
	require.NoError(t, err)
	require.Equal(t, 2, changed)
	require.Equal(t, []int{10, 10, 0}, []int{f.stored(right), f.stored(wrong), f.stored(leftover)})
	changed, err = FixDrift(f.db)
	require.NoError(t, err)
	require.Zero(t, changed)
}

// More users than one transaction handles.
func TestFixDrift_ManyUsers(t *testing.T) {
	f := onSQLite(t)
	profiles := make([]models.Profile, batchSize+20)
	for i := range profiles {
		profiles[i] = models.Profile{UserID: uint(10000 + i), Timezone: "UTC", ContributionPoints: i + 1}
	}
	require.NoError(t, f.db.CreateInBatches(&profiles, 50).Error)
	changed, err := FixDrift(f.db)
	require.NoError(t, err)
	require.Equal(t, len(profiles), changed)
	var left int64
	require.NoError(t, f.db.Model(&models.Profile{}).Where("contribution_points <> 0").Count(&left).Error)
	require.Zero(t, left)
}

// Each request commits its vote and then recalculates. Whoever is last must
// have seen every vote.
func TestRecalculate_ParallelVotesOnMariaDB(t *testing.T) {
	f := onMariaDB(t)
	author := f.user()
	comments := make([]models.Comment, 20)
	for i := range comments {
		comments[i] = f.comment(author, 0, false)
	}
	errs := make([]error, len(comments))
	var wg sync.WaitGroup
	for i, c := range comments {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if errs[i] = f.db.Model(&c).UpdateColumn("score", gorm.Expr("score + 1")).Error; errs[i] == nil {
				_, errs[i] = Recalculate(f.db, author)
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, len(comments), f.stored(author))
}

func TestProblemPeople(t *testing.T) {
	f := onSQLite(t)
	suggester, author, curator, tester, editor := f.user(), f.user(), f.user(), f.user(), f.user()
	p := f.problem(&suggester, false, false)
	for table, id := range map[string]uint{"judge_problem_authors": author, "judge_problem_curators": curator, "judge_problem_testers": tester} {
		require.NoError(t, f.db.Exec("INSERT INTO "+table+" (problem_id, profile_id) VALUES (?, ?)", p.ID, id).Error)
	}
	solution := models.Solution{ProblemID: p.ID, Content: "x"}
	f.create(&solution)
	require.NoError(t, f.db.Exec("INSERT INTO judge_solution_authors (solution_id, profile_id) VALUES (?, ?)", solution.ID, editor).Error)

	ids, err := ProblemPeople(f.db, p.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []uint{suggester, author, curator, tester, editor}, ids)
	ids, err = ProblemPeople(f.db, f.problem(nil, true, false).ID)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestRecalculateAll(t *testing.T) {
	f := onSQLite(t)
	right, wrong, leftover := f.user(), f.user(), f.user()
	f.ticket(right, true)
	f.setStored(right, 10)
	f.ticket(wrong, true)
	f.setStored(leftover, 5)
	for _, want := range []int{2, 0} {
		changed, err := RecalculateAll(f.db)
		require.NoError(t, err)
		require.Equal(t, want, changed)
		require.Equal(t, []int{10, 10, 0}, []int{f.stored(right), f.stored(wrong), f.stored(leftover)})
	}
}

// A vote that read the old values may store its total after the new ones are
// saved. Recalculating everyone waits for its lock and corrects it.
func TestSaveValues_ParallelVotesOnMariaDB(t *testing.T) {
	f := onMariaDB(t)
	const users, votes = 5, 8
	var authors []uint
	var comments []models.Comment
	for range users {
		id := f.user()
		authors, comments = append(authors, id), append(comments, f.comment(id, 0, false))
	}
	for value := 2; value <= 4; value++ {
		var wg sync.WaitGroup
		errs := make(chan error, users*votes+2)
		for i, c := range comments {
			for range votes {
				wg.Add(1)
				go func() {
					defer wg.Done()
					err := f.db.Model(&models.Comment{}).Where("id = ?", c.ID).UpdateColumn("score", gorm.Expr("score + 1")).Error
					if err == nil {
						_, err = Recalculate(f.db, authors[i])
					}
					errs <- err
				}()
			}
		}
		values := DefaultValues()
		values[CommentVote] = value
		errs <- SaveValues(f.db, values)
		_, err := RecalculateAll(f.db)
		errs <- err
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		for _, id := range authors {
			require.Equal(t, (value-1)*votes*value, f.stored(id))
		}
	}
}
