package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOutboxPreservesAcknowledgedRows(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	store, err := Initialize(ctx, filepath.Join(t.TempDir(), "polling.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	var (
		id        int64
		lastError sql.NullString
	)

	err = store.db.QueryRowContext(ctx, `INSERT INTO outbox_messages (event_id, subject, payload)
		VALUES ('event', 'subject', X'00') RETURNING id, last_error`).Scan(&id, &lastError)
	if err != nil || lastError.Valid {
		t.Fatalf("new outbox last_error = %v, %v, want NULL", lastError, err)
	}

	if err := store.RecordOutboxPublishFailure(ctx, id, "publish failed"); err != nil {
		t.Fatal(err)
	}

	err = store.db.QueryRowContext(ctx, `SELECT last_error FROM outbox_messages WHERE id = ?`, id).Scan(&lastError)
	if err != nil || !lastError.Valid || lastError.String != "publish failed" {
		t.Fatalf("failed outbox last_error = %v, %v, want publish failure", lastError, err)
	}

	if err := store.MarkOutboxPublished(ctx, id); err != nil {
		t.Fatal(err)
	}

	err = store.db.QueryRowContext(ctx, `SELECT last_error FROM outbox_messages WHERE id = ?`, id).Scan(&lastError)
	if err != nil || lastError.Valid {
		t.Fatalf("published outbox last_error = %v, %v, want NULL", lastError, err)
	}

	// Use a fixed time to catch a second acknowledgement rewriting the timestamp.
	const acknowledgedAt = "2026-01-01 00:00:00"
	if _, err := store.db.ExecContext(ctx, `UPDATE outbox_messages SET published_at = ? WHERE id = ?`, acknowledgedAt, id); err != nil {
		t.Fatal(err)
	}

	if err := store.RecordOutboxPublishFailure(ctx, id, "late timeout"); err != nil {
		t.Fatal(err)
	}

	if err := store.MarkOutboxPublished(ctx, id); err != nil {
		t.Fatal(err)
	}

	var (
		publishedAt string
		attempts    int
	)

	err = store.db.QueryRowContext(ctx, `SELECT published_at, attempt_count, last_error
		FROM outbox_messages WHERE id = ?`, id).Scan(&publishedAt, &attempts, &lastError)
	if err != nil || publishedAt != acknowledgedAt || attempts != 2 || lastError.Valid {
		t.Fatalf("acknowledged outbox state = %q, %d, %v, %v; want original time, 2 attempts and NULL error",
			publishedAt, attempts, lastError, err)
	}

	if err := store.MarkOutboxPublished(ctx, id+1); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("publish missing outbox message = %v, want os.ErrNotExist", err)
	}

	if err := store.RecordOutboxPublishFailure(ctx, id+1, "publish failed"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("record failure for missing outbox message = %v, want os.ErrNotExist", err)
	}
}
