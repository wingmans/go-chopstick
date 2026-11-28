package pipeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"wingman.com/chopstick/internal/edgar/pipeline/store"
	"wingman.com/chopstick/internal/edgar/pipeline/store/dbgen"
	"wingman.com/chopstick/internal/platform/ctxlog"
)

// Event represents the unified schema for both master.zip and RSS feeds.
type Event struct {
	SchemaVersion   int       `json:"schema_version"`
	EventID         string    `json:"event_id"`
	AccessionNumber string    `json:"accession_number"`
	CIK             string    `json:"cik"`
	CompanyName     string    `json:"company_name"`
	FormType        string    `json:"form_type"`
	FilingDate      string    `json:"filing_date"`
	FilingPath      string    `json:"filing_path"`
	IndexPath       string    `json:"index_path"`
	FilingURL       string    `json:"filing_url"`
	SourceFeed      string    `json:"source_feed"` // "BATCH" or "ATOM"
	Timestamp       time.Time `json:"observed_at"`
	Selected        *bool     `json:"selected,omitempty"`
	SelectionReason string    `json:"selection_reason,omitempty"`
	SelectionMode   string    `json:"selection_mode,omitempty"`
	SelectionSet    string    `json:"selection_set,omitempty"`
}

// EventSchemaVersion is the serialized filing-event contract version.
const EventSchemaVersion = 1

func normalizeEvent(event Event) Event {
	if event.SchemaVersion == 0 {
		event.SchemaVersion = EventSchemaVersion
	}

	if event.EventID == "" {
		event.EventID = "filing.discovered:" + event.AccessionNumber
	}

	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	return event
}

type DeadLetter struct {
	FeedURL  string
	Title    string
	Link     string
	RawEntry string
	Reason   string
}

type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
	mu      sync.Mutex
}

// Stats summarizes durable ingestion and failure state without exposing the
// polling database schema to callers.
type Stats struct {
	Accessions      int64 `json:"accessions"`
	OutboxPending   int64 `json:"outbox_pending"`
	OutboxPublished int64 `json:"outbox_published"`
	Failures        int64 `json:"failures"`
}

// Initialize prepares the polling database for use by setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, err := store.Initialize(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens a provisioned polling database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := store.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// InspectSchema checks the schema of an existing polling database.
func InspectSchema(ctx context.Context, path string) error {
	return store.InspectSchema(ctx, path)
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("prepare polling queries: %w", err)
	}

	return &Store{db: db, queries: queries}, nil
}

// Stats returns the current durable pipeline counts.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	row, err := s.queries.PollingStats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("read polling statistics: %w", err)
	}

	return Stats(row), nil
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

// IsDuplicate performs a fast check against the index.
func (s *Store) IsDuplicate(accessionNumber string) (bool, error) {
	return s.IsDuplicateContext(context.Background(), accessionNumber)
}

// IsDuplicate checks if the given accession number has already been processed.
func (s *Store) IsDuplicateContext(ctx context.Context, accessionNumber string) (bool, error) {
	return s.queries.IsDuplicate(ctx, accessionNumber)
}

// SaveAccession records a newly emitted accession number atomically.
// It ensures that the accession number is only saved if it hasn't been processed before.
func (s *Store) SaveAccession(event Event) error {
	return s.SaveAccessionContext(context.Background(), event)
}

func (s *Store) SaveAccessionContext(ctx context.Context, event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.saveBatchContext(ctx, []Event{event})

	return err
}

// SaveBatch performs bulk insertions inside a single transaction (essential for nightly master.zip).
func (s *Store) SaveBatch(events []Event) ([]Event, error) {
	return s.SaveBatchContext(context.Background(), events)
}

// SaveBatchContext performs bulk insertions inside a single transaction (essential for nightly master.zip).
func (s *Store) SaveBatchContext(ctx context.Context, events []Event) ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveBatchContext(ctx, events)
}

// PublishPending publishes every pending row and marks it only after PubAck.
func (s *Store) PublishPending(ctx context.Context,
	publisher Publisher,
) error {
	if publisher == nil {
		return nil
	}

	messages, err := s.queries.PendingOutboxMessages(ctx)
	if err != nil {
		return fmt.Errorf("read polling outbox: %w", err)
	}

	if len(messages) == 0 {
		return nil
	}

	logger := ctxlog.FromContext(ctx)
	started := time.Now()
	lastProgress := started
	published := 0

	logger.Info("outbox flush started", "pending", len(messages))

	for index, message := range messages {
		if err := publisher.Publish(ctx, message.Subject, message.EventID,
			message.Payload); err != nil {
			_ = s.queries.RecordOutboxPublishFailure(
				ctx,
				dbgen.RecordOutboxPublishFailureParams{
					LastError: err.Error(),
					ID:        message.ID,
				},
			)

			logger.Error("outbox flush failed",
				"published", published,
				"remaining", len(messages)-published,
				"event_id", message.EventID,
				"error", err)

			return fmt.Errorf("publish outbox message %d of %d: %w",
				index+1, len(messages), err)
		}

		if err := s.queries.MarkOutboxPublished(ctx, message.ID); err != nil {
			logger.Error("outbox acknowledgement persistence failed",
				"published", published,
				"remaining", len(messages)-published,
				"event_id", message.EventID,
				"error", err)

			return fmt.Errorf("mark polling outbox published: %w", err)
		}

		published++
		if time.Since(lastProgress) >= progressEvery {
			logger.Info("outbox publication progress",
				"published", published,
				"total", len(messages),
				"remaining", len(messages)-published)

			lastProgress = time.Now()
		}
	}

	logger.Info("outbox flush completed",
		"published", published,
		"duration_ms", time.Since(started).Milliseconds())

	return nil
}

// PendingOutbox returns the number of discovery events awaiting publication.
func (s *Store) PendingOutbox(ctx context.Context) (int, error) {
	count, err := s.queries.PendingOutboxCount(ctx)
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

// FilterNew persists the batch and returns only events inserted this time.
func (s *Store) FilterNew(ctx context.Context, events []Event) ([]Event, error) {
	return s.SaveBatchContext(ctx, events)
}

// Close terminates the database connection associated with the work store.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}

func (s *Store) saveBatchContext(ctx context.Context,
	events []Event,
) ([]Event, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)

	var newEvents []Event

	for _, event := range events {
		event = normalizeEvent(event)

		result, err := queries.SaveProcessedAccession(
			ctx,
			dbgen.SaveProcessedAccessionParams{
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

		// If a row was affected, it means the item was NOT a duplicate and was successfully inserted
		if rowsAffected > 0 {
			payload, err := json.Marshal(event)
			if err != nil {
				return nil, fmt.Errorf("encode discovery event: %w", err)
			}

			subject := SubjectFor(DiscoverySubject,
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
