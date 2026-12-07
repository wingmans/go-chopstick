package polling

import (
	"context"
	"time"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
)

// RecordDiscoveries normalizes new discoveries before storing them in the outbox.
func RecordDiscoveries(ctx context.Context, db *store.Store, discoveries []events.Event) ([]events.Event, error) {
	normalized := make([]events.Event, len(discoveries))
	for i, event := range discoveries {
		normalized[i] = normalizeEvent(event)
	}

	return db.SaveDiscoveries(ctx, normalized)
}

func normalizeEvent(event events.Event) events.Event {
	if event.SchemaVersion == 0 {
		event.SchemaVersion = events.EventSchemaVersion
	}

	if event.EventID == "" {
		event.EventID = "filing.discovered:" + event.AccessionNumber
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	return event
}
