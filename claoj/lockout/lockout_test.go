package lockout

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// Remaining attempts count down to the same limit IsLocked enforces, so the
// warning never disagrees with the lock (per-IP keys allow far more).
func TestGetRemainingAttempts_UsesKeyLimit(t *testing.T) {
	r := NewRepository(redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()}))
	ctx := context.Background()
	for _, id := range []string{"user:a|ip:1.2.3.4", "ip:1.2.3.4"} {
		for i := 0; i < 3; i++ {
			if _, err := r.RecordFailedAttempt(ctx, id); err != nil {
				t.Fatal(err)
			}
		}
		got, err := r.GetRemainingAttempts(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if want := limitFor(id) - 3; got != want {
			t.Errorf("%s: remaining %d, want %d", id, got, want)
		}
	}
}
