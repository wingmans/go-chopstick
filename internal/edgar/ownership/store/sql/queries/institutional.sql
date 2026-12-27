-- name: CreateInstitutionalSummary :exec
INSERT INTO institutional_summaries (
            accession, entry_count, total_value, included_manager_count,
            has_confidential_omissions
        ) VALUES (
            sqlc.arg(accession), sqlc.arg(entry_count), sqlc.arg(total_value),
            sqlc.arg(included_manager_count), sqlc.arg(has_confidential_omissions)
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
       f.amendment_type, f.report_kind, f.diagnostic,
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
SELECT issuer_name, cusip, security_class, amount, amount_type, put_call, reported_value,
       investment_discretion, other_managers
FROM institutional_positions
WHERE accession = sqlc.arg(accession)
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
SELECT DISTINCT b.cusip, p.cik, p.name, f.accession, f.filing_date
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
SELECT manager_party_id, accession, cusip, security_class, amount, reported_value,
       investment_discretion, other_managers
FROM institutional_positions
WHERE cusip = @cusip AND report_period IN (@period, @previous)
  AND amount_type = 'SH' AND put_call = ''
ORDER BY accession, row_number;

-- name: CountInvestorRows :one
SELECT count(*) FROM institutional_positions WHERE accession = @accession;

-- name: ListValuationRows :many
-- All rows contribute to the filing total. Only ordinary shares have
-- a comparable unit price. Avoid reading descriptive fields here.
SELECT CAST(CASE WHEN amount_type = 'SH' AND put_call = '' THEN cusip ELSE '' END AS TEXT) AS cusip,
       amount, reported_value
FROM institutional_positions
WHERE accession = @accession
ORDER BY row_number;

-- name: ListQuarterRevisions :many
-- Any manager can be a peer, even if it does not hold the requested stock.
SELECT accession, updated_at FROM filings
WHERE form_family = 'institutional' AND status = 'processed'
  AND report_date IN (@period, @previous)
ORDER BY accession;

-- name: ListUnitPeers :many
-- Use only a manager's latest standalone baseline. A notice or an addition
-- makes that manager ineligible as a reference. Limit the indexed scan.
SELECT p.manager_party_id, p.accession, f.filing_date,
       CAST(total(p.reported_value) / total(p.amount) AS REAL) AS price
FROM institutional_positions p
JOIN filings f USING (accession)
JOIN institutional_summaries s USING (accession)
WHERE p.cusip = @cusip AND p.report_period = @period
  AND p.amount_type = 'SH' AND p.put_call = ''
  AND p.manager_party_id LIKE 'cik:%' AND f.amendment_type <> 'NEW HOLDINGS'
  AND f.report_kind <> '13F COMBINATION REPORT' AND s.has_confidential_omissions = 0
  AND p.accession = (
      SELECT latest.accession FROM filing_parties fp
      JOIN filings latest USING (accession)
      WHERE fp.party_id = p.manager_party_id AND fp.role = 'manager'
        AND latest.report_date = p.report_period AND latest.status = 'processed'
        AND latest.form_family = 'institutional'
      ORDER BY latest.filing_date DESC, latest.accession DESC LIMIT 1
  )
GROUP BY p.manager_party_id
HAVING total(p.amount) > 0 AND total(p.reported_value) > 0
ORDER BY p.manager_party_id LIMIT 16;

-- name: UnitPeerReconciles :one
-- Keep malformed or oversized values out of the reference set.
SELECT CAST(CAST(count(*) AS TEXT) = s.entry_count AND
       CAST(CAST(total(p.reported_value) AS INTEGER) AS TEXT) = s.total_value AND
       total(p.reported_value) < 9007199254740992 AND
       min(p.reported_value <> '' AND p.reported_value NOT GLOB '*[^0-9]*'
           AND p.amount <> '' AND p.amount NOT GLOB '*[^0-9]*') AS INTEGER) AS valid
FROM institutional_positions p
JOIN institutional_summaries s USING (accession)
WHERE p.accession = @accession;
