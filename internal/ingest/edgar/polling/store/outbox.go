package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
)

// OutboxMessage is a discovery queued for delivery.
type OutboxMessage struct {
	ID      int64
	EventID string
	Subject string
	Payload []byte
}

func (s *Store) PendingOutboxMessages(ctx context.Context) ([]OutboxMessage, error) {
	rows, err := s.queries.ListPendingOutboxMessages(ctx)
	if err != nil {
		return nil, err
	}

	messages := make([]OutboxMessage, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, OutboxMessage(row))
	}

	return messages, nil
}

func (s *Store) RecordOutboxPublishFailure(ctx context.Context, id int64, lastError string) error {
	rows, err := s.queries.RecordOutboxPublishFailure(ctx, dbgen.RecordOutboxPublishFailureParams{
		ID:        id,
		LastError: sql.NullString{String: lastError, Valid: lastError != ""},
	})
	if err := s.checkOutboxUpdate(ctx, id, rows, err); err != nil {
		return fmt.Errorf("record publication failure for outbox message %d: %w", id, err)
	}

	return nil
}

func (s *Store) MarkOutboxPublished(ctx context.Context, id int64) error {
	rows, err := s.queries.MarkOutboxPublished(ctx, id)
	if err := s.checkOutboxUpdate(ctx, id, rows, err); err != nil {
		return fmt.Errorf("mark outbox message %d published: %w", id, err)
	}

	return nil
}

// PendingOutbox returns the number of discovery events awaiting publication.
func (s *Store) PendingOutbox(ctx context.Context) (int, error) {
	count, err := s.queries.CountPendingOutboxMessages(ctx)
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func (s *Store) checkOutboxUpdate(ctx context.Context, id, rows int64, updateErr error) error {
	if updateErr != nil || rows != 0 {
		return updateErr
	}

	// A zero-row update can mean another publisher already acknowledged it.
	exists, err := s.queries.HasOutboxMessage(ctx, id)
	if err == nil && !exists {
		return os.ErrNotExist
	}

	return err
}
