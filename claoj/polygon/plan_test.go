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

// planOf decides the subtasks and reports the codes of the messages they cause.
func planOf(t *testing.T, p *Package) ([]Subtask, []string, *Refusal) {
	got, notes, err := p.Subtasks()
	if err != nil {
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal)
		return nil, nil, refusal
	}
	return got, messageCodes(notes), nil
}

func TestSubtasks(t *testing.T) {
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		want   []Subtask
		codes  []string // the messages to show
		refuse string   // the refusal, or "" when the package is planned
	}{
		"no points, no groups": {
			tests: []Test{withFiles(1, "", 0), withFiles(2, "", 0)},
			want:  []Subtask{{Points: 100, Tests: []int{0, 1}}},
		},
		"points without groups, zero left out": {
			tests: []Test{fileless(1, "", 0), withFiles(2, "", 4), withFiles(3, "", 6)},
			want:  []Subtask{{Points: 4, Tests: []int{1}}, {Points: 6, Tests: []int{2}}},
			codes: []string{"zero_points"},
		},
		"group points, apart, dependency": {
			tests: []Test{
				fileless(1, "0", 0), withFiles(2, "2", 0),
				withFiles(3, "1", 0), withFiles(4, "2", 0),
			},
			groups: []Group{complete("0", 0), complete("1", 30), complete("2", 70, "0", "1")},
			want:   []Subtask{{Points: 30, Tests: []int{2}}, {Points: 70, Tests: []int{1, 3}, Needs: []int{1}}},
			codes:  []string{"zero_points", "needs_left_out"},
		},
		"group sum keeps its zero test": {
			tests: []Test{
				withFiles(1, "1", 0), withFiles(2, "1", 2.5), withFiles(3, "1", 2.5),
			},
			groups: []Group{complete("1", 0)},
			want:   []Subtask{{Points: 5, Tests: []int{0, 1, 2}}},
		},
		"group and tests differ": {
			tests:  []Test{withFiles(1, "1", 3)},
			groups: []Group{complete("1", 10)},
			want:   []Subtask{{Points: 10, Tests: []int{0}}},
			codes:  []string{"points_differ"},
		},
		"each test": {
			tests:  []Test{withFiles(1, "e", 1), withFiles(2, "e", 2)},
			groups: []Group{{Name: "e", Policy: eachTest}},
			want:   []Subtask{{Points: 1, Tests: []int{0}}, {Points: 2, Tests: []int{1}}},
		},
		"no policy": {
			tests:  []Test{withFiles(1, "1", 5), withFiles(2, "1", 5)},
			groups: []Group{{Name: "1"}},
			want:   []Subtask{{Points: 10, Tests: []int{0, 1}}},
			codes:  []string{"no_policy"},
		},
		"group without tests is left out": {
			tests:  []Test{withFiles(1, "g", 5)},
			groups: []Group{complete("g", 0), complete("e", 30)},
			want:   []Subtask{{Points: 5, Tests: []int{0}}},
			codes:  []string{"empty_group"},
		},
		"no whole points": {
			tests:  []Test{withFiles(1, "", 2.5), withFiles(2, "", 1)},
			refuse: "not_whole",
		},
		"groups without points": {
			tests:  []Test{fileless(1, "1", 0)},
			groups: []Group{complete("1", 0)},
			refuse: "groups_without_points",
		},
		"each test, only group's": {
			tests:  []Test{fileless(1, "e", 0)},
			groups: []Group{each("e", 9)},
			refuse: "each_test_without_points",
		},
		"unknown policy": {
			tests:  []Test{withFiles(1, "1", 5)},
			groups: []Group{{Name: "1", Policy: "best"}},
			refuse: "unknown_policy",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, codes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.refuse != "" {
				require.NotNil(t, refusal, "expected a refusal")
				require.Equal(t, c.refuse, refusal.Code)
				return
			}
			require.Nil(t, refusal)
			require.Equal(t, c.want, got)
			require.Equal(t, c.codes, codes)
		})
	}
}

func TestSubtaskNeeds(t *testing.T) {
	for name, c := range map[string]struct {
		tests  []Test
		groups []Group
		want   []Subtask
		codes  []string
		refuse string
	}{
		"needed group first": {
			groups: []Group{complete("a", 30), complete("b", 70, "a")},
			want:   []Subtask{{Points: 30, Tests: []int{0}}, {Points: 70, Tests: []int{1}, Needs: []int{1}}},
		},
		"needed group listed later": {
			groups: []Group{complete("b", 70, "a"), complete("a", 30)},
			want:   []Subtask{{Points: 30, Tests: []int{1}}, {Points: 70, Tests: []int{0}, Needs: []int{1}}},
		},
		"a and b need each other": {
			groups: []Group{complete("a", 30, "b"), complete("b", 70, "a")},
			refuse: "circular",
		},
		"a group that needs itself": {
			groups: []Group{complete("a", 30, "a")},
			refuse: "circular",
		},
		"a left-out group is out of the needs": {
			groups: []Group{complete("samples", 0), complete("a", 100, "samples")},
			want:   []Subtask{{Points: 100, Tests: []int{1}}},
			codes:  []string{"zero_points", "needs_left_out"},
		},
		"a left-out group passes its own needs on": {
			groups: []Group{complete("s", 0, "a"), complete("a", 30), complete("b", 70, "s")},
			want:   []Subtask{{Points: 30, Tests: []int{1}}, {Points: 70, Tests: []int{2}, Needs: []int{1}}},
			codes:  []string{"zero_points", "needs_left_out"},
		},
		"a cycle through a left-out group": {
			groups: []Group{complete("s", 0, "a"), complete("a", 30, "s"), complete("b", 70)},
			refuse: "circular",
		},
		"an each-test group is every subtask it holds": {
			tests: []Test{
				withFiles(1, "e", 10), withFiles(2, "e", 20), withFiles(3, "b", 70),
			},
			groups: []Group{each("e", 0), complete("b", 0, "e")},
			want: []Subtask{
				{Points: 10, Tests: []int{0}}, {Points: 20, Tests: []int{1}},
				{Points: 70, Tests: []int{2}, Needs: []int{1, 2}},
			},
		},
		"an each-test group stays when a test remains": {
			tests: []Test{
				fileless(1, "e", 0), withFiles(2, "e", 10), withFiles(3, "b", 70),
			},
			groups: []Group{each("e", 0), complete("b", 0, "e")},
			want: []Subtask{
				{Points: 10, Tests: []int{1}}, {Points: 70, Tests: []int{2}, Needs: []int{1}},
			},
			codes: []string{"zero_points"},
		},
		"the same left-out group needed twice": {
			groups: []Group{complete("samples", 0), complete("a", 100, "samples", "samples")},
			want:   []Subtask{{Points: 100, Tests: []int{1}}},
			codes:  []string{"zero_points", "needs_left_out"},
		},
		"a group that is not in the package": {
			groups: []Group{complete("a", 100, "x")},
			refuse: "unknown_group",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if c.tests == nil {
				c.tests = testsForGroups(c.groups)
			}
			got, codes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.refuse != "" {
				require.NotNil(t, refusal, "expected a refusal")
				require.Equal(t, c.refuse, refusal.Code)
				return
			}
			require.Nil(t, refusal)
			require.Equal(t, c.want, got)
			require.Equal(t, c.codes, codes)
		})
	}
}

func TestMissingFilesAreRefused(t *testing.T) {
	scored := func(index int, group, input, answer string) Test {
		return Test{Index: index, Group: group, Points: 10, Input: input, Answer: answer}
	}
	for name, c := range map[string]struct {
		tests   []Test
		groups  []Group
		missing string // the tests the refusal names, or "" when nothing is refused
	}{
		"no input": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "", "tests/02.a")},
			missing: "2",
		},
		"no answer": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "tests/02", "")},
			missing: "2",
		},
		"neither": {
			tests:   []Test{scored(1, "", "tests/01", "tests/01.a"), scored(2, "", "", "")},
			missing: "2",
		},
		"both missing at once": {
			tests:   []Test{scored(1, "", "", ""), scored(2, "", "tests/02", "tests/02.a"), scored(3, "", "", ""), scored(4, "", "tests/04", "tests/04.a")},
			missing: "1, 3",
		},
		"a left-out test may be without files": {
			// The test is worth 0 points, so its group holds no subtask and no file.
			tests: []Test{
				{Index: 1, Group: "zero"},
				scored(2, "paid", "tests/02", "tests/02.a"),
			},
			groups:  []Group{complete("zero", 0), complete("paid", 0)},
			missing: "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, codes, refusal := planOf(t, &Package{Tests: c.tests, Groups: c.groups})
			if c.missing == "" {
				require.Nil(t, refusal)
				require.Equal(t, []Subtask{{Points: 10, Tests: []int{1}}}, got)
				require.Equal(t, []string{"zero_points"}, codes)
				return
			}
			require.NotNil(t, refusal, "expected a refusal")
			require.Equal(t, "needs_full", refusal.Code)
			require.Equal(t, map[string]string{"tests": c.missing}, refusal.Args)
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
