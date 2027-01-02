// Package problem provides problem management services.
package problem

import (
	"errors"
	"fmt"
	"strings"
)

// ProblemInUseError reports that a problem still has rows that make a hard
// delete impossible: submissions, or membership in a contest. Handlers map it
// to 409 and tell the admin to hide the problem instead.
type ProblemInUseError struct {
	Submissions int64
	Contests    int64
}

func countNoun(n int64, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func (e *ProblemInUseError) Error() string {
	parts := make([]string, 0, 2)
	if e.Submissions > 0 {
		parts = append(parts, "has "+countNoun(e.Submissions, "submission"))
	}
	if e.Contests > 0 {
		parts = append(parts, "is used in "+countNoun(e.Contests, "contest"))
	}
	return "problem " + strings.Join(parts, " and ") + " — hide it instead"
}

// Service errors
var (
	ErrProblemNotFound       = errors.New("problem: problem not found")
	ErrProblemCodeExists     = errors.New("problem: problem code already exists")
	ErrInvalidCode           = errors.New("problem: invalid problem code")
	ErrProblemJudging        = errors.New("problem: submissions are still being judged")
	ErrCodeFilesExist        = errors.New("problem: files already exist under the new code")
	ErrInvalidGroup          = errors.New("problem: group does not exist")
	ErrInvalidLicense        = errors.New("problem: license does not exist")
	ErrInvalidSuggester      = errors.New("problem: suggester does not exist")
	ErrInvalidLimits         = errors.New("problem: limits out of range")
	ErrFieldTooLong          = errors.New("problem: field value too long")
	ErrClarificationNotFound = errors.New("problem: clarification not found")
	ErrInvalidVisibilityMode = errors.New("problem: invalid visibility mode")
	ErrStatementMissing      = errors.New("problem: without its PDF the statement would be empty")
	ErrInvalidPdfURL         = errors.New("problem: pdf_url must be a bare file name or /pdf/<file>")
)

// One error for each limit and field, so that a form can show it at the right place.
var (
	ErrTimeLimit     = fmt.Errorf("%w: the time limit must be from 0.001 to 60 seconds, in whole milliseconds", ErrInvalidLimits)
	ErrMemoryLimit   = fmt.Errorf("%w: the memory limit must be at least 1 MB", ErrInvalidLimits)
	ErrPoints        = fmt.Errorf("%w: the points must not be negative", ErrInvalidLimits)
	ErrNameTooLong   = fmt.Errorf("%w: name must be at most %d characters", ErrFieldTooLong, maxName)
	ErrSourceTooLong = fmt.Errorf("%w: source must be at most %d characters", ErrFieldTooLong, maxSource)
	ErrOgImageLong   = fmt.Errorf("%w: og_image must be at most %d characters", ErrFieldTooLong, maxOgImage)
)
