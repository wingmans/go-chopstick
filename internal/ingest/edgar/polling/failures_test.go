package polling

import (
	"context"
	"errors"
	"testing"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestWorkFailureLifecycle(t *testing.T) {
	t.Parallel()

	store, err := pollingstore.Initialize(t.Context(),
		t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	for want := 1; want <= 2; want++ {
		attempts, err := store.RecordWorkFailure(t.Context(), "download",
			"0000000001-26-000001", "sec.filing.discovered.10-K",
			[]byte(`{"accession_number":"0000000001-26-000001"}`),
			errors.New("temporary failure"))
		if err != nil {
			t.Fatal(err)
		}

		if attempts != want {
			t.Fatalf("attempts = %d, want %d", attempts, want)
		}
	}

	failures, err := store.WorkFailures(t.Context(), "download")
	if err != nil {
		t.Fatal(err)
	}

	if len(failures) != 1 || failures[0].Attempts != 2 {
		t.Fatalf("unexpected failures: %+v", failures)
	}

	if err := store.ResolveWorkFailure(t.Context(), "download",
		"0000000001-26-000001"); err != nil {
		t.Fatal(err)
	}

	failures, err = store.WorkFailures(t.Context(), "download")
	if err != nil {
		t.Fatal(err)
	}

	if len(failures) != 0 {
		t.Fatalf("resolved failures still visible: %+v", failures)
	}

	attempts, err := store.RecordWorkFailure(t.Context(), "download",
		"0000000001-26-000001", "sec.filing.discovered.10-K",
		[]byte(`{"accession_number":"0000000001-26-000001"}`),
		errors.New("failed again after resolution"))
	if err != nil || attempts != 1 {
		t.Fatalf("attempts after resolution = %d, %v; want 1, nil", attempts, err)
	}
}

func TestRetryWorkFailuresPublishesUnresolvedItems(t *testing.T) {
	t.Parallel()

	store, err := pollingstore.Initialize(t.Context(),
		t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	if _, err := store.RecordWorkFailure(t.Context(), "process",
		"0000000001-26-000001", "sec.filing.downloaded.10-K",
		[]byte(`{"accession_number":"0000000001-26-000001"}`),
		errors.New("parse failure")); err != nil {
		t.Fatal(err)
	}

	if count, err := RetryWorkFailures(t.Context(), store, "process", failingPublisher{}); err == nil || count != 0 {
		t.Fatalf("retry during publish failure = %d, %v; want zero and a publish error", count, err)
	}

	failures, err := store.WorkFailures(t.Context(), "process")
	if err != nil {
		t.Fatal(err)
	}

	if len(failures) != 1 || failures[0].Attempts != 0 ||
		failures[0].LastError != "parse failure" {
		t.Fatalf("publish failure should leave the original diagnostic visible: %+v", failures)
	}

	publisher := &recordingPublisher{}

	count, err := RetryWorkFailures(t.Context(), store, "process", publisher)
	if err != nil || count != 1 || publisher.messages != 1 {
		t.Fatalf("retried=%d published=%d err=%v, want 1, 1, nil", count, publisher.messages, err)
	}
}

type retryPublisherFunc func(context.Context, string, string, []byte) error

func (publish retryPublisherFunc) Publish(ctx context.Context, subject, id string, payload []byte) error {
	return publish(ctx, subject, id, payload)
}

func TestRetryWorkFailuresResetsBeforeDelivery(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	store, err := pollingstore.Initialize(ctx, t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	const stage, accession, subject = "download", "0000000001-26-000001", "sec.filing.discovered.10-K"

	payload := []byte(`{"accession_number":"0000000001-26-000001"}`)
	for range 5 {
		if _, err := store.RecordWorkFailure(ctx, stage, accession, subject, payload, errors.New("old failure")); err != nil {
			t.Fatal(err)
		}
	}

	// Simulate the consumer recording a failure before the publish returns.
	publisher := retryPublisherFunc(func(ctx context.Context, subject, _ string, payload []byte) error {
		attempts, err := store.RecordWorkFailure(ctx, stage, accession, subject, payload, errors.New("fresh failure"))
		if err != nil || attempts != 1 {
			t.Fatalf("consumer saw attempt %d, err %v; want one and nil", attempts, err)
		}

		return nil
	})
	if count, err := RetryWorkFailures(ctx, store, stage, publisher); err != nil || count != 1 {
		t.Fatalf("retried = %d, %v; want one and nil", count, err)
	}

	failures, err := store.WorkFailures(ctx, stage)
	if err != nil {
		t.Fatal(err)
	}

	if len(failures) != 1 || failures[0].Attempts != 1 || failures[0].LastError != "fresh failure" {
		t.Fatalf("retry command overwrote the worker's result: %+v", failures)
	}
}

func TestOwnershipRetryIncludesAcquisitionAndProcessing(t *testing.T) {
	t.Parallel()

	store, err := pollingstore.Initialize(t.Context(), t.TempDir()+"/polling.db")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	for _, stage := range []string{"ownership", "ownership-process"} {
		if _, err := store.RecordWorkFailure(t.Context(), stage,
			"0000000001-26-000001", "sec.filing.test.4", []byte("{}"),
			errors.New("retry ownership work")); err != nil {
			t.Fatal(err)
		}
	}

	publisher := &recordingPublisher{}

	count, err := RetryWorkFailures(t.Context(), store, "ownership", publisher)
	if err != nil {
		t.Fatal(err)
	}

	if count != 2 || publisher.messages != 2 {
		t.Fatalf("retried=%d published=%d, want 2 and 2", count, publisher.messages)
	}
}
