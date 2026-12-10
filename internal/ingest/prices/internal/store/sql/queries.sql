-- name: RegisterSecurity :exec
INSERT INTO securities (
    provider,
    symbol,
    cik,
    name,
    updated_at
) VALUES (?, ?, ?, ?, ?)
ON CONFLICT(provider, symbol) DO UPDATE SET
    cik = excluded.cik,
    name = excluded.name,
    updated_at = excluded.updated_at;

-- name: SearchSecurities :many
SELECT symbol, name, cik
FROM securities
WHERE provider = sqlc.arg(provider)
  AND (instr(lower(symbol), sqlc.arg(term)) > 0
       OR instr(lower(name), sqlc.arg(term)) > 0)
ORDER BY symbol
LIMIT 20;

-- name: ListDailyPrices :many
SELECT observation_date, currency, open, close, adjusted_close
FROM prices
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND observation_date >= sqlc.arg(from_date)
  AND observation_date <= sqlc.arg(through_date)
ORDER BY observation_date DESC
LIMIT sqlc.arg(row_limit);

-- name: ListDailyBars :many
SELECT p.observation_date, p.currency, p.open, p.close, p.adjusted_close,
       d.high, d.low, d.volume
FROM prices p
LEFT JOIN bar_details d
  ON d.provider = p.provider AND d.symbol = p.symbol
  AND d.observation_date = p.observation_date
WHERE p.provider = sqlc.arg(provider)
  AND p.symbol = sqlc.arg(symbol)
  AND p.observation_date >= sqlc.arg(from_date)
  AND p.observation_date <= sqlc.arg(through_date)
ORDER BY p.observation_date DESC
LIMIT sqlc.arg(row_limit);

-- name: ListChartActions :many
SELECT action_date, action_type, amount, numerator, denominator
FROM corporate_actions
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND action_date >= sqlc.arg(from_date)
  AND action_date <= sqlc.arg(through_date)
ORDER BY action_date, source_id;

-- name: ClaimWork :execresult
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

-- name: UpsertPrice :exec
INSERT INTO prices (
    provider,
    symbol,
    observation_date,
    currency,
    open,
    close,
    adjusted_close,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(observation_date),
    'USD',
    sqlc.narg(open),
    sqlc.arg(close),
    sqlc.arg(adjusted_close),
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol, observation_date) DO UPDATE SET
    currency = excluded.currency,
    open = excluded.open,
    close = excluded.close,
    adjusted_close = excluded.adjusted_close,
    updated_at = excluded.updated_at;

-- name: UpsertBarDetails :exec
INSERT INTO bar_details (
    provider, symbol, observation_date, high, low, volume
) VALUES (
    sqlc.arg(provider), sqlc.arg(symbol), sqlc.arg(observation_date),
    sqlc.narg(high), sqlc.narg(low), sqlc.narg(volume)
)
ON CONFLICT(provider, symbol, observation_date) DO UPDATE SET
    high = COALESCE(excluded.high, bar_details.high),
    low = COALESCE(excluded.low, bar_details.low),
    volume = COALESCE(excluded.volume, bar_details.volume);

-- name: DeleteActions :exec
DELETE FROM corporate_actions
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol);

-- name: MarketAction :one
SELECT action_date, action_type, amount, numerator, denominator
FROM corporate_actions
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND source_id = sqlc.arg(source_id);

-- name: UpsertAction :exec
INSERT INTO corporate_actions (
    provider,
    symbol,
    source_id,
    action_date,
    action_type,
    amount,
    numerator,
    denominator,
    reconciled_at,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(source_id),
    sqlc.arg(action_date),
    sqlc.arg(action_type),
    sqlc.narg(amount),
    sqlc.narg(numerator),
    sqlc.narg(denominator),
    sqlc.narg(reconciled_at),
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol, source_id) DO UPDATE SET
    action_date = excluded.action_date,
    action_type = excluded.action_type,
    amount = excluded.amount,
    numerator = excluded.numerator,
    denominator = excluded.denominator,
    reconciled_at = CASE
        WHEN excluded.reconciled_at IS NOT NULL
        THEN excluded.reconciled_at
        WHEN corporate_actions.action_date != excluded.action_date
          OR corporate_actions.action_type != excluded.action_type
          OR corporate_actions.amount IS NOT excluded.amount
          OR corporate_actions.numerator IS NOT excluded.numerator
          OR corporate_actions.denominator IS NOT excluded.denominator
        THEN NULL
        ELSE corporate_actions.reconciled_at
    END,
    updated_at = excluded.updated_at;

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

-- name: CompleteRepair :exec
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
) VALUES (?, ?, ?, ?, ?, ?)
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
) VALUES (?, ?, ?, ?, ?)
ON CONFLICT(provider, symbol, from_date, through_date)
DO UPDATE SET completed_at = NULL;

-- name: LoadSyncState :one
SELECT
    state.is_bootstrap_complete,
    state.covered_from,
    state.covered_through,
    state.observed_through,
    state.is_reconciliation_required,
    state.next_attempt_at,
    state.failure_count,
    state.last_error,
    state.lease_expires_at
FROM sync_states state
WHERE state.provider = sqlc.arg(provider)
  AND state.symbol = sqlc.arg(symbol);

-- name: PendingRepair :one
SELECT from_date, through_date
FROM repairs
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND completed_at IS NULL
ORDER BY from_date
LIMIT 1;

-- name: HasPrices :one
SELECT EXISTS(
    SELECT 1
    FROM prices
    WHERE provider = sqlc.arg(provider)
      AND symbol = sqlc.arg(symbol)
);

-- name: InspectPriceDates :many
SELECT s.symbol,
       CAST(COALESCE((SELECT MIN(p.observation_date) FROM prices AS p
                      WHERE p.provider = s.provider AND p.symbol = s.symbol), '') AS TEXT) AS first_date,
       CAST(COALESCE((SELECT MAX(p.observation_date) FROM prices AS p
                      WHERE p.provider = s.provider AND p.symbol = s.symbol), '') AS TEXT) AS latest_date,
       (SELECT COUNT(*) FROM prices AS p
        WHERE p.provider = s.provider AND p.symbol = s.symbol
          AND p.observation_date >= sqlc.arg(from_date) AND p.observation_date <= sqlc.arg(through_date)
          AND strftime('%w', p.observation_date) BETWEEN '1' AND '5') AS recent_weekdays
FROM securities AS s
WHERE s.provider = sqlc.arg(provider);
