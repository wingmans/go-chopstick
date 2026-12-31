package polling

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

type recordingPublisher struct {
	messages int
	failOn   int
	id       string
	payload  []byte
}

type failingPublisher struct{}

func (failingPublisher) Publish(context.Context, string, string, []byte) error {
	return errors.New("NATS unavailable")
}

func (p *recordingPublisher) Publish(_ context.Context, _, id string, payload []byte) error {
	p.messages++
	if p.messages == p.failOn {
		return errors.New("NATS unavailable")
	}

	p.id, p.payload = id, payload

	return nil
}

func TestPublishFailureLeavesOutboxPending(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	path := t.TempDir() + "/polling.db"

	store, err := pollingstore.Initialize(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	first := events.Event{AccessionNumber: "0000000001-26-000001", CIK: "1", FormType: "10-K", SourceFeed: "ATOM"}
	second := events.Event{AccessionNumber: "0000000001-26-000002", CIK: "1", FormType: "10-Q", SourceFeed: "ATOM"}

	if _, err := RecordDiscoveries(ctx, store, []events.Event{first, second}); err != nil {
		t.Fatal(err)
	}

	publisher := &recordingPublisher{failOn: 2}
	if err := PublishPending(ctx, store, publisher); err == nil || publisher.id != "filing.discovered:"+first.AccessionNumber {
		t.Fatalf("expected failure after publishing the first filing, published %q, error %v", publisher.id, err)
	}

	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := pollingstore.OpenExisting(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	retry := &recordingPublisher{}
	if err := PublishPending(ctx, reopened, retry); err != nil {
		t.Fatal(err)
	}

	if retry.messages != 1 || retry.id != "filing.discovered:"+second.AccessionNumber {
		t.Fatalf("retry published %d messages, last ID %q, want only the second filing", retry.messages, retry.id)
	}

	var event events.Event
	if err := json.Unmarshal(retry.payload, &event); err != nil {
		t.Fatal(err)
	}

	if event.AccessionNumber != second.AccessionNumber {
		t.Fatalf("retry accession = %q, want %q", event.AccessionNumber, second.AccessionNumber)
	}

	if pending, err := reopened.PendingOutbox(ctx); err != nil || pending != 0 {
		t.Fatalf("pending after retry = %d, want 0, error %v", pending, err)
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
		CIK:             "2",
		FormType:        "10-K",
		FilingPath:      "edgar/data/2/0000000001-26-000001.txt",
		SourceFeed:      "BATCH",
	}
	other := event
	other.CIK = "1"

	other.FilingPath = "edgar/data/1/0000000001-26-000001.txt"
	if _, err := RecordDiscoveries(t.Context(), store,
		[]events.Event{event, other, event}); err != nil {
		t.Fatal(err)
	}

	filing, err := store.GetFiling(t.Context(), event.AccessionNumber)
	if err != nil || filing.FilingPath != other.FilingPath || filing.CIK != "0000000001" {
		t.Fatalf("catalog did not select the first index path: %+v, %v", filing, err)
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
