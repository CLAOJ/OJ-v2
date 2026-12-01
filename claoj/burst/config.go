package burst

import (
	"os"
	"strconv"
	"time"
)

// Defaults; the env vars override them and invalid values fall back.
const (
	defaultWindow         = 30 * time.Minute
	defaultMinProblems    = 12
	defaultRefMaxProblems = 5
)

func Window() time.Duration { return envDuration("BURST_WINDOW", defaultWindow) }

func MinProblems() int { return envInt("BURST_MIN_PROBLEMS", defaultMinProblems) }

// RefMaxProblems caps the problems one admin-triggered reference check covers.
func RefMaxProblems() int { return envInt("BURST_REF_MAX_PROBLEMS", defaultRefMaxProblems) }

func envDuration(key string, def time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return def
	}
	return d
}

func envInt(key string, def int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return def
	}
	return v
}
