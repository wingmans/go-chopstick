-- name: ListCoverageDates :many
WITH previous AS (
    SELECT r.observation_date
    FROM rates AS r
    WHERE r.currency = sqlc.arg(currency) AND r.denomination = sqlc.arg(denomination)
      AND r.observation_date < sqlc.arg(from_date) AND r.observation_date <= sqlc.arg(through_date)
    ORDER BY r.observation_date DESC
    LIMIT 1
)
SELECT previous.observation_date FROM previous
UNION ALL
SELECT r.observation_date
FROM rates AS r
WHERE r.currency = sqlc.arg(currency) AND r.denomination = sqlc.arg(denomination)
  AND r.observation_date >= sqlc.arg(from_date) AND r.observation_date <= sqlc.arg(through_date);

-- name: ListSeries :many
SELECT currency, denomination, CAST(MIN(observation_date) AS TEXT) AS first_date,
       CAST(MAX(observation_date) AS TEXT) AS latest_date, COUNT(*) AS observations
FROM rates
GROUP BY currency, denomination
ORDER BY currency, denomination;

-- name: ListObservations :many
SELECT observation_date, rate
FROM rates
WHERE currency = sqlc.arg(currency) AND denomination = sqlc.arg(denomination)
ORDER BY observation_date;

-- name: UpsertObservation :exec
INSERT INTO rates (currency, denomination, observation_date, rate)
VALUES (sqlc.arg(currency), sqlc.arg(denomination), sqlc.arg(observation_date), sqlc.arg(rate))
ON CONFLICT (currency, denomination, observation_date) DO UPDATE SET rate = excluded.rate;
