// Package sqlite implements the common lifecycle for feature databases.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/xerr"

	"github.com/mattn/go-sqlite3"
)

// ErrUninitialized identifies a SQLite file without application schema objects.
var ErrUninitialized = errors.New("database schema is uninitialized")

const writerOptions = "&_txlock=immediate&_foreign_keys=on"

// OpenExisting opens a provisioned database for writing without creating it.
func OpenExisting(ctx context.Context, path string) (*sql.DB, error) {
	return openExisting(ctx, path, "mode=rw"+writerOptions)
}

// OpenReadOnly opens a provisioned database for inspection.
func OpenReadOnly(ctx context.Context, path string) (*sql.DB, error) {
	return openExisting(ctx, path, "mode=ro")
}

func openExisting(ctx context.Context, path, options string) (*sql.DB, error) {
	if err := checkFile(path); err != nil {
		return nil, err
	}

	db, err := open(path, options)
	if err != nil {
		return nil, err
	}

	populated, err := hasSchema(ctx, db)
	if err == nil && populated {
		return db, nil
	}

	_ = db.Close()

	if err != nil {
		return nil, err
	}

	return nil, ErrUninitialized
}

// Initialize applies the current schema only to a new or empty database.
func Initialize(ctx context.Context, path, label, schema string) (*sql.DB, bool, error) {
	if err := checkFile(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, false, err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, false, fmt.Errorf("create database directory: %w", err)
	}

	db, err := open(path, "mode=rwc"+writerOptions)
	if err != nil {
		return nil, false, err
	}

	created, err := initializeSchema(ctx, db, schema)
	if err != nil {
		_ = db.Close()

		return nil, false, err
	}

	if created {
		ctxlog.FromContext(ctx).Info("database created", "database", label, "path", path)
	}

	return db, created, nil
}

func checkFile(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("database path is required")
	}

	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular database file", path)
	}

	return nil
}

func open(path, options string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	dsn := url.URL{
		Scheme: "file", Path: filepath.ToSlash(absolute),
		RawQuery: options + "&_busy_timeout=5000",
	}

	db, err := sql.Open("sqlite3", dsn.String())
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	return db, nil
}

type schemaReader interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func hasSchema(ctx context.Context, db schemaReader) (bool, error) {
	var populated bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'
	)`).Scan(&populated); err != nil {
		return false, fmt.Errorf("read database schema: %w", err)
	}

	return populated, nil
}

func initializeSchema(ctx context.Context, db *sql.DB, schema string) (bool, error) {
	created, err := applySchema(ctx, db, schema)
	if err != nil {
		return false, err
	}

	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode); err != nil {
		return false, fmt.Errorf("enable database WAL: %w", err)
	}

	if mode != "wal" {
		return false, fmt.Errorf("enable database WAL: SQLite returned journal mode %q", mode)
	}

	return created, nil
}

func applySchema(ctx context.Context, db *sql.DB, schema string) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin schema transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	populated, err := hasSchema(ctx, tx)
	if err != nil {
		return false, err
	}

	if populated {
		return false, tx.Commit()
	}

	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return false, fmt.Errorf("create database schema: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 1"); err != nil {
		return false, fmt.Errorf("record database schema version: %w", err)
	}

	return true, tx.Commit()
}

// NeedsSetup reports whether initializing a database can resolve the error.
func NeedsSetup(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, ErrUninitialized)
}

// NeedsReset reports a database format that setup cannot repair in place.
func NeedsReset(err error) bool {
	driverErr, ok := errors.AsType[sqlite3.Error](err)

	return ok && (driverErr.Code == sqlite3.ErrCorrupt || driverErr.Code == sqlite3.ErrNotADB)
}

// SetupError reports a database problem and includes a command for initialization.
func SetupError(err error, label, path, command string) error {
	problem := err.Error()

	if errors.Is(err, os.ErrNotExist) {
		problem = "database file is missing"
	}

	report := &xerr.PreflightError{
		Title:    label + " database is unavailable",
		Problems: []string{fmt.Sprintf("%s: %s", path, problem)},
		Cause:    err,
	}
	if NeedsSetup(err) {
		report.Hints = []string{command}
	} else if NeedsReset(err) {
		report.Hints = []string{"After an explicitly authorized reset, initialize the database:", command}
	}

	return report
}
