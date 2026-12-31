package contribution

import (
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Part is one source's share of a user's points.
type Part struct {
	Count  int `json:"count"`
	Points int `json:"points"`
}

// Breakdown is where a user's contribution points come from.
type Breakdown struct {
	Problems    Part `json:"problems"`
	Contests    Part `json:"contests"`
	Editorials  Part `json:"editorials"`
	Suggestions Part `json:"suggestions"`
	Exams       Part `json:"exams"` // suggested ones
	Tickets     Part `json:"tickets"`
	Comments    Part `json:"comments"`
	Blogs       Part `json:"blogs"`
}

func (b Breakdown) Total() int {
	return b.Problems.Points + b.Contests.Points + b.Editorials.Points + b.Suggestions.Points + b.Exams.Points +
		b.Tickets.Points + b.Comments.Points + b.Blogs.Points
}

// Compute works out the breakdown of the given profiles, or of everyone when
// ids is nil. A profile without contributions is not in the result.
func Compute(tx *gorm.DB, ids []uint, now time.Time) (map[uint]Breakdown, error) {
	values, err := LoadValues(tx)
	if err != nil {
		return nil, err
	}
	result := map[uint]Breakdown{}

	// Each query gives, per profile, the number of items and the number of
	// units (votes or items) that the value is multiplied by.
	for _, source := range []struct {
		value   string
		profile string // column holding the judge_profile id
		units   string
		query   *gorm.DB
		part    func(*Breakdown) *Part
	}{
		{CommentVote, "author_id", "SUM(score)",
			tx.Table("judge_comment").Where("hidden = ?", false),
			func(b *Breakdown) *Part { return &b.Comments }},
		{BlogVote, "ba.profile_id", "SUM(p.score)",
			tx.Table("judge_blogpost p").Joins("JOIN judge_blogpost_authors ba ON ba.blogpost_id = p.id").
				Where("p.visible = ? AND p.publish_on <= ? AND p.organization_id IS NULL", true, now),
			func(b *Breakdown) *Part { return &b.Blogs }},
		{Ticket, "user_id", "COUNT(*)",
			tx.Table("judge_ticket").Where("is_contributive = ?", true),
			func(b *Breakdown) *Part { return &b.Tickets }},
		{EditorialAuthor, "sa.profile_id", "COUNT(*)",
			tx.Table("judge_solution s").Joins("JOIN judge_solution_authors sa ON sa.solution_id = s.id").
				Joins("JOIN judge_problem ON judge_problem.id = s.problem_id AND "+models.PublicProblemSQL).
				Where("s.is_public = ? AND (s.publish_on IS NULL OR s.publish_on <= ?)", true, now),
			func(b *Breakdown) *Part { return &b.Editorials }},
		// The exam itself. Its new problems count as suggested problems; those
		// that were already on the site keep their own suggester.
		{ExamSuggestion, "s.author_id", "COUNT(*)",
			tx.Table("suggestion s").Joins("JOIN exam e ON e.id = s.result_id").
				Where("s.kind = ? AND s.state = ? AND e.is_public = ?", models.SuggestExam, models.SuggestionAccepted, true),
			func(b *Breakdown) *Part { return &b.Exams }},
	} {
		query := source.query
		if ids != nil {
			query = query.Where(source.profile+" IN ?", ids)
		}
		var rows []struct {
			ProfileID uint
			Items     int
			Units     int
		}
		if err := query.Select(source.profile + " AS profile_id, COUNT(*) AS items, " + source.units + " AS units").
			Group(source.profile).Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			b := result[row.ProfileID]
			*source.part(&b) = Part{Count: row.Items, Points: row.Units * values[source.value]}
			result[row.ProfileID] = b
		}
	}

	problems := func(b *Breakdown) *Part { return &b.Problems }
	contests := func(b *Breakdown) *Part { return &b.Contests }
	if err := addAwards(tx, ids, result, []role{
		{"SELECT r.profile_id, r.problem_id AS item_id, ? AS role FROM judge_problem_authors r JOIN judge_problem ON judge_problem.id = r.problem_id",
			"r.profile_id", values[ProblemAuthor], problems},
		{"SELECT r.profile_id, r.problem_id, ? FROM judge_problem_curators r JOIN judge_problem ON judge_problem.id = r.problem_id",
			"r.profile_id", values[ProblemCurator], problems},
		{"SELECT r.profile_id, r.problem_id, ? FROM judge_problem_testers r JOIN judge_problem ON judge_problem.id = r.problem_id",
			"r.profile_id", values[ProblemTester], problems},
		{"SELECT judge_problem.suggester_id, judge_problem.id, ? FROM judge_problem",
			"judge_problem.suggester_id", values[Suggestion], func(b *Breakdown) *Part { return &b.Suggestions }},
	}, models.PublicProblemSQL); err != nil {
		return nil, err
	}
	// An access code does not make a contest private.
	err = addAwards(tx, ids, result, []role{
		{"SELECT r.profile_id, r.contest_id AS item_id, ? AS role FROM judge_contest_authors r JOIN judge_contest c ON c.id = r.contest_id",
			"r.profile_id", values[ContestAuthor], contests},
		{"SELECT r.profile_id, r.contest_id, ? FROM judge_contest_curators r JOIN judge_contest c ON c.id = r.contest_id",
			"r.profile_id", values[ContestCurator], contests},
		{"SELECT r.profile_id, r.contest_id, ? FROM judge_contest_testers r JOIN judge_contest c ON c.id = r.contest_id",
			"r.profile_id", values[ContestTester], contests},
	}, "c.is_visible = 1 AND c.is_private = 0 AND c.is_organization_private = 0 AND c.end_time <= ?", now)
	return result, err
}

// role is one way to earn points on an item. Its query selects the profile, the
// item and, for the ?, the role's place in the list.
type role struct {
	query   string
	profile string
	value   int
	part    func(*Breakdown) *Part
}

// addAwards gives each person one award per item: their role with the highest
// value, or the first of them in the list when values are equal.
func addAwards(tx *gorm.DB, ids []uint, result map[uint]Breakdown, roles []role, counts string, countsArgs ...any) error {
	var queries []string
	var args []any
	for i, r := range roles {
		query := r.query + " WHERE " + r.profile + " IS NOT NULL AND " + counts
		args = append(append(args, i), countsArgs...)
		if ids != nil {
			query += " AND " + r.profile + " IN ?"
			args = append(args, ids)
		}
		queries = append(queries, query)
	}
	var rows []struct {
		ProfileID uint
		ItemID    uint
		Role      int
	}
	if err := tx.Raw(strings.Join(queries, " UNION ALL "), args...).Scan(&rows).Error; err != nil {
		return err
	}
	type key struct{ profile, item uint }
	best := map[key]int{}
	for _, row := range rows {
		k := key{row.ProfileID, row.ItemID}
		old, ok := best[k]
		if better := roles[row.Role].value - roles[old].value; !ok || better > 0 || better == 0 && row.Role < old {
			best[k] = row.Role
		}
	}
	for k, i := range best {
		b := result[k.profile]
		part := roles[i].part(&b)
		part.Count++
		part.Points += roles[i].value
		result[k.profile] = b
	}
	return nil
}

// ExamPeople lists who earns points through an exam, also after it was deleted:
// the person whose suggestion it came from.
func ExamPeople(tx *gorm.DB, examID string) ([]uint, error) {
	var ids []uint
	err := tx.Model(&models.Suggestion{}).Where("kind = ? AND state = ? AND result_id = ?", models.SuggestExam, models.SuggestionAccepted, examID).
		Pluck("author_id", &ids).Error
	return ids, err
}

// ProblemPeople lists the profiles that can earn points through a problem: its
// suggester, authors, curators and testers, and the authors of its editorial.
func ProblemPeople(tx *gorm.DB, problemIDs ...uint) ([]uint, error) {
	var ids []uint
	err := tx.Raw(`
		SELECT suggester_id FROM judge_problem WHERE id IN @ids AND suggester_id IS NOT NULL
		UNION SELECT profile_id FROM judge_problem_authors WHERE problem_id IN @ids
		UNION SELECT profile_id FROM judge_problem_curators WHERE problem_id IN @ids
		UNION SELECT profile_id FROM judge_problem_testers WHERE problem_id IN @ids
		UNION SELECT sa.profile_id FROM judge_solution_authors sa
			JOIN judge_solution s ON s.id = sa.solution_id WHERE s.problem_id IN @ids`,
		map[string]any{"ids": problemIDs}).Scan(&ids).Error
	return ids, err
}
