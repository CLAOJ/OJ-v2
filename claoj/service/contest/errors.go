// Package contest provides contest management services.
package contest

import "errors"

// Service errors
var (
	ErrContestNotFound              = errors.New("contest: contest not found")
	ErrContestKeyExists             = errors.New("contest: contest key already exists")
	ErrInvalidKey                   = errors.New("contest: invalid contest key")
	ErrInvalidFormatConfig          = errors.New("contest: invalid format config JSON")
	ErrInvalidLockedAfter           = errors.New("contest: invalid locked_after format, use ISO 8601")
	ErrInvalidStartTime             = errors.New("contest: invalid new_start_time format")
	ErrInvalidEndTime               = errors.New("contest: invalid new_end_time format")
	ErrParticipationNotFound        = errors.New("contest: participation not found")
	ErrTagNotFound                  = errors.New("contest: tag not found")
	ErrInvalidTime                  = errors.New("contest: start_time and end_time must be RFC 3339 timestamps")
	ErrInvalidSchedule              = errors.New("contest: end_time must be after start_time")
	ErrUnknownFormat                = errors.New("contest: unknown contest format")
	ErrUnknownProblem               = errors.New("contest: unknown or duplicate problem in problems list")
	ErrInvalidMaxSubmissions        = errors.New("contest: max submissions must not be negative")
	ErrInvalidPoints                = errors.New("contest: problem points must not be negative")
	ErrContestProblemHasSubmissions = errors.New("contest: problem has contest submissions and cannot be removed")
	ErrInvalidStatus                = errors.New("contest: status must be upcoming, ongoing or past")
	ErrInvalidScoreboardVisibility  = errors.New("contest: scoreboard_visibility must be V, C or P")
	ErrInvalidPointsPrecision       = errors.New("contest: points_precision must be between 0 and 10")
	ErrInvalidCounted               = errors.New("contest: counted must be last or best")
	ErrResultsModeSettled           = errors.New("contest: how results are shown and counted cannot change after the first submission")
	ErrFieldTooLong                 = errors.New("contest: field value too long")
)
