-- name: ClearWorkFailures :exec
DELETE FROM work_failures;

-- name: RecordWorkFailure :one
INSERT INTO work_failures (
    stage,
    accession_number,
    subject,
    payload,
    attempt_count,
    last_error
) VALUES (
    sqlc.arg(stage),
    sqlc.arg(accession_number),
    sqlc.arg(subject),
    sqlc.arg(payload),
    1,
    sqlc.arg(last_error)
)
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
    resolved_at = NULL
RETURNING attempt_count;

-- name: ResolveWorkFailure :exec
UPDATE work_failures
SET resolved_at = CURRENT_TIMESTAMP
WHERE stage = sqlc.arg(stage)
  AND accession_number = sqlc.arg(accession_number)
  AND resolved_at IS NULL;

-- name: ListWorkFailures :many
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
