-- name: InsertEntity :exec
INSERT INTO register_entities (id, name, lei, source) VALUES (?, ?, ?, ?);

-- name: InsertSecurity :exec
INSERT INTO register_securities
    (id, isin, cusip, figi, kind, share_class, first_seen, source,
     underlying_id, underlying_units, depositary_units, underlying_source)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InvalidUnderlying :one
SELECT s.id FROM register_securities s
LEFT JOIN register_securities underlying ON underlying.id = s.underlying_id
WHERE s.underlying_id IS NOT NULL
  AND (underlying.id IS NULL OR underlying.underlying_id IS NOT NULL)
LIMIT 1;

-- name: InsertListing :execrows
INSERT INTO register_listings
    (id, security_id, ticker, mic, figi, valid_from, valid_to, source)
SELECT sqlc.arg(id), sqlc.arg(security_id), sqlc.arg(ticker), sqlc.arg(mic),
       sqlc.arg(figi), sqlc.arg(valid_from), sqlc.arg(valid_to), sqlc.arg(source)
WHERE NOT EXISTS (
    SELECT 1 FROM register_listings
    WHERE ticker = sqlc.arg(ticker) AND mic = sqlc.arg(mic)
      AND (valid_to = '' OR valid_to > sqlc.arg(valid_from))
      AND (sqlc.arg(valid_to) = '' OR valid_from < sqlc.arg(valid_to))
);

-- name: InsertAssociation :execrows
INSERT INTO register_associations
    (id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
SELECT sqlc.arg(id), sqlc.arg(security_id), sqlc.arg(entity_id), sqlc.arg(cik),
       sqlc.arg(role), sqlc.arg(status), sqlc.arg(valid_from), sqlc.arg(valid_to),
       sqlc.arg(verified_on), sqlc.arg(source)
WHERE sqlc.arg(status) != 'confirmed' OR NOT EXISTS (
    SELECT 1 FROM register_associations
    WHERE security_id = sqlc.arg(security_id) AND role = sqlc.arg(role) AND status = 'confirmed'
      AND (entity_id != sqlc.arg(entity_id) OR (cik != '' AND sqlc.arg(cik) != '' AND cik != sqlc.arg(cik)))
      AND (valid_to = '' OR valid_to > sqlc.arg(valid_from))
      AND (sqlc.arg(valid_to) = '' OR valid_from < sqlc.arg(valid_to))
);

-- name: CloseListing :execrows
UPDATE register_listings SET valid_to = sqlc.arg(valid_to), end_source = sqlc.arg(end_source)
WHERE id = sqlc.arg(id) AND valid_from < sqlc.arg(valid_to)
  AND (valid_to = '' OR valid_to > sqlc.arg(valid_to));

-- name: CloseAssociation :execrows
UPDATE register_associations SET valid_to = sqlc.arg(valid_to), end_source = sqlc.arg(end_source)
WHERE id = sqlc.arg(id) AND valid_from < sqlc.arg(valid_to)
  AND (valid_to = '' OR valid_to > sqlc.arg(valid_to));

-- name: SecuritiesAsOf :many
SELECT s.*, CAST(COALESCE(u.isin, '') AS TEXT) AS underlying_isin
FROM register_securities s LEFT JOIN register_securities u ON u.id = s.underlying_id
WHERE s.first_seen <= sqlc.arg(as_of) ORDER BY s.isin;

-- name: ListingsAsOf :many
SELECT * FROM register_listings
WHERE valid_from <= sqlc.arg(as_of) AND (valid_to = '' OR valid_to > sqlc.arg(as_of))
ORDER BY ticker, mic, id;

-- name: AssociationsAsOf :many
SELECT a.*, e.name AS entity_name, e.lei, e.source AS entity_source
FROM register_associations a JOIN register_entities e ON e.id = a.entity_id
WHERE a.valid_from <= sqlc.arg(as_of) AND (a.valid_to = '' OR a.valid_to > sqlc.arg(as_of))
ORDER BY a.role, a.cik, a.id;

-- name: BatchStatuses :many
SELECT f.batch_id, a.started_at, a.finished_at, a.attempts,
       a.processed, a.total, a.last_error, CAST(r.batch_id IS NOT NULL AS BOOLEAN) AS applied
FROM (SELECT batch_id FROM register_attempts UNION SELECT batch_id FROM register_receipts) f
LEFT JOIN register_attempts a ON a.batch_id = f.batch_id
LEFT JOIN register_receipts r ON r.batch_id = f.batch_id;

-- name: HasReceipt :one
SELECT CAST(EXISTS(SELECT 1 FROM register_receipts WHERE batch_id = ?) AS BOOLEAN);

-- name: Receipts :many
SELECT batch_id FROM register_receipts;

-- name: RecordReceipt :exec
INSERT INTO register_receipts (batch_id) VALUES (?);

-- name: StartAttempt :exec
INSERT INTO register_attempts(batch_id, started_at, attempts) VALUES (?, ?, 1)
ON CONFLICT(batch_id) DO UPDATE SET started_at = excluded.started_at,
    attempts = attempts + 1, finished_at = '', processed = 0, total = 0, last_error = '';

-- name: FinishAttempt :exec
UPDATE register_attempts SET finished_at = ?, processed = ?, total = ?, last_error = ?
WHERE batch_id = ?;

-- name: DeleteAssociations :exec
DELETE FROM register_associations;

-- name: DeleteListings :exec
DELETE FROM register_listings;

-- name: DeleteSecurities :exec
DELETE FROM register_securities;

-- name: DeleteEntities :exec
DELETE FROM register_entities;

-- name: DeleteReceipts :exec
DELETE FROM register_receipts;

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

-- name: UpsertCode :exec
INSERT INTO codes (scheme, scheme_version, code, label) VALUES (?, ?, ?, ?)
ON CONFLICT(scheme, scheme_version, code) DO UPDATE SET label = excluded.label;

-- name: UpsertFiler :exec
INSERT INTO filers (
    cik, observed_on, name, entity_type, sic_code, sic_label, phone, website, ir_website,
    business_street1, business_street2, business_city, business_region_code,
    business_region, business_postal_code, business_country,
    mailing_street1, mailing_street2, mailing_city, mailing_region_code,
    mailing_region, mailing_postal_code, mailing_country
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(cik, observed_on) DO UPDATE SET
    name = excluded.name,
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
