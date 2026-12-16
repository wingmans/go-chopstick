-- name: CreateIndex :exec
INSERT INTO indexes (id, name, provider) VALUES (@id, @name, @provider)
ON CONFLICT (id) DO NOTHING;

-- name: CreateIndexSnapshot :one
INSERT INTO index_snapshots (index_id, observed_on, source_url)
VALUES (@index_id, @observed_on, @source_url)
ON CONFLICT (index_id, observed_on) DO NOTHING
RETURNING id;

-- name: CreateIndexMember :exec
INSERT INTO index_members (snapshot_id, ticker, cik, name, mic, isin)
VALUES (@snapshot_id, @ticker, @cik, @name, sqlc.narg(mic), sqlc.narg(isin));

-- name: GetIndexSnapshot :one
SELECT * FROM index_snapshots WHERE index_id = @index_id AND observed_on = @observed_on;

-- name: ListIndexSnapshots :many
SELECT * FROM index_snapshots WHERE index_id = @index_id ORDER BY observed_on DESC;

-- name: ListIndexMembers :many
SELECT * FROM index_members WHERE snapshot_id = @snapshot_id ORDER BY ticker;

-- name: ListConfirmedIndexIdentifiers :many
SELECT DISTINCT a.cik, l.ticker, l.mic, s.isin
FROM associations AS a
JOIN listings AS l ON l.security_id = a.security_id
JOIN securities AS s ON s.id = a.security_id
WHERE a.status = 'confirmed' AND a.cik <> ''
  AND s.first_seen_on <= @observed_on
  AND a.valid_from <= @observed_on AND (a.valid_to = '' OR a.valid_to > @observed_on)
  AND l.valid_from <= @observed_on AND (l.valid_to = '' OR l.valid_to > @observed_on);
