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

-- name: DeleteInstitutionalPositions :exec
DELETE FROM institutional_positions WHERE accession = ?;

-- name: DeleteInstitutionalSummaries :exec
DELETE FROM institutional_summaries WHERE accession = ?;

-- name: DeleteInstitutionalNotices :exec
DELETE FROM institutional_notices WHERE accession = ?;
