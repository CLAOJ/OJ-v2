package streak

import (
	"testing"
	"time"
)

func d(n int32) Day { return Day(n) }

func pd(n int32) *Day { v := Day(n); return &v }

// solvedEvery returns one problem per day in [from, to], all published at the
// epoch, so each day in the range is a counted solve.
func solvedEvery(from, to int32) []ProblemDays {
	var ps []ProblemDays
	for day := from; day <= to; day++ {
		ps = append(ps, ProblemDays{Published: 0, FirstSolve: pd(day)})
	}
	return ps
}

func TestReplay_NoSolves(t *testing.T) {
	got := Replay(Input{Problems: []ProblemDays{{Published: 0}}, Today: 10})
	if got.Current != 0 || got.Longest != 0 || got.Freezes != 0 || got.State != Normal || got.SolvedToday {
		t.Fatalf("no solves: got %+v, want zero Normal", got)
	}
}

func TestReplay_ConsecutiveDays(t *testing.T) {
	got := Replay(Input{Problems: solvedEvery(1, 5), Today: 5})
	if got.Current != 5 || got.Longest != 5 || !got.SolvedToday {
		t.Fatalf("got %+v, want current 5 longest 5 solvedToday", got)
	}
}

func TestReplay_TodayPendingKeepsStreak(t *testing.T) {
	got := Replay(Input{Problems: solvedEvery(1, 5), Today: 6})
	if got.Current != 5 || got.SolvedToday {
		t.Fatalf("got %+v, want current 5 not solved today", got)
	}
}

func TestReplay_FreezeEarnedAndUsed(t *testing.T) {
	problems := append(solvedEvery(1, 7), ProblemDays{Published: 0, FirstSolve: pd(9)})
	got := Replay(Input{Problems: problems, Today: 9})
	if got.Current != 8 || got.Freezes != 0 {
		t.Fatalf("got %+v, want current 8 freezes 0", got)
	}
	if len(got.FrozenDays) != 1 || got.FrozenDays[0] != d(8) {
		t.Fatalf("frozen days: got %v, want [8]", got.FrozenDays)
	}
}

func TestReplay_FreezeCap(t *testing.T) {
	got := Replay(Input{Problems: solvedEvery(1, 21), Today: 21})
	if got.Current != 21 || got.Freezes != 2 {
		t.Fatalf("got %+v, want current 21 freezes 2", got)
	}
}

func TestReplay_ResetWithoutFreeze(t *testing.T) {
	problems := append(solvedEvery(1, 3), ProblemDays{Published: 0, FirstSolve: pd(5)})
	got := Replay(Input{Problems: problems, Today: 5})
	if got.Current != 1 || got.Longest != 3 {
		t.Fatalf("got %+v, want current 1 longest 3", got)
	}
}

func TestReplay_PauseWhenAllSolved(t *testing.T) {
	problems := []ProblemDays{
		{Published: 0, FirstSolve: pd(1)},
		{Published: 0, FirstSolve: pd(2)},
	}
	got := Replay(Input{Problems: problems, Today: 40})
	if got.State != Paused || got.Current != 2 {
		t.Fatalf("got %+v, want paused current 2", got)
	}
}

func TestReplay_GraceThenSolveThenPause(t *testing.T) {
	problems := []ProblemDays{
		{Published: 0, FirstSolve: pd(1)},
		{Published: 0, FirstSolve: pd(2)},
		{Published: 50, FirstSolve: pd(55)},
	}
	got := Replay(Input{Problems: problems, Today: 60})
	if got.Current != 3 || got.State != Paused {
		t.Fatalf("got %+v, want current 3 paused (no reset in 50-54)", got)
	}
}

func TestReplay_GraceExpires(t *testing.T) {
	problems := []ProblemDays{
		{Published: 0, FirstSolve: pd(1)},
		{Published: 0, FirstSolve: pd(2)},
		{Published: 50},
	}
	got := Replay(Input{Problems: problems, Today: 85})
	if got.State != Normal || got.Current != 0 {
		t.Fatalf("got %+v, want normal current 0", got)
	}
	if got.GraceUntil == nil || *got.GraceUntil != d(80) {
		t.Fatalf("grace until: got %v, want 80", got.GraceUntil)
	}
}

func TestReplay_GraceNotExtended(t *testing.T) {
	problems := []ProblemDays{
		{Published: 0, FirstSolve: pd(1)},
		{Published: 0, FirstSolve: pd(2)},
		{Published: 50},
		{Published: 70},
	}
	got := Replay(Input{Problems: problems, Today: 85})
	if got.GraceUntil == nil || *got.GraceUntil != d(80) {
		t.Fatalf("grace until: got %v, want 80 (not extended by day 70)", got.GraceUntil)
	}
}

func TestReplay_TesterSolvedBeforePublish(t *testing.T) {
	problems := []ProblemDays{
		{Published: 0, FirstSolve: pd(10)},
		{Published: 10, FirstSolve: pd(3)},
	}
	got := Replay(Input{Problems: problems, Today: 12})
	if got.State != Paused || got.Current != 1 {
		t.Fatalf("got %+v, want paused current 1 (pre-publish solve counts)", got)
	}
}

func TestDayOf_Timezone(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		t.Skip("tzdata unavailable:", err)
	}
	dec1 := DayOf(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.UTC)
	if got := DayOf(time.Date(2026, 12, 1, 16, 30, 0, 0, time.UTC), loc); got != dec1 {
		t.Errorf("16:30Z local: got %d, want %d", got, dec1)
	}
	if got := DayOf(time.Date(2026, 12, 1, 17, 30, 0, 0, time.UTC), loc); got != dec1+1 {
		t.Errorf("17:30Z local: got %d, want %d", got, dec1+1)
	}
}
func TestReplay_GrantCoversOutage(t *testing.T) {
	out := Day(20435)
	ps := append(solvedEvery(int32(out)-3, int32(out)-1), // 3-day streak, no freeze earned
		ProblemDays{Published: 0, FirstSolve: pd(int32(out) + 2)},
		ProblemDays{Published: 0}) // unsolved, so the streak never pauses
	got := Replay(Input{Problems: ps, Today: out + 2, Grants: map[Day]int{out: 2}})
	if got.Current != 4 || got.Freezes != 0 || len(got.FrozenDays) != 2 || got.FrozenDays[0] != out || got.FrozenDays[1] != out+1 {
		t.Fatalf("got %+v, want current 4, 0 freezes, frozen [%d %d]", got, out, out+1)
	}
	if got := Replay(Input{Problems: ps, Today: out + 2}); got.Current != 1 {
		t.Fatalf("without grant: got current %d, want 1 (reset)", got.Current)
	}
}
