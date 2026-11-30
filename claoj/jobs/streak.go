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
	// A restart still covers the contests that ended in the last interval.
	lastRun := time.Now().Add(-every)
	for {
		now := time.Now()
		Safely("jobs: streak sweep", func() {
			if err := streak.Sweep(db.DB, now); err != nil {
				log.Printf("jobs: streak sweep: %v", err)
			}
		})
		Safely("jobs: achievement sweep", func() {
			if err := achievement.Sweep(db.DB, now, lastRun); err != nil {
				log.Printf("jobs: achievement sweep: %v", err)
			}
		})
		lastRun = now
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
