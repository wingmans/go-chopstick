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

// MarkSeen uses the reserved connection that owns the temporary seen_accessions table.
// It reports whether this import first saw the accession.
func (session *ImportSession) MarkSeen(ctx context.Context, accession string) (bool, error) {
	result, err := session.conn.ExecContext(ctx, `
		INSERT INTO temp.seen_accessions (accession) VALUES (:accession)
		ON CONFLICT(accession) DO NOTHING`, sql.Named("accession", accession))
	if err != nil {
		return false, fmt.Errorf("record ownership run accession %s: %w", accession, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("count recorded ownership run accession %s: %w", accession, err)
	}

	return rows == 1, nil
}

// Close drops the session table before returning the connection to the pool.
func (session *ImportSession) Close(ctx context.Context) error {
	_, err := session.conn.ExecContext(ctx, "DROP TABLE temp.seen_accessions")

	return errors.Join(err, session.conn.Close())
}
