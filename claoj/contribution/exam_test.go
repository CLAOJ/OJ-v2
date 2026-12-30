package contribution

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func testExams(t *testing.T, f *fixture) {
	user, other := f.user(), f.user()
	suggest := func(author uint, kind, state string, public bool) models.Exam {
		e := models.Exam{Slug: f.name(), Name: "x", CategoryID: 1, Year: 2026, IsPublic: public}
		f.create(&e)
		now := time.Now().UTC()
		f.create(&models.Suggestion{Kind: kind, State: state, AuthorID: author, Title: "x", Content: "{}", Contacts: "[]", Notes: "[]", SentAt: now, ResultID: &e.ID})
		return e
	}
	public := suggest(user, models.SuggestExam, models.SuggestionAccepted, true)
	suggest(user, models.SuggestExam, models.SuggestionAccepted, false)
	// The number of a problem or organization can equal that of an exam.
	suggest(other, models.SuggestProblem, models.SuggestionAccepted, true)
	suggest(other, models.SuggestExam, models.SuggestionWaiting, true)
	f.problem(&user, true, false)

	want := map[uint]Breakdown{user: {Exams: Part{1, 5}, Suggestions: Part{1, 20}}}
	require.Equal(t, want, f.compute())
	require.Equal(t, want, f.compute(user, other))
	require.Equal(t, 25, want[user].Total())
	f.config(`{"exam_suggestion":15}`)
	require.Equal(t, Part{1, 15}, f.compute(user)[user].Exams)

	require.NoError(t, f.db.Delete(&public).Error)
	people, err := ExamPeople(f.db, fmt.Sprint(public.ID))
	require.NoError(t, err)
	require.Equal(t, []uint{user}, people, "also after the exam is gone")
	require.Zero(t, f.compute(user)[user].Exams)
}

func TestExams(t *testing.T)          { testExams(t, onSQLite(t)) }
func TestExamsOnMariaDB(t *testing.T) { testExams(t, onMariaDB(t)) }
