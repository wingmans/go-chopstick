-- name: CreateDeadLetter :exec
INSERT INTO dead_letters (feed_url, title, link, raw_entry, reason)
VALUES (
    sqlc.arg(feed_url),
    sqlc.arg(title),
    sqlc.arg(link),
    sqlc.arg(raw_entry),
    sqlc.arg(reason)
);

-- name: CreateDiscoveredAccession :execrows
INSERT INTO processed_accessions (
    accession_number,
    cik,
    company_name,
    form_type,
    filing_date,
    filing_path,
    filing_url,
    source_feed
) VALUES (
    sqlc.arg(accession_number),
    sqlc.arg(cik),
    sqlc.arg(company_name),
    sqlc.arg(form_type),
    sqlc.arg(filing_date),
    sqlc.arg(filing_path),
    sqlc.arg(filing_url),
    sqlc.arg(source_feed)
)
ON CONFLICT(accession_number) DO NOTHING;

-- name: PreferIndexPath :exec
UPDATE processed_accessions
SET cik = sqlc.arg(cik),
    company_name = sqlc.arg(company_name),
    form_type = sqlc.arg(form_type),
    filing_date = sqlc.arg(filing_date),
    filing_path = sqlc.arg(filing_path),
    filing_url = sqlc.arg(filing_url)
WHERE accession_number = sqlc.arg(accession_number)
    AND source_feed = 'BATCH'
    AND filing_path > sqlc.arg(filing_path);

-- name: GetFiling :one
SELECT * FROM processed_accessions WHERE accession_number = sqlc.arg(accession_number);

-- name: ListFilings :many
SELECT * FROM processed_accessions
WHERE (
    sqlc.arg(query_pattern) = ''
    OR company_name LIKE sqlc.arg(query_pattern)
    OR accession_number LIKE sqlc.arg(query_pattern)
    OR cik LIKE sqlc.arg(query_pattern)
)
    AND (sqlc.arg(filter_cik) = '' OR cik = sqlc.arg(filter_cik))
    AND (sqlc.arg(filter_form) = '' OR upper(form_type) = sqlc.arg(filter_form))
    AND (sqlc.arg(topic_forms) = '[]'
        OR upper(form_type) IN (SELECT value FROM json_each(sqlc.arg(topic_forms))))
    AND (sqlc.arg(from_date) = '' OR filing_date >= sqlc.arg(from_date))
    AND (sqlc.arg(to_date) = '' OR filing_date <= sqlc.arg(to_date))
ORDER BY filing_date DESC, processed_at DESC, accession_number DESC
LIMIT sqlc.arg(row_limit);

-- name: ListCalendarFilings :many
SELECT * FROM processed_accessions
WHERE accession_number > sqlc.arg(after_accession)
  AND filing_date >= sqlc.arg(from_date)
  AND cik IN (SELECT value FROM json_each(CAST(sqlc.arg(cik_json) AS TEXT)))
  AND form_type IN (SELECT value FROM json_each(sqlc.arg(forms)))
ORDER BY accession_number
LIMIT 500;

-- name: GetPollingStats :one
SELECT
    (SELECT COUNT(*) FROM processed_accessions) AS accessions,
    (SELECT COUNT(*) FROM outbox_messages WHERE published_at IS NULL) AS outbox_pending,
    (SELECT COUNT(*) FROM outbox_messages WHERE published_at IS NOT NULL) AS outbox_published,
    (SELECT COUNT(*) FROM work_failures WHERE resolved_at IS NULL) AS failures;

-- name: ListIndexFilings :many
SELECT accession_number, filing_date, form_type
FROM processed_accessions
WHERE filing_date BETWEEN sqlc.arg(from_date) AND sqlc.arg(through_date);

-- name: SetAtomFilingDate :exec
UPDATE processed_accessions
SET filing_date = sqlc.arg(filing_date)
WHERE accession_number = sqlc.arg(accession_number) AND source_feed = 'ATOM';
