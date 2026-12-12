package polling

import (
	"context"
	"errors"
	"fmt"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar/polling/store"
	"wingmans/chopstick/internal/platform/ctxlog"
)

// PublishPending publishes every pending row and marks it only after PubAck.
func PublishPending(ctx context.Context, db *store.Store,
	publisher events.Publisher,
) error {
	if publisher == nil {
		return nil
	}

	messages, err := db.PendingOutboxMessages(ctx)
	if err != nil {
		return fmt.Errorf("read polling outbox: %w", err)
	}

	if len(messages) == 0 {
		return nil
	}

	logger := ctxlog.FromContext(ctx)
	started := time.Now()
	lastProgress := started
	published := 0

	logger.Info("outbox flush started", "pending", len(messages))

	for index, message := range messages {
		if err := publisher.Publish(ctx, message.Subject, message.EventID,
			message.Payload); err != nil {
			err = errors.Join(err, db.RecordOutboxPublishFailure(ctx, message.ID, err.Error()))

			logger.Error("outbox flush failed",
				"published", published,
				"remaining", len(messages)-published,
				"event_id", message.EventID,
				"error", err)

			return fmt.Errorf("publish outbox message %d of %d: %w",
				index+1, len(messages), err)
		}

		if err := db.MarkOutboxPublished(ctx, message.ID); err != nil {
			logger.Error("outbox acknowledgement persistence failed",
				"published", published,
				"remaining", len(messages)-published,
				"event_id", message.EventID,
				"error", err)

			return fmt.Errorf("mark polling outbox published: %w", err)
		}

		published++
		if time.Since(lastProgress) >= 5*time.Second {
			logger.Info("outbox publication progress",
				"published", published,
				"total", len(messages),
				"remaining", len(messages)-published)

			lastProgress = time.Now()
		}
	}

	logger.Info("outbox flush completed",
		"published", published,
		"duration_ms", time.Since(started).Milliseconds())

	return nil
}
