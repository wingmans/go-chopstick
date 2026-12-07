package polling

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"wingman.com/chopstick/internal/edgar/events"
	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
)

type recordingPublisher struct {
	messages int
}

type failingPublisher struct{}

func (failingPublisher) Publish(context.Context, string, string, []byte) error {
	return errors.New("NATS unavailable")
}

func (p *recordingPublisher) Publish(_ context.Context, _, _ string,
	_ []byte,
) error {
	p.messages++

	return nil
}

func TestPublishFailureLeavesOutboxPending(t *testing.T) {
	t.Parallel()

	store, err := pollingstore.Initialize(t.Context(),
		t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	if _, err := RecordDiscoveries(t.Context(), store, []events.Event{{
		AccessionNumber: "0000000001-26-000002",
		CIK:             "1",
		FormType:        "10-Q",
		SourceFeed:      "ATOM",
	}}); err != nil {
		t.Fatal(err)
	}

	if err := PublishPending(t.Context(), store, failingPublisher{}); err == nil {
		t.Fatal("PublishPending() succeeded, want failure")
	}

	pending, err := store.PendingOutbox(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if pending != 1 {
		t.Fatalf("pending outbox after failure = %d, want 1", pending)
	}
}

func TestRecordDiscoveriesCreatesOneOutboxMessagePerAccession(t *testing.T) {
	t.Parallel()

	store, err := pollingstore.Initialize(t.Context(),
		t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	event := events.Event{
		AccessionNumber: "0000000001-26-000001",
		CIK:             "1",
		FormType:        "10-K",
		SourceFeed:      "ATOM",
	}
	if _, err := RecordDiscoveries(t.Context(), store,
		[]events.Event{event, event}); err != nil {
		t.Fatal(err)
	}

	pending, err := store.PendingOutbox(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if pending != 1 {
		t.Fatalf("pending outbox = %d, want 1", pending)
	}

	publisher := &recordingPublisher{}
	if err := PublishPending(t.Context(), store, publisher); err != nil {
		t.Fatal(err)
	}

	if publisher.messages != 1 {
		t.Fatalf("published messages = %d, want 1", publisher.messages)
	}

	pending, err = store.PendingOutbox(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if pending != 0 {
		t.Fatalf("pending outbox after publish = %d, want 0", pending)
	}
}

func TestRecordDiscoveriesRollsBackOnEncodeError(t *testing.T) {
	t.Parallel()

	db, err := pollingstore.Initialize(t.Context(), t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = RecordDiscoveries(t.Context(), db, []events.Event{
		{AccessionNumber: "0000000001-26-000001", FormType: "10-K"},
		{
			AccessionNumber: "0000000001-26-000002",
			FormType:        "10-Q",
			Timestamp:       time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
		},
	})
	if _, ok := errors.AsType[*json.MarshalerError](err); !ok {
		t.Fatalf("record discoveries error = %v, want JSON encoding error", err)
	}

	stats, err := db.Stats(t.Context())
	if err != nil || stats.Accessions != 0 || stats.OutboxPending != 0 {
		t.Fatalf("polling stats after failed batch = %+v, %v", stats, err)
	}
}
