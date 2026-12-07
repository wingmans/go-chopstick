package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ImportSession holds the connection-local deduplication table for one import.
type ImportSession struct {
	conn *sql.Conn
}

// BeginImportSession reserves a connection for the duration of the import.
func (store *Store) BeginImportSession(ctx context.Context) (*ImportSession, error) {
	conn, err := store.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("open ownership import session: %w", err)
	}

	if _, err := conn.ExecContext(ctx, sessionSchema); err != nil {
		_ = conn.Close()

		return nil, fmt.Errorf("create ownership run deduplication table: %w", err)
	}

	return &ImportSession{conn: conn}, nil
}

// MarkSeen records the accession and reports whether this import first saw it.
func (session *ImportSession) MarkSeen(ctx context.Context, accession string) (bool, error) {
	result, err := session.conn.ExecContext(ctx,
		"INSERT OR IGNORE INTO temp.ownership_run_seen (accession) VALUES (?)", accession)
	if err != nil {
		return false, fmt.Errorf("record ownership run accession: %w", err)
	}

	rows, err := result.RowsAffected()

	return rows == 1, err
}

// Close drops the session table before returning the connection to the pool.
func (session *ImportSession) Close(ctx context.Context) error {
	_, err := session.conn.ExecContext(ctx, "DROP TABLE temp.ownership_run_seen")

	return errors.Join(err, session.conn.Close())
}
