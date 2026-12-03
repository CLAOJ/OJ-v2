package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/CLAOJ/claoj/burst"
	"github.com/CLAOJ/claoj/db"
	"github.com/hibiken/asynq"
)

const TypeBurstScore = "burst:score"

type burstScorePayload struct {
	ProfileID uint `json:"profile_id"`
}

// EnqueueBurstScore queues one scoring run per user, at most one per minute.
// burst.MaybeEnqueue calls it through the burst.Enqueue hook.
func EnqueueBurstScore(profileID uint, _ time.Time) error {
	if Client == nil {
		return nil
	}
	raw, err := json.Marshal(burstScorePayload{ProfileID: profileID})
	if err != nil {
		return err
	}
	_, err = Client.Enqueue(asynq.NewTask(TypeBurstScore, raw, asynq.Unique(time.Minute)))
	if errors.Is(err, asynq.ErrDuplicateTask) {
		return nil
	}
	return err
}

// HandleBurstScoreTask opens or extends the user's flag. Idempotent, so a
// retried task is harmless.
func HandleBurstScoreTask(_ context.Context, t *asynq.Task) error {
	var p burstScorePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	flag, err := burst.Score(db.DB, p.ProfileID, time.Now())
	if err != nil {
		return err
	}
	// Auto-review only a flag never reviewed; growth after a review is re-run by an admin.
	if flag != nil && flag.Status == "open" && (flag.ReferenceStatus == "none" || flag.ReferenceStatus == "") {
		// A queue failure is logged, not returned: the scoring is done and must not be retried for it.
		if err := EnqueueBurstReference(flag.ID, nil, burstReviewDelay); err != nil {
			log.Printf("jobs: auto burst review for flag %d not queued: %v", flag.ID, err)
		}
	}
	return nil
}
