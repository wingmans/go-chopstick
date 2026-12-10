-- name: SecuritiesAsOf :many
SELECT s.*, CAST(COALESCE(u.isin, '') AS TEXT) AS underlying_isin
FROM securities s LEFT JOIN securities u ON u.id = s.underlying_security_id
WHERE s.first_seen_on <= sqlc.arg(as_of) ORDER BY s.isin;

-- name: ListingsAsOf :many
SELECT * FROM listings
WHERE valid_from <= sqlc.arg(as_of) AND (valid_to = '' OR valid_to > sqlc.arg(as_of))
ORDER BY ticker, mic, id;

-- name: ListingHistoryAsOf :many
SELECT * FROM listings
WHERE security_id = sqlc.arg(security_id) AND valid_from <= sqlc.arg(as_of)
ORDER BY valid_from DESC, ticker, mic, id;

-- name: AssociationsAsOf :many
SELECT a.*, e.name AS entity_name, e.lei, e.source AS entity_source
FROM associations a JOIN entities e ON e.id = a.entity_id
WHERE a.valid_from <= sqlc.arg(as_of) AND (a.valid_to = '' OR a.valid_to > sqlc.arg(as_of))
ORDER BY a.role, a.cik, a.id;

-- name: ImportsBySource :many
SELECT * FROM imports WHERE source = ? ORDER BY observed_on;

-- name: RecordImport :exec
INSERT INTO imports (source, observed_on, source_url, synced_at, imported_at, last_error, row_count)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(source, observed_on) DO UPDATE SET
    synced_at = coalesce(excluded.synced_at, imports.synced_at),
    imported_at = coalesce(excluded.imported_at, imports.imported_at),
    last_error = excluded.last_error,
    row_count = CASE WHEN excluded.imported_at IS NULL THEN imports.row_count ELSE excluded.row_count END;

-- name: InsertCode :exec
INSERT INTO codes (code, label) VALUES (?, ?);

-- name: ClearCodes :exec
DELETE FROM codes;

-- name: UpsertFiler :exec
INSERT INTO filers (
    cik, observed_on, name, search_name, entity_type, sic_code, sic_label, phone, website, ir_website,
    business_street1, business_street2, business_city, business_region_code,
    business_region, business_postal_code, business_country,
    mailing_street1, mailing_street2, mailing_city, mailing_region_code,
    mailing_region, mailing_postal_code, mailing_country
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(cik, observed_on) DO UPDATE SET
    name = excluded.name,
    search_name = excluded.search_name,
    entity_type = excluded.entity_type,
    sic_code = excluded.sic_code,
    sic_label = excluded.sic_label,
    phone = excluded.phone,
    website = excluded.website,
    ir_website = excluded.ir_website,
    business_street1 = excluded.business_street1,
    business_street2 = excluded.business_street2,
    business_city = excluded.business_city,
    business_region_code = excluded.business_region_code,
    business_region = excluded.business_region,
    business_postal_code = excluded.business_postal_code,
    business_country = excluded.business_country,
    mailing_street1 = excluded.mailing_street1,
    mailing_street2 = excluded.mailing_street2,
    mailing_city = excluded.mailing_city,
    mailing_region_code = excluded.mailing_region_code,
    mailing_region = excluded.mailing_region,
    mailing_postal_code = excluded.mailing_postal_code,
    mailing_country = excluded.mailing_country;

-- name: InsertFormerName :exec
INSERT INTO names (cik, observed_on, name, valid_from, valid_to) VALUES (?, ?, ?, ?, ?)
ON CONFLICT(cik, observed_on, name, valid_from, valid_to) DO NOTHING;

-- name: FormerNamesAsOf :many
SELECT n.* FROM names n
JOIN imports i ON i.source = 'submissions' AND i.observed_on = n.observed_on
WHERE i.imported_at IS NOT NULL AND n.observed_on <= sqlc.arg(as_of)
  AND n.cik = sqlc.arg(cik)
  AND (n.valid_from = '' OR n.valid_from <= sqlc.arg(as_of))
ORDER BY n.observed_on DESC, n.name;

-- name: FilerObservationsAsOf :many
SELECT f.*, i.source_url FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.cik = sqlc.arg(cik) AND f.observed_on <= sqlc.arg(as_of)
  AND i.imported_at IS NOT NULL
ORDER BY f.observed_on DESC;

-- name: FilerCIKsByName :many
SELECT f.cik FROM filers f INDEXED BY idx_filers_search_name_observed_on_cik
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.search_name GLOB sqlc.arg(prefix)
  AND f.observed_on <= sqlc.arg(as_of) AND i.imported_at IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM filers newer
      JOIN imports completed ON completed.source = 'submissions'
        AND completed.observed_on = newer.observed_on
      WHERE newer.cik = f.cik AND newer.name != ''
        AND newer.observed_on > f.observed_on AND newer.observed_on <= sqlc.arg(as_of)
        AND completed.imported_at IS NOT NULL
  )
ORDER BY f.cik;

-- name: FilerCIKsBySIC :many
SELECT f.cik FROM filers f INDEXED BY idx_filers_sic_code_observed_on_cik
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.sic_code >= sqlc.arg(first_code) AND f.sic_code <= sqlc.arg(last_code)
  AND f.observed_on <= sqlc.arg(as_of) AND i.imported_at IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM filers newer
      JOIN imports completed ON completed.source = 'submissions'
        AND completed.observed_on = newer.observed_on
      WHERE newer.cik = f.cik AND newer.sic_code IS NOT NULL AND newer.sic_code != ''
        AND newer.observed_on > f.observed_on AND newer.observed_on <= sqlc.arg(as_of)
        AND completed.imported_at IS NOT NULL
  )
ORDER BY f.cik;

-- name: FilerSICAsOf :one
SELECT f.sic_code FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.cik = sqlc.arg(cik) AND f.observed_on <= sqlc.arg(as_of)
  AND i.imported_at IS NOT NULL AND f.sic_code IS NOT NULL AND f.sic_code != ''
ORDER BY f.observed_on DESC
LIMIT 1;

-- name: SICLabel :one
SELECT label FROM codes WHERE code = ?;

-- name: SICCodes :many
SELECT code, label FROM codes ORDER BY code;
