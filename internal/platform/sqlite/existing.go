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
	"strconv"
	"strings"

	"github.com/mattn/go-sqlite3"

	"wingman.com/chopstick/internal/platform/ctxlog"
	"wingman.com/chopstick/internal/platform/xerr"
)

// ErrUninitialized identifies a SQLite file without a feature schema.
var ErrUninitialized = errors.New("database schema is uninitialized")

// SchemaVersionError reports a populated database with an unexpected version.
type SchemaVersionError struct {
	Found int
	Want  int
}

func (e *SchemaVersionError) Error() string {
	return fmt.Sprintf("database schema version is %d, want %d; rebuild is required", e.Found, e.Want)
}

const writerOptions = "&_txlock=immediate&_foreign_keys=on"

// OpenExisting opens a provisioned database for writing without creating it.
func OpenExisting(ctx context.Context, path string, version int) (*sql.DB, error) {
	return openExisting(ctx, path, "mode=rw"+writerOptions, version)
}

// OpenReadOnly opens a provisioned database for inspection.
func OpenReadOnly(ctx context.Context, path string, version int) (*sql.DB, error) {
	return openExisting(ctx, path, "mode=ro", version)
}

// InspectSchema checks a database without allowing writes.
func InspectSchema(ctx context.Context, path string, version int) error {
	db, err := OpenReadOnly(ctx, path, version)
	if err != nil {
		return err
	}

	return db.Close()
}

func openExisting(ctx context.Context, path, options string, version int) (*sql.DB, error) {
	if err := checkFile(path); err != nil {
		return nil, err
	}

	db, err := open(path, options)
	if err != nil {
		return nil, err
	}

	if err := checkSchema(ctx, db, version); err != nil {
		_ = db.Close()

		return nil, err
	}

	return db, nil
}

// Initialize applies the current schema only to a new or empty database.
func Initialize(ctx context.Context, path, label string, version int, schema string) (*sql.DB, bool, error) {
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

	created, err := initializeSchema(ctx, db, version, schema)
	if err != nil {
		_ = db.Close()

		return nil, false, err
	}

	if created {
		ctxlog.FromContext(ctx).Info("database created", "database", label,
			"path", path, "schema_version", version)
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

	return sql.Open("sqlite3", dsn.String())
}

type schemaReader interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func checkSchema(ctx context.Context, db schemaReader, want int) error {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read database schema version: %w", err)
	}

	if version == want {
		return nil
	}

	if version == 0 {
		var populated bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'
		)`).Scan(&populated); err != nil {
			return fmt.Errorf("inspect database schema: %w", err)
		}

		if !populated {
			return ErrUninitialized
		}
	}

	return &SchemaVersionError{Found: version, Want: want}
}

func initializeSchema(ctx context.Context, db *sql.DB, version int, schema string) (bool, error) {
	created, err := applySchema(ctx, db, version, schema)
	if err != nil {
		return false, err
	}

	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return false, fmt.Errorf("enable database WAL: %w", err)
	}

	return created, nil
}

func applySchema(ctx context.Context, db *sql.DB, version int, schema string) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin schema transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	err = checkSchema(ctx, tx, version)
	if err == nil {
		return false, tx.Commit()
	}

	if !errors.Is(err, ErrUninitialized) {
		return false, err
	}

	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return false, fmt.Errorf("create database schema: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "PRAGMA user_version = "+strconv.Itoa(version)); err != nil {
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
	if _, ok := errors.AsType[*SchemaVersionError](err); ok {
		return true
	}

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
