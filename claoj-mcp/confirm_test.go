package main

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// confirmerAt returns a Confirmer on a clock the test can move.
func confirmerAt(start time.Time) (*Confirmer, *time.Time) {
	now := start
	return &Confirmer{now: func() time.Time { return now }}, &now
}

func TestConfirmerCodeWorksOnce(t *testing.T) {
	confirmer, _ := confirmerAt(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))

	code := confirmer.Issue("delete 7")
	require.NotEmpty(t, code)
	require.NoError(t, confirmer.Use(code, "delete 7"))
	require.Error(t, confirmer.Use(code, "delete 7"), "a code works once")
}

func TestConfirmerWrongRequestFails(t *testing.T) {
	confirmer, _ := confirmerAt(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))

	code := confirmer.Issue("delete 7")
	require.Error(t, confirmer.Use(code, "delete 8"), "a code belongs to one request")
	require.Error(t, confirmer.Use(code, "delete 7"), "the code was dropped by the mismatch")
	require.NoError(t, confirmer.Use(confirmer.Issue("delete 8"), "delete 8"))
}

func TestConfirmerCodeExpires(t *testing.T) {
	start := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	// Exactly ten minutes is still inside the limit.
	confirmer, now := confirmerAt(start)
	code := confirmer.Issue("delete 7")
	*now = start.Add(confirmationLifetime)
	require.NoError(t, confirmer.Use(code, "delete 7"))

	// One second past ten minutes is too late.
	confirmer, now = confirmerAt(start)
	code = confirmer.Issue("delete 7")
	*now = start.Add(confirmationLifetime + time.Second)
	require.Error(t, confirmer.Use(code, "delete 7"), "one second past ten minutes is too late")
}

func TestConfirmerCodesAreDistinct(t *testing.T) {
	confirmer, _ := confirmerAt(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))

	seen := map[string]bool{}
	for range 200 {
		code := confirmer.Issue("delete 7")
		require.False(t, seen[code], "two codes were the same: %s", code)
		seen[code] = true
	}
}

func TestConfirmerExpiresCodesAreDropped(t *testing.T) {
	start := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	confirmer, now := confirmerAt(start)

	for range 50 {
		confirmer.Issue("old")
	}
	*now = start.Add(confirmationLifetime + time.Second)
	confirmer.Issue("new") // issuing drops what is expired

	confirmer.mu.Lock()
	require.Len(t, confirmer.codes, 1)
	confirmer.mu.Unlock()
}

func TestConfirmerIsSafeForConcurrentUse(t *testing.T) {
	confirmer, _ := confirmerAt(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))

	var workers sync.WaitGroup
	for worker := range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for step := range 50 {
				fingerprint := string(rune(worker)) + string(rune(step))
				code := confirmer.Issue(fingerprint)
				if err := confirmer.Use(code, fingerprint); err != nil {
					t.Errorf("worker %d: %v", worker, err)
					return
				}
			}
		}()
	}
	workers.Wait()
}

func TestFingerprintIsStable(t *testing.T) {
	require.Equal(t, fingerprint("delete", map[string]any{"id": "7"}, nil), fingerprint("delete", map[string]any{"id": "7"}, nil))
	require.NotEqual(t, fingerprint("delete", "7"), fingerprint("delete", "8"))
	require.Equal(t, fingerprint("delete", map[string]any{"a": 1, "b": 2}), fingerprint("delete", map[string]any{"b": 2, "a": 1}), "the order of keys is one request")
	require.Len(t, fingerprint("delete", "7"), 64)
}
