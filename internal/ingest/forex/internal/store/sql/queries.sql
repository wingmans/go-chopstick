-- name: LatestObservation :one
SELECT CAST(COALESCE(MAX(observation_date), '') AS TEXT) AS latest
FROM rates
WHERE currency = sqlc.arg(currency) AND denomination = sqlc.arg(denomination)
  AND observation_date <= sqlc.arg(through_date);

-- name: ObservationDates :many
SELECT observation_date
FROM rates
WHERE currency = sqlc.arg(currency) AND denomination = sqlc.arg(denomination)
  AND observation_date >= sqlc.arg(from_date) AND observation_date <= sqlc.arg(through_date)
ORDER BY observation_date;

-- name: ListSeries :many
SELECT currency, denomination, CAST(MIN(observation_date) AS TEXT) AS first_date,
       CAST(MAX(observation_date) AS TEXT) AS latest_date, COUNT(*) AS observations
FROM rates
GROUP BY currency, denomination
ORDER BY currency, denomination;

-- name: ReadObservations :many
SELECT observation_date, rate
FROM rates
WHERE currency = sqlc.arg(currency) AND denomination = sqlc.arg(denomination)
ORDER BY observation_date;

-- name: SaveObservation :exec
INSERT INTO rates (currency, denomination, observation_date, rate)
VALUES (sqlc.arg(currency), sqlc.arg(denomination), sqlc.arg(observation_date), sqlc.arg(rate))
ON CONFLICT (currency, denomination, observation_date) DO UPDATE SET rate = excluded.rate;
