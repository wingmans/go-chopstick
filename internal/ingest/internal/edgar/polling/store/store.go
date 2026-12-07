package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"wingman.com/chopstick/internal/ingest/internal/edgar/polling/store/dbgen"
	"wingman.com/chopstick/internal/platform/sqlite"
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

// InspectSchema checks the schema of an existing polling database.
func InspectSchema(ctx context.Context, path string) error {
	db, err := sqlite.OpenReadOnly(ctx, path, pollingSchemaVersion)
	if err != nil {
		return err
	}

	work, err := prepare(ctx, db)
	if err != nil {
		return err
	}

	return work.Close()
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
