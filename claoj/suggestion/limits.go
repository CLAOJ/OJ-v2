package suggestion

import (
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxPerDay       = 30
	maxOrgPerDay    = 3 // requests for organizations, withdrawn ones too
	spamWindow      = 90 * 24 * time.Hour
	spamBlock       = 30 * 24 * time.Hour
	organizationGap = 7 * 24 * time.Hour
)

// materialKinds count together: an exam is one suggestion like a problem.
var materialKinds = []string{models.SuggestProblem, models.SuggestExam}

var waitingStates = []string{models.SuggestionWaiting, models.SuggestionAccepting}

// Usage is how much of their limits a person has used.
type Usage struct {
	Waiting      int        `json:"waiting"`
	WaitingMax   int        `json:"waiting_max"`
	Today        int        `json:"today"` // in the last 24 hours
	TodayMax     int        `json:"today_max"`
	TodayUntil   *time.Time `json:"today_until"`   // when the next may be sent, at the daily limit
	BlockedUntil *time.Time `json:"blocked_until"` // after repeated spam
	OrgWaiting   bool       `json:"organization_waiting"`
	OrgAgain     *time.Time `json:"organization_again"` // when to ask again after a refusal, or after too many requests
}

// UsageOf counts what the person sent. trusted is Standing.Trusted.
func UsageOf(tx *gorm.DB, profileID uint, trusted bool, now time.Time) (Usage, error) {
	u := Usage{WaitingMax: 5, TodayMax: maxPerDay}
	var byState []struct {
		State string
		N     int
	}
	if err := tx.Model(&models.Suggestion{}).Select("state, COUNT(*) AS n").
		Where("author_id = ? AND kind IN ?", profileID, materialKinds).Group("state").Scan(&byState).Error; err != nil {
		return u, err
	}
	accepted := 0
	for _, r := range byState {
		switch r.State {
		case models.SuggestionWaiting, models.SuggestionAccepting:
			u.Waiting += r.N
		case models.SuggestionAccepted:
			accepted = r.N
		}
	}
	switch {
	case trusted || accepted >= 5:
		u.WaitingMax = 100
	case accepted >= 1:
		u.WaitingMax = 20
	}

	var recent []time.Time
	if err := tx.Model(&models.Suggestion{}).
		Where("author_id = ? AND kind IN ? AND created_at > ?", profileID, materialKinds, now.Add(-24*time.Hour)).
		Order("created_at DESC").Limit(maxPerDay).Pluck("created_at", &recent).Error; err != nil {
		return u, err
	}
	if u.Today = len(recent); u.Today >= maxPerDay {
		until := recent[maxPerDay-1].Add(24 * time.Hour)
		u.TodayUntil = &until
	}

	// The last mark counts from the one before it, so undoing either lifts the block.
	var spam []time.Time
	if err := tx.Model(&models.Suggestion{}).Where("author_id = ? AND spam_at IS NOT NULL", profileID).
		Order("spam_at DESC").Limit(2).Pluck("spam_at", &spam).Error; err != nil {
		return u, err
	}
	if len(spam) == 2 && spam[0].Sub(spam[1]) <= spamWindow {
		if until := spam[0].Add(spamBlock); until.After(now) {
			u.BlockedUntil = &until
		}
	}

	var orgs []models.Suggestion
	if err := tx.Select("state", "decided_at").
		Where("author_id = ? AND kind = ? AND (state IN ? OR (state = ? AND decided_at > ?))", profileID, models.SuggestOrganization,
			append([]string{models.SuggestionChanges}, waitingStates...), models.SuggestionDeclined, now.Add(-organizationGap)).
		Find(&orgs).Error; err != nil {
		return u, err
	}
	for _, o := range orgs {
		if o.State != models.SuggestionDeclined {
			u.OrgWaiting = true
		} else if again := o.DecidedAt.Add(organizationGap); u.OrgAgain == nil || again.After(*u.OrgAgain) {
			u.OrgAgain = &again
		}
	}
	var asked []time.Time
	if err := tx.Model(&models.Suggestion{}).
		Where("author_id = ? AND kind = ? AND created_at > ?", profileID, models.SuggestOrganization, now.Add(-24*time.Hour)).
		Order("created_at DESC").Limit(maxOrgPerDay).Pluck("created_at", &asked).Error; err != nil {
		return u, err
	}
	if len(asked) == maxOrgPerDay {
		if again := asked[maxOrgPerDay-1].Add(24 * time.Hour); u.OrgAgain == nil || again.After(*u.OrgAgain) {
			u.OrgAgain = &again
		}
	}
	return u, nil
}

// RightState is where an organization stands with the right to create problems.
type RightState struct {
	Request *uint      // that waits for a decision or for changes
	Author  uint       // of Request, a judge_profile id
	Again   *time.Time // when to ask again after a refusal
}

// RightOf reads the requests of the organization for the right to create problems.
func RightOf(tx *gorm.DB, organizationID uint, now time.Time) (RightState, error) {
	var s RightState
	var rows []models.Suggestion
	err := tx.Select("id", "author_id", "state", "decided_at").
		Where("kind = ? AND result_id = ? AND (state IN ? OR (state = ? AND decided_at > ?))", models.SuggestRight, organizationID,
			append([]string{models.SuggestionChanges}, waitingStates...), models.SuggestionDeclined, now.Add(-organizationGap)).
		Order("id").Find(&rows).Error
	for _, r := range rows {
		if r.State != models.SuggestionDeclined {
			s.Request, s.Author = &r.ID, r.AuthorID
		} else if again := r.DecidedAt.Add(organizationGap); s.Again == nil || again.After(*s.Again) {
			s.Again = &again
		}
	}
	return s, err
}

// Refused is why the organization may not ask now, or nil.
func (s RightState) Refused() *Refusal {
	if s.Request != nil {
		return &Refusal{Code: "right_waiting", Text: "a request of this organization is still waiting", Args: map[string]any{"id": *s.Request}}
	}
	if s.Again != nil {
		return &Refusal{Code: "right_again", Text: "this organization cannot ask again yet", Args: map[string]any{"until": s.Again}}
	}
	return nil
}

// RightAsked refuses more than 3 requests for rights by one person in 24 hours.
func RightAsked(tx *gorm.DB, profileID uint, now time.Time) error {
	var asked []time.Time
	if err := tx.Model(&models.Suggestion{}).Where("author_id = ? AND kind = ? AND created_at > ?", profileID, models.SuggestRight, now.Add(-24*time.Hour)).
		Order("created_at DESC").Limit(maxOrgPerDay).Pluck("created_at", &asked).Error; err != nil {
		return err
	}
	if len(asked) == maxOrgPerDay {
		return &Refusal{Code: "right_again", Text: "you asked too often today", Args: map[string]any{"until": asked[maxOrgPerDay-1].Add(24 * time.Hour)}}
	}
	return nil
}

// Refused is why the person may not send one more of the kind now, or nil.
func (u Usage) Refused(kind string) *Refusal {
	limit := func(code, text string, args map[string]any) *Refusal {
		return &Refusal{Code: code, Text: text, Args: args}
	}
	if u.BlockedUntil != nil {
		return limit("blocked", "sending is stopped for a while after suggestions marked as spam", map[string]any{"until": u.BlockedUntil})
	}
	if kind == models.SuggestOrganization {
		if u.OrgWaiting {
			return limit("organization_waiting", "your request is still waiting", nil)
		}
		if u.OrgAgain != nil {
			return limit("organization_again", "you cannot ask again yet", map[string]any{"until": u.OrgAgain})
		}
		return nil
	}
	if kind == models.SuggestRight {
		return nil // see RightOf: it belongs to the organization
	}
	if u.Waiting >= u.WaitingMax {
		return limit("limit_waiting", "too many of your suggestions are waiting for a review", map[string]any{"max": u.WaitingMax})
	}
	if u.TodayUntil != nil {
		return limit("limit_today", "you sent the most suggestions possible in one day", map[string]any{"max": u.TodayMax, "until": u.TodayUntil})
	}
	return nil
}

// LockPerson makes requests of one person wait for each other, so that they
// count what the others wrote.
func LockPerson(tx *gorm.DB, profileID uint) error {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&models.Profile{}, profileID).Error
}
