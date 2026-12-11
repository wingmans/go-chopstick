-- name: UpsertFiler :exec
INSERT INTO filers (
    cik, observed_on, name, search_name, entity_type, sic_code, sic_label, phone, website, ir_website,
    business_street1, business_street2, business_city, business_region_code,
    business_region, business_postal_code, business_country,
    mailing_street1, mailing_street2, mailing_city, mailing_region_code,
    mailing_region, mailing_postal_code, mailing_country
)
VALUES (
    sqlc.arg(cik),
    sqlc.arg(observed_on),
    sqlc.arg(name),
    sqlc.arg(search_name),
    sqlc.narg(entity_type),
    sqlc.narg(sic_code),
    sqlc.narg(sic_label),
    sqlc.narg(phone),
    sqlc.narg(website),
    sqlc.narg(ir_website),
    sqlc.narg(business_street1),
    sqlc.narg(business_street2),
    sqlc.narg(business_city),
    sqlc.narg(business_region_code),
    sqlc.narg(business_region),
    sqlc.narg(business_postal_code),
    sqlc.narg(business_country),
    sqlc.narg(mailing_street1),
    sqlc.narg(mailing_street2),
    sqlc.narg(mailing_city),
    sqlc.narg(mailing_region_code),
    sqlc.narg(mailing_region),
    sqlc.narg(mailing_postal_code),
    sqlc.narg(mailing_country)
)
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

-- name: CreateFormerName :exec
INSERT INTO names (cik, observed_on, name, valid_from, valid_to)
VALUES (sqlc.arg(cik), sqlc.arg(observed_on), sqlc.arg(name), sqlc.arg(valid_from), sqlc.arg(valid_to))
ON CONFLICT(cik, observed_on, name, valid_from, valid_to) DO NOTHING;

-- name: ListFormerNamesAsOf :many
SELECT n.* FROM names n
JOIN imports i ON i.source = 'submissions' AND i.observed_on = n.observed_on
WHERE i.imported_at IS NOT NULL AND n.observed_on <= sqlc.arg(as_of)
  AND n.cik = sqlc.arg(cik)
  AND (n.valid_from = '' OR n.valid_from <= sqlc.arg(as_of))
ORDER BY n.observed_on DESC, n.name;

-- name: ListFilerObservationsAsOf :many
SELECT f.*, i.source_url FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.cik = sqlc.arg(cik) AND f.observed_on <= sqlc.arg(as_of)
  AND i.imported_at IS NOT NULL
ORDER BY f.observed_on DESC;

-- name: ListFilerCIKsByName :many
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

-- name: ListFilerCIKsBySIC :many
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

-- name: GetFilerSICAsOf :one
SELECT f.sic_code FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.cik = sqlc.arg(cik) AND f.observed_on <= sqlc.arg(as_of)
  AND i.imported_at IS NOT NULL AND f.sic_code IS NOT NULL AND f.sic_code != ''
ORDER BY f.observed_on DESC
LIMIT 1;
