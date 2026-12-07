package polling

import (
	"context"
	"fmt"
	"time"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
)

// RetryWorkFailures republishes unresolved items and resets their consecutive
// attempt count. The failure remains visible until the worker succeeds.
func RetryWorkFailures(ctx context.Context, db *store.Store, stage string, publisher events.Publisher) (int, error) {
	failures, err := db.WorkFailures(ctx, stage)
	if err != nil {
		return 0, err
	}

	retried := 0

	for _, failure := range failures {
		messageID := fmt.Sprintf("filing.retry:%s:%s:%d", failure.Stage,
			failure.AccessionNumber, time.Now().UTC().UnixNano())
		if err := publisher.Publish(ctx, failure.Subject, messageID,
			failure.Payload); err != nil {
			return retried, err
		}

		if err := db.MarkWorkFailureRetryQueued(ctx, failure.Stage, failure.AccessionNumber); err != nil {
			return retried, err
		}

		retried++
	}

	return retried, nil
}
