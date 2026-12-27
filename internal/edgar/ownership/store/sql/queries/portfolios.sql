-- name: FilingPortfolio :one
SELECT fp.party_id, f.report_date FROM filing_parties fp JOIN filings f USING (accession)
WHERE fp.accession = @accession AND fp.role = 'manager' AND f.form_family = 'institutional';

-- name: GetPortfolio :one
SELECT * FROM portfolios WHERE manager_party_id = @manager_party_id AND report_period = @report_period;

-- name: DeletePortfolio :exec
DELETE FROM portfolios WHERE manager_party_id = @manager_party_id AND report_period = @report_period;

-- name: CreatePortfolio :exec
INSERT INTO portfolios (
    manager_party_id, report_period, accession, baseline, reporting_cik, order_conflict,
    quantities_complete, value_mismatch, rounding_candidate, peer_candidate, can_estimate, total_usd
) VALUES (
    @manager_party_id, @report_period, @accession, @baseline, @reporting_cik, @order_conflict,
    @quantities_complete, @value_mismatch, @rounding_candidate, @peer_candidate, @can_estimate, @total_usd
);

-- name: SelectSummary :exec
UPDATE institutional_summaries SET selected = @selected WHERE accession = @accession;

-- name: ClearPositionChecks :exec
UPDATE institutional_positions SET unit_price = 0, comparison = '', amendment_overlap = 0
WHERE manager_party_id = @manager_party_id AND report_period = @report_period
  AND (unit_price > 0 OR amendment_overlap = 1);

-- name: SetSharePrice :exec
UPDATE institutional_positions SET unit_price = @unit_price
WHERE accession = @accession AND row_number = @row_number;

-- name: SetOverlap :exec
UPDATE institutional_positions SET amendment_overlap = 1
WHERE accession = @accession AND row_number = @row_number;

-- name: ListShareCUSIPs :many
SELECT cusip FROM institutional_positions
WHERE manager_party_id = @manager_party_id AND report_period = @report_period AND unit_price > 0;

-- name: ListUnitPeers :many
SELECT p.manager_party_id, p.accession, p.unit_price, b.value_mismatch, b.quantities_complete
FROM institutional_positions p
JOIN portfolios b ON b.manager_party_id = p.manager_party_id AND b.report_period = p.report_period
WHERE p.cusip = @cusip AND p.report_period = @period AND p.unit_price > 0 AND b.peer_candidate = 1
ORDER BY p.manager_party_id LIMIT 16;

-- name: ListComparisons :many
SELECT manager_party_id, accession, row_number, unit_price, comparison
FROM institutional_positions
WHERE cusip = @cusip AND report_period = @period AND unit_price > 0;

-- name: SetComparison :exec
UPDATE institutional_positions SET comparison = @comparison
WHERE accession = @accession AND row_number = @row_number;

-- name: CountComparisons :one
SELECT count(*) AS comparisons, count(*) FILTER (WHERE comparison = 'low') AS low_matches,
       count(*) FILTER (WHERE comparison = 'high') AS high_matches
FROM institutional_positions
WHERE manager_party_id = @manager_party_id AND report_period = @report_period AND comparison <> '';

-- name: SetValuation :exec
UPDATE portfolios SET comparisons = @comparisons, low_matches = @low_matches, high_matches = @high_matches,
       scale_direction = @scale_direction, usd_treatment = @usd_treatment, display_usd = @display_usd
WHERE manager_party_id = @manager_party_id AND report_period = @report_period;

-- name: ListFilingChecks :many
SELECT f.accession, f.form_type, f.amendment_type, f.filing_date, f.accepted_at, f.report_date,
       f.status, f.diagnostic, coalesce(p.cik,'') AS cik, coalesce(p.name,'') AS name,
       coalesce(s.entry_count,'') AS entry_count, coalesce(s.total_value,'') AS total_value,
       coalesce(s.actual_count,0) AS actual_count, coalesce(s.actual_value,0) AS actual_value,
       coalesce(s.count_mismatch,0) AS count_mismatch, coalesce(s.value_mismatch,0) AS value_mismatch,
       coalesce(s.has_confidential_omissions,0) AS confidential, f.report_kind,
       coalesce(s.missing_summary,0) AS missing_summary, coalesce(s.selected,0) AS selected,
       coalesce(s.usd_multiplier,0) AS usd_multiplier, coalesce(b.accession,'') AS baseline_accession,
       coalesce(b.baseline,'') AS baseline, coalesce(b.order_conflict,0) AS order_conflict,
       coalesce(b.reporting_cik,'') AS reporting_cik, coalesce(b.scale_direction,'') AS scale_direction,
       coalesce(reported.accession,'') AS reporting_accession,
       coalesce(b.low_matches,0) AS low_matches, coalesce(b.high_matches,0) AS high_matches,
       coalesce(b.comparisons,0) AS comparisons, coalesce(b.usd_treatment,'') AS usd_treatment,
       coalesce(b.rounding_candidate,0) AS rounding_candidate,
       CAST(CASE WHEN s.entry_count='0' AND EXISTS (
          SELECT 1 FROM institutional_positions x WHERE x.accession=f.accession AND x.excluded=1
       ) THEN 1 ELSE 0 END AS INTEGER) AS placeholder
FROM filings f
LEFT JOIN filing_parties fp ON fp.accession=f.accession AND fp.role='manager'
LEFT JOIN parties p ON p.id=fp.party_id
LEFT JOIN institutional_summaries s ON s.accession=f.accession AND f.status='processed'
LEFT JOIN portfolios b ON b.manager_party_id=p.id AND b.report_period=f.report_date
LEFT JOIN portfolios reported ON b.baseline='notice' AND reported.manager_party_id='cik:' || b.reporting_cik
    AND reported.report_period=b.report_period AND reported.baseline='holdings'
WHERE f.form_family='institutional' AND (@period='' OR f.report_date=@period)
  AND (@manager='' OR p.cik=@manager)
ORDER BY f.report_date, p.cik, f.filing_date, f.accession;

-- name: ListPriceEvidence :many
SELECT e.cusip, CAST(max(e.unit_price) AS REAL) AS unit_price,
       CAST(max(e.comparison) AS TEXT) AS comparison, CAST(min(e.issuer_name) AS TEXT) AS issuer_name,
       CAST(sum(CAST(e.amount AS INTEGER)) AS INTEGER) AS shares,
       CAST(sum(e.conventional_usd) AS INTEGER) AS value_usd,
       CAST(group_concat(DISTINCT e.accession) AS TEXT) AS sources
FROM effective_institutional_positions e
WHERE e.manager_party_id = @manager_party_id AND e.report_period = @report_period
  AND e.amount_type = 'SH' AND e.put_call = '' AND CAST(e.amount AS INTEGER) > 0
GROUP BY e.cusip HAVING max(e.unit_price)>0 ORDER BY e.cusip;
