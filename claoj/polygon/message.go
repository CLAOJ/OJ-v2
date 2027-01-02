package polygon

// message.go holds what an import tells the user about a package. One message is
// one sentence in English, with the parts taken from the package beside it, so a
// page can show the same message in either language.

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// maxMessageRunes is how much of a package's own text a message repeats, because
// a package made by another person can hold a name of any length.
const maxMessageRunes = 200

// maxListed is how many numbers or names one message lists.
const maxListed = 20

// maxNotes is how many messages one package gives beside its preview; a variable so
// a test can shrink it.
var maxNotes = 100

const (
	codeBadPackage         = "bad_package"
	codeNotPolygon         = "not_polygon"
	codeManyProblems       = "many_problems"
	codeTooBig             = "too_big"
	codeMissingFile        = "missing_file"
	codeInteractorNotCpp   = "interactor_not_cpp"
	codeCheckerByHand      = "checker_by_hand"
	codeCheckerNotRun      = "checker_not_run"
	codeMissingHeader      = "missing_header"
	codeHeaderMaybeMissing = "header_maybe_missing"
	codeBadIOName          = "bad_io_name"
	codeIOWithInteractor   = "io_with_interactor"
	codeTestsetsUnnamed    = "testsets_unnamed"
	codeExtraTestset       = "extra_testset"
	codeCompiledWith       = "compiled_with"

	codeZeroPoints            = "zero_points"
	codeEmptyGroup            = "empty_group"
	codeNoPolicy              = "no_policy"
	codePointsDiffer          = "points_differ"
	codeNeedsLeftOut          = "needs_left_out"
	codeNeedsFull             = "needs_full"
	codePointsShared          = "points_shared"
	codeSplitGroup            = "split_group"
	codeCheckerPoints         = "checker_points"
	codeGroupsWithoutPoints   = "groups_without_points"
	codeEachTestWithoutPoints = "each_test_without_points"
	codeUnknownPolicy         = "unknown_policy"
	codeUnknownGroup          = "unknown_group"
	codeCircular              = "circular"
)

// needFullPackage ends every message about a file the package leaves out.
const needFullPackage = "download the full package from Polygon, which holds every test file"

// Message is one thing to tell the user. Text is the sentence on its own; Args
// holds the same variable parts as strings, for a caller that words the message
// itself.
type Message struct {
	Code string            `json:"code"`
	Args map[string]string `json:"args"`
	Text string            `json:"text"`
}

// Refusal is a Message the package caused, so the import stops with it.
type Refusal struct{ Message }

func (r *Refusal) Error() string { return r.Text }

// badPackage refuses a package that cannot be used, keeping the reason.
func badPackage(detail string) *Refusal {
	return refusal(codeBadPackage, "The package cannot be used: "+detail, map[string]string{"detail": detail})
}

// missingFile refuses a file the package leaves out: a full package holds every
// file, a standard one does not.
func missingFile(what, name string) *Refusal {
	return refusal(codeMissingFile,
		fmt.Sprintf("The %s %s is not in the package: %s", what, shownName(name), needFullPackage),
		map[string]string{"what": what, "file": short(name)})
}

// badPath refuses a path problem.xml gives that cannot be used.
func badPath(what, name string, err error) *Refusal {
	return badPackage(fmt.Sprintf("the %s %s: %s", what, shownName(name), err))
}

// BadFile refuses a file of the package the import finds it cannot use.
func BadFile(what, name, reason string) *Refusal {
	return badPath(what, name, errors.New(reason))
}

func message(code, text string, args map[string]string) Message {
	if args == nil {
		args = map[string]string{} // a page reads {}, never null
	}
	return Message{Code: code, Args: args, Text: text}
}

func refusal(code, text string, args map[string]string) *Refusal {
	return &Refusal{Message: message(code, text, args)}
}

// short cuts text a package holds, which another person wrote, to what a message
// shows.
func short(text string) string { return firstRunes(text, maxMessageRunes) }

var plainNameRe = regexp.MustCompile(`^[\pL\pN_.+-]+$`)

// shownName is a name cut like short, and quoted when it could be read as more than
// one name.
func shownName(name string) string {
	name = short(name)
	if plainNameRe.MatchString(name) {
		return name
	}
	return strconv.Quote(name)
}

// listed joins the first texts of a list, and ends in "…" when it leaves some out.
func listed[T any](items []T, text func(T) string) string {
	var out []string
	for i, item := range items {
		if i == maxListed {
			out = append(out, "…")
			break
		}
		out = append(out, text(item))
	}
	return strings.Join(out, ", ")
}

// firstRunes reads no further than it has to, as s can be megabytes long.
func firstRunes(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}
