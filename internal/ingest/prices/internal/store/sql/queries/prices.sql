-- name: RegisterSecurity :exec
INSERT INTO securities (
    provider,
    symbol,
    cik,
    name,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(cik),
    sqlc.arg(name),
    sqlc.arg(updated_at)
)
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

-- name: ListDailyBars :many
SELECT observation_date, currency, open, close, adjusted_close, high, low, volume
FROM prices
WHERE provider = sqlc.arg(provider)
  AND symbol = sqlc.arg(symbol)
  AND observation_date >= sqlc.arg(from_date)
  AND observation_date <= sqlc.arg(through_date)
ORDER BY observation_date DESC
LIMIT sqlc.arg(row_limit);

-- name: UpsertPrice :exec
INSERT INTO prices (
    provider,
    symbol,
    observation_date,
    currency,
    open,
    high,
    low,
    close,
    adjusted_close,
    volume,
    updated_at
) VALUES (
    sqlc.arg(provider),
    sqlc.arg(symbol),
    sqlc.arg(observation_date),
    'USD',
    sqlc.narg(open),
    sqlc.narg(high),
    sqlc.narg(low),
    sqlc.arg(close),
    sqlc.arg(adjusted_close),
    sqlc.narg(volume),
    sqlc.arg(updated_at)
)
ON CONFLICT(provider, symbol, observation_date) DO UPDATE SET
    currency = excluded.currency,
    open = excluded.open,
    high = excluded.high,
    low = excluded.low,
    close = excluded.close,
    adjusted_close = excluded.adjusted_close,
    volume = excluded.volume,
    updated_at = excluded.updated_at;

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
