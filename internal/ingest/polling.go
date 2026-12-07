package ingest

import (
	"context"
	"io"

	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
)

// FailureStore is the processing worker's view of the polling database.
type FailureStore struct {
	store *pollingstore.Store
}

// OpenFailureStore opens the existing polling database for failure recording.
func OpenFailureStore(ctx context.Context, path string) (*FailureStore, error) {
	store, err := pollingstore.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return &FailureStore{store: store}, nil
}

// RecordWorkFailure records a failed processing attempt.
func (s *FailureStore) RecordWorkFailure(ctx context.Context, stage, accession, subject string,
	payload []byte, workErr error,
) (int, error) {
	return s.store.RecordWorkFailure(ctx, stage, accession, subject, payload, workErr)
}

// ResolveWorkFailure clears the failure for successfully processed work.
func (s *FailureStore) ResolveWorkFailure(ctx context.Context, stage, accession string) error {
	return s.store.ResolveWorkFailure(ctx, stage, accession)
}

// Close releases the polling database.
func (s *FailureStore) Close() error {
	return s.store.Close()
}

// InitializePolling creates the polling schema in a new or empty database.
func InitializePolling(ctx context.Context, path string) (io.Closer, error) {
	store, err := pollingstore.Initialize(ctx, path)
	if err != nil {
		return nil, err
	}

	return store, nil
}

// InspectPolling checks the polling schema without allowing writes.
func InspectPolling(ctx context.Context, path string) error {
	return pollingstore.InspectSchema(ctx, path)
}
