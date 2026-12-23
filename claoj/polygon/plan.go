package polygon

// plan.go decides the subtasks of a package: which tests each one holds, and
// which of the earlier ones its points depend on. The judge numbers subtasks from
// 1 and only waits for earlier ones, so a group another group needs is placed
// first, and a group that is worth nothing holds no subtask of its own.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	policyCompleteGroup = "complete-group"
	policyEachTest      = "each-test"
	// noPointsTotal is what a problem with no points anywhere is worth.
	noPointsTotal = 100
	// pointsTolerance is how far a total may sit from a whole number of points.
	pointsTolerance = 1e-9
)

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
// them. A test that is scored and has no file of its own is refused.
func (p *Package) Subtasks() ([]Subtask, []Message, error) {
	subtasks, notes, err := p.plan()
	if err != nil {
		return nil, nil, err
	}
	var missing []int
	for _, sub := range subtasks {
		for _, i := range sub.Tests {
			if p.Tests[i].Input == "" || p.Tests[i].Answer == "" {
				missing = append(missing, p.Tests[i].Index)
			}
		}
	}
	if len(missing) > 0 {
		text := numbersText(missing)
		return nil, nil, refusal(codeNeedsFull,
			fmt.Sprintf("Tests %s are scored and the package holds no file for them: %s", text, needFullPackage),
			map[string]string{"tests": text})
	}
	return subtasks, notes, nil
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

	// Every unit is placed, so a unit comes after every unit it needs, and the
	// needs of a group worth nothing are already known by the time it is placed.
	numbers := map[int][]int{}  // the subtask numbers each unit holds
	resolved := map[int][]int{} // the subtask numbers each unit waits for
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
		var needs []int
		for n := 1; n <= len(subtasks); n++ {
			if wanted[n] {
				needs = append(needs, n)
			}
		}
		resolved[i] = needs

		mine := make([]int, 0, len(units[i].pieces))
		for _, part := range units[i].pieces {
			mine = append(mine, len(subtasks)+1)
			subtasks = append(subtasks, Subtask{Points: part.points, Tests: part.tests, Needs: needs})
		}
		numbers[i] = mine
	}
	return subtasks, notes, nil
}

// place orders the units so that every unit comes after the ones it needs, taking
// the first unit in list order whose needs are all placed. What is left over is a
// cycle, which no order can place.
func place(units []*unit, byName map[string]int) (ordered, stuck []int) {
	placed := map[int]bool{}
	left := make([]int, len(units))
	for i := range left {
		left[i] = i
	}
	for len(left) > 0 {
		taken := false
		for k := 0; k < len(left); {
			if ready(units[left[k]], byName, placed) {
				placed[left[k]] = true
				ordered = append(ordered, left[k])
				left = append(left[:k], left[k+1:]...)
				taken = true
			} else {
				k++
			}
		}
		if !taken {
			break
		}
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
		return nil, nil, refusal(codeGroupsWithoutPoints,
			"The package has groups and no points, so the score of each group is unknown: set the points on Polygon and build the package again.", nil)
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
	var worthless []int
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
				return nil, nil, refusal(codeEachTestWithoutPoints,
					fmt.Sprintf("The group %s is worth %s points for each test, but its tests are worth nothing: give every test points on Polygon and build the package again.",
						shownName(name), pointsText(group.Points)),
					map[string]string{"group": shownName(name)})
			}
			if group.Points > 0 && math.Abs(group.Points-sum) > pointsTolerance {
				notes = append(notes, pointsDiffer(name, group.Points, sum, "the tests' points"))
			}
			for _, i := range tests {
				worth, err := whole(fmt.Sprintf("test %d", p.Tests[i].Index), p.Tests[i].Points)
				if err != nil {
					return nil, nil, err
				}
				if worth == 0 {
					worthless = append(worthless, p.Tests[i].Index)
					continue
				}
				out.pieces = append(out.pieces, piece{points: worth, tests: []int{i}})
			}
		case policyCompleteGroup:
			total := sum
			if group.Points > 0 {
				total = group.Points
				if sum > 0 && math.Abs(total-sum) > pointsTolerance {
					notes = append(notes, pointsDiffer(name, group.Points, sum, "the group's points"))
				}
			}
			worth, err := whole(fmt.Sprintf("group %s", shownName(name)), total)
			if err != nil {
				return nil, nil, err
			}
			if worth == 0 {
				for _, i := range tests {
					worthless = append(worthless, p.Tests[i].Index)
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
	if len(worthless) > 0 {
		notes = append(notes, zeroPoints(worthless))
	}
	return units, notes, nil
}

// whole is the points as a whole number, or the refusal that says CLAOJ needs one.
func whole(what string, value float64) (int, error) {
	rounded := math.Round(value)
	if math.Abs(value-rounded) > pointsTolerance {
		points := pointsText(value)
		return 0, refusal(codeNotWhole,
			fmt.Sprintf("%s is worth %s points, and CLAOJ needs whole points: change it on Polygon and build the package again", what, points),
			map[string]string{"what": what, "points": points})
	}
	return int(rounded), nil
}

func zeroPoints(tests []int) Message {
	text := numbersText(tests)
	return message(codeZeroPoints,
		fmt.Sprintf("Tests %s are worth 0 points and are left out", text),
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
		fmt.Sprintf("The group %s is worth %s points and its tests add up to %s: %s are used",
			shownName(name), pointsText(group), pointsText(tests), used),
		map[string]string{"group": shownName(name), "points": pointsText(group), "tests": pointsText(tests)})
}

func needsLeftOut(from, to string) Message {
	return message(codeNeedsLeftOut,
		fmt.Sprintf("The group %s needs the group %s, which is left out: the two are judged on their own",
			shownName(from), shownName(to)),
		map[string]string{"group": shownName(from), "needs": shownName(to)})
}

func unknownGroup(from, to string) *Refusal {
	return refusal(codeUnknownGroup,
		fmt.Sprintf("The group %s needs the group %s, which problem.xml does not list: add the group on Polygon and build the package again",
			shownName(from), shownName(to)),
		map[string]string{"group": shownName(from), "needs": shownName(to)})
}

func circular(units []*unit, stuck []int) *Refusal {
	names := make([]string, len(stuck))
	for i, unit := range stuck {
		names[i] = shownName(units[unit].name)
	}
	if len(stuck) == 1 {
		return refusal(codeCircular,
			fmt.Sprintf("The group %s needs itself, and a subtask cannot need itself: remove the dependency on Polygon and build the package again", names[0]),
			map[string]string{"group": names[0]})
	}
	return refusal(codeCircular,
		fmt.Sprintf("The groups %s cannot be put in order: one of them needs a group that comes later, and a subtask can only need an earlier one: remove a dependency on Polygon and build the package again",
			strings.Join(names, ", ")),
		map[string]string{"groups": strings.Join(names, ", ")})
}

func numbersText(numbers []int) string {
	texts := make([]string, len(numbers))
	for i, number := range numbers {
		texts[i] = strconv.Itoa(number)
	}
	return strings.Join(texts, ", ")
}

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
