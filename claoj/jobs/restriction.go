package jobs

import (
	"context"
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/restriction"
)

// RunRestrictionExpiryLoop ends due restrictions now and then every interval
// until ctx is done, so a timed ban expires without an admin.
func RunRestrictionExpiryLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		Safely("jobs: restriction expiry", func() {
			n, err := restriction.ExpireDue(db.DB, time.Now())
			if err != nil {
				log.Printf("jobs: restriction expiry: %v", err)
				return
			}
			if n > 0 {
				log.Printf("jobs: restriction expiry: ended %d", n)
			}
		})
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}