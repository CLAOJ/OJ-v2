package polygon

// plan_test.go is about how a package is scored: which tests stand on their own, which
// form a subtask, what a subtask needs, and what the package says about it.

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

// each is a group whose every test gives its own points.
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
func planOf(t *testing.T, p *Package) ([]Entry, []Message, *Message) {
	plan, err := p.Plan()
	if err != nil {
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal)
		return nil, nil, &bare([]Message{refusal.Message})[0]
	}
	return plan.Entries, bare(plan.Notes), nil
}

func TestSubtasks(t *testing.T) {
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		want   []Entry
		notes  []Message // the messages to show, without their sentences
		refuse *Message  // the refusal, or nil when the package is planned
	}{
		"no points, no groups": {
			tests: []Test{withFiles(1, "", 0), withFiles(2, "", 0)},
			want:  []Entry{{Single: true, Points: 1, Tests: []int{0}}, {Single: true, Points: 1, Tests: []int{1}}},
		},
		"points without groups, zero left out": {
			tests: []Test{fileless(1, "", 0), withFiles(2, "", 4), withFiles(3, "", 6)},
			want: []Entry{
				{Single: true, Points: 4, Tests: []int{1}},
				{Single: true, Points: 6, Tests: []int{2}},
			},
			notes: []Message{note("zero_points", map[string]string{"tests": "1"})},
		},
		"group points, apart, dependency": {
			tests: []Test{
				fileless(1, "0", 0), withFiles(2, "2", 0),
				withFiles(3, "1", 0), withFiles(4, "2", 0),
			},
			groups: []Group{complete("0", 0), complete("1", 30), complete("2", 70, "0", "1")},
			want: []Entry{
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
			want:   []Entry{{Points: 5, Tests: []int{0, 1, 2}, Needs: []int{}}},
		},
		"group and tests differ": {
			tests:  []Test{withFiles(1, "1", 3)},
			groups: []Group{complete("1", 10)},
			want:   []Entry{{Points: 10, Tests: []int{0}, Needs: []int{}}},
			notes: []Message{note("points_differ",
				map[string]string{"group": "1", "points": "10", "tests": "3", "used": "group"})},
		},
		"each test": {
			tests:  []Test{withFiles(1, "e", 1), withFiles(2, "e", 2)},
			groups: []Group{{Name: "e", Policy: eachTest}},
			want: []Entry{
				{Single: true, Points: 1, Tests: []int{0}},
				{Single: true, Points: 2, Tests: []int{1}},
			},
		},
		"no policy": {
			tests:  []Test{withFiles(1, "1", 5), withFiles(2, "1", 5)},
			groups: []Group{{Name: "1"}},
			want:   []Entry{{Points: 10, Tests: []int{0, 1}, Needs: []int{}}},
			notes:  []Message{note("no_policy", map[string]string{"group": "1"})},
		},
		"group without tests is left out": {
			tests:  []Test{withFiles(1, "g", 5)},
			groups: []Group{complete("g", 0), complete("e", 30)},
			want:   []Entry{{Points: 5, Tests: []int{0}, Needs: []int{}}},
			notes:  []Message{note("empty_group", map[string]string{"group": "e"})},
		},
		"the left-out tests are named in order": {
			// high is placed before low, which is worth nothing, so the tests it holds
			// come before the ones of low.
			tests:  []Test{fileless(1, "low", 0), fileless(2, "high", 0), withFiles(3, "mid", 10)},
			groups: []Group{complete("low", 0, "high"), complete("high", 0), complete("mid", 0)},
			want:   []Entry{{Points: 10, Tests: []int{2}, Needs: []int{}}},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1, 2"}),
				note("needs_left_out", map[string]string{"group": "low", "needs": "high"}),
			},
		},
		"decimal points": {
			tests:  []Test{withFiles(1, "", 2.5), withFiles(2, "g", 0.1), withFiles(3, "g", 0.2), withFiles(4, "h", 0)},
			groups: []Group{complete("g", 0), complete("h", 33.33)},
			want: []Entry{
				{Single: true, Points: 2.5, Tests: []int{0}},
				{Points: 0.3, Tests: []int{1, 2}, Needs: []int{}},
				{Points: 33.33, Tests: []int{3}, Needs: []int{}},
			},
		},
		"a group worth too much": {
			tests:  []Test{withFiles(1, "g", 1e6), withFiles(2, "g", 1)},
			groups: []Group{complete("g", 0)},
			refuse: refused("bad_package", map[string]string{"detail": "the group g is worth more than 1000000 points"}),
		},
		"groups without points get the same": {
			tests:  []Test{withFiles(1, "", 0), withFiles(2, "a", 0), withFiles(3, "a", 0), withFiles(4, "e", 0), withFiles(5, "e", 0), withFiles(6, "", 0)},
			groups: []Group{complete("a", 0), each("e", 0), complete("empty", 0)},
			want: []Entry{
				{Points: 33, Tests: []int{0, 5}, Needs: []int{}},
				{Points: 33, Tests: []int{1, 2}, Needs: []int{}},
				{Single: true, Points: 16.5, Tests: []int{3}},
				{Single: true, Points: 16.5, Tests: []int{4}},
			},
			notes: []Message{note("points_shared", map[string]string{"points": "33"}), note("empty_group", map[string]string{"group": "empty"})},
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
		want   []Entry
		notes  []Message
		refuse *Message
	}{
		"needed group first": {
			groups: []Group{complete("a", 30), complete("b", 70, "a")},
			want: []Entry{
				{Points: 30, Tests: []int{0}, Needs: []int{}},
				{Points: 70, Tests: []int{1}, Needs: []int{1}},
			},
		},
		"needed group listed later": {
			groups: []Group{complete("b", 70, "a"), complete("a", 30)},
			want: []Entry{
				{Points: 30, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{0}, Needs: []int{1}},
			},
		},
		"the first group in list order that can be placed": {
			groups: []Group{complete("b", 10, "a"), complete("a", 20), complete("c", 30)},
			want: []Entry{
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
			want:   []Entry{{Points: 100, Tests: []int{1}, Needs: []int{}}},
			notes: []Message{
				note("zero_points", map[string]string{"tests": "1"}),
				note("needs_left_out", map[string]string{"group": "a", "needs": "samples"}),
			},
		},
		"a left-out group passes its own needs on": {
			groups: []Group{complete("s", 0, "a"), complete("a", 30), complete("b", 70, "s")},
			want: []Entry{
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
			want: []Entry{
				{Points: 10, Tests: []int{0}, Needs: []int{}},
				{Points: 20, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{2}, Needs: []int{1, 2}},
			},
			notes: []Message{note("split_group", map[string]string{"group": "e"})},
		},
		"an each-test group stays when a test remains": {
			tests: []Test{
				fileless(1, "e", 0), withFiles(2, "e", 10), withFiles(3, "b", 70),
			},
			groups: []Group{each("e", 0), complete("b", 0, "e")},
			want: []Entry{
				{Points: 10, Tests: []int{1}, Needs: []int{}},
				{Points: 70, Tests: []int{2}, Needs: []int{1}},
			},
			notes: []Message{note("zero_points", map[string]string{"tests": "1"}), note("split_group", map[string]string{"group": "e"})},
		},
		"an each-test group that needs one": {
			tests:  []Test{withFiles(1, "a", 30), withFiles(2, "e", 10), withFiles(3, "e", 20)},
			groups: []Group{complete("a", 0), {Name: "e", Policy: eachTest, DependsOn: []string{"a"}}},
			want: []Entry{
				{Points: 30, Tests: []int{0}, Needs: []int{}},
				{Points: 10, Tests: []int{1}, Needs: []int{1}},
				{Points: 20, Tests: []int{2}, Needs: []int{1}},
			},
			notes: []Message{note("split_group", map[string]string{"group": "e"})},
		},
		"an each-test group tied to nothing that counts": {
			tests:  []Test{withFiles(1, "s", 0), withFiles(2, "e", 10), withFiles(3, "t", 0)},
			groups: []Group{complete("s", 0), {Name: "e", Policy: eachTest, DependsOn: []string{"s"}}, complete("t", 0, "e")},
			want:   []Entry{{Single: true, Points: 10, Tests: []int{1}}},
			notes: []Message{note("zero_points", map[string]string{"tests": "1, 3"}),
				note("needs_left_out", map[string]string{"group": "e", "needs": "s"})},
		},
		"tests on their own do not count as subtasks": {
			tests:  []Test{withFiles(1, "a", 20), withFiles(2, "", 5), withFiles(3, "", 5), withFiles(4, "b", 70)},
			groups: []Group{complete("a", 0), complete("b", 0, "a", "c"), complete("c", 0, "a")},
			want: []Entry{
				{Points: 20, Tests: []int{0}, Needs: []int{}},
				{Single: true, Points: 5, Tests: []int{1}},
				{Single: true, Points: 5, Tests: []int{2}},
				{Points: 70, Tests: []int{3}, Needs: []int{1}},
			},
			notes: []Message{note("empty_group", map[string]string{"group": "c"}),
				note("needs_left_out", map[string]string{"group": "b", "needs": "c"})},
		},
		"the same left-out group needed twice": {
			groups: []Group{complete("samples", 0), complete("a", 100, "samples", "samples")},
			want:   []Entry{{Points: 100, Tests: []int{1}, Needs: []int{}}},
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

func TestPlanChoose(t *testing.T) {
	plan := func(p *Package) Plan {
		got, err := p.Plan()
		require.NoError(t, err)
		return got
	}
	bareTests := []Test{withFiles(1, "", 0), withFiles(2, "", 0)}
	require.True(t, plan(&Package{Tests: bareTests}).Choose)
	require.False(t, plan(&Package{Tests: []Test{withFiles(1, "", 1)}}).Choose)
	require.False(t, plan(&Package{Tests: []Test{withFiles(1, "a", 0)}}).Choose)

	// A checker that gives 2 points to a test of 1 ends in an error.
	scores := plan(&Package{Tests: bareTests, checkerScores: true})
	require.Equal(t, []string{"checker_points"}, messageCodes(scores.Notes))
	require.Empty(t, plan(&Package{Tests: []Test{withFiles(1, "", 1)}, checkerScores: true}).Notes)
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
		made    []Entry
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
			made:   []Entry{{Points: 10, Tests: []int{1}, Needs: []int{}}},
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
