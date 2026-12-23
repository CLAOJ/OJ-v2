package polygon

// plan.go decides the subtasks of a package: which tests each one holds, and which
// of the earlier ones its points depend on. The judge numbers subtasks from 1 and
// only waits for earlier ones, so a group another group needs is placed first, and a
// group that is worth nothing holds no subtask of its own.

import (
	"fmt"
	"math"
	"strconv"
)

const (
	policyCompleteGroup = "complete-group"
	policyEachTest      = "each-test"
	// The kinds a message names, so a page can word one code in either language.
	kindTest  = "test"
	kindGroup = "group"
	kindTests = "tests"
	// noPointsTotal is what a problem with no points anywhere is worth.
	noPointsTotal = 100
	// pointsTolerance is how far a total may sit from a whole number of points.
	pointsTolerance = 1e-9
)

// maxNeeds limits the needs of all subtasks together: every test of an each-test group
// repeats the needs of the group. A variable so a test can shrink it.
var maxNeeds = 300000

// statementLanguages are the languages the import prefers, in order; problem.xml
// names them as lower-case English words.
var statementLanguages = []string{"vietnamese", "english"}

// Subtask is one group of tests judged on its own, with the earlier subtasks its
// points depend on. Tests holds positions in Package.Tests.
type Subtask struct {
	Points int   `json:"points"`
	Tests  []int `json:"tests"`
	Needs  []int `json:"needs"`
}

// piece is one subtask a unit holds.
type piece struct {
	points int
	tests  []int
}

// unit is one group of tests, or the tests that have no group, that becomes one
// or more subtasks. It holds no piece when it is worth nothing.
type unit struct {
	name   string
	needs  []string // groups problem.xml names, which are not looked up until later
	pieces []piece
}

// Subtasks decides the subtasks of the package, and the messages to show beside
// them, which with Notes are at most maxNotes. A test that is scored and has no file of its own is refused.
func (p *Package) Subtasks() ([]Subtask, []Message, error) {
	subtasks, notes, err := p.plan()
	if err != nil {
		return nil, nil, err
	}
	missing := map[int]bool{}
	for _, sub := range subtasks {
		for _, i := range sub.Tests {
			if p.Tests[i].Input == "" || p.Tests[i].Answer == "" {
				missing[p.Tests[i].Index] = true
			}
		}
	}
	if len(missing) > 0 {
		tests := ascending(missing, len(p.Tests))
		text := numbersText(tests)
		subject, verb, pronoun := testsOf(tests)
		return nil, nil, refusal(codeNeedsFull,
			fmt.Sprintf("%s %s scored and the package holds no file for %s: %s", subject, verb, pronoun, needFullPackage),
			map[string]string{"tests": text})
	}
	return subtasks, notes[:min(len(notes), max(0, maxNotes-len(p.Notes)))], nil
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

func (p *Package) plan() ([]Subtask, []Message, error) {
	units, notes, err := p.units()
	if err != nil {
		return nil, nil, err
	}

	byName := map[string]int{}
	for i, u := range units {
		byName[u.name] = i
	}
	for _, u := range units {
		for _, on := range u.needs {
			if _, known := byName[on]; !known {
				return nil, nil, unknownGroup(u.name, on)
			}
		}
	}
	ordered, stuck := place(units, byName)
	if len(stuck) > 0 {
		return nil, nil, circular(units, stuck)
	}

	// Every unit is placed, so a unit comes after every unit it needs, and the needs
	// of a group worth nothing are known by the time it is placed.
	numbers := map[int][]int{}  // the subtask numbers each unit holds
	resolved := map[int][]int{} // the subtask numbers each unit waits for
	allNeeds := 0
	var subtasks []Subtask
	for _, i := range ordered {
		wanted := map[int]bool{}
		for _, on := range units[i].needs {
			j := byName[on]
			if len(units[j].pieces) == 0 {
				// A group worth nothing has no subtask to wait for, so what it needs
				// becomes what the group that needs it needs.
				notes = append(notes, needsLeftOut(units[i].name, units[j].name))
				for _, n := range resolved[j] {
					wanted[n] = true
				}
				continue
			}
			for _, n := range numbers[j] {
				wanted[n] = true
			}
		}
		needs := ascending(wanted, len(subtasks))
		// A group without a subtask keeps its list once, for the groups that need it.
		if allNeeds += len(needs) * max(1, len(units[i].pieces)); allNeeds > maxNeeds {
			return nil, nil, badPackage(fmt.Sprintf("the subtasks need more than the %d earlier subtasks allowed in all", maxNeeds))
		}

		mine := make([]int, 0, len(units[i].pieces))
		for _, part := range units[i].pieces {
			mine = append(mine, len(subtasks)+1)
			subtasks = append(subtasks, Subtask{
				Points: part.points,
				Tests:  append([]int{}, part.tests...),
				Needs:  append([]int{}, needs...),
			})
		}
		resolved[i] = needs
		numbers[i] = mine
	}
	if len(subtasks) == 0 {
		return nil, nil, groupsWithoutPoints()
	}
	return subtasks, notes, nil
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
func (p *Package) units() ([]*unit, []Message, error) {
	anyPoints, anyGroup := false, len(p.Groups) > 0
	for _, group := range p.Groups {
		anyPoints = anyPoints || group.Points > 0
	}
	for _, test := range p.Tests {
		anyPoints = anyPoints || test.Points > 0
		anyGroup = anyGroup || test.Group != ""
	}
	switch {
	case !anyPoints && !anyGroup:
		all := make([]int, len(p.Tests))
		for i := range all {
			all[i] = i
		}
		return []*unit{{pieces: []piece{{points: noPointsTotal, tests: all}}}}, nil, nil
	case !anyPoints:
		return nil, nil, groupsWithoutPoints()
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

	var units []*unit
	var notes []Message
	leftOut := map[int]bool{}
	for _, name := range order {
		group, listed := groups[name]
		tests := members[name]
		out := &unit{name: name, needs: uniqueNeeds(group.DependsOn)}
		units = append(units, out)

		policy := group.Policy
		if policy == "" {
			// Tests without a group are each their own subtask; a named group is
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
			sum += p.Tests[i].Points
		}

		switch policy {
		case policyEachTest:
			if group.Points > 0 && sum == 0 {
				return nil, nil, eachTestWithoutPoints(name, group.Points)
			}
			if group.Points > 0 && math.Abs(group.Points-sum) > pointsTolerance {
				notes = append(notes, pointsDiffer(name, group.Points, sum, kindTests))
			}
			for _, i := range tests {
				worth, err := whole(kindTest, strconv.Itoa(p.Tests[i].Index), p.Tests[i].Points)
				if err != nil {
					return nil, nil, err
				}
				if worth == 0 {
					leftOut[p.Tests[i].Index] = true
					continue
				}
				out.pieces = append(out.pieces, piece{points: worth, tests: []int{i}})
			}
		case policyCompleteGroup:
			total := sum
			if group.Points > 0 {
				total = group.Points
				if sum > 0 && math.Abs(total-sum) > pointsTolerance {
					notes = append(notes, pointsDiffer(name, group.Points, sum, kindGroup))
				}
			}
			worth, err := whole(kindGroup, name, total)
			if err != nil {
				return nil, nil, err
			}
			if worth == 0 {
				for _, i := range tests {
					leftOut[p.Tests[i].Index] = true
				}
				continue
			}
			out.pieces = append(out.pieces, piece{points: worth, tests: tests})
		default:
			return nil, nil, refusal(codeUnknownPolicy,
				fmt.Sprintf("The group %s has the unknown points policy %s: use complete-group or each-test on Polygon and build the package again.",
					shownName(name), shownName(policy)),
				map[string]string{"group": shownName(name), "policy": short(policy)})
		}
	}
	if len(leftOut) > 0 {
		notes = append(notes, zeroPoints(ascending(leftOut, len(p.Tests))))
	}
	return units, notes, nil
}

// whole is the points of one test or one group as a whole number, or the refusal
// that says CLAOJ needs whole points.
func whole(kind, name string, value float64) (int, error) {
	rounded := math.Round(value)
	if math.Abs(value-rounded) > pointsTolerance {
		points := pointsText(value)
		return 0, refusal(codeNotWhole,
			fmt.Sprintf("%s is worth %s points, and CLAOJ needs whole points: change it on Polygon and build the package again",
				whatIs(kind, name), points),
			map[string]string{"kind": kind, "name": short(name), "points": points})
	}
	return int(rounded), nil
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

// whatIs names what a message is about: a test by its number, a group by its name.
func whatIs(kind, name string) string {
	if kind == kindTest {
		return "Test " + name
	}
	return "The group " + shownName(name)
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

func pointsText(value float64) string { return strconv.FormatFloat(value, 'g', -1, 64) }
