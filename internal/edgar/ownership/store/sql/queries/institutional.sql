-- name: CreateInstitutionalSummary :exec
INSERT INTO institutional_summaries (
            accession, entry_count, total_value, included_manager_count,
            has_confidential_omissions, missing_summary, actual_count, actual_value,
            count_mismatch, value_mismatch, usd_multiplier
        ) VALUES (
            sqlc.arg(accession), sqlc.arg(entry_count), sqlc.arg(total_value),
            sqlc.arg(included_manager_count), sqlc.arg(has_confidential_omissions),
            @missing_summary, @actual_count, @actual_value, @count_mismatch,
            @value_mismatch, @usd_multiplier
        );

-- name: CreateInstitutionalNotice :exec
INSERT INTO institutional_notices (
            accession, row_number, manager_party_id, report_period,
            notice_kind, reporting_manager_name, reporting_manager_file
        ) VALUES (
            sqlc.arg(accession),
            sqlc.arg(row_number),
            sqlc.arg(manager_party_id),
            sqlc.arg(report_period),
            sqlc.arg(notice_kind),
            sqlc.arg(reporting_manager_name),
            sqlc.arg(reporting_manager_file)
        );

-- name: DeleteInstitutionalPositions :exec
DELETE FROM institutional_positions WHERE accession = sqlc.arg(accession);

-- name: DeleteInstitutionalSummaries :exec
DELETE FROM institutional_summaries WHERE accession = sqlc.arg(accession);

-- name: DeleteInstitutionalNotices :exec
DELETE FROM institutional_notices WHERE accession = sqlc.arg(accession);

-- name: ListInvestors :many
SELECT p.cik, p.name, CAST(MAX(f.report_date) AS TEXT) AS latest_period
FROM filing_parties fp
JOIN parties p ON p.id = fp.party_id
JOIN filings f ON f.accession = fp.accession
WHERE fp.role = 'manager' AND p.cik != ''
  AND f.status = 'processed' AND f.form_family = 'institutional'
  AND (instr(lower(p.name), lower(sqlc.arg(search))) > 0
       OR instr(p.cik, sqlc.arg(search)) > 0)
GROUP BY p.id
ORDER BY latest_period DESC, p.name COLLATE NOCASE, p.cik
LIMIT 25;

-- name: ListInvestorIssuers :many
-- Preserve competing CIKs and classes. A later filing cannot establish
-- the original identity of a holding at the previous quarter end.
WITH links AS (
    SELECT b.cusip, p.cik, CAST(min(f.filing_date) AS TEXT) AS first_filed
    FROM beneficial_reports b
    JOIN parties p ON p.id = b.issuer_party_id
    JOIN filings f USING (accession)
    WHERE f.status = 'processed' AND f.filing_date <> '' AND f.filing_date <= @period
      AND p.cik <> '' AND length(b.cusip) = 9 AND b.cusip <> '000000000'
      AND b.cusip NOT GLOB '*[^0-9A-Z]*'
    GROUP BY b.cusip, p.cik
)
SELECT cusip, cik, first_filed, count(*) OVER (PARTITION BY cik) AS identifiers
FROM links;

-- name: ListInvestorFilings :many
SELECT p.cik, p.name, f.accession, f.form_type, f.filing_date, f.report_date,
       f.amendment_type, f.report_kind, f.diagnostic, f.accepted_at,
       coalesce(s.selected, 0) AS selected, coalesce(s.usd_multiplier, 1) AS usd_multiplier,
       coalesce(s.actual_count, 0) AS actual_count, coalesce(s.actual_value, 0) AS actual_value,
       coalesce(s.count_mismatch, 0) AS count_mismatch, coalesce(s.value_mismatch, 0) AS value_mismatch,
       coalesce(s.entry_count, '') AS entry_count,
       coalesce(s.total_value, '') AS total_value,
       coalesce(s.has_confidential_omissions, 0) AS confidential
FROM filing_parties fp
JOIN parties p ON p.id = fp.party_id
JOIN filings f ON f.accession = fp.accession
LEFT JOIN institutional_summaries s ON s.accession = f.accession
WHERE fp.party_id = sqlc.arg(manager_party_id) AND fp.role = 'manager'
  AND f.status = 'processed' AND f.form_family = 'institutional'
ORDER BY f.report_date DESC, f.filing_date DESC, f.accession DESC;

-- name: ListReportingManagers :many
SELECT p.cik
FROM filing_parties fp
JOIN parties p ON p.id = fp.party_id
WHERE fp.accession = sqlc.arg(accession) AND fp.role = 'reporting_manager';

-- name: ListInvestorRows :many
SELECT row_number, issuer_name, cusip, security_class, amount, amount_type, put_call, reported_value
FROM institutional_positions
WHERE accession = sqlc.arg(accession) AND excluded = 0
ORDER BY row_number;

-- name: ListMappingEvidence :many
WITH identifiers AS (
    SELECT DISTINCT p.cusip FROM institutional_positions p
    JOIN filings f USING (accession)
    WHERE f.status = 'processed' AND f.filing_date <> '' AND f.filing_date <= sqlc.arg(as_of)
), evidence AS (
    SELECT DISTINCT b.cusip, p.cik, f.accession, f.filing_date
    FROM beneficial_reports b
    JOIN parties p ON p.id = b.issuer_party_id
    JOIN filings f USING (accession)
    WHERE f.status = 'processed' AND f.filing_date <> '' AND f.filing_date <= sqlc.arg(as_of) AND p.cik <> ''
)
SELECT i.cusip, CAST(coalesce(e.cik, '') AS TEXT) AS cik,
       CAST(coalesce(e.accession, '') AS TEXT) AS accession,
       CAST(coalesce(e.filing_date, '') AS TEXT) AS filing_date
FROM identifiers i LEFT JOIN evidence e ON e.cusip = i.cusip
ORDER BY i.cusip, e.filing_date DESC, e.accession DESC;

-- name: ListHolderEvidence :many
-- An issuer link must predate the holding, not necessarily the 13F filing.
-- Include competing issuers so the caller can withhold ambiguous identifiers.
SELECT DISTINCT b.cusip, p.cik, p.name, f.accession, f.filing_date, b.schedule_class
FROM beneficial_reports b
JOIN parties p ON p.id = b.issuer_party_id
JOIN filings f USING (accession)
WHERE b.cusip IN (SELECT i.cusip FROM beneficial_reports i WHERE i.issuer_party_id = @issuer_id)
  AND b.cusip <> '000000000' AND length(b.cusip) = 9
  AND b.cusip NOT GLOB '*[^0-9A-Z]*'
  AND f.status = 'processed' AND f.filing_date <> '' AND f.filing_date <= @period
  AND p.cik <> ''
ORDER BY b.cusip, f.filing_date DESC, f.accession DESC;

-- name: ListHolderRows :many
SELECT e.manager_party_id, e.accession, e.cusip, e.security_class, e.amount,
       e.investment_discretion, e.other_managers, e.amendment_overlap, e.report_period,
       CAST(coalesce(e.display_usd, 0) AS INTEGER) AS usd,
       p.cik, p.name, f.form_type, f.filing_date, f.amendment_type,
       b.quantities_complete, b.usd_treatment, b.scale_direction, b.rounding_candidate,
       b.order_conflict, coalesce(current.quantities_complete, 0) AS current_complete
FROM effective_institutional_positions e
JOIN parties p ON p.id = e.manager_party_id
JOIN filings f ON f.accession = e.accession
JOIN portfolios b ON b.manager_party_id = e.manager_party_id AND b.report_period = e.report_period
LEFT JOIN portfolios current ON current.manager_party_id = e.manager_party_id AND current.report_period = @period
WHERE e.cusip = @cusip AND e.report_period IN (@period, @previous)
  AND e.amount_type = 'SH' AND e.put_call = '' AND p.cik <> ''
ORDER BY e.manager_party_id, e.report_period, f.filing_date, e.accession, e.row_number;

-- name: ListEffectiveRows :many
SELECT issuer_name, cusip, security_class, amount, amount_type, put_call,
       CAST(coalesce(display_usd, 0) AS INTEGER) AS usd
FROM effective_institutional_positions
WHERE accession = @accession
ORDER BY row_number;
