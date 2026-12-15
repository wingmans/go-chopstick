-- name: UpsertFiler :exec
INSERT INTO filers (
    cik, observed_on, name, search_name, entity_type, sic_code, sic_label, phone, website, ir_website, fiscal_year_end,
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
    sqlc.narg(fiscal_year_end),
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
    website = COALESCE(excluded.website, filers.website),
    ir_website = COALESCE(excluded.ir_website, filers.ir_website),
    fiscal_year_end = COALESCE(excluded.fiscal_year_end, filers.fiscal_year_end),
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

-- name: UpsertFilingProfile :exec
INSERT INTO filing_profiles (cik, filed_on, accession, website, ir_website, fiscal_year_end)
VALUES (sqlc.arg(cik), sqlc.arg(filed_on), sqlc.arg(accession), sqlc.narg(website), sqlc.narg(ir_website), sqlc.narg(fiscal_year_end))
ON CONFLICT (cik, filed_on, accession) DO UPDATE SET
    website = excluded.website,
    ir_website = excluded.ir_website,
    fiscal_year_end = excluded.fiscal_year_end;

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

-- name: ListFilerSummaries :many
WITH completed AS (
    SELECT i.observed_on FROM imports i
    WHERE i.source = 'submissions' AND i.observed_on <= sqlc.arg(as_of) AND i.imported_at IS NOT NULL
), current_filers AS (
    SELECT f.cik, f.name, f.search_name,
        (SELECT n.sic_code FROM filers n
         WHERE n.cik = f.cik AND n.sic_code != ''
           AND n.observed_on IN (SELECT c.observed_on FROM completed c)
         ORDER BY n.observed_on DESC
         LIMIT 1) AS sic_code
    FROM filers f INDEXED BY idx_filers_search_name_observed_on_cik
    WHERE f.search_name GLOB sqlc.arg(prefix)
      AND f.observed_on IN (SELECT c.observed_on FROM completed c)
      AND f.observed_on = (
          SELECT n.observed_on FROM filers n
          WHERE n.cik = f.cik AND n.observed_on IN (SELECT c.observed_on FROM completed c)
          ORDER BY (n.name != '') DESC, n.observed_on DESC
          LIMIT 1
      )
)
SELECT c.cik, c.name, CAST(COALESCE(c.sic_code, '') AS TEXT) AS sic_code
FROM current_filers c
WHERE CAST(sqlc.arg(first_code) AS TEXT) = ''
   OR (c.sic_code >= sqlc.arg(first_code) AND c.sic_code <= CAST(sqlc.arg(last_code) AS TEXT))
ORDER BY c.search_name, c.cik
LIMIT CASE WHEN EXISTS (SELECT 1 FROM completed) THEN CAST(sqlc.arg(page_size) AS INTEGER) ELSE 0 END
OFFSET sqlc.arg(page_offset);

-- name: ListFilerSummariesBySIC :many
WITH completed AS (
    SELECT i.observed_on FROM imports i
    WHERE i.source = 'submissions' AND i.observed_on <= sqlc.arg(as_of) AND i.imported_at IS NOT NULL
)
SELECT f.cik, CAST(COALESCE(n.name, '') AS TEXT) AS name, CAST(f.sic_code AS TEXT) AS sic_code
FROM filers f INDEXED BY idx_filers_sic_code_observed_on_cik
LEFT JOIN filers n ON n.cik = f.cik AND n.observed_on = (
    SELECT named.observed_on FROM filers named
    WHERE named.cik = f.cik AND named.name != '' AND named.observed_on IN (SELECT c.observed_on FROM completed c)
    ORDER BY named.observed_on DESC
    LIMIT 1
)
WHERE f.sic_code >= sqlc.arg(first_code) AND f.sic_code <= sqlc.arg(last_code)
  AND f.observed_on IN (SELECT c.observed_on FROM completed c)
  AND NOT EXISTS (
      SELECT 1 FROM filers newer
      WHERE newer.cik = f.cik AND newer.sic_code IS NOT NULL AND newer.sic_code != ''
        AND newer.observed_on > f.observed_on
        AND newer.observed_on IN (SELECT c.observed_on FROM completed c)
  )
ORDER BY n.search_name, f.cik
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ListFilerProfileFieldsAsOf :many
WITH cutoff AS (
    SELECT CAST(sqlc.arg(as_of) AS TEXT) AS as_of
), completed AS (
    SELECT i.observed_on FROM imports i
    WHERE i.source = 'submissions' AND i.observed_on <= (SELECT c.as_of FROM cutoff c) AND i.imported_at IS NOT NULL
), page AS (
    SELECT CAST(j.value AS TEXT) AS cik FROM json_each(CAST(sqlc.arg(cik_json) AS TEXT)) j
)
SELECT p.cik,
    CAST(COALESCE((
        SELECT f.website FROM filers f
        WHERE f.cik = p.cik AND f.website != '' AND f.observed_on IN (SELECT c.observed_on FROM completed c)
        ORDER BY f.observed_on DESC LIMIT 1
    ), (
        SELECT d.website FROM filing_profiles d
        WHERE d.cik = p.cik AND d.website IS NOT NULL AND d.filed_on <= (SELECT c.as_of FROM cutoff c)
        ORDER BY d.filed_on DESC, d.accession DESC LIMIT 1
    ), '') AS TEXT) AS website,
    CAST(COALESCE((
        SELECT f.ir_website FROM filers f
        WHERE f.cik = p.cik AND f.ir_website != '' AND f.observed_on IN (SELECT c.observed_on FROM completed c)
        ORDER BY f.observed_on DESC LIMIT 1
    ), (
        SELECT d.ir_website FROM filing_profiles d
        WHERE d.cik = p.cik AND d.ir_website IS NOT NULL AND d.filed_on <= (SELECT c.as_of FROM cutoff c)
        ORDER BY d.filed_on DESC, d.accession DESC LIMIT 1
    ), '') AS TEXT) AS ir_website,
    CAST(COALESCE((
        SELECT d.fiscal_year_end FROM filing_profiles d
        WHERE d.cik = p.cik AND d.fiscal_year_end IS NOT NULL AND d.filed_on <= (SELECT c.as_of FROM cutoff c)
        ORDER BY d.filed_on DESC, d.accession DESC LIMIT 1
    ), (
        SELECT f.fiscal_year_end FROM filers f
        WHERE f.cik = p.cik AND f.fiscal_year_end IS NOT NULL
          AND f.observed_on IN (SELECT c.observed_on FROM completed c)
        ORDER BY f.observed_on DESC LIMIT 1
    ), '') AS TEXT) AS fiscal_year_end
FROM page p;

-- name: GetFilerSICAsOf :one
SELECT f.sic_code FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE f.cik = sqlc.arg(cik) AND f.observed_on <= sqlc.arg(as_of)
  AND i.imported_at IS NOT NULL AND f.sic_code IS NOT NULL AND f.sic_code != ''
ORDER BY f.observed_on DESC
LIMIT 1;
