package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func startRedis(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	mr := miniredis.RunT(t)
	old := Client
	Client = redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { Client.Close(); Client = old })
	return mr
}

func get(t *testing.T, variant, fresh string) string {
	t.Helper()
	body, err := Shared("g", variant, time.Minute, func() ([]byte, error) { return []byte(fresh), nil })
	require.NoError(t, err)
	return string(body)
}

func TestShared_KeepsUntilTTLOrForget(t *testing.T) {
	mr := startRedis(t)
	require.Equal(t, "one\nline two", get(t, "a", "one\nline two"))
	require.Equal(t, "one\nline two", get(t, "a", "new"))
	require.Equal(t, "other", get(t, "b", "other"), "variants must not mix")
	Forget("g")
	require.Equal(t, "new", get(t, "a", "new"))
	mr.FastForward(2 * time.Minute)
	require.Equal(t, "newer", get(t, "a", "newer"))
}

func TestShared_ForgetDuringBuildIsNotLost(t *testing.T) {
	startRedis(t)
	_, err := Shared("g", "a", time.Minute, func() ([]byte, error) {
		Forget("g") // e.g. a disqualification while the old standings render
		return []byte("stale"), nil
	})
	require.NoError(t, err)
	require.Equal(t, "fresh", get(t, "a", "fresh"))
}

func TestShared_BuildsOnceForWaitingCallers(t *testing.T) {
	startRedis(t)
	var builds atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, err := Shared("g", "a", time.Minute, func() ([]byte, error) {
				builds.Add(1)
				time.Sleep(200 * time.Millisecond)
				return []byte("x"), nil
			})
			if err != nil || string(body) != "x" {
				t.Errorf("got %q, %v", body, err)
			}
		}()
	}
	wg.Wait()
	require.EqualValues(t, 1, builds.Load())
}

func TestShared_ErrorsAreNotKeptAndRedisIsOptional(t *testing.T) {
	mr := startRedis(t)
	_, err := Shared("g", "a", time.Minute, func() ([]byte, error) { return nil, errors.New("db down") })
	require.Error(t, err)
	require.Equal(t, "ok", get(t, "a", "ok"))
	mr.Close()
	require.Equal(t, "built", get(t, "a", "built"), "Redis down must fall back to building")
}
