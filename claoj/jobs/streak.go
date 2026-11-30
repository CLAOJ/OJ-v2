package jobs

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/streak"
)

// RunStreakSweepLoop sweeps daily streaks now and then every interval until ctx
// is done. The first sweep backfills every profile with an AC.
func RunStreakSweepLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	lastRun := time.Now()
	for {
		now := time.Now()
		if err := streak.Sweep(db.DB, now); err != nil {
			log.Printf("jobs: streak sweep: %v", err)
		}
		if err := achievement.Sweep(db.DB, now, lastRun); err != nil {
			log.Printf("jobs: achievement sweep: %v", err)
		}
		lastRun = now
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
