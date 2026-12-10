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
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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

-- name: SaveInstitutionalSummary :exec
INSERT INTO institutional_summaries (
            accession, entry_count, total_value, included_manager_count,
            has_confidential_omissions
        ) VALUES (?, ?, ?, ?, ?);

-- name: SaveInstitutionalNotice :exec
INSERT INTO institutional_notices (
            accession, row_number, manager_party_id, report_period,
            notice_kind, reporting_manager_name, reporting_manager_file
        ) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: SaveBeneficialReport :exec
INSERT INTO beneficial_reports (
            accession, row_number, issuer_party_id, owner_party_id,
            security_id, cusip, event_date, shares, percentage,
            sole_voting_power, shared_voting_power,
            sole_dispositive_power, shared_dispositive_power,
            reporting_person_type, filer_category
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SaveBeneficialNarrative :exec
INSERT INTO beneficial_narratives (
                accession, row_number, item_name, field_name, field_text
            ) VALUES (?, ?, ?, ?, ?);

-- name: SaveInsiderHolding :exec
INSERT INTO insider_holdings (
            accession, row_number, owner_ordinal, issuer_party_id,
            owner_party_id, security_id, report_date, is_derivative,
            amount, direct_or_indirect, nature_of_ownership,
            transaction_form_type, exercise_price, exercise_date,
            expiration_date, underlying_title, underlying_shares,
            footnote_refs
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SaveInsiderTransaction :exec
INSERT INTO insider_transactions (
            accession, row_number, owner_ordinal, issuer_party_id,
            owner_party_id, security_id, report_date, is_derivative,
            transaction_date, execution_date, transaction_form_type,
            transaction_code, equity_swap_involved, acquired_disposed,
            amount, price, shares_after, direct_or_indirect,
            nature_of_ownership, exercise_price, exercise_date,
            expiration_date, underlying_title, underlying_shares,
            footnote_refs
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
            ?, ?, ?, ?, ?, ?, ?);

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

-- name: DeleteInstitutionalPositions :exec
DELETE FROM institutional_positions WHERE accession = ?;

-- name: DeleteInstitutionalSummaries :exec
DELETE FROM institutional_summaries WHERE accession = ?;

-- name: DeleteInstitutionalNotices :exec
DELETE FROM institutional_notices WHERE accession = ?;

-- name: DeleteBeneficialOwnershipReports :exec
DELETE FROM beneficial_reports WHERE accession = ?;

-- name: DeleteBeneficialOwnershipNarratives :exec
DELETE FROM beneficial_narratives WHERE accession = ?;

-- name: DeleteInsiderHoldings :exec
DELETE FROM insider_holdings WHERE accession = ?;

-- name: DeleteInsiderTransactions :exec
DELETE FROM insider_transactions WHERE accession = ?;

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

-- name: CompanyBeneficial :many
SELECT
        report.accession, report.form_type, report.filing_date,
        filing.source_path, owner.cik, owner.name, report.event_date,
        security.title, report.cusip, report.shares, report.percentage
    FROM latest_beneficial_reports report
    JOIN filings filing ON filing.accession = report.accession
    JOIN parties owner ON owner.id = report.owner_party_id
    JOIN securities security
      ON security.id = report.security_id
    WHERE report.issuer_party_id = ?
    ORDER BY CAST(NULLIF(report.shares, '') AS REAL) DESC,
        CAST(NULLIF(report.percentage, '') AS REAL) DESC,
        report.event_date DESC, report.filing_date DESC, owner.name
    LIMIT 250;

-- name: CompanyInsiderHoldings :many
SELECT
        holding.accession, filing.form_type, filing.filing_date,
        filing.source_path, owner.cik, owner.name, holding.as_of_date,
        security.title, holding.amount, holding.direct_or_indirect,
        holding.is_derivative
    FROM latest_insider_holdings holding
    JOIN filings filing ON filing.accession = holding.accession
    JOIN parties owner ON owner.id = holding.owner_party_id
    JOIN securities security
      ON security.id = holding.security_id
    WHERE holding.issuer_party_id = ?
    ORDER BY CAST(NULLIF(holding.amount, '') AS REAL) DESC,
        holding.as_of_date DESC, owner.name, security.title
    LIMIT 250;

-- name: CompanyInsiderTransactions :many
SELECT
        txn.accession, filing.form_type, filing.filing_date,
        filing.source_path, owner.cik, owner.name,
        txn.transaction_date, security.title,
        txn.transaction_code, txn.acquired_disposed,
        txn.amount, txn.price, txn.shares_after
    FROM insider_transactions txn
    JOIN filings filing ON filing.accession = txn.accession
    JOIN parties owner ON owner.id = txn.owner_party_id
    JOIN securities security
      ON security.id = txn.security_id
    WHERE txn.issuer_party_id = ? AND filing.status = 'processed'
    ORDER BY txn.transaction_date DESC, filing.filing_date DESC,
        txn.accession DESC
    LIMIT 100;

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
