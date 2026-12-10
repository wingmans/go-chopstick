package store

import (
	"context"
	"fmt"
	"time"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
)

// WorkFailure is the current failure state for one pipeline item.
type WorkFailure struct {
	Stage           string
	AccessionNumber string
	Subject         string
	Payload         []byte
	Attempts        int
	LastFailedAt    time.Time
	LastError       string
}

// RecordWorkFailure records one failed delivery and returns the consecutive
// attempt count. A failure after a resolved item starts at one again.
func (s *Store) RecordWorkFailure(ctx context.Context, stage,
	accession, subject string, payload []byte, workErr error,
) (int, error) {
	if err := s.queries.RecordWorkFailure(
		ctx,
		dbgen.RecordWorkFailureParams{
			Stage:           stage,
			AccessionNumber: accession,
			Subject:         subject,
			Payload:         payload,
			LastError:       workErr.Error(),
		},
	); err != nil {
		return 0, fmt.Errorf("record %s failure: %w", stage, err)
	}

	attempts, err := s.queries.WorkFailureAttempts(
		ctx,
		dbgen.WorkFailureAttemptsParams{
			Stage:           stage,
			AccessionNumber: accession,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("read %s failure attempts: %w", stage, err)
	}

	return int(attempts), nil
}

// ResolveWorkFailure marks any previous failure for an item as resolved.
func (s *Store) ResolveWorkFailure(ctx context.Context, stage, accession string) error {
	err := s.queries.ResolveWorkFailure(ctx, dbgen.ResolveWorkFailureParams{
		Stage:           stage,
		AccessionNumber: accession,
	})
	if err != nil {
		return fmt.Errorf("resolve %s failure: %w", stage, err)
	}

	return nil
}

// WorkFailures returns unresolved failures, optionally for one stage.
func (s *Store) WorkFailures(ctx context.Context, stage string) ([]WorkFailure, error) {
	rows, err := s.queries.WorkFailures(ctx, stage)
	if err != nil {
		return nil, fmt.Errorf("read work failures: %w", err)
	}

	failures := make([]WorkFailure, 0, len(rows))

	for _, row := range rows {
		lastFailedAt, err := time.Parse(time.DateTime, row.LastFailedAt)
		if err != nil {
			return nil, fmt.Errorf("read %s failure time for %s: %w", row.Stage, row.AccessionNumber, err)
		}

		failures = append(failures, WorkFailure{
			Stage:           row.Stage,
			AccessionNumber: row.AccessionNumber,
			Subject:         row.Subject,
			Payload:         row.Payload,
			Attempts:        int(row.AttemptCount),
			LastFailedAt:    lastFailedAt,
			LastError:       row.LastError,
		})
	}

	return failures, nil
}

func (s *Store) MarkWorkFailureRetryQueued(ctx context.Context, stage, accession string) error {
	err := s.queries.MarkWorkFailureRetryQueued(ctx, dbgen.MarkWorkFailureRetryQueuedParams{
		Stage: stage, AccessionNumber: accession,
	})
	if err != nil {
		return fmt.Errorf("mark retry queued: %w", err)
	}

	return nil
}
