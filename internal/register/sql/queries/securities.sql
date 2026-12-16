-- name: ListSecuritiesAsOf :many
SELECT s.*, CAST(COALESCE(u.isin, '') AS TEXT) AS underlying_isin
FROM securities s LEFT JOIN securities u ON u.id = s.underlying_security_id
WHERE s.first_seen_on <= sqlc.arg(as_of) ORDER BY s.isin;

-- name: ListListingsAsOf :many
SELECT * FROM listings
WHERE valid_from <= sqlc.arg(as_of) AND (valid_to = '' OR valid_to > sqlc.arg(as_of))
ORDER BY ticker, mic, id;

-- name: ListTickerCandidatesAsOf :many
SELECT DISTINCT l.ticker FROM listings l JOIN securities s ON s.id = l.security_id
WHERE (l.ticker = sqlc.arg(ticker) COLLATE NOCASE
       OR upper(replace(l.ticker, '.', '-')) GLOB sqlc.arg(prefix)
       OR l.ticker GLOB '*[^ -~]*')
  AND s.first_seen_on <= sqlc.arg(as_of)
  AND l.valid_from <= sqlc.arg(as_of) AND (l.valid_to = '' OR l.valid_to > sqlc.arg(as_of));

-- name: ListTickerCIKsAsOf :many
SELECT a.cik FROM listings l
JOIN securities s ON s.id = l.security_id
JOIN associations a ON a.security_id = l.security_id
WHERE upper(replace(l.ticker, '.', '-')) GLOB sqlc.arg(prefix)
  AND s.first_seen_on <= sqlc.arg(as_of)
  AND l.valid_from <= sqlc.arg(as_of) AND (l.valid_to = '' OR l.valid_to > sqlc.arg(as_of))
  AND a.status = 'confirmed' AND a.cik <> ''
  AND a.valid_from <= sqlc.arg(as_of) AND (a.valid_to = '' OR a.valid_to > sqlc.arg(as_of))
UNION
SELECT m.cik FROM indexes i
JOIN index_members m ON m.snapshot_id = (
    SELECT x.id FROM index_snapshots x
    WHERE x.index_id = i.id AND x.observed_on <= sqlc.arg(as_of)
    ORDER BY x.observed_on DESC LIMIT 1
)
WHERE m.ticker GLOB sqlc.arg(prefix);

-- name: ListListingHistoryAsOf :many
SELECT * FROM listings
WHERE security_id = sqlc.arg(security_id) AND valid_from <= sqlc.arg(as_of)
ORDER BY valid_from DESC, ticker, mic, id;

-- name: ListAssociationsAsOf :many
SELECT a.*, e.name AS entity_name, e.lei, e.source AS entity_source
FROM associations a JOIN entities e ON e.id = a.entity_id
WHERE a.valid_from <= sqlc.arg(as_of) AND (a.valid_to = '' OR a.valid_to > sqlc.arg(as_of))
ORDER BY a.role, a.cik, a.id;
