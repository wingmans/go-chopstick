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

-- name: DeleteBeneficialOwnershipReports :exec
DELETE FROM beneficial_reports WHERE accession = ?;

-- name: DeleteBeneficialOwnershipNarratives :exec
DELETE FROM beneficial_narratives WHERE accession = ?;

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
