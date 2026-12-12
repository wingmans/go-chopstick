package polling

import (
	"context"
	"fmt"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// RetryWorkFailures resets the attempt count and republishes unresolved items.
// The failure remains visible until the worker succeeds.
func RetryWorkFailures(ctx context.Context, db *store.Store, stage string, publisher events.Publisher) (int, error) {
	failures, err := db.WorkFailures(ctx, stage)
	if err != nil {
		return 0, err
	}

	retried := 0

	for _, failure := range failures {
		// A worker can handle the message before Publish returns. Reset the
		// filing's retry budget first and keep its last error if publishing fails.
		reset, err := db.ResetWorkFailureAttempts(ctx, failure.Stage, failure.AccessionNumber)
		if err != nil {
			return retried, err
		}

		if !reset {
			continue // The worker may have resolved the failure since we listed it.
		}

		messageID := fmt.Sprintf("filing.retry:%s:%s:%d", failure.Stage,
			failure.AccessionNumber, time.Now().UTC().UnixNano())
		if err := publisher.Publish(ctx, failure.Subject, messageID,
			failure.Payload); err != nil {
			return retried, err
		}

		retried++
	}

	return retried, nil
}
