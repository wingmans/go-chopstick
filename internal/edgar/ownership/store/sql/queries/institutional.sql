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
