-- name: SaveDeadLetter :exec
INSERT INTO dead_letters (feed_url, title, link, raw_entry, reason)
VALUES (?, ?, ?, ?, ?);

-- name: InsertDiscoveredAccession :execresult
INSERT INTO processed_accessions (
    accession_number,
    cik,
    company_name,
    form_type,
    filing_date,
    filing_path,
    filing_url,
    source_feed
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(accession_number) DO NOTHING;

-- name: PreferIndexPath :exec
UPDATE processed_accessions
SET cik = sqlc.arg(cik),
    company_name = sqlc.arg(company_name),
    form_type = sqlc.arg(form_type),
    filing_date = sqlc.arg(filing_date),
    filing_path = sqlc.arg(filing_path),
    filing_url = sqlc.arg(filing_url)
WHERE accession_number = sqlc.arg(accession_number)
    AND source_feed = 'BATCH'
    AND filing_path > sqlc.arg(filing_path);

-- name: GetFiling :one
SELECT * FROM processed_accessions WHERE accession_number = ?;

-- name: ListFilings :many
SELECT * FROM processed_accessions
WHERE (
    sqlc.arg(query_pattern) = ''
    OR company_name LIKE sqlc.arg(query_pattern)
    OR accession_number LIKE sqlc.arg(query_pattern)
    OR cik LIKE sqlc.arg(query_pattern)
)
    AND (sqlc.arg(filter_cik) = '' OR cik = sqlc.arg(filter_cik))
    AND (sqlc.arg(filter_form) = '' OR upper(form_type) = sqlc.arg(filter_form))
    AND (sqlc.arg(topic_forms) = '[]'
        OR upper(form_type) IN (SELECT value FROM json_each(sqlc.arg(topic_forms))))
    AND (sqlc.arg(from_date) = '' OR filing_date >= sqlc.arg(from_date))
    AND (sqlc.arg(to_date) = '' OR filing_date <= sqlc.arg(to_date))
ORDER BY filing_date DESC, processed_at DESC, accession_number DESC
LIMIT sqlc.arg(row_limit);

-- name: SaveOutboxMessage :execresult
INSERT INTO outbox_messages (event_id, subject, payload)
VALUES (?, ?, ?)
ON CONFLICT(event_id) DO NOTHING;

-- name: ClearOutbox :exec
DELETE FROM outbox_messages;

-- name: ClearWorkFailures :exec
DELETE FROM work_failures;

-- name: PendingOutboxMessages :many
SELECT id, event_id, subject, payload
FROM outbox_messages
WHERE published_at IS NULL
ORDER BY id;

-- name: RecordOutboxPublishFailure :exec
UPDATE outbox_messages
SET attempt_count = attempt_count + 1,
    last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id);

-- name: MarkOutboxPublished :exec
UPDATE outbox_messages
SET published_at = CURRENT_TIMESTAMP,
    attempt_count = attempt_count + 1,
    last_error = ''
WHERE id = ?;

-- name: PendingOutboxCount :one
SELECT COUNT(*)
FROM outbox_messages
WHERE published_at IS NULL;

-- name: RecordWorkFailure :exec
INSERT INTO work_failures (
    stage,
    accession_number,
    subject,
    payload,
    attempt_count,
    last_error
) VALUES (?, ?, ?, ?, 1, ?)
ON CONFLICT(stage, accession_number) DO UPDATE SET
    subject = excluded.subject,
    payload = excluded.payload,
    attempt_count = CASE
        WHEN work_failures.resolved_at IS NULL
        THEN work_failures.attempt_count + 1
        ELSE 1
    END,
    last_failed_at = CURRENT_TIMESTAMP,
    last_error = excluded.last_error,
    resolved_at = NULL;

-- name: WorkFailureAttempts :one
SELECT attempt_count
FROM work_failures
WHERE stage = sqlc.arg(stage)
  AND accession_number = sqlc.arg(accession_number);

-- name: ResolveWorkFailure :exec
UPDATE work_failures
SET resolved_at = CURRENT_TIMESTAMP
WHERE stage = sqlc.arg(stage)
  AND accession_number = sqlc.arg(accession_number)
  AND resolved_at IS NULL;

-- name: WorkFailures :many
SELECT
    stage,
    accession_number,
    subject,
    payload,
    attempt_count,
    last_failed_at,
    last_error
FROM work_failures
WHERE resolved_at IS NULL
  AND (
    CAST(sqlc.arg(filter_stage) AS TEXT) = ''
    OR stage = CAST(sqlc.arg(filter_stage) AS TEXT)
    OR (sqlc.arg(filter_stage) = 'ownership' AND stage = 'ownership-process')
  )
ORDER BY last_failed_at DESC, accession_number;

-- name: MarkWorkFailureRetryQueued :exec
UPDATE work_failures
SET attempt_count = 0,
    last_error = 'retry queued'
WHERE stage = sqlc.arg(stage)
  AND accession_number = sqlc.arg(accession_number);

-- name: PollingStats :one
SELECT
    (SELECT COUNT(*) FROM processed_accessions) AS accessions,
    (SELECT COUNT(*) FROM outbox_messages WHERE published_at IS NULL) AS outbox_pending,
    (SELECT COUNT(*) FROM outbox_messages WHERE published_at IS NOT NULL) AS outbox_published,
    (SELECT COUNT(*) FROM work_failures WHERE resolved_at IS NULL) AS failures;
