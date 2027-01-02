package polygon

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

const (
	// longestText is what the longest message, a list of 20 long names, may take.
	longestText  = 5000
	longNameSize = 100000
)

func requireShort(t *testing.T, m Message) {
	t.Helper()
	require.LessOrEqual(t, utf8.RuneCountInString(m.Text), longestText, m.Code)
	for name, arg := range m.Args {
		require.LessOrEqual(t, utf8.RuneCountInString(arg), longestText, "%s: %s", m.Code, name)
	}
}

// messagesOf is every message a package gives, its refusal too.
func messagesOf(t *testing.T, p *Package, err error) []Message {
	t.Helper()
	var notes, more []Message
	if err == nil {
		notes = p.Notes
		var plan Plan
		plan, err = p.Plan()
		more = plan.Notes
	}
	all := append(append([]Message{}, notes...), more...)
	if err != nil {
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal)
		all = append(all, refusal.Message)
	}
	return all
}

func codesOf(messages []Message) []string {
	codes := messageCodes(messages)
	return append([]string{}, codes...)
}

func TestReadMessagesStayShort(t *testing.T) {
	long := strings.Repeat("n", longNameSize)
	good := polygonXML(testsetXML(testsMixed, groupsTwo), checkerTestlibCpp+interactorCpp)
	for name, c := range map[string]struct{ old, new, code string }{
		"testset":        {`</judging>`, `<testset name="` + long + `"/></judging>`, "extra_testset"},
		"input file":     {`input-file=""`, `input-file="` + long + `"`, "io_with_interactor"},
		"testset names":  {`<testset name="tests">`, `<testset name="` + long + `"/><testset name="a">`, "testsets_unnamed"},
		"resource":       {`<file path="files/testlib.h" type="h.g++"/>`, `<file path="` + long + `"><assets><asset name="solution"/></assets></file>`, "compiled_with"},
		"statement":      {`statements/english/problem.tex`, long, "bad_package"},
		"checker":        {`files/check.cpp`, long, "bad_package"},
		"interactor":     {`files/int.cpp`, long, "bad_package"},
		"pattern":        {`tests/%02d<`, long + `%d<`, "bad_package"},
		"no pattern":     {`tests/%02d<`, long + `<`, "bad_package"},
		"test count":     {`<test-count>2`, `<test-count>` + long, "bad_package"},
		"time limit":     {`<time-limit>1500`, `<time-limit>` + long, "bad_package"},
		"test points":    {`points="10.0"`, `points="` + long + `"`, "bad_package"},
		"group points":   {`points="30.0"`, `points="` + long + `"`, "bad_package"},
		"a group twice":  {`<groups>`, `<groups><group name="` + long + `"/><group name="` + long + `"/>`, "bad_package"},
		"group's points": {`<groups>`, `<groups><group name="` + long + `" points="x"/>`, "bad_package"},
		"broken xml":     {`</problem>`, `</` + long + `>`, "bad_package"},
		"unknown needs":  {`<dependency group="0"/>`, `<dependency group="` + long + `"/>`, "unknown_group"},
		"unknown policy": {`points="30.0" points-policy="complete-group"`, `points="30.0" points-policy="` + long + `"`, "unknown_policy"},
	} {
		t.Run(name, func(t *testing.T) {
			require.Contains(t, good, c.old)
			pkg, err := Read(writeTree(t, polygonFiles(strings.Replace(good, c.old, c.new, 1)), ""))
			messages := messagesOf(t, pkg, err)
			require.Contains(t, codesOf(messages), c.code)
			for _, m := range messages {
				requireShort(t, m)
			}
		})
	}

	var refusal *Refusal
	require.ErrorAs(t, Unpack(context.Background(), zipOf(t, strings.Repeat("n", 60000)), filepath.Join(t.TempDir(), "out")), &refusal)
	requireShort(t, refusal.Message)
	requireShort(t, missingFile("checker", long).Message)
	requireShort(t, BadFile("checker", long, "the reason").Message)
}

func TestPlanMessagesStayShort(t *testing.T) {
	long := strings.Repeat("n", longNameSize)
	var ring []Group
	for i := range 100 {
		ring = append(ring, complete(long+strconv.Itoa(i), 1, long+strconv.Itoa((i+1)%100)))
	}
	many := func(size int, points float64) []Test {
		tests := make([]Test, size)
		for i := range tests {
			tests[i] = fileless(i+1, "", points)
		}
		return tests
	}
	for code, p := range map[string]*Package{
		"no_policy":                {Tests: []Test{withFiles(1, long, 1)}, Groups: []Group{{Name: long}}},
		"empty_group":              {Tests: []Test{withFiles(1, "a", 1)}, Groups: []Group{complete("a", 1), complete(long, 1)}},
		"points_differ":            {Tests: []Test{withFiles(1, long, 1)}, Groups: []Group{complete(long, 2)}},
		"needs_left_out":           {Tests: []Test{withFiles(1, "a", 1)}, Groups: []Group{complete("a", 1, long), complete(long, 0)}},
		"split_group":              {Tests: []Test{withFiles(1, long, 1), withFiles(2, "a", 1)}, Groups: []Group{each(long, 0), complete("a", 0, long)}},
		"each_test_without_points": {Tests: []Test{withFiles(1, long, 0)}, Groups: []Group{each(long, 5)}},
		"circular":                 {Tests: testsForGroups(ring), Groups: ring},
		"zero_points":              {Tests: append(many(9999, 0), withFiles(10000, "", 1))},
		"needs_full":               {Tests: many(10000, 1)},
	} {
		t.Run(code, func(t *testing.T) {
			messages := messagesOf(t, p, nil)
			require.Contains(t, codesOf(messages), code)
			for _, m := range messages {
				requireShort(t, m)
			}
		})
	}
}

func TestListsAreCut(t *testing.T) {
	numbers := make([]int, 21)
	for i := range numbers {
		numbers[i] = i + 1
	}
	whole := "1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20"
	require.Equal(t, whole, numbersText(numbers[:20]))
	require.Equal(t, whole+", …", numbersText(numbers))
}

func TestNotesAreLimited(t *testing.T) {
	old := maxNotes
	defer func() { maxNotes = old }()
	maxNotes = 3

	// Two assets of one file are one note.
	file := `<file path="g.h"><assets><asset name="solution"/><asset name="solution"/></assets></file>`
	extra := `<testset name="x"/>`
	read := func(testsets, files int) *Package {
		xml := polygonXML(testsetXML(`<test group="1"/>`+`<test points="1"/>`, `<group name="1"/>`)+strings.Repeat(extra, testsets), "")
		xml = strings.Replace(xml, `<file path="files/testlib.h" type="h.g++"/>`, strings.Repeat(file, files), 1)
		p, err := Read(writeTree(t, polygonFiles(xml), ""))
		require.NoError(t, err)
		// The package holds the files of its first test only.
		p.Tests[1].Input, p.Tests[1].Answer = p.Tests[0].Input, p.Tests[0].Answer
		return p
	}

	p := read(1, 1)
	require.Equal(t, []string{"extra_testset", "compiled_with"}, codesOf(p.Notes))
	plan, err := p.Plan()
	require.NoError(t, err)
	require.Equal(t, []string{"no_policy"}, codesOf(plan.Notes), "zero_points is over the limit of both together")

	p = read(5, 1)
	require.Equal(t, []string{"extra_testset", "extra_testset", "extra_testset"}, codesOf(p.Notes))
	plan, err = p.Plan()
	require.NoError(t, err)
	require.Empty(t, plan.Notes)
}

func TestReadRefusesLongAndDeepPaths(t *testing.T) {
	for _, path := range []string{strings.Repeat("a", maxEntryName+1), strings.Repeat("a/", maxEntryDepth) + "a", strings.Repeat(`a\`, maxEntryDepth) + "a"} {
		_, _, err := (&Package{}).at(t.TempDir(), path)
		require.ErrorContains(t, err, "too long or too deep")
	}
	_, there, err := (&Package{}).at(t.TempDir(), strings.Repeat("a/", maxEntryDepth-1)+"a")
	require.NoError(t, err)
	require.False(t, there)
}

func TestStatementsAreLimited(t *testing.T) {
	old := maxStatements
	defer func() { maxStatements = old }()
	dir := writeTree(t, polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), "")), "") // 2 statements
	maxStatements = 2
	_, err := Read(dir)
	require.NoError(t, err)
	maxStatements = 1
	_, err = Read(dir)
	var refusal *Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "bad_package", refusal.Code)
	require.ErrorContains(t, err, "more than the 1 statements")
}

// TestHonestNeedsFit is 10 each-test groups of 50 tests, each needing all earlier ones.
func TestHonestNeedsFit(t *testing.T) {
	p := &Package{}
	for g := range 10 {
		group := each(strconv.Itoa(g), 0)
		for before := range g {
			group.DependsOn = append(group.DependsOn, strconv.Itoa(before))
		}
		p.Groups = append(p.Groups, group)
		for range 50 {
			p.Tests = append(p.Tests, withFiles(len(p.Tests)+1, group.Name, 1))
		}
	}
	plan, err := p.Plan()
	require.NoError(t, err)
	require.Len(t, plan.Entries, 500)
}

func TestNeedsAreLimited(t *testing.T) {
	old := maxNeeds
	defer func() { maxNeeds = old }()
	// Two subtasks that each need the same three.
	p := &Package{
		Tests:  []Test{withFiles(1, "a", 1), withFiles(2, "a", 1), withFiles(3, "a", 1), withFiles(4, "b", 1), withFiles(5, "b", 1)},
		Groups: []Group{each("a", 0), {Name: "b", Policy: "each-test", DependsOn: []string{"a"}}},
	}
	maxNeeds = 6
	plan, err := p.Plan()
	require.NoError(t, err)
	require.Equal(t, []int{1, 2, 3}, plan.Entries[4].Needs)

	maxNeeds = 5
	_, err = p.Plan()
	var refusal *Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "bad_package", refusal.Code)
	require.ErrorContains(t, err, "more than the 5")
}
