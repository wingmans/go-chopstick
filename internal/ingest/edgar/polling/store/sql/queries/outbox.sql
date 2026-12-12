-- name: EnqueueOutboxMessage :execrows
INSERT INTO outbox_messages (event_id, subject, payload)
VALUES (sqlc.arg(event_id), sqlc.arg(subject), sqlc.arg(payload))
ON CONFLICT(event_id) DO NOTHING;

-- name: ClearOutbox :exec
DELETE FROM outbox_messages;

-- name: ListPendingOutboxMessages :many
SELECT id, event_id, subject, payload
FROM outbox_messages
WHERE published_at IS NULL
ORDER BY id;

-- name: RecordOutboxPublishFailure :execrows
UPDATE outbox_messages
SET attempt_count = attempt_count + 1,
    last_error = sqlc.narg(last_error)
WHERE id = sqlc.arg(id) AND published_at IS NULL;

-- name: MarkOutboxPublished :execrows
UPDATE outbox_messages
SET published_at = CURRENT_TIMESTAMP,
    attempt_count = attempt_count + 1,
    last_error = NULL
WHERE id = sqlc.arg(id) AND published_at IS NULL;

-- name: HasOutboxMessage :one
SELECT EXISTS(SELECT 1 FROM outbox_messages WHERE id = sqlc.arg(id));

-- name: CountPendingOutboxMessages :one
SELECT COUNT(*)
FROM outbox_messages
WHERE published_at IS NULL;
