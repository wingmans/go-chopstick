// Package store persists daily forex rates in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"

	"wingman.com/chopstick/internal/platform/sqlite"
)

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

// Coverage describes the latest stored date and dates within a requested range.
type Coverage struct {
	Latest string
	Dates  map[string]struct{}
}

// ReadCoverage reads stored observation dates without creating a database.
func ReadCoverage(ctx context.Context, path string, pair Pair, from, through string) (Coverage, error) {
	db, err := openReadOnly(ctx, path)
	if errors.Is(err, os.ErrNotExist) {
		return Coverage{}, nil
	}

	if err != nil {
		return Coverage{}, err
	}

	defer func() { _ = db.Close() }()

	rows, err := db.QueryContext(ctx, `SELECT observation_date FROM forex_rates
		WHERE currency = ? AND denomination = ? AND observation_date <= ?
		ORDER BY observation_date`, pair.Currency, pair.Denomination, through)
	if err != nil {
		return Coverage{}, err
	}
	defer func() { _ = rows.Close() }()

	result := Coverage{Dates: make(map[string]struct{})}

	for rows.Next() {
		var date string

		if err := rows.Scan(&date); err != nil {
			return Coverage{}, err
		}

		result.Latest = date
		if date >= from {
			result.Dates[date] = struct{}{}
		}
	}

	return result, rows.Err()
}

// Series describes the full downloaded date range of a currency pair.
type Series struct {
	Currency     string
	Denomination string
	First        string
	Latest       string
	Observations int
}

// Inventory lists the currency pairs and ranges present in the local database.
func Inventory(ctx context.Context, path string) ([]Series, error) {
	db, err := openReadOnly(ctx, path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	defer func() { _ = db.Close() }()

	rows, err := db.QueryContext(ctx, `SELECT currency, denomination, MIN(observation_date), MAX(observation_date), COUNT(*)
		FROM forex_rates GROUP BY currency, denomination ORDER BY currency, denomination`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var result []Series

	for rows.Next() {
		var series Series

		if err := rows.Scan(&series.Currency, &series.Denomination, &series.First, &series.Latest, &series.Observations); err != nil {
			return nil, err
		}

		result = append(result, series)
	}

	return result, rows.Err()
}

func openReadOnly(ctx context.Context, path string) (*sql.DB, error) {
	dsn, err := sqlite.ReadOnlyDSN(path)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	var initialized bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
	)`).Scan(&initialized); err != nil {
		_ = db.Close()

		return nil, err
	}

	if !initialized {
		_ = db.Close()

		return nil, os.ErrNotExist
	}

	return db, nil
}

// Save upserts a batch of observations in one transaction.
func Save(ctx context.Context, path string, pair Pair, observations []Observation) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(absolute), 0o750); err != nil {
		return err
	}

	dsn := url.URL{
		Scheme: "file", Path: filepath.ToSlash(absolute),
		RawQuery: "mode=rwc&_busy_timeout=5000&_txlock=immediate&_journal_mode=WAL",
	}

	db, err := sql.Open("sqlite3", dsn.String())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS forex_rates (
		currency TEXT NOT NULL,
		denomination TEXT NOT NULL,
		observation_date TEXT NOT NULL,
		rate REAL NOT NULL CHECK (rate > 0),
		PRIMARY KEY (currency, denomination, observation_date)
	)`); err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO forex_rates (currency, denomination, observation_date, rate)
		VALUES (?, ?, ?, ?) ON CONFLICT (currency, denomination, observation_date) DO UPDATE SET rate = excluded.rate`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	for _, observation := range observations {
		if _, err := stmt.ExecContext(ctx, pair.Currency, pair.Denomination, observation.Date, observation.Value); err != nil {
			return err
		}
	}

	return tx.Commit()
}
