-- name: ListImportsBySource :many
SELECT * FROM imports WHERE source = sqlc.arg(source) ORDER BY observed_on;

-- name: RecordImport :exec
INSERT INTO imports (source, observed_on, source_url, synced_at, imported_at, last_error, row_count)
VALUES (
    sqlc.arg(source),
    sqlc.arg(observed_on),
    sqlc.arg(source_url),
    sqlc.narg(synced_at),
    sqlc.narg(imported_at),
    sqlc.narg(last_error),
    sqlc.arg(row_count)
)
ON CONFLICT(source, observed_on) DO UPDATE SET
    synced_at = coalesce(excluded.synced_at, imports.synced_at),
    imported_at = coalesce(excluded.imported_at, imports.imported_at),
    last_error = excluded.last_error,
    row_count = CASE WHEN excluded.imported_at IS NULL THEN imports.row_count ELSE excluded.row_count END;

-- name: CreateCode :exec
INSERT INTO codes (code, label) VALUES (sqlc.arg(code), sqlc.arg(label));

-- name: ClearCodes :exec
DELETE FROM codes;

-- name: GetSICLabel :one
SELECT label FROM codes WHERE code = sqlc.arg(code);

-- name: ListSICCodes :many
SELECT code, label FROM codes ORDER BY code;
