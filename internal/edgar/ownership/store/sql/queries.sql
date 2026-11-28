-- name: FirstSeen :execresult
INSERT OR IGNORE INTO
        ownership_run_seen (accession) VALUES (?);

-- name: FilingState :one
SELECT
        status, parser_version, source_path, source_sha256
        FROM ownership_filings WHERE accession = ?;

-- name: FilingSourcePath :one
SELECT source_path
        FROM ownership_filings WHERE accession = ?;

-- name: FilingStatus :one
SELECT
        accession, form_type, form_family, filing_date,
        parser_version, status, diagnostic
        FROM ownership_filings WHERE accession = ?;

-- name: SaveParty :exec
INSERT INTO ownership_parties (
        party_id, cik, name, party_type, updated_at
    ) VALUES (?, ?, ?, ?, ?)
    ON CONFLICT(party_id) DO UPDATE SET
        cik = CASE WHEN excluded.cik != '' THEN excluded.cik ELSE cik END,
        name = CASE WHEN excluded.name != '' THEN excluded.name ELSE name END,
        party_type = CASE
            WHEN excluded.party_type != '' THEN excluded.party_type
            ELSE party_type
        END,
        updated_at = excluded.updated_at;

-- name: SaveFilingParty :exec
INSERT INTO ownership_filing_parties (
            accession, party_id, role, ordinal, is_director, is_officer,
            is_ten_percent_owner, is_other, officer_title, member_of_group
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SaveSecurity :exec
INSERT INTO ownership_securities (
            security_id, issuer_party_id, title, security_class,
            security_kind, updated_at
        ) VALUES (?, ?, ?, ?, ?, ?)
        ON CONFLICT(security_id) DO UPDATE SET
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
INSERT INTO ownership_signatures (
        accession, ordinal, signer_name, signature_date
    ) VALUES (?, ?, ?, ?);

-- name: SaveFootnote :exec
INSERT INTO ownership_footnotes (
        accession, footnote_id, footnote_text
    ) VALUES (?, ?, ?);

-- name: SaveFiling :exec
INSERT INTO ownership_filings (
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
            confidential_omitted
        ) VALUES (?, ?, ?, ?, ?);

-- name: SaveInstitutionalNotice :exec
INSERT INTO institutional_notices (
            accession, row_number, manager_party_id, report_period,
            notice_kind, reporting_manager_name, reporting_manager_file
        ) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: SaveBeneficialReport :exec
INSERT INTO beneficial_ownership_reports (
            accession, row_number, issuer_party_id, owner_party_id,
            security_id, cusip, event_date, shares, percentage,
            sole_voting_power, shared_voting_power,
            sole_dispositive_power, shared_dispositive_power,
            reporting_person_type, filer_category
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: SaveBeneficialNarrative :exec
INSERT INTO beneficial_ownership_narratives (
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
INSERT INTO ownership_coverage (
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
INSERT OR REPLACE INTO ownership_security_identifiers (
            security_id, identifier_type, identifier_value,
            source_accession, confidence
        ) VALUES (?, ?, ?, ?, ?);

-- name: DeleteOwnershipSecurityIdentifiers :exec
DELETE FROM ownership_security_identifiers WHERE source_accession = ?;

-- name: DeleteInstitutionalPositions :exec
DELETE FROM institutional_positions WHERE accession = ?;

-- name: DeleteInstitutionalSummaries :exec
DELETE FROM institutional_summaries WHERE accession = ?;

-- name: DeleteInstitutionalNotices :exec
DELETE FROM institutional_notices WHERE accession = ?;

-- name: DeleteBeneficialOwnershipReports :exec
DELETE FROM beneficial_ownership_reports WHERE accession = ?;

-- name: DeleteBeneficialOwnershipNarratives :exec
DELETE FROM beneficial_ownership_narratives WHERE accession = ?;

-- name: DeleteInsiderHoldings :exec
DELETE FROM insider_holdings WHERE accession = ?;

-- name: DeleteInsiderTransactions :exec
DELETE FROM insider_transactions WHERE accession = ?;

-- name: DeleteOwnershipFootnotes :exec
DELETE FROM ownership_footnotes WHERE accession = ?;

-- name: DeleteOwnershipSignatures :exec
DELETE FROM ownership_signatures WHERE accession = ?;

-- name: DeleteOwnershipFilingParties :exec
DELETE FROM ownership_filing_parties WHERE accession = ?;

-- name: OutcomeCounts :many
SELECT
        form_family, status, COUNT(*) AS filing_count
        FROM ownership_filings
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
                ORDER BY completed_at DESC, from_date ASC
            ) AS rank_number
        FROM ownership_coverage
        WHERE parser_version = ?
    )
    SELECT
        form_family, from_date, through_date, parser_version,
        expected_count, processed_count, failed_count, unsupported_count,
        coverage_status, started_at, completed_at
    FROM ranked
    WHERE rank_number = 1
    ORDER BY form_family;

-- name: CompanyInstitutional :many
SELECT
        position.accession, filing.form_type, filing.filing_date,
        filing.source_path, manager.cik, manager.name,
        position.report_period, security.title, position.cusip,
        position.reported_value, position.amount, position.amount_type,
        position.put_call
    FROM effective_institutional_positions position
    JOIN ownership_filings filing ON filing.accession = position.accession
    JOIN ownership_parties manager
      ON manager.party_id = position.manager_party_id
    JOIN ownership_securities security
      ON security.security_id = position.security_id
    WHERE security.issuer_party_id = ?
    ORDER BY position.report_period DESC, manager.name, position.cusip
    LIMIT 250;

-- name: CompanyBeneficial :many
SELECT
        report.accession, report.form_type, report.filing_date,
        filing.source_path, owner.cik, owner.name, report.event_date,
        security.title, report.cusip, report.shares, report.percentage
    FROM latest_beneficial_ownership report
    JOIN ownership_filings filing ON filing.accession = report.accession
    JOIN ownership_parties owner ON owner.party_id = report.owner_party_id
    JOIN ownership_securities security
      ON security.security_id = report.security_id
    WHERE report.issuer_party_id = ?
    ORDER BY report.event_date DESC, report.filing_date DESC, owner.name
    LIMIT 250;

-- name: CompanyInsiderHoldings :many
SELECT
        holding.accession, filing.form_type, filing.filing_date,
        filing.source_path, owner.cik, owner.name, holding.as_of_date,
        security.title, holding.amount, holding.direct_or_indirect,
        holding.is_derivative
    FROM latest_insider_holdings holding
    JOIN ownership_filings filing ON filing.accession = holding.accession
    JOIN ownership_parties owner ON owner.party_id = holding.owner_party_id
    JOIN ownership_securities security
      ON security.security_id = holding.security_id
    WHERE holding.issuer_party_id = ?
    ORDER BY holding.as_of_date DESC, owner.name, security.title
    LIMIT 250;

-- name: CompanyInsiderTransactions :many
SELECT
        txn.accession, filing.form_type, filing.filing_date,
        filing.source_path, owner.cik, owner.name,
        txn.transaction_date, security.title,
        txn.transaction_code, txn.acquired_disposed,
        txn.amount, txn.price, txn.shares_after
    FROM insider_transactions txn
    JOIN ownership_filings filing ON filing.accession = txn.accession
    JOIN ownership_parties owner ON owner.party_id = txn.owner_party_id
    JOIN ownership_securities security
      ON security.security_id = txn.security_id
    WHERE txn.issuer_party_id = ? AND filing.status = 'processed'
    ORDER BY txn.transaction_date DESC, filing.filing_date DESC,
        txn.accession DESC
    LIMIT 100;

-- name: RowCount :one
SELECT CAST(CASE CAST(sqlc.arg(table_name) AS TEXT)
    WHEN 'ownership_filings' THEN (SELECT COUNT(*) FROM ownership_filings)
    WHEN 'institutional_positions' THEN (SELECT COUNT(*) FROM institutional_positions)
    WHEN 'institutional_notices' THEN (SELECT COUNT(*) FROM institutional_notices)
    WHEN 'institutional_summaries' THEN (SELECT COUNT(*) FROM institutional_summaries)
    WHEN 'beneficial_ownership_reports' THEN (SELECT COUNT(*) FROM beneficial_ownership_reports)
    WHEN 'beneficial_ownership_narratives' THEN (SELECT COUNT(*) FROM beneficial_ownership_narratives)
    WHEN 'insider_holdings' THEN (SELECT COUNT(*) FROM insider_holdings)
    WHEN 'insider_transactions' THEN (SELECT COUNT(*) FROM insider_transactions)
    WHEN 'ownership_signatures' THEN (SELECT COUNT(*) FROM ownership_signatures)
    WHEN 'effective_institutional_positions' THEN (SELECT COUNT(*) FROM effective_institutional_positions)
    WHEN 'latest_beneficial_ownership' THEN (SELECT COUNT(*) FROM latest_beneficial_ownership)
    WHEN 'latest_insider_holdings' THEN (SELECT COUNT(*) FROM latest_insider_holdings)
    ELSE -1 END AS INTEGER) AS row_count;
