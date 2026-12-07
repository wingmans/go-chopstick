package store

import (
	"context"
	"encoding/json"
	"fmt"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/ingest/internal/edgar/polling/store/dbgen"
)

type DeadLetter struct {
	FeedURL  string
	Title    string
	Link     string
	RawEntry string
	Reason   string
}

// SaveDeadLetter persists a dead letter entry into the database.
func (s *Store) SaveDeadLetter(ctx context.Context, letter DeadLetter) error {
	return s.queries.SaveDeadLetter(ctx, dbgen.SaveDeadLetterParams{
		FeedURL:  letter.FeedURL,
		Title:    letter.Title,
		Link:     letter.Link,
		RawEntry: letter.RawEntry,
		Reason:   letter.Reason,
	})
}

// SaveDiscoveries atomically records new accessions and queues their events.
func (s *Store) SaveDiscoveries(ctx context.Context,
	discoveries []events.Event,
) ([]events.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)

	var newEvents []events.Event

	for _, event := range discoveries {
		result, err := queries.InsertDiscoveredAccession(
			ctx,
			dbgen.InsertDiscoveredAccessionParams{
				AccessionNumber: event.AccessionNumber,
				CIK:             event.CIK,
				FormType:        event.FormType,
				SourceFeed:      event.SourceFeed,
			},
		)
		if err != nil {
			return nil, err
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return nil, err
		}

		// Queue an event only when its accession was newly inserted.
		if rowsAffected > 0 {
			payload, err := json.Marshal(event)
			if err != nil {
				return nil, fmt.Errorf("encode discovery event: %w", err)
			}

			subject := events.SubjectFor(events.DiscoverySubject,
				event.FormType)
			if err := queries.SaveOutboxMessage(
				ctx,
				dbgen.SaveOutboxMessageParams{
					EventID: event.EventID,
					Subject: subject,
					Payload: payload,
				},
			); err != nil {
				return nil, fmt.Errorf("enqueue discovery event: %w", err)
			}

			newEvents = append(newEvents, event)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return newEvents, nil
}
