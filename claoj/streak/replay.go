// Package streak implements the daily solving streak rules: a pure replay over
// one user's first-solve days and problem publish days, and the DB-backed
// refresh that stores its result.
package streak

import "time"

const (
	// FreezeEvery is the streak length that earns one freeze.
	FreezeEvery = 7
	// FreezeCap is the most freezes a user can hold.
	FreezeCap = 2
	// GraceDays is how long a returning student is exempt after new problems
	// appear, counted from the first new problem's publish day.
	GraceDays = 30
	// freezeWindow is how many days of frozen history are kept.
	freezeWindow = 365
)

// Day is a calendar day, as days since 1970-01-01.
type Day int32

// Time returns the day as UTC midnight.
func (d Day) Time() time.Time { return time.Unix(int64(d)*86400, 0).UTC() }

// DayOf returns the calendar day t falls on in loc (UTC if loc is nil).
func DayOf(t time.Time, loc *time.Location) Day {
	if loc == nil {
		loc = time.UTC
	}
	y, m, d := t.In(loc).Date()
	return Day(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// ProblemDays is one currently public problem: its publish day and the user's
// first AC day on it (nil when unsolved).
type ProblemDays struct {
	Published  Day
	FirstSolve *Day
}

// Input is everything Replay needs.
type Input struct {
	Problems []ProblemDays
	Today    Day
	// Grants are site-wide freeze giveaways: extra freezes added at the start
	// of that day, above FreezeCap.
	Grants map[Day]int
}

// State is the streak's mode.
type State string

const (
	Normal State = "normal"
	Paused State = "paused"
	Grace  State = "grace"
)

// Result is the replayed streak state.
type Result struct {
	Current      int
	Longest      int
	Freezes      int
	State        State
	GraceUntil   *Day
	FrozenDays   []Day
	LastSolveDay *Day
	SolvedToday  bool
}

// Replay applies the streak rules from the user's first solve day to Today.
func Replay(in Input) Result {
	res := Result{State: Normal}

	solved := map[Day]bool{}
	var first *Day
	for _, p := range in.Problems {
		if p.FirstSolve == nil {
			continue
		}
		solved[*p.FirstSolve] = true
		if fs := *p.FirstSolve; first == nil || fs < *first {
			first = &fs
		}
	}
	if first == nil || *first > in.Today {
		res.SolvedToday = solved[in.Today]
		return res
	}

	state := Normal
	var pausedSince Day
	for day := *first; day <= in.Today; day++ {
		res.Freezes += in.Grants[day]
		if state == Paused {
			if pub, ok := firstNewUnsolved(in.Problems, pausedSince, day); ok {
				state = Grace
				until := pub + GraceDays
				res.GraceUntil = &until
			}
		}
		if state == Grace && res.GraceUntil != nil && day > *res.GraceUntil {
			state = Normal
		}

		if solved[day] {
			res.Current++
			if res.Current > res.Longest {
				res.Longest = res.Current
			}
			if res.Current%FreezeEvery == 0 && res.Freezes < FreezeCap {
				res.Freezes++
			}
			if solvedAll(in.Problems, day) {
				state = Paused
				pausedSince = day
			}
		} else if day < in.Today && state == Normal {
			if res.Freezes > 0 {
				res.Freezes--
				res.FrozenDays = append(res.FrozenDays, day)
			} else {
				res.Current = 0
			}
		}
	}

	res.State = state
	res.SolvedToday = solved[in.Today]
	if solved[in.Today] {
		last := in.Today
		res.LastSolveDay = &last
	} else {
		for day := in.Today - 1; day >= *first; day-- {
			if solved[day] {
				last := day
				res.LastSolveDay = &last
				break
			}
		}
	}

	// Keep only the frozen days a year's worth of API output can show.
	keepFrom := in.Today - (freezeWindow - 1)
	kept := res.FrozenDays[:0]
	for _, day := range res.FrozenDays {
		if day >= keepFrom {
			kept = append(kept, day)
		}
	}
	res.FrozenDays = kept

	return res
}

// firstNewUnsolved returns the earliest publish day in (since, upTo] of a
// problem still unsolved at upTo.
func firstNewUnsolved(problems []ProblemDays, since, upTo Day) (Day, bool) {
	var best Day
	found := false
	for _, p := range problems {
		if p.Published <= since || p.Published > upTo {
			continue
		}
		if p.FirstSolve != nil && *p.FirstSolve <= upTo {
			continue
		}
		if !found || p.Published < best {
			best, found = p.Published, true
		}
	}
	return best, found
}

// solvedAll reports whether every problem published by day has been solved by
// day (per problem: a tester's pre-publish solve counts once published).
func solvedAll(problems []ProblemDays, day Day) bool {
	for _, p := range problems {
		if p.Published > day {
			continue
		}
		if p.FirstSolve == nil || *p.FirstSolve > day {
			return false
		}
	}
	return true
}