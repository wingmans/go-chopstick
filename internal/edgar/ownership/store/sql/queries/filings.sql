-- name: FilingState :one
SELECT
        status, parser_version, source_path, source_sha256
        FROM filings WHERE accession = ?;

-- name: FilingSourcePath :one
SELECT source_path
        FROM filings WHERE accession = ?;

-- name: FilingStatus :one
SELECT
        accession, form_type, form_family, filing_date,
        parser_version, status, diagnostic
        FROM filings WHERE accession = ?;

-- name: SaveParty :exec
INSERT INTO parties (
        id, cik, name, party_type, updated_at
    ) VALUES (?, ?, ?, ?, ?)
    ON CONFLICT(id) DO UPDATE SET
        cik = CASE WHEN excluded.cik != '' THEN excluded.cik ELSE cik END,
        name = CASE WHEN excluded.name != '' THEN excluded.name ELSE name END,
        party_type = CASE
            WHEN excluded.party_type != '' THEN excluded.party_type
            ELSE party_type
        END,
        updated_at = excluded.updated_at;

-- name: SaveFilingParty :exec
INSERT INTO filing_parties (
            accession, party_id, role, ordinal, is_director, is_officer,
            is_ten_percent_owner, is_other, officer_title, member_of_group
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SaveSecurity :exec
INSERT INTO securities (
            id, issuer_party_id, title, security_class,
            security_kind, updated_at
        ) VALUES (?, ?, ?, ?, ?, ?)
        ON CONFLICT(id) DO UPDATE SET
            issuer_party_id = COALESCE(
                excluded.issuer_party_id, issuer_party_id),
            title = CASE
                WHEN excluded.title != '' THEN excluded.title ELSE title
            END,
            security_class = CASE
                WHEN excluded.security_class != ''
                THEN excluded.security_class ELSE security_class
            END,
            security_kind = CASE
                WHEN excluded.security_kind != ''
                THEN excluded.security_kind ELSE security_kind
            END,
            updated_at = excluded.updated_at;

-- name: SaveSignature :exec
INSERT INTO signatures (
        accession, ordinal, signer_name, signature_date
    ) VALUES (?, ?, ?, ?);

-- name: SaveFootnote :exec
INSERT INTO footnotes (
        accession, footnote_id, footnote_text
    ) VALUES (?, ?, ?);

-- name: SaveFiling :exec
INSERT INTO filings (
        accession, form_type, form_family, filing_date, report_date,
        source_path, source_sha256, parser_version, is_amendment,
        amendment_type, amendment_number, original_submission_date,
        previous_accession, report_kind, status, diagnostic, updated_at
    ) VALUES (
        sqlc.arg(accession),
        sqlc.arg(form_type),
        sqlc.arg(form_family),
        sqlc.arg(filing_date),
        sqlc.arg(report_date),
        sqlc.arg(source_path),
        sqlc.arg(source_sha256),
        sqlc.arg(parser_version),
        sqlc.arg(is_amendment),
        sqlc.arg(amendment_type),
        sqlc.arg(amendment_number),
        sqlc.arg(original_submission_date),
        sqlc.arg(previous_accession),
        sqlc.arg(report_kind),
        sqlc.arg(status),
        sqlc.arg(diagnostic),
        sqlc.arg(updated_at)
    )
    ON CONFLICT(accession) DO UPDATE SET
        form_type = excluded.form_type,
        form_family = excluded.form_family,
        filing_date = excluded.filing_date,
        report_date = excluded.report_date,
        source_path = excluded.source_path,
        source_sha256 = excluded.source_sha256,
        parser_version = excluded.parser_version,
        is_amendment = excluded.is_amendment,
        amendment_type = excluded.amendment_type,
        amendment_number = excluded.amendment_number,
        original_submission_date = excluded.original_submission_date,
        previous_accession = excluded.previous_accession,
        report_kind = excluded.report_kind,
        status = excluded.status,
        diagnostic = excluded.diagnostic,
        updated_at = excluded.updated_at;

-- name: SaveCoverage :exec
INSERT INTO coverage_intervals (
        form_family, from_date, through_date, parser_version,
        expected_count, processed_count, failed_count, unsupported_count,
        coverage_status, started_at, completed_at
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    ON CONFLICT(form_family, from_date, through_date, parser_version)
    DO UPDATE SET
        expected_count = excluded.expected_count,
        processed_count = excluded.processed_count,
        failed_count = excluded.failed_count,
        unsupported_count = excluded.unsupported_count,
        coverage_status = excluded.coverage_status,
        started_at = excluded.started_at,
        completed_at = excluded.completed_at;

-- name: SaveSecurityIdentifier :exec
INSERT OR REPLACE INTO security_identifiers (
            security_id, identifier_type, identifier_value,
            source_accession, confidence
        ) VALUES (?, ?, ?, ?, ?);

-- name: DeleteOwnershipSecurityIdentifiers :exec
DELETE FROM security_identifiers WHERE source_accession = ?;

-- name: DeleteOwnershipFootnotes :exec
DELETE FROM footnotes WHERE accession = ?;

-- name: DeleteOwnershipSignatures :exec
DELETE FROM signatures WHERE accession = ?;

-- name: DeleteOwnershipFilingParties :exec
DELETE FROM filing_parties WHERE accession = ?;

-- name: OutcomeCounts :many
SELECT
        form_family, status, COUNT(*) AS filing_count
        FROM filings
        WHERE (filing_date >= sqlc.arg(from_date) OR sqlc.arg(from_date) = '')
          AND (filing_date <= sqlc.arg(through_date) OR sqlc.arg(through_date) = '')
        GROUP BY form_family, status
        ORDER BY form_family, status;

-- name: LatestCoverage :many
WITH ranked AS (
        SELECT
            form_family, from_date, through_date, parser_version,
            expected_count, processed_count, failed_count,
            unsupported_count, coverage_status, started_at, completed_at,
            ROW_NUMBER() OVER (
                PARTITION BY form_family
                ORDER BY replace(rtrim(completed_at, 'Z'), 'T', ' ') DESC, from_date ASC
            ) AS rank_number
        FROM coverage_intervals
        WHERE parser_version = ?
    )
    SELECT
        form_family, from_date, through_date, parser_version,
        expected_count, processed_count, failed_count, unsupported_count,
        coverage_status, started_at, completed_at
    FROM ranked
    WHERE rank_number = 1
    ORDER BY form_family;

-- name: RowCount :one
SELECT CAST(CASE CAST(sqlc.arg(table_name) AS TEXT)
    WHEN 'filings' THEN (SELECT COUNT(*) FROM filings)
    WHEN 'institutional_positions' THEN (SELECT COUNT(*) FROM institutional_positions)
    WHEN 'institutional_notices' THEN (SELECT COUNT(*) FROM institutional_notices)
    WHEN 'institutional_summaries' THEN (SELECT COUNT(*) FROM institutional_summaries)
    WHEN 'beneficial_reports' THEN (SELECT COUNT(*) FROM beneficial_reports)
    WHEN 'beneficial_narratives' THEN (SELECT COUNT(*) FROM beneficial_narratives)
    WHEN 'insider_holdings' THEN (SELECT COUNT(*) FROM insider_holdings)
    WHEN 'insider_transactions' THEN (SELECT COUNT(*) FROM insider_transactions)
    WHEN 'signatures' THEN (SELECT COUNT(*) FROM signatures)
    WHEN 'effective_institutional_positions' THEN (SELECT COUNT(*) FROM effective_institutional_positions)
    WHEN 'latest_beneficial_reports' THEN (SELECT COUNT(*) FROM latest_beneficial_reports)
    WHEN 'latest_insider_holdings' THEN (SELECT COUNT(*) FROM latest_insider_holdings)
    ELSE -1 END AS INTEGER) AS row_count;
