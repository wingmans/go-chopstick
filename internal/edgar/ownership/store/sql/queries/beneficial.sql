-- name: CreateBeneficialReport :exec
INSERT INTO beneficial_reports (
            accession, row_number, issuer_party_id, owner_party_id,
            security_id, cusip, schedule_class, event_date, shares, percentage,
            sole_voting_power, shared_voting_power,
            sole_dispositive_power, shared_dispositive_power,
            reporting_person_type, filer_category
        ) VALUES (
            sqlc.arg(accession),
            sqlc.arg(row_number),
            sqlc.arg(issuer_party_id),
            sqlc.arg(owner_party_id),
            sqlc.arg(security_id),
            sqlc.arg(cusip),
            sqlc.arg(schedule_class),
            sqlc.arg(event_date),
            sqlc.arg(shares),
            sqlc.arg(percentage),
            sqlc.arg(sole_voting_power),
            sqlc.arg(shared_voting_power),
            sqlc.arg(sole_dispositive_power),
            sqlc.arg(shared_dispositive_power),
            sqlc.arg(reporting_person_type),
            sqlc.arg(filer_category)
        );

-- name: CreateBeneficialNarrative :exec
INSERT INTO beneficial_narratives (
                accession, row_number, item_name, field_name, field_text
            ) VALUES (
                sqlc.arg(accession), sqlc.arg(row_number), sqlc.arg(item_name),
                sqlc.arg(field_name), sqlc.arg(field_text)
            );

-- name: DeleteBeneficialOwnershipReports :exec
DELETE FROM beneficial_reports WHERE accession = sqlc.arg(accession);

-- name: DeleteBeneficialOwnershipNarratives :exec
DELETE FROM beneficial_narratives WHERE accession = sqlc.arg(accession);

-- name: ListCompanyBeneficialReports :many
SELECT
        report.accession, report.form_type, report.filing_date,
        filing.source_path, owner.cik, owner.name, report.event_date,
        security.title, report.cusip, report.shares, report.percentage
    FROM latest_beneficial_reports report
    JOIN filings filing ON filing.accession = report.accession
    JOIN parties owner ON owner.id = report.owner_party_id
    JOIN securities security
      ON security.id = report.security_id
    WHERE report.issuer_party_id = sqlc.arg(issuer_party_id)
    ORDER BY CAST(NULLIF(report.shares, '') AS REAL) DESC,
        CAST(NULLIF(report.percentage, '') AS REAL) DESC,
        report.event_date DESC, report.filing_date DESC, owner.name
    LIMIT 250;
