-- name: ListStockSplits :many
SELECT s.cik, a.symbol, a.action_date, a.numerator, a.denominator,
       (SELECT count(*) FROM securities other
        WHERE other.provider = s.provider AND other.cik = s.cik) AS symbols
FROM corporate_actions a
JOIN securities s USING (provider, symbol)
WHERE a.provider = @provider AND a.action_type = 'split' AND s.cik <> ''
  AND a.action_date > @previous AND a.action_date <= @period
ORDER BY s.cik, a.action_date, a.symbol;

-- name: ListChartActions :many
SELECT action_date, action_type, amount, numerator, denominator
FROM corporate_actions
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND action_date >= sqlc.arg(from_date)
  AND action_date <= sqlc.arg(through_date)
ORDER BY action_date, source_id;

-- name: DeleteActions :exec
DELETE FROM corporate_actions
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol);

-- name: GetActionBySourceID :one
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
