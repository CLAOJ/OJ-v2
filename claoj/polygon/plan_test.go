package polygon

// plan_test.go decides what the subtasks of a package are: which tests each one
// holds, which earlier ones it needs, and what the package says about it.

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	completeGroup = "complete-group"
	eachTest      = "each-test"
)

// complete is a group the import takes as all-or-nothing, with the groups it needs.
func complete(name string, points float64, on ...string) Group {
	return Group{Name: name, Policy: completeGroup, Points: points, DependsOn: on}
}

// each is a group whose every test is its own subtask.
func each(name string, points float64) Group {
	return Group{Name: name, Policy: eachTest, Points: points}
}

// withFiles is one test the package holds both files for.
func withFiles(index int, group string, points float64) Test {
	return Test{Index: index, Group: group, Points: points,
		Input: fmt.Sprintf("tests/%02d", index), Answer: fmt.Sprintf("tests/%02d.a", index)}
}

// fileless is one test whose files the package leaves out.
func fileless(index int, group string, points float64) Test {
	return Test{Index: index, Group: group, Points: points}
}

// testsForGroups gives every group one test of its own, so a case that lists only
// groups is about the groups and their points.
func testsForGroups(groups []Group) []Test {
	var tests []Test
	for _, g := range groups {
		tests = append(tests, withFiles(len(tests)+1, g.Name, 0))
	}
	return tests
}

// note is a message as a page reads it: a code and its parts, no English sentence.
func note(code string, args map[string]string) Message { return Message{Code: code, Args: args} }

// refused is the message of a refusal, as a page reads it.
func refused(code string, args map[string]string) *Message { return &Message{Code: code, Args: args} }

// bare is every message with its sentence taken off, which is all a page needs.
func bare(messages []Message) []Message {
	var out []Message
	for _, m := range messages {
		m.Text = ""
		out = append(out, m)
	}
	return out
}

// planOf decides the subtasks and reports the messages the package caused, without
// an English sentence in any of them.
func planOf(t *testing.T, p *Package) ([]Subtask, []Message, *Message) {
	got, notes, err := p.Subtasks()
	if err != nil {
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal)
		return nil, nil, &bare([]Message{refusal.Message})[0]
	}
	return got, bare(notes), nil
}

func TestSubtasks(t *testing.T) {
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		want   []Subtask
		notes  []Message // the messages to show, without their sentences
		refuse *Message  // the refusal, or nil when the package is planned
	}{
		"no points, no groups": {
			tests: []Test{withFiles(1, "", 0), withFiles(2, "", 0)},
			want:  []Subtask{{Points: 100, Tests: []int{0, 1}, Needs: []int{}}},
		},
		"points without groups, zero left out": {
			tests: []Test{fileless(1, "", 0), withFiles(2, "", 4), withFiles(3, "", 6)},
			want: []Subtask{
				{Points: 4, Tests: []int{1}, Needs: []int{}},
				{Points: 6, Tests: []int{2}, Needs: []int{}},
			},
			notes: []Message{note("zero_points", map[string]string{"tests": "1"})},
		},
		"group points, apart, dependency": {
			tests: []Test{
				fileless(1, "0", 0), withFiles(2, "2", 0),
				withFiles(3, "1", 0), withFiles(4, "2", 0),
			},
			groups: []Group{complete("0", 0), complete("1", 30), complete("2", 70, "0", "1")},
			want: []Subtask{
				{Points: 30, Tests: []int{2}, Needs: []int{}},
				{Points: 70, Tests: []int{1, 3}, Needs: []int{1}},
			},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1"}),
				note("needs_left_out", map[string]string{"group": "2", "needs": "0"}),
			},
		},
		"group sum keeps its zero test": {
			tests: []Test{
				withFiles(1, "1", 0), withFiles(2, "1", 2.5), withFiles(3, "1", 2.5),
			},
			groups: []Group{complete("1", 0)},
			want:   []Subtask{{Points: 5, Tests: []int{0, 1, 2}, Needs: []int{}}},
		},
		"group and tests differ": {
			tests:  []Test{withFiles(1, "1", 3)},
			groups: []Group{complete("1", 10)},
			want:   []Subtask{{Points: 10, Tests: []int{0}, Needs: []int{}}},
			notes: []Message{note("points_differ",
				map[string]string{"group": "1", "points": "10", "tests": "3", "used": "group"})},
		},
		"each test": {
			tests:  []Test{withFiles(1, "e", 1), withFiles(2, "e", 2)},
			groups: []Group{{Name: "e", Policy: eachTest}},
			want: []Subtask{
				{Points: 1, Tests: []int{0}, Needs: []int{}},
				{Points: 2, Tests: []int{1}, Needs: []int{}},
			},
		},
		"no policy": {
			tests:  []Test{withFiles(1, "1", 5), withFiles(2, "1", 5)},
			groups: []Group{{Name: "1"}},
			want:   []Subtask{{Points: 10, Tests: []int{0, 1}, Needs: []int{}}},
			notes:  []Message{note("no_policy", map[string]string{"group": "1"})},
		},
		"group without tests is left out": {
			tests:  []Test{withFiles(1, "g", 5)},
			groups: []Group{complete("g", 0), complete("e", 30)},
			want:   []Subtask{{Points: 5, Tests: []int{0}, Needs: []int{}}},
			notes:  []Message{note("empty_group", map[string]string{"group": "e"})},
		},
		"the left-out tests are named in order": {
			// high is placed before low, which is worth nothing, so the tests it holds
			// come before the ones of low.
			tests:  []Test{fileless(1, "low", 0), fileless(2, "high", 0), withFiles(3, "mid", 10)},
			groups: []Group{complete("low", 0, "high"), complete("high", 0), complete("mid", 0)},
			want:   []Subtask{{Points: 10, Tests: []int{2}, Needs: []int{}}},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1, 2"}),
				note("needs_left_out", map[string]string{"group": "low", "needs": "high"}),
			},
		},
		"no whole points": {
			tests:  []Test{withFiles(1, "", 2.5), withFiles(2, "", 1)},
			refuse: refused("not_whole", map[string]string{"kind": "test", "name": "1", "points": "2.5"}),
		},
		"whole points of a group": {
			tests:  []Test{withFiles(1, "g", 0)},
			groups: []Group{complete("g", 2.5)},
			refuse: refused("not_whole", map[string]string{"kind": "group", "name": "g", "points": "2.5"}),
		},
		"groups without points": {
			tests:  []Test{fileless(1, "1", 0)},
			groups: []Group{complete("1", 0)},
			refuse: refused("groups_without_points", map[string]string{}),
		},
		"every group is left out": {
			tests:  []Test{withFiles(1, "b", 0)},
			groups: []Group{complete("a", 30), complete("b", 0)},
			refuse: refused("groups_without_points", map[string]string{}),
		},
		"each test, only group's": {
			tests:  []Test{fileless(1, "e", 0)},
			groups: []Group{each("e", 9)},
			refuse: refused("each_test_without_points", map[string]string{"group": "e", "points": "9"}),
		},
		"unknown policy": {
			tests:  []Test{withFiles(1, "1", 5)},
			groups: []Group{{Name: "1", Policy: "best"}},
			refuse: refused("unknown_policy", map[string]string{"group": "1", "policy": "best"}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.refuse != nil {
				require.Equal(t, c.refuse, refusal)
				require.Empty(t, notes)
				require.Empty(t, got)
				return
			}
			require.Nil(t, refusal)
			require.Equal(t, c.want, got)
			require.Equal(t, c.notes, notes)
		})
	}
}

func TestSubtaskNeeds(t *testing.T) {
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		want   []Subtask
		notes  []Message
		refuse *Message
	}{
		"needed group first": {
			groups: []Group{complete("a", 30), complete("b", 70, "a")},
			want: []Subtask{
				{Points: 30, Tests: []int{0}, Needs: []int{}},
				{Points: 70, Tests: []int{1}, Needs: []int{1}},
			},
		},
		"needed group listed later": {
			groups: []Group{complete("b", 70, "a"), complete("a", 30)},
			want: []Subtask{
				{Points: 30, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{0}, Needs: []int{1}},
			},
		},
		"the first group in list order that can be placed": {
			groups: []Group{complete("b", 10, "a"), complete("a", 20), complete("c", 30)},
			want: []Subtask{
				{Points: 20, Tests: []int{1}, Needs: []int{}},
				{Points: 10, Tests: []int{0}, Needs: []int{1}},
				{Points: 30, Tests: []int{2}, Needs: []int{}},
			},
		},
		"a and b need each other": {
			groups: []Group{complete("a", 30, "b"), complete("b", 70, "a")},
			refuse: refused("circular", map[string]string{"groups": "a, b"}),
		},
		"a group that needs itself": {
			groups: []Group{complete("a", 30, "a")},
			refuse: refused("circular", map[string]string{"groups": "a"}),
		},
		"a left-out group is out of the needs": {
			groups: []Group{complete("samples", 0), complete("a", 100, "samples")},
			want:   []Subtask{{Points: 100, Tests: []int{1}, Needs: []int{}}},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1"}),
				note("needs_left_out", map[string]string{"group": "a", "needs": "samples"}),
			},
		},
		"a left-out group passes its own needs on": {
			groups: []Group{complete("s", 0, "a"), complete("a", 30), complete("b", 70, "s")},
			want: []Subtask{
				{Points: 30, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{2}, Needs: []int{1}},
			},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1"}),
				note("needs_left_out", map[string]string{"group": "b", "needs": "s"}),
			},
		},
		"a cycle through a left-out group": {
			groups: []Group{complete("s", 0, "a"), complete("a", 30, "s"), complete("b", 70)},
			refuse: refused("circular", map[string]string{"groups": "s, a"}),
		},
		"an each-test group is every subtask it holds": {
			tests: []Test{
				withFiles(1, "e", 10), withFiles(2, "e", 20), withFiles(3, "b", 70),
			},
			groups: []Group{each("e", 0), complete("b", 0, "e")},
			want: []Subtask{
				{Points: 10, Tests: []int{0}, Needs: []int{}},
				{Points: 20, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{2}, Needs: []int{1, 2}},
			},
		},
		"an each-test group stays when a test remains": {
			tests: []Test{
				fileless(1, "e", 0), withFiles(2, "e", 10), withFiles(3, "b", 70),
			},
			groups: []Group{each("e", 0), complete("b", 0, "e")},
			want: []Subtask{
				{Points: 10, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{2}, Needs: []int{1}},
			},
			notes: []Message{note("zero_points", map[string]string{"tests": "1"})},
		},
		"the same left-out group needed twice": {
			groups: []Group{complete("samples", 0), complete("a", 100, "samples", "samples")},
			want:   []Subtask{{Points: 100, Tests: []int{1}, Needs: []int{}}},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1"}),
				note("needs_left_out", map[string]string{"group": "a", "needs": "samples"}),
			},
		},
		"a group that is not in the package": {
			groups: []Group{complete("a", 100, "x")},
			refuse: refused("unknown_group", map[string]string{"group": "a", "needs": "x"}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			if c.tests == nil {
				c.tests = testsForGroups(c.groups)
			}
			got, notes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.refuse != nil {
				require.Equal(t, c.refuse, refusal)
				require.Empty(t, notes)
				require.Empty(t, got)
				return
			}
			require.Nil(t, refusal)
			require.Equal(t, c.want, got)
			require.Equal(t, c.notes, notes)
		})
	}
}

func TestMissingFilesAreRefused(t *testing.T) {
	scored := func(index int, group, input, answer string) Test {
		return Test{Index: index, Group: group, Points: 10, Input: input, Answer: answer}
	}
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		// refuses is the refusal when a scored test has no file, and made and notes
		// are the subtasks and the messages when none is missing.
		refuses *Message
		made    []Subtask
		notes   []Message
	}{
		"no input": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "", "tests/02.a")},
			refuses: refused("needs_full", map[string]string{"tests": "2"}),
		},
		"no answer": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "tests/02", "")},
			refuses: refused("needs_full", map[string]string{"tests": "2"}),
		},
		"neither": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "", "")},
			refuses: refused("needs_full", map[string]string{"tests": "2"}),
		},
		"many at once": {
			tests: []Test{
				scored(1, "", "", ""), scored(2, "", "tests/02", "tests/02.a"),
				scored(3, "", "", ""), scored(4, "", "tests/04", "tests/04.a"),
			},
			refuses: refused("needs_full", map[string]string{"tests": "1, 3"}),
		},
		"the missing tests are named in order": {
			tests:   []Test{fileless(1, "b", 10), fileless(2, "a", 10)},
			groups:  []Group{complete("a", 10), complete("b", 0, "a")},
			refuses: refused("needs_full", map[string]string{"tests": "1, 2"}),
		},
		"a left-out test may be without files": {
			// The test is worth 0 points, so its group holds no subtask and no file.
			tests:  []Test{{Index: 1, Group: "zero"}, scored(2, "paid", "tests/02", "tests/02.a")},
			groups: []Group{complete("zero", 0), complete("paid", 0)},
			made:   []Subtask{{Points: 10, Tests: []int{1}, Needs: []int{}}},
			notes:  []Message{note("zero_points", map[string]string{"tests": "1"})},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.refuses != nil {
				require.Equal(t, c.refuses, refusal)
				require.Empty(t, notes)
				require.Empty(t, got)
				return
			}
			require.Nil(t, refusal)
			require.Equal(t, c.made, got)
			require.Equal(t, c.notes, notes)
		})
	}
}

func TestStatement(t *testing.T) {
	pdf := func(language string) Statement {
		return Statement{Language: language, Path: "statements/" + language + "/problem.pdf", PDF: true}
	}
	tex := func(language string) Statement {
		return Statement{Language: language, Path: "statements/" + language + "/problem.tex"}
	}
	for name, c := range map[string]struct {
		statements []Statement
		want       Statement
		ok         bool
	}{
		"none":                        {},
		"english pdf":                 {statements: []Statement{pdf("english")}, want: pdf("english"), ok: true},
		"first pdf":                   {statements: []Statement{pdf("english"), pdf("russian")}, want: pdf("english"), ok: true},
		"vietnamese before english":   {statements: []Statement{pdf("english"), pdf("vietnamese")}, want: pdf("vietnamese"), ok: true},
		"any pdf before any latex":    {statements: []Statement{tex("vietnamese"), pdf("english")}, want: pdf("english"), ok: true},
		"latex in the language order": {statements: []Statement{tex("english"), tex("vietnamese")}, want: tex("vietnamese"), ok: true},
		"latex of one language":       {statements: []Statement{tex("english")}, want: tex("english"), ok: true},
		"a pdf of another language":   {statements: []Statement{pdf("russian"), tex("vietnamese")}, want: pdf("russian"), ok: true},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := (&Package{Statements: c.statements}).Statement()
			require.Equal(t, c.ok, ok)
			require.Equal(t, c.want, got)
		})
	}
}
