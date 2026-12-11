-- name: CreateInsiderHolding :exec
INSERT INTO insider_holdings (
            accession, row_number, owner_ordinal, issuer_party_id,
            owner_party_id, security_id, report_date, is_derivative,
            amount, direct_or_indirect, nature_of_ownership,
            transaction_form_type, exercise_price, exercise_date,
            expiration_date, underlying_title, underlying_shares,
            footnote_refs
        ) VALUES (
            sqlc.arg(accession),
            sqlc.arg(row_number),
            sqlc.arg(owner_ordinal),
            sqlc.arg(issuer_party_id),
            sqlc.arg(owner_party_id),
            sqlc.arg(security_id),
            sqlc.arg(report_date),
            sqlc.arg(is_derivative),
            sqlc.arg(amount),
            sqlc.arg(direct_or_indirect),
            sqlc.arg(nature_of_ownership),
            sqlc.arg(transaction_form_type),
            sqlc.arg(exercise_price),
            sqlc.arg(exercise_date),
            sqlc.arg(expiration_date),
            sqlc.arg(underlying_title),
            sqlc.arg(underlying_shares),
            sqlc.arg(footnote_refs)
        );

-- name: CreateInsiderTransaction :exec
INSERT INTO insider_transactions (
            accession, row_number, owner_ordinal, issuer_party_id,
            owner_party_id, security_id, report_date, is_derivative,
            transaction_date, execution_date, transaction_form_type,
            transaction_code, equity_swap_involved, acquired_disposed,
            amount, price, shares_after, direct_or_indirect,
            nature_of_ownership, exercise_price, exercise_date,
            expiration_date, underlying_title, underlying_shares,
            footnote_refs
        ) VALUES (
            sqlc.arg(accession),
            sqlc.arg(row_number),
            sqlc.arg(owner_ordinal),
            sqlc.arg(issuer_party_id),
            sqlc.arg(owner_party_id),
            sqlc.arg(security_id),
            sqlc.arg(report_date),
            sqlc.arg(is_derivative),
            sqlc.arg(transaction_date),
            sqlc.arg(execution_date),
            sqlc.arg(transaction_form_type),
            sqlc.arg(transaction_code),
            sqlc.arg(equity_swap_involved),
            sqlc.arg(acquired_disposed),
            sqlc.arg(amount),
            sqlc.arg(price),
            sqlc.arg(shares_after),
            sqlc.arg(direct_or_indirect),
            sqlc.arg(nature_of_ownership),
            sqlc.arg(exercise_price),
            sqlc.arg(exercise_date),
            sqlc.arg(expiration_date),
            sqlc.arg(underlying_title),
            sqlc.arg(underlying_shares),
            sqlc.arg(footnote_refs)
        );

-- name: DeleteInsiderHoldings :exec
DELETE FROM insider_holdings WHERE accession = sqlc.arg(accession);

-- name: DeleteInsiderTransactions :exec
DELETE FROM insider_transactions WHERE accession = sqlc.arg(accession);

-- name: ListCompanyInsiderHoldings :many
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
    WHERE holding.issuer_party_id = sqlc.arg(issuer_party_id)
    ORDER BY CAST(NULLIF(holding.amount, '') AS REAL) DESC,
        holding.as_of_date DESC, owner.name, security.title
    LIMIT 250;

-- name: ListCompanyInsiderTransactions :many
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
    WHERE txn.issuer_party_id = sqlc.arg(issuer_party_id) AND filing.status = 'processed'
    ORDER BY txn.transaction_date DESC, filing.filing_date DESC,
        txn.accession DESC
    LIMIT 100;
