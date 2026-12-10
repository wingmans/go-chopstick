package polling

import (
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

	publisher := &recordingPublisher{}

	count, err := RetryWorkFailures(t.Context(), store, "process", publisher)
	if err != nil {
		t.Fatal(err)
	}

	if count != 1 || publisher.messages != 1 {
		t.Fatalf("retried=%d published=%d, want 1 and 1", count,
			publisher.messages)
	}

	failures, err := store.WorkFailures(t.Context(), "process")
	if err != nil {
		t.Fatal(err)
	}

	if len(failures) != 1 || failures[0].Attempts != 0 ||
		failures[0].LastError != "retry queued" {
		t.Fatalf("unexpected queued retry: %+v", failures)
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
