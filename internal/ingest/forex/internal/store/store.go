// Package store persists daily forex rates in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"wingman.com/chopstick/internal/ingest/forex/internal/store/dbgen"
	"wingman.com/chopstick/internal/platform/sqlite"
)

// Store holds the database and prepared forex queries for one command.
type Store struct {
	db      *sql.DB
	queries *dbgen.Queries
}

// Initialize prepares the forex database for use by setup.
func Initialize(ctx context.Context, path string) error {
	db, _, err := sqlite.Initialize(ctx, path, "forex", schemaVersion, schema)
	if err != nil {
		db, err = openLegacy(ctx, path, sqlite.OpenExisting, err)
		if err != nil {
			return err
		}
	}

	store, err := prepare(ctx, db)
	if err != nil {
		return err
	}

	return store.Close()
}

// OpenExisting opens a provisioned forex database.
func OpenExisting(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenExisting(ctx, path, schemaVersion)
	if err != nil {
		db, err = openLegacy(ctx, path, sqlite.OpenExisting, err)
		if err != nil {
			return nil, err
		}
	}

	return prepare(ctx, db)
}

// OpenReadOnly opens a provisioned forex database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.OpenReadOnly(ctx, path, schemaVersion)
	if err != nil {
		db, err = openLegacy(ctx, path, sqlite.OpenReadOnly, err)
		if err != nil {
			return nil, err
		}
	}

	return prepare(ctx, db)
}

// openLegacy recognizes the exact rate table used before version markers.
func openLegacy(ctx context.Context, path string, open func(context.Context, string, int) (*sql.DB, error),
	versionErr error,
) (*sql.DB, error) {
	version, mismatch := errors.AsType[*sqlite.SchemaVersionError](versionErr)
	if !mismatch || version.Found != 0 {
		return nil, versionErr
	}

	db, err := open(ctx, path, 0)
	if err != nil {
		return nil, err
	}

	var definition string

	err = db.QueryRowContext(ctx, "SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'forex_rates'").Scan(&definition)
	if err == nil && strings.EqualFold(normalizeDDL(definition), normalizeDDL(schema)) {
		return db, nil
	}

	_ = db.Close()

	return nil, fmt.Errorf("legacy forex table does not match the supported schema: %w", errors.Join(versionErr, err))
}

func normalizeDDL(ddl string) string {
	return strings.Join(strings.Fields(strings.TrimSuffix(strings.TrimSpace(ddl), ";")), " ")
}

func prepare(ctx context.Context, db *sql.DB) (*Store, error) {
	db.SetMaxOpenConns(1)

	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		_ = db.Close()

		return nil, err
	}

	return &Store{db: db, queries: queries}, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	return errors.Join(s.queries.Close(), s.db.Close())
}

// Pair identifies a stored currency series.
type Pair struct {
	Currency     string
	Denomination string
}

// Observation is one stored daily rate.
type Observation struct {
	Date  string
	Value float64
}

// ReadObservations returns all the pair's rates in publication date order.
func (s *Store) ReadObservations(ctx context.Context, pair Pair) ([]Observation, error) {
	rows, err := s.queries.ReadObservations(ctx, dbgen.ReadObservationsParams{
		Currency: pair.Currency, Denomination: pair.Denomination,
	})
	if err != nil {
		return nil, err
	}

	observations := make([]Observation, 0, len(rows))
	for _, row := range rows {
		observations = append(observations, Observation{Date: row.ObservationDate, Value: row.Rate})
	}

	return observations, nil
}

// Coverage describes the latest stored date and dates within a requested range.
type Coverage struct {
	Latest string
	Dates  map[string]struct{}
}

// ReadCoverage reads the latest date through the end date and the dates in the window.
func (s *Store) ReadCoverage(ctx context.Context, pair Pair, from, through string) (Coverage, error) {
	latest, err := s.queries.LatestObservation(ctx, dbgen.LatestObservationParams{
		Currency: pair.Currency, Denomination: pair.Denomination, ThroughDate: through,
	})
	if err != nil {
		return Coverage{}, err
	}

	dates, err := s.queries.ObservationDates(ctx, dbgen.ObservationDatesParams{
		Currency: pair.Currency, Denomination: pair.Denomination, FromDate: from, ThroughDate: through,
	})
	if err != nil {
		return Coverage{}, err
	}

	result := Coverage{Latest: latest, Dates: make(map[string]struct{}, len(dates))}
	for _, date := range dates {
		result.Dates[date] = struct{}{}
	}

	return result, nil
}

// Series describes the full downloaded date range of a currency pair.
type Series struct {
	Currency     string
	Denomination string
	First        string
	Latest       string
	Observations int
}

// Inventory lists the currency pairs and ranges present in the database.
func (s *Store) Inventory(ctx context.Context) ([]Series, error) {
	rows, err := s.queries.ListSeries(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]Series, len(rows))
	for i, row := range rows {
		result[i] = Series{
			Currency: row.Currency, Denomination: row.Denomination,
			First: row.FirstDate, Latest: row.LatestDate, Observations: int(row.Observations),
		}
	}

	return result, nil
}

// Save upserts a batch of observations in one transaction.
func (s *Store) Save(ctx context.Context, pair Pair, observations []Observation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	queries := s.queries.WithTx(tx)
	for _, observation := range observations {
		if err := queries.SaveObservation(ctx, dbgen.SaveObservationParams{
			Currency: pair.Currency, Denomination: pair.Denomination,
			ObservationDate: observation.Date, Rate: observation.Value,
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}
