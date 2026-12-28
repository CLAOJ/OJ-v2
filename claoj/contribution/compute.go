package contribution

import (
	"time"

	"gorm.io/gorm"
)

// Part is one source's share of a user's points.
type Part struct {
	Count  int `json:"count"`
	Points int `json:"points"`
}

// Breakdown is where a user's contribution points come from.
type Breakdown struct {
	Suggestions Part `json:"suggestions"`
	Tickets     Part `json:"tickets"`
	Comments    Part `json:"comments"`
	Blogs       Part `json:"blogs"`
}

func (b Breakdown) Total() int {
	return b.Suggestions.Points + b.Tickets.Points + b.Comments.Points + b.Blogs.Points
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
		{Suggestion, "suggester_id", "COUNT(*)",
			tx.Table("judge_problem").
				Where("suggester_id IS NOT NULL AND is_public = ? AND is_organization_private = ?", true, false),
			func(b *Breakdown) *Part { return &b.Suggestions }},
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
	return result, nil
}

// ProblemPeople lists the profiles that can earn points through a problem: its
// suggester, authors, curators and testers, and the authors of its editorial.
func ProblemPeople(tx *gorm.DB, problemID uint) ([]uint, error) {
	var ids []uint
	err := tx.Raw(`
		SELECT suggester_id FROM judge_problem WHERE id = @id AND suggester_id IS NOT NULL
		UNION SELECT profile_id FROM judge_problem_authors WHERE problem_id = @id
		UNION SELECT profile_id FROM judge_problem_curators WHERE problem_id = @id
		UNION SELECT profile_id FROM judge_problem_testers WHERE problem_id = @id
		UNION SELECT sa.profile_id FROM judge_solution_authors sa
			JOIN judge_solution s ON s.id = sa.solution_id WHERE s.problem_id = @id`,
		map[string]any{"id": problemID}).Scan(&ids).Error
	return ids, err
}
