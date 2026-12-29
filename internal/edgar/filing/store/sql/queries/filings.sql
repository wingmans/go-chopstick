-- name: UpsertFilingView :exec
INSERT INTO filing_views (
    cik,
    accession,
    form_type,
    filing_date,
    report_date,
    company,
    status,
    fact_count,
    review_key,
    schema_version,
    payload,
    updated_at
) VALUES (
    sqlc.arg(cik),
    sqlc.arg(accession),
    sqlc.arg(form_type),
    sqlc.arg(filing_date),
    sqlc.arg(report_date),
    sqlc.arg(company),
    sqlc.arg(status),
    sqlc.arg(fact_count),
    sqlc.arg(review_key),
    sqlc.arg(schema_version),
    sqlc.arg(payload),
    sqlc.arg(updated_at)
)
ON CONFLICT(cik, accession) DO UPDATE SET
    form_type = excluded.form_type,
    filing_date = excluded.filing_date,
    report_date = excluded.report_date,
    company = excluded.company,
    status = excluded.status,
    fact_count = excluded.fact_count,
    review_key = excluded.review_key,
    is_review_dismissed = CASE WHEN filing_views.review_key = excluded.review_key
        THEN filing_views.is_review_dismissed ELSE 0 END,
    schema_version = excluded.schema_version,
    payload = excluded.payload,
    updated_at = excluded.updated_at;

-- name: HasFilingView :one
SELECT EXISTS(
    SELECT 1
    FROM filing_views
    WHERE cik = sqlc.arg(cik)
      AND accession = sqlc.arg(accession)
);

-- name: GetFilingViewStatus :one
SELECT status
FROM filing_views
WHERE cik = sqlc.arg(cik)
  AND accession = sqlc.arg(accession)
  AND json_extract(CAST(payload AS TEXT), '$.source_path') = CAST(sqlc.arg(source_path) AS TEXT);

-- name: GetFilingCIKByAccession :one
SELECT cik
FROM filing_views
WHERE accession = sqlc.arg(accession)
GROUP BY accession
HAVING count(*) = 1;

-- name: DismissReview :execrows
UPDATE filing_views
SET is_review_dismissed = 1
WHERE cik = sqlc.arg(cik) AND accession = sqlc.arg(accession)
  AND review_key <> '' AND review_key = sqlc.arg(review_key)
  AND is_review_dismissed = 0;

-- name: GetFilingViewPayload :one
SELECT payload, review_key, is_review_dismissed
FROM filing_views
WHERE cik = sqlc.arg(cik)
  AND accession = sqlc.arg(accession);

-- name: ListAnnualFilingViewPayloads :many
SELECT payload
FROM filing_views
WHERE cik = sqlc.arg(cik)
  AND form_type IN ('10-K', '10-K/A')
ORDER BY filing_date DESC, accession DESC;

-- name: ListFilingSummaries :many
SELECT cik, accession, form_type, filing_date, report_date, company, status, fact_count,
       CAST(review_key <> '' AND is_review_dismissed = 0 AS INTEGER) AS needs_review
FROM filing_views
WHERE (CAST(sqlc.arg(review_only) AS BOOLEAN) = 0 OR (review_key <> '' AND is_review_dismissed = 0))
  AND (CAST(sqlc.arg(cik_list_json) AS TEXT) = '[]'
       OR cik IN (SELECT value FROM json_each(sqlc.arg(cik_list_json))))
  AND (CAST(sqlc.arg(form_type) AS TEXT) = '' OR form_type = sqlc.arg(form_type) COLLATE NOCASE)
  AND substr(filing_date, 1, length(CAST(sqlc.arg(date_prefix) AS TEXT))) = sqlc.arg(date_prefix)
ORDER BY filing_date DESC, accession DESC;
