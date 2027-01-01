package problem

import (
	"fmt"
	"math"
)

// What a problem or a language limit may be set to.
const (
	MinTimeLimit   = 0.001 // seconds
	MaxTimeLimit   = 60.0  // seconds
	MinMemoryLimit = 1024  // KB
)

// CheckTimeLimit refuses a time limit out of range or finer than a millisecond.
func CheckTimeLimit(seconds float64) error {
	ms := seconds * 1000
	if !(seconds >= MinTimeLimit && seconds <= MaxTimeLimit) || math.Abs(ms-math.Round(ms)) > 1e-6 {
		return fmt.Errorf("%w: the time limit must be from 0.001 to 60 seconds, in whole milliseconds", ErrInvalidLimits)
	}
	return nil
}

// CheckMemoryLimit refuses a memory limit that no program could run in.
func CheckMemoryLimit(kb int64) error {
	if kb < MinMemoryLimit {
		return fmt.Errorf("%w: the memory limit must be at least 1 MB", ErrInvalidLimits)
	}
	return nil
}

func checkPoints(points float64) error {
	if !(points >= 0) {
		return fmt.Errorf("%w: the points must not be negative", ErrInvalidLimits)
	}
	return nil
}
