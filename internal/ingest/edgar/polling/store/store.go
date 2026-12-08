package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"wingmans/chopstick/internal/ingest/edgar/polling/store/dbgen"
	"wingmans/chopstick/internal/platform/sqlite"
)

// Store owns the polling SQLite database and its prepared queries.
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

// Initialize creates the polling schema during setup.
func Initialize(ctx context.Context, path string) (*Store, error) {
	db, _, err := sqlite.Initialize(ctx, path, "polling", pollingSchemaVersion, pollingSchema)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenExisting opens the provisioned polling database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path, pollingSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens the filing catalog for readers.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path, pollingSchemaVersion)
	if err != nil {
		return nil, err
	}

	return prepare(ctx, db)
}

// InspectSchema checks the schema of an existing polling database.
func InspectSchema(ctx context.Context, path string) error {
	work, err := OpenReadOnly(ctx, path)
	if err != nil {
		return err
	}

	return work.Close()
}

// Filing is one catalog entry keyed by SEC accession.
type Filing = dbgen.ProcessedAccession

// FilingFilter controls the filing catalog listing.
type FilingFilter struct {
	Query      string
	CIK        string
	FormType   string
	TopicForms []string
	From       string
	To         string
}

// GetFiling returns the retained reference for an accession.
func (s *Store) GetFiling(ctx context.Context, accession string) (Filing, error) {
	return s.queries.GetFiling(ctx, accession)
}

// ListFilings returns the most recent filings matching the News filters.
func (s *Store) ListFilings(ctx context.Context, filter FilingFilter) ([]Filing, error) {
	pattern := ""
	if filter.Query != "" {
		pattern = "%" + filter.Query + "%"
	}

	topicForms, err := json.Marshal(append([]string{}, filter.TopicForms...))
	if err != nil {
		return nil, err
	}

	return s.queries.ListFilings(ctx, dbgen.ListFilingsParams{
		QueryPattern: pattern,
		FilterCIK:    filter.CIK,
		FilterForm:   strings.ToUpper(filter.FormType),
		TopicForms:   string(topicForms),
		FromDate:     filter.From,
		ToDate:       filter.To,
		RowLimit:     100,
	})
}

// ResetWork clears the outbox and failures before repopulating a rebuilt stream.
func (s *Store) ResetWork(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	if err := queries.ClearOutbox(ctx); err != nil {
		return err
	}

	if err := queries.ClearWorkFailures(ctx); err != nil {
		return err
	}

	return tx.Commit()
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

// Close terminates the database connection associated with the work store.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}
