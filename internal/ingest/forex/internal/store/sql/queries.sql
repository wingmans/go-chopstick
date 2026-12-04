-- name: LatestObservation :one
SELECT CAST(COALESCE(MAX(observation_date), '') AS TEXT) AS latest
FROM forex_rates
WHERE currency = ? AND denomination = ? AND observation_date <= sqlc.arg(through_date);

-- name: ObservationDates :many
SELECT observation_date
FROM forex_rates
WHERE currency = ? AND denomination = ?
  AND observation_date >= sqlc.arg(from_date) AND observation_date <= sqlc.arg(through_date)
ORDER BY observation_date;

-- name: ListSeries :many
SELECT currency, denomination, CAST(MIN(observation_date) AS TEXT) AS first_date,
       CAST(MAX(observation_date) AS TEXT) AS latest_date, COUNT(*) AS observations
FROM forex_rates
GROUP BY currency, denomination
ORDER BY currency, denomination;

-- name: ReadObservations :many
SELECT observation_date, rate
FROM forex_rates
WHERE currency = ? AND denomination = ?
ORDER BY observation_date;

-- name: SaveObservation :exec
INSERT INTO forex_rates (currency, denomination, observation_date, rate)
VALUES (?, ?, ?, ?)
ON CONFLICT (currency, denomination, observation_date) DO UPDATE SET rate = excluded.rate;
