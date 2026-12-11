-- name: ClaimWork :execrows
INSERT INTO sync_states (
    provider,
    symbol,
    lease_expires_at,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(lease_expires_at),
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol) DO UPDATE SET
    lease_expires_at = excluded.lease_expires_at,
    updated_at = excluded.updated_at
WHERE sync_states.lease_expires_at IS NULL
   OR replace(rtrim(sync_states.lease_expires_at, 'Z'), 'T', ' ') <= excluded.updated_at;

-- name: AdvanceSyncState :exec
INSERT INTO sync_states (
    provider,
    symbol,
    is_bootstrap_complete,
    covered_from,
    covered_through,
    observed_from,
    observed_through,
    is_reconciliation_required,
    failure_count,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    1,
    sqlc.narg(covered_from),
    sqlc.arg(covered_through),
    sqlc.narg(observed_from),
    sqlc.narg(observed_through),
    sqlc.arg(is_reconciliation_required),
    0,
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol) DO UPDATE SET
    is_bootstrap_complete = 1,
    covered_from = CASE
        WHEN excluded.covered_from IS NULL
        THEN sync_states.covered_from
        WHEN sync_states.covered_from IS NULL
          OR excluded.covered_from < sync_states.covered_from
        THEN excluded.covered_from
        ELSE sync_states.covered_from
    END,
    covered_through = CASE
        WHEN sync_states.covered_through IS NULL
          OR sync_states.covered_through < excluded.covered_through
        THEN excluded.covered_through
        ELSE sync_states.covered_through
    END,
    observed_from = CASE
        WHEN excluded.observed_from IS NULL
        THEN sync_states.observed_from
        WHEN sync_states.observed_from IS NULL
          OR excluded.observed_from < sync_states.observed_from
        THEN excluded.observed_from
        ELSE sync_states.observed_from
    END,
    observed_through = CASE
        WHEN excluded.observed_through IS NULL
        THEN sync_states.observed_through
        WHEN sync_states.observed_through IS NULL
          OR excluded.observed_through > sync_states.observed_through
        THEN excluded.observed_through
        ELSE sync_states.observed_through
    END,
    is_reconciliation_required = CASE
        WHEN sync_states.is_reconciliation_required = 1
          OR excluded.is_reconciliation_required = 1
        THEN 1
        ELSE 0
    END,
    next_attempt_at = NULL,
    failure_count = 0,
    last_error = NULL,
    lease_expires_at = NULL,
    updated_at = excluded.updated_at;

-- name: ClearReconciliation :exec
UPDATE sync_states
SET is_reconciliation_required = 0
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol);

-- name: CompleteRepair :execrows
UPDATE repairs
SET completed_at = sqlc.arg(completed_at)
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND from_date = sqlc.arg(from_date)
  AND through_date = sqlc.arg(through_date);

-- name: CompleteCoveredRepairs :exec
UPDATE repairs
SET completed_at = sqlc.arg(completed_at)
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND completed_at IS NULL
  AND from_date >= sqlc.arg(from_date)
  AND through_date <= sqlc.arg(through_date);

-- name: RecordFailure :exec
INSERT INTO sync_states (
    provider,
    symbol,
    next_attempt_at,
    failure_count,
    last_error,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.narg(next_attempt_at),
    sqlc.arg(failure_count),
    sqlc.narg(last_error),
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol) DO UPDATE SET
    next_attempt_at = excluded.next_attempt_at,
    failure_count = excluded.failure_count,
    last_error = excluded.last_error,
    lease_expires_at = NULL,
    updated_at = excluded.updated_at;

-- name: QueueRepair :exec
INSERT INTO repairs (
    provider,
    symbol,
    from_date,
    through_date,
    created_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(from_date),
    sqlc.arg(through_date),
    sqlc.arg(created_at)
)
ON CONFLICT(provider, symbol, from_date, through_date)
DO UPDATE SET completed_at = NULL;

-- name: GetLeaseExpiresAt :one
SELECT lease_expires_at
FROM sync_states
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol);

-- name: GetSyncState :one
WITH pending_repair AS (
    SELECT from_date, through_date
    FROM repairs
    WHERE provider = sqlc.arg(provider)
      AND symbol = sqlc.arg(symbol)
      AND completed_at IS NULL
    ORDER BY from_date
    LIMIT 1
)
SELECT
    CAST(COALESCE(state.is_bootstrap_complete, 0) AS INTEGER) AS is_bootstrap_complete,
    state.covered_from,
    state.covered_through,
    state.observed_through,
    CAST(COALESCE(state.is_reconciliation_required, 0) AS INTEGER) AS is_reconciliation_required,
    state.next_attempt_at,
    CAST(COALESCE(state.failure_count, 0) AS INTEGER) AS failure_count,
    state.last_error,
    state.lease_expires_at,
    repair.from_date AS repair_from,
    repair.through_date AS repair_through,
    EXISTS (
        SELECT 1 FROM prices
        WHERE provider = security.provider AND symbol = security.symbol
    ) AS has_prices
FROM securities AS security
LEFT JOIN sync_states AS state USING (provider, symbol)
LEFT JOIN pending_repair AS repair ON TRUE
WHERE security.provider = sqlc.arg(provider)
  AND security.symbol = sqlc.arg(symbol);
