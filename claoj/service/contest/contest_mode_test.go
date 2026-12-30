package contest

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestContestMode(t *testing.T) {
	setupContestDB(t)
	s := NewContestService()
	author := newProfile(t, "author")
	start := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	made, err := s.CreateContest(CreateContestRequest{Key: "c", Name: "C", StartTime: start, EndTime: start.Add(time.Hour), FormatName: "default",
		AuthorIDs: []uint{author.ID}, Strict: true, DelayedResults: true})
	require.NoError(t, err)
	mode := func(key string) (bool, bool, string) {
		got, err := s.GetContest(GetContestRequest{ContestKey: key})
		require.NoError(t, err)
		return got.Strict, got.DelayedResults, got.Counted
	}
	is := func(key string, strict, delayed bool, counted string) {
		t.Helper()
		a, b, c := mode(key)
		require.Equal(t, []any{strict, delayed, counted}, []any{a, b, c})
	}
	is("c", true, true, "last")

	update := func(r UpdateContestRequest) error {
		r.ContestKey = "c"
		_, err := s.UpdateContest(r)
		return err
	}
	best, bad := "best", "first"
	require.NoError(t, update(UpdateContestRequest{Counted: &best}))
	require.ErrorIs(t, update(UpdateContestRequest{Counted: &bad}), ErrInvalidCounted)
	require.NoError(t, update(UpdateContestRequest{Name: strp("other"), Unlisted: bp(true)}))
	is("c", true, true, "best")

	_, err = s.CloneContest(CloneContestRequest{SourceKey: "c", NewKey: "copy", NewName: "Copy"})
	require.NoError(t, err)
	is("copy", true, true, "best")
	copied, err := s.GetContest(GetContestRequest{ContestKey: "copy"})
	require.NoError(t, err)
	require.True(t, copied.Unlisted)

	// A rated contest is not cloned into another one inside an organization.
	for key, private := range map[string]bool{"open": false, "inside": true} {
		require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", made.ID).Updates(map[string]any{"is_rated": true, "is_organization_private": private}).Error)
		again, err := s.CloneContest(CloneContestRequest{SourceKey: "c", NewKey: key, NewName: key})
		require.NoError(t, err)
		require.Equal(t, !private, again.IsRated)
	}

	part := models.ContestParticipation{ContestID: made.ID, UserID: author.ID}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&part).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: 1, ProblemID: 1, ParticipationID: part.ID}).Error)
	last := "last"
	require.ErrorIs(t, update(UpdateContestRequest{Counted: &last}), ErrResultsModeSettled)
	require.ErrorIs(t, update(UpdateContestRequest{DelayedResults: bp(false)}), ErrResultsModeSettled)
	require.NoError(t, update(UpdateContestRequest{Strict: bp(false), DelayedResults: bp(true), Counted: &best}), "the form sends them all")
	is("c", false, true, "best")
}
