-- name: UpsertDividendView :exec
INSERT INTO dividend_views (
    cik,
    company,
    schema_version,
    payload,
    updated_at
) VALUES (
    sqlc.arg(cik),
    sqlc.arg(company),
    sqlc.arg(schema_version),
    sqlc.arg(payload),
    sqlc.arg(updated_at)
)
ON CONFLICT(cik) DO UPDATE SET
    company = excluded.company,
    schema_version = excluded.schema_version,
    payload = excluded.payload,
    updated_at = excluded.updated_at;

-- name: DeleteDividendEvents :exec
DELETE FROM dividend_events
WHERE cik = sqlc.arg(cik);

-- name: CreateDividendEvent :exec
INSERT INTO dividend_events (
    cik,
    id,
    declaration_date,
    ex_dividend_date,
    record_date,
    payable_date,
    amount_per_share,
    currency,
    type,
    status,
    confidence,
    payload
) VALUES (
    sqlc.arg(cik),
    sqlc.arg(id),
    sqlc.narg(declaration_date),
    sqlc.narg(ex_dividend_date),
    sqlc.narg(record_date),
    sqlc.narg(payable_date),
    sqlc.narg(amount_per_share),
    sqlc.narg(currency),
    sqlc.arg(type),
    sqlc.arg(status),
    sqlc.arg(confidence),
    sqlc.arg(payload)
);

-- name: DeleteDividendObservations :exec
DELETE FROM dividend_observations
WHERE cik = sqlc.arg(cik);

-- name: CreateDividendObservation :exec
INSERT INTO dividend_observations (
    cik,
    id,
    kind,
    period,
    context_id,
    context_start,
    context_end,
    accession,
    value,
    unit,
    form_type,
    filing_date,
    payload
) VALUES (
    sqlc.arg(cik),
    sqlc.arg(id),
    sqlc.arg(kind),
    sqlc.arg(period),
    sqlc.narg(context_id),
    sqlc.narg(context_start),
    sqlc.narg(context_end),
    sqlc.arg(accession),
    sqlc.arg(value),
    sqlc.narg(unit),
    sqlc.arg(form_type),
    sqlc.arg(filing_date),
    sqlc.arg(payload)
);

-- name: GetDividendViewPayload :one
SELECT payload
FROM dividend_views
WHERE cik = sqlc.arg(cik);
