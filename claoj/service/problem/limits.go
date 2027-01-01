package problem

import (
	"math"
	"unicode/utf8"
)

// What a problem or a language limit may be set to.
const (
	MinTimeLimit   = 0.001 // seconds
	MaxTimeLimit   = 60.0  // seconds
	MinMemoryLimit = 1024  // KB
)

// Lengths of judge_problem columns, in characters.
const (
	maxName    = 100
	maxSource  = 200
	maxOgImage = 150
)

// CheckName refuses a name that the column would not hold.
func CheckName(name string) error { return checkLength(name, maxName, ErrNameTooLong) }

func checkLength(value string, max int, tooLong error) error {
	if utf8.RuneCountInString(value) > max {
		return tooLong
	}
	return nil
}

// CheckTimeLimit refuses a time limit out of range or finer than a millisecond.
func CheckTimeLimit(seconds float64) error {
	ms := seconds * 1000
	if !(seconds >= MinTimeLimit && seconds <= MaxTimeLimit) || math.Abs(ms-math.Round(ms)) > 1e-6 {
		return ErrTimeLimit
	}
	return nil
}

// CheckMemoryLimit refuses a memory limit that no program could run in.
func CheckMemoryLimit(kb int64) error {
	if kb < MinMemoryLimit {
		return ErrMemoryLimit
	}
	return nil
}

func checkPoints(points float64) error {
	if !(points >= 0) {
		return ErrPoints
	}
	return nil
}
