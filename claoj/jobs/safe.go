package jobs

import (
	"log"
	"runtime/debug"
)

// Safely runs fn, logging a panic with its stack instead of letting it take
// down the process.
func Safely(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("%s: panic: %v\n%s", name, r, debug.Stack())
		}
	}()
	fn()
}