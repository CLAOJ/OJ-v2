package polygon

// plan.go decides what the tests of a package are scored as: tests on their own, and
// subtasks with the earlier ones their points depend on. The judge numbers subtasks
// from 1, does not count the tests between them, and only waits for earlier ones, so
// a group another group needs is placed first, and a group that is worth nothing
// holds nothing.

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
)

const (
	policyCompleteGroup = "complete-group"
	policyEachTest      = "each-test"
	// The kinds a message names, so a page can word one code in either language.
	kindGroup = "group"
	kindTests = "tests"
	// sharedPoints is what groups without any points are worth together.
	sharedPoints = 100
	// maxPoints is what a test or a subtask is worth at most.
	maxPoints = 1e6
	// pointsTolerance is how far apart two totals may be and still be the same.
	pointsTolerance = 1e-9
)

// maxNeeds limits the needs of all subtasks together: every test of an each-test group
// repeats the needs of the group. A variable so a test can shrink it.
var maxNeeds = 300000

// statementLanguages are the languages the import prefers, in order; problem.xml
// names them as lower-case English words.
var statementLanguages = []string{"vietnamese", "english"}

// Entry is one thing that gives points: a test on its own, or a subtask, whose tests
// score together once the subtasks it needs are right. Tests holds positions in
// Package.Tests, and Needs numbers of subtasks.
type Entry struct {
	Single bool
	Points float64
	Tests  []int
	Needs  []int
}

// Plan is how a package is scored.
type Plan struct {
	Entries []Entry
	Notes   []Message // with those of the package at most maxNotes
	// Choose says that the package has neither points nor groups: whether a partly
	// right solution gets points is for the setter to choose.
	Choose bool
}

// piece is one test or subtask a unit holds.
type piece struct {
	points float64
	tests  []int
}

// unit is one group of tests, or the tests that have no group. It holds no piece
// when it is worth nothing.
type unit struct {
	name   string
	each   bool     // every piece is one test that gives its own points
	needs  []string // groups problem.xml names, which are not looked up until later
	pieces []piece
}

// Plan decides how the package is scored. A test that is scored and has no file of
// its own is refused.
func (p *Package) Plan() (Plan, error) {
	plan, err := p.plan()
	if err != nil {
		return Plan{}, err
	}
	missing := map[int]bool{}
	for _, entry := range plan.Entries {
		for _, i := range entry.Tests {
			if p.Tests[i].Input == "" || p.Tests[i].Answer == "" {
				missing[p.Tests[i].Index] = true
			}
		}
	}
	if len(missing) > 0 {
		tests := ascending(missing, len(p.Tests))
		text := numbersText(tests)
		subject, verb, pronoun := testsOf(tests)
		return Plan{}, refusal(codeNeedsFull,
			fmt.Sprintf("%s %s scored and the package holds no file for %s: %s", subject, verb, pronoun, needFullPackage),
			map[string]string{"tests": text})
	}
	plan.Notes = plan.Notes[:min(len(plan.Notes), max(0, maxNotes-len(p.Notes)))]
	return plan, nil
}

// Statement is the statement the import uses: a PDF in Vietnamese, else in
// English, else the first, and the same order among the LaTeX sources when the
// package holds no PDF.
func (p *Package) Statement() (Statement, bool) {
	for _, pdf := range []bool{true, false} {
		for _, language := range statementLanguages {
			for _, st := range p.Statements {
				if st.PDF == pdf && st.Language == language {
					return st, true
				}
			}
		}
		for _, st := range p.Statements {
			if st.PDF == pdf {
				return st, true
			}
		}
	}
	return Statement{}, false
}

func (p *Package) plan() (Plan, error) {
	units, notes, choose, err := p.units()
	if err != nil {
		return Plan{}, err
	}

	byName := map[string]int{}
	for i, u := range units {
		byName[u.name] = i
	}
	for _, u := range units {
		for _, on := range u.needs {
			if _, known := byName[on]; !known {
				return Plan{}, unknownGroup(u.name, on)
			}
		}
	}
	ordered, stuck := place(units, byName)
	if len(stuck) > 0 {
		return Plan{}, circular(units, stuck)
	}

	// Every unit is placed, so a unit comes after every unit it needs, and the needs
	// of a group worth nothing are known by the time it is placed.
	waits := make([]map[int]bool, len(units)) // the units with points each unit waits for
	tied := make([]bool, len(units))          // it waits for a unit, or one waits for it
	for _, i := range ordered {
		waits[i] = map[int]bool{}
		for _, on := range units[i].needs {
			j := byName[on]
			if len(units[j].pieces) > 0 {
				waits[i][j] = true
				continue
			}
			// A group worth nothing has nothing to wait for, so what it needs
			// becomes what the group that needs it needs.
			notes = append(notes, needsLeftOut(units[i].name, units[j].name))
			maps.Copy(waits[i], waits[j])
		}
		if len(units[i].pieces) > 0 {
			for j := range waits[i] {
				tied[i], tied[j] = true, true
			}
		}
	}

	numbers := make([][]int, len(units)) // the subtask numbers each unit holds
	allNeeds, subtasks := 0, 0
	var entries []Entry
	for _, i := range ordered {
		u := units[i]
		// Only a subtask can wait or be waited for.
		single := u.each && !tied[i]
		if u.each && tied[i] && len(u.pieces) > 0 {
			notes = append(notes, splitGroup(u.name))
		}
		wanted := map[int]bool{}
		for j := range waits[i] {
			for _, n := range numbers[j] {
				wanted[n] = true
			}
		}
		needs := ascending(wanted, subtasks)
		if allNeeds += len(needs) * len(u.pieces); allNeeds > maxNeeds {
			return Plan{}, badPackage(fmt.Sprintf("the subtasks need more than the %d earlier subtasks allowed in all", maxNeeds))
		}
		for _, part := range u.pieces {
			entry := Entry{Single: single, Points: part.points, Tests: slices.Clone(part.tests)}
			if !single {
				subtasks++
				numbers[i] = append(numbers[i], subtasks)
				entry.Needs = append([]int{}, needs...)
			}
			entries = append(entries, entry)
		}
	}
	if len(entries) == 0 {
		return Plan{}, groupsWithoutPoints()
	}
	return Plan{Entries: entries, Notes: notes, Choose: choose}, nil
}

// place orders the units so that every unit comes after the ones it needs, taking
// the first unit in list order whose needs are all placed and starting again from
// the front after every one taken. What is left over is a cycle, which no order can
// place.
func place(units []*unit, byName map[string]int) (ordered, stuck []int) {
	placed := map[int]bool{}
	left := make([]int, len(units))
	for i := range left {
		left[i] = i
	}
	for len(left) > 0 {
		taken := -1
		for i, candidate := range left {
			if ready(units[candidate], byName, placed) {
				taken = i
				break
			}
		}
		if taken < 0 {
			break
		}
		placed[left[taken]] = true
		ordered = append(ordered, left[taken])
		left = append(left[:taken], left[taken+1:]...)
	}
	return ordered, left
}

func ready(u *unit, byName map[string]int, placed map[int]bool) bool {
	for _, on := range u.needs {
		if !placed[byName[on]] {
			return false
		}
	}
	return true
}

// units decides what every group of tests is worth and which groups it needs.
// choose is Plan.Choose.
func (p *Package) units() (units []*unit, notes []Message, choose bool, err error) {
	anyPoints, anyGroup := false, len(p.Groups) > 0
	for _, group := range p.Groups {
		anyPoints = anyPoints || group.Points > 0
	}
	for _, test := range p.Tests {
		anyPoints = anyPoints || test.Points > 0
		anyGroup = anyGroup || test.Group != ""
	}
	if !anyPoints && p.checkerScores {
		notes = append(notes, message(codeCheckerPoints,
			"The package has no points and its checker gives points itself: a checker that gives more than a test is worth here ends in an error.", nil))
	}
	if !anyPoints && !anyGroup {
		all := &unit{each: true}
		for i := range p.Tests {
			all.pieces = append(all.pieces, piece{points: 1, tests: []int{i}})
		}
		return []*unit{all}, notes, true, nil
	}

	// The tests of one group can be apart in the list, so the order is the one in
	// which the groups first appear, and the groups no test uses come after them.
	groups := map[string]Group{}
	for _, group := range p.Groups {
		groups[group.Name] = group
	}
	var order []string
	members := map[string][]int{}
	for i, test := range p.Tests {
		if _, seen := members[test.Group]; !seen {
			order = append(order, test.Group)
		}
		members[test.Group] = append(members[test.Group], i)
	}
	for _, group := range p.Groups {
		if _, seen := members[group.Name]; !seen {
			order = append(order, group.Name)
		}
	}

	// Without any points every group with tests gets the same.
	shared := 0.0
	if !anyPoints {
		shared = math.Max(1, math.Floor(sharedPoints/float64(len(members))))
		notes = append(notes, pointsShared(shared))
	}

	leftOut := map[int]bool{}
	for _, name := range order {
		group, listed := groups[name]
		tests := members[name]
		points := func(i int) float64 { return p.Tests[i].Points }
		if shared > 0 {
			group.Points = shared
			if name == "" && !listed {
				group.Policy = policyCompleteGroup
			}
			if group.Policy == policyEachTest {
				points = func(int) float64 { return shared / float64(len(tests)) }
			}
		}
		out := &unit{name: name, needs: uniqueNeeds(group.DependsOn)}
		units = append(units, out)

		policy := group.Policy
		if policy == "" {
			// Tests without a group each stand on their own; a named group is
			// all-or-nothing, and the package did not say so.
			if name != "" || listed {
				policy = policyCompleteGroup
				notes = append(notes, noPolicy(name))
			} else {
				policy = policyEachTest
			}
		}
		if len(tests) == 0 {
			// A group with no tests has nothing to score, however much it is worth.
			notes = append(notes, emptyGroup(name))
			continue
		}
		sum := 0.0
		for _, i := range tests {
			sum += points(i)
		}

		switch policy {
		case policyEachTest:
			out.each = true
			if group.Points > 0 && sum == 0 {
				return nil, nil, false, eachTestWithoutPoints(name, group.Points)
			}
			if group.Points > 0 && math.Abs(group.Points-sum) > pointsTolerance {
				notes = append(notes, pointsDiffer(name, group.Points, sum, kindTests))
			}
			for _, i := range tests {
				if points(i) < pointsTolerance {
					leftOut[p.Tests[i].Index] = true
					continue
				}
				out.pieces = append(out.pieces, piece{points: points(i), tests: []int{i}})
			}
		case policyCompleteGroup:
			// Adding decimals leaves a rest far behind the point.
			worth := math.Round(sum*1e9) / 1e9
			if group.Points > 0 {
				worth = group.Points
				if sum > 0 && math.Abs(worth-sum) > pointsTolerance {
					notes = append(notes, pointsDiffer(name, group.Points, sum, kindGroup))
				}
			}
			if worth > maxPoints {
				return nil, nil, false, badPackage(fmt.Sprintf("the group %s is worth more than %d points", shownName(name), int(maxPoints)))
			}
			if worth < pointsTolerance {
				for _, i := range tests {
					leftOut[p.Tests[i].Index] = true
				}
				continue
			}
			out.pieces = append(out.pieces, piece{points: worth, tests: tests})
		default:
			return nil, nil, false, refusal(codeUnknownPolicy,
				fmt.Sprintf("The group %s has the unknown points policy %s: use complete-group or each-test on Polygon and build the package again.",
					shownName(name), shownName(policy)),
				map[string]string{"group": shownName(name), "policy": short(policy)})
		}
	}
	if len(leftOut) > 0 {
		notes = append(notes, zeroPoints(ascending(leftOut, len(p.Tests))))
	}
	return units, notes, false, nil
}

func pointsShared(points float64) Message {
	return message(codePointsShared,
		fmt.Sprintf("The package has groups and no points, so every group is worth %s points", pointsText(points)),
		map[string]string{"points": pointsText(points)})
}

func splitGroup(name string) Message {
	return message(codeSplitGroup,
		fmt.Sprintf("Every test of the group %s is a subtask of its own, because the group needs another or another needs it", shownName(name)),
		map[string]string{"group": shownName(name)})
}

func zeroPoints(tests []int) Message {
	text := numbersText(tests)
	subject, verb, _ := testsOf(tests)
	return message(codeZeroPoints,
		fmt.Sprintf("%s %s worth 0 points and left out", subject, verb),
		map[string]string{"tests": text})
}

func emptyGroup(name string) Message {
	return message(codeEmptyGroup,
		fmt.Sprintf("The group %s has no tests and is left out", shownName(name)),
		map[string]string{"group": shownName(name)})
}

func noPolicy(name string) Message {
	return message(codeNoPolicy,
		fmt.Sprintf("The group %s has no points policy in the package, so it is all-or-nothing", shownName(name)),
		map[string]string{"group": shownName(name)})
}

func pointsDiffer(name string, group, tests float64, used string) Message {
	return message(codePointsDiffer,
		fmt.Sprintf("The group %s is worth %s points and its tests add up to %s: the points come from the %s",
			shownName(name), pointsText(group), pointsText(tests), used),
		map[string]string{"group": shownName(name), "points": pointsText(group), "tests": pointsText(tests), "used": used})
}

func needsLeftOut(from, to string) Message {
	return message(codeNeedsLeftOut,
		fmt.Sprintf("The group %s needs the group %s, which is worth nothing or has no tests, so it is not waited for",
			shownName(from), shownName(to)),
		map[string]string{"group": shownName(from), "needs": shownName(to)})
}

func groupsWithoutPoints() *Refusal {
	return refusal(codeGroupsWithoutPoints,
		"There are no points to score in the package: set the points on Polygon and build the package again.", nil)
}

func eachTestWithoutPoints(name string, points float64) *Refusal {
	return refusal(codeEachTestWithoutPoints,
		fmt.Sprintf("The group %s is worth %s points and gives points for each test, but no test has any: give every test points on Polygon and build the package again",
			shownName(name), pointsText(points)),
		map[string]string{"group": shownName(name), "points": pointsText(points)})
}

func unknownGroup(from, to string) *Refusal {
	return refusal(codeUnknownGroup,
		fmt.Sprintf("The group %s needs the group %s, which problem.xml does not list: add the group on Polygon and build the package again",
			shownName(from), shownName(to)),
		map[string]string{"group": shownName(from), "needs": shownName(to)})
}

func circular(units []*unit, stuck []int) *Refusal {
	groups := listed(stuck, func(unit int) string { return shownName(units[unit].name) })
	return refusal(codeCircular,
		fmt.Sprintf("The groups %s cannot be put in order: one of them needs a group that comes later, and a subtask can only need an earlier one: remove a dependency on Polygon and build the package again",
			groups),
		map[string]string{"groups": groups})
}

// ascending is the numbers a set holds, smallest first.
func ascending(chosen map[int]bool, upTo int) []int {
	var out []int
	for n := 1; n <= upTo; n++ {
		if chosen[n] {
			out = append(out, n)
		}
	}
	return out
}

// testsOf names a list of test numbers, with the verb and the pronoun that go with it.
func testsOf(numbers []int) (subject, verb, pronoun string) {
	if len(numbers) == 1 {
		return "Test " + strconv.Itoa(numbers[0]), "is", "it"
	}
	return "Tests " + numbersText(numbers), "are", "them"
}

// numbersText lists numbers in the order they are given.
func numbersText(numbers []int) string { return listed(numbers, strconv.Itoa) }

// uniqueNeeds keeps the groups a group needs once, in the order problem.xml lists them.
func uniqueNeeds(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

func pointsText(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
