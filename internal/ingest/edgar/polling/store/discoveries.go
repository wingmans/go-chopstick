package store

import (
	"context"
	"encoding/json"
	"fmt"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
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
	return s.saveDiscoveries(ctx, discoveries, false)
}

// ReplayDiscoveries queues discoveries in the historical rebuild scope.
func (s *Store) ReplayDiscoveries(ctx context.Context, discoveries []events.Event) ([]events.Event, error) {
	return s.saveDiscoveries(ctx, discoveries, true)
}

func (s *Store) saveDiscoveries(ctx context.Context, discoveries []events.Event, replay bool) ([]events.Event, error) {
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
		cik, err := normalizeCIK(event.CIK)
		if err != nil {
			return nil, fmt.Errorf("normalize CIK for %s: %w", event.AccessionNumber, err)
		}

		result, err := queries.InsertDiscoveredAccession(
			ctx,
			dbgen.InsertDiscoveredAccessionParams{
				AccessionNumber: event.AccessionNumber,
				CIK:             cik,
				CompanyName:     event.CompanyName,
				FormType:        event.FormType,
				FilingDate:      event.FilingDate,
				FilingPath:      event.FilingPath,
				FilingURL:       event.FilingURL,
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

		if rowsAffected == 0 && event.SourceFeed == "BATCH" {
			if err := queries.PreferIndexPath(ctx, dbgen.PreferIndexPathParams{
				AccessionNumber: event.AccessionNumber,
				CIK:             cik,
				CompanyName:     event.CompanyName,
				FormType:        event.FormType,
				FilingDate:      event.FilingDate,
				FilingPath:      event.FilingPath,
				FilingURL:       event.FilingURL,
			}); err != nil {
				return nil, err
			}
		}

		if rowsAffected > 0 || replay {
			payload, err := json.Marshal(event)
			if err != nil {
				return nil, fmt.Errorf("encode discovery event: %w", err)
			}

			subject := events.SubjectFor(events.DiscoverySubject,
				event.FormType)

			queued, err := queries.SaveOutboxMessage(
				ctx,
				dbgen.SaveOutboxMessageParams{
					EventID: event.EventID,
					Subject: subject,
					Payload: payload,
				},
			)
			if err != nil {
				return nil, fmt.Errorf("enqueue discovery event: %w", err)
			}

			count, err := queued.RowsAffected()
			if err != nil {
				return nil, err
			}

			if count > 0 {
				newEvents = append(newEvents, event)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return newEvents, nil
}
