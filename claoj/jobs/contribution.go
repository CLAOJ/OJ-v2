package jobs

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
)

// RunContributionLoop corrects contribution points now and then every interval
// until ctx is done: publish dates pass without a request, and not every edit
// recalculates its people.
func RunContributionLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		Safely("jobs: contribution points", func() {
			start := time.Now()
			n, err := contribution.FixDrift(db.DB)
			if err != nil {
				log.Printf("jobs: contribution points: %v", err)
				return
			}
			if n > 0 {
				log.Printf("jobs: contribution points: corrected %d in %v", n, time.Since(start).Round(time.Millisecond))
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
