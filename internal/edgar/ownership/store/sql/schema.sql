CREATE TABLE filings (
    accession TEXT NOT NULL PRIMARY KEY,
    form_type TEXT NOT NULL,
    form_family TEXT NOT NULL,
    filing_date TEXT NOT NULL,
    accepted_at TEXT NOT NULL,
    report_date TEXT NOT NULL,
    source_path TEXT NOT NULL,
    source_sha256 TEXT NOT NULL,
    parser_version TEXT NOT NULL,
    is_amendment INTEGER NOT NULL,
    amendment_type TEXT NOT NULL,
    amendment_number TEXT NOT NULL,
    original_submission_date TEXT NOT NULL,
    previous_accession TEXT NOT NULL,
    report_kind TEXT NOT NULL,
    status TEXT NOT NULL,
    diagnostic TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CONSTRAINT chk_filings_is_amendment CHECK (is_amendment IN (0, 1)),
    CONSTRAINT chk_filings_status CHECK (status IN ('processed', 'unsupported', 'failed'))
) STRICT;

CREATE INDEX idx_filings_form_family_filing_date_accession
    ON filings (form_family, filing_date, accession);

CREATE INDEX idx_filings_status_parser_version_filing_date
    ON filings (status, parser_version, filing_date);

CREATE TABLE parties (
    id TEXT NOT NULL PRIMARY KEY,
    cik TEXT NOT NULL,
    name TEXT NOT NULL,
    party_type TEXT NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;

CREATE INDEX idx_parties_cik
    ON parties (cik)
    WHERE cik != '';

CREATE TABLE filing_parties (
    accession TEXT NOT NULL,
    party_id TEXT NOT NULL,
    role TEXT NOT NULL,
    ordinal INTEGER NOT NULL,
    is_director INTEGER NOT NULL,
    is_officer INTEGER NOT NULL,
    is_ten_percent_owner INTEGER NOT NULL,
    is_other INTEGER NOT NULL,
    officer_title TEXT NOT NULL,
    member_of_group TEXT NOT NULL,
    PRIMARY KEY (accession, role, ordinal),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (party_id) REFERENCES parties (id),
    CONSTRAINT chk_filing_parties_is_director CHECK (is_director IN (0, 1)),
    CONSTRAINT chk_filing_parties_is_officer CHECK (is_officer IN (0, 1)),
    CONSTRAINT chk_filing_parties_is_ten_percent_owner CHECK (is_ten_percent_owner IN (0, 1)),
    CONSTRAINT chk_filing_parties_is_other CHECK (is_other IN (0, 1))
) STRICT;

CREATE INDEX idx_filing_parties_party_id_role_accession
    ON filing_parties (party_id, role, accession);

CREATE TABLE signatures (
    accession TEXT NOT NULL,
    ordinal INTEGER NOT NULL,
    signer_name TEXT NOT NULL,
    signature_date TEXT NOT NULL,
    PRIMARY KEY (accession, ordinal),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE
) STRICT;

CREATE TABLE securities (
    id TEXT NOT NULL PRIMARY KEY,
    issuer_party_id TEXT,
    title TEXT NOT NULL,
    security_class TEXT NOT NULL,
    security_kind TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY (issuer_party_id) REFERENCES parties (id)
) STRICT;

CREATE TABLE security_identifiers (
    security_id TEXT NOT NULL,
    identifier_type TEXT NOT NULL,
    identifier_value TEXT NOT NULL,
    source_accession TEXT NOT NULL,
    confidence TEXT NOT NULL,
    -- Replacing a filing removes all identifiers for its accession.
    PRIMARY KEY (
        source_accession,
        security_id,
        identifier_type,
        identifier_value
    ),
    FOREIGN KEY (security_id) REFERENCES securities (id),
    FOREIGN KEY (source_accession) REFERENCES filings (accession)
        ON DELETE CASCADE
) STRICT;

CREATE INDEX idx_security_identifiers_identifier_type_identifier_value_security_id
    ON security_identifiers
    (identifier_type, identifier_value, security_id);

CREATE TABLE institutional_positions (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    manager_party_id TEXT NOT NULL,
    security_id TEXT NOT NULL,
    report_period TEXT NOT NULL,
    issuer_name TEXT NOT NULL,
    security_class TEXT NOT NULL,
    cusip TEXT NOT NULL,
    figi TEXT NOT NULL,
    reported_value TEXT NOT NULL,
    amount TEXT NOT NULL,
    amount_type TEXT NOT NULL,
    put_call TEXT NOT NULL,
    investment_discretion TEXT NOT NULL,
    other_managers TEXT NOT NULL,
    voting_sole TEXT NOT NULL,
    voting_shared TEXT NOT NULL,
    voting_none TEXT NOT NULL,
    excluded INTEGER NOT NULL DEFAULT 0 CHECK (excluded IN (0, 1)),
    amendment_overlap INTEGER NOT NULL DEFAULT 0 CHECK (amendment_overlap IN (0, 1)),
    -- One effective share row per manager, quarter and CUSIP carries
    -- the combined price and its comparison against other managers.
    unit_price REAL NOT NULL DEFAULT 0,
    comparison TEXT NOT NULL DEFAULT '' CHECK (comparison IN ('', 'low', 'high', 'other')),
    PRIMARY KEY (accession, row_number),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (manager_party_id) REFERENCES parties (id),
    FOREIGN KEY (security_id) REFERENCES securities (id)
) STRICT;

CREATE INDEX idx_institutional_positions_cusip_report_period_manager_party_id
    ON institutional_positions (cusip, report_period, manager_party_id);

CREATE INDEX idx_institutional_positions_manager_party_id_report_period_cusip
    ON institutional_positions (manager_party_id, report_period, cusip);

CREATE TABLE institutional_summaries (
    accession TEXT NOT NULL PRIMARY KEY,
    entry_count TEXT NOT NULL,
    total_value TEXT NOT NULL,
    included_manager_count TEXT NOT NULL,
    has_confidential_omissions INTEGER NOT NULL,
    missing_summary INTEGER NOT NULL CHECK (missing_summary IN (0, 1)),
    selected INTEGER NOT NULL DEFAULT 0 CHECK (selected IN (0, 1)),
    actual_count INTEGER NOT NULL,
    actual_value INTEGER NOT NULL,
    count_mismatch INTEGER NOT NULL CHECK (count_mismatch IN (0, 1)),
    value_mismatch INTEGER NOT NULL CHECK (value_mismatch IN (0, 1)),
    usd_multiplier INTEGER NOT NULL CHECK (usd_multiplier IN (1, 1000)),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    CONSTRAINT chk_institutional_summaries_has_confidential_omissions
        CHECK (has_confidential_omissions IN (0, 1))
) STRICT;

CREATE TABLE institutional_notices (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    manager_party_id TEXT NOT NULL,
    report_period TEXT NOT NULL,
    notice_kind TEXT NOT NULL,
    reporting_manager_name TEXT NOT NULL,
    reporting_manager_file TEXT NOT NULL,
    PRIMARY KEY (accession, row_number),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (manager_party_id) REFERENCES parties (id)
) STRICT;

CREATE TABLE beneficial_reports (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    issuer_party_id TEXT NOT NULL,
    owner_party_id TEXT NOT NULL,
    security_id TEXT NOT NULL,
    cusip TEXT NOT NULL,
    -- Empty when the Schedule cannot tie a class to this issuer and CUSIP.
    schedule_class TEXT NOT NULL,
    event_date TEXT NOT NULL,
    shares TEXT NOT NULL,
    percentage TEXT NOT NULL,
    sole_voting_power TEXT NOT NULL,
    shared_voting_power TEXT NOT NULL,
    sole_dispositive_power TEXT NOT NULL,
    shared_dispositive_power TEXT NOT NULL,
    reporting_person_type TEXT NOT NULL,
    filer_category TEXT NOT NULL,
    PRIMARY KEY (accession, row_number),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (issuer_party_id) REFERENCES parties (id),
    FOREIGN KEY (owner_party_id) REFERENCES parties (id),
    FOREIGN KEY (security_id) REFERENCES securities (id)
) STRICT;

CREATE INDEX idx_beneficial_reports_issuer_party_id_owner_party_id_event_date_accession
    ON beneficial_reports
    (issuer_party_id, owner_party_id, event_date, accession);

CREATE INDEX idx_beneficial_reports_cusip_event_date_accession
    ON beneficial_reports (cusip, event_date, accession);

CREATE TABLE beneficial_narratives (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    item_name TEXT NOT NULL,
    field_name TEXT NOT NULL,
    field_text TEXT NOT NULL,
    PRIMARY KEY (accession, row_number),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE
) STRICT;

CREATE TABLE insider_holdings (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    owner_ordinal INTEGER NOT NULL,
    issuer_party_id TEXT NOT NULL,
    owner_party_id TEXT NOT NULL,
    security_id TEXT NOT NULL,
    report_date TEXT NOT NULL,
    is_derivative INTEGER NOT NULL,
    amount TEXT NOT NULL,
    direct_or_indirect TEXT NOT NULL,
    nature_of_ownership TEXT NOT NULL,
    transaction_form_type TEXT NOT NULL,
    exercise_price TEXT NOT NULL,
    exercise_date TEXT NOT NULL,
    expiration_date TEXT NOT NULL,
    underlying_title TEXT NOT NULL,
    underlying_shares TEXT NOT NULL,
    footnote_refs TEXT NOT NULL,
    PRIMARY KEY (accession, row_number, owner_ordinal),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (issuer_party_id) REFERENCES parties (id),
    FOREIGN KEY (owner_party_id) REFERENCES parties (id),
    FOREIGN KEY (security_id) REFERENCES securities (id),
    CONSTRAINT chk_insider_holdings_is_derivative CHECK (is_derivative IN (0, 1))
) STRICT;

CREATE INDEX idx_insider_holdings_issuer_party_id_owner_party_id_report_date_accession
    ON insider_holdings
    (issuer_party_id, owner_party_id, report_date, accession);

CREATE TABLE insider_transactions (
    accession TEXT NOT NULL,
    row_number INTEGER NOT NULL,
    owner_ordinal INTEGER NOT NULL,
    issuer_party_id TEXT NOT NULL,
    owner_party_id TEXT NOT NULL,
    security_id TEXT NOT NULL,
    report_date TEXT NOT NULL,
    is_derivative INTEGER NOT NULL,
    transaction_date TEXT NOT NULL,
    execution_date TEXT NOT NULL,
    transaction_form_type TEXT NOT NULL,
    transaction_code TEXT NOT NULL,
    equity_swap_involved TEXT NOT NULL,
    acquired_disposed TEXT NOT NULL,
    amount TEXT NOT NULL,
    price TEXT NOT NULL,
    shares_after TEXT NOT NULL,
    direct_or_indirect TEXT NOT NULL,
    nature_of_ownership TEXT NOT NULL,
    exercise_price TEXT NOT NULL,
    exercise_date TEXT NOT NULL,
    expiration_date TEXT NOT NULL,
    underlying_title TEXT NOT NULL,
    underlying_shares TEXT NOT NULL,
    footnote_refs TEXT NOT NULL,
    PRIMARY KEY (accession, row_number, owner_ordinal),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE,
    FOREIGN KEY (issuer_party_id) REFERENCES parties (id),
    FOREIGN KEY (owner_party_id) REFERENCES parties (id),
    FOREIGN KEY (security_id) REFERENCES securities (id),
    CONSTRAINT chk_insider_transactions_is_derivative CHECK (is_derivative IN (0, 1))
) STRICT;

CREATE INDEX idx_insider_transactions_issuer_party_id_owner_party_id_transaction_date_accession
    ON insider_transactions
    (issuer_party_id, owner_party_id, transaction_date, accession);

CREATE TABLE footnotes (
    accession TEXT NOT NULL,
    footnote_id TEXT NOT NULL,
    footnote_text TEXT NOT NULL,
    PRIMARY KEY (accession, footnote_id),
    FOREIGN KEY (accession) REFERENCES filings (accession)
        ON DELETE CASCADE
) STRICT;

CREATE TABLE coverage_intervals (
    form_family TEXT NOT NULL,
    from_date TEXT NOT NULL,
    through_date TEXT NOT NULL,
    parser_version TEXT NOT NULL,
    expected_count INTEGER NOT NULL,
    processed_count INTEGER NOT NULL,
    failed_count INTEGER NOT NULL,
    unsupported_count INTEGER NOT NULL,
    coverage_status TEXT NOT NULL,
    started_at TEXT,
    completed_at TEXT,
    PRIMARY KEY (form_family, from_date, through_date, parser_version),
    CONSTRAINT chk_coverage_intervals_expected_count CHECK (expected_count >= 0),
    CONSTRAINT chk_coverage_intervals_processed_count CHECK (processed_count >= 0),
    CONSTRAINT chk_coverage_intervals_failed_count CHECK (failed_count >= 0),
    CONSTRAINT chk_coverage_intervals_unsupported_count CHECK (unsupported_count >= 0),
    CONSTRAINT chk_coverage_intervals_status CHECK (coverage_status IN ('pending', 'running', 'partial', 'complete'))
) STRICT;

CREATE TABLE portfolios (
    manager_party_id TEXT NOT NULL REFERENCES parties(id),
    report_period TEXT NOT NULL,
    accession TEXT NOT NULL REFERENCES filings(accession),
    baseline TEXT NOT NULL CHECK (baseline IN ('holdings', 'notice', 'missing')),
    reporting_cik TEXT NOT NULL,
    order_conflict INTEGER NOT NULL CHECK (order_conflict IN (0, 1)),
    quantities_complete INTEGER NOT NULL CHECK (quantities_complete IN (0, 1)),
    value_mismatch INTEGER NOT NULL CHECK (value_mismatch IN (0, 1)),
    rounding_candidate INTEGER NOT NULL CHECK (rounding_candidate IN (0, 1)),
    peer_candidate INTEGER NOT NULL CHECK (peer_candidate IN (0, 1)),
    can_estimate INTEGER NOT NULL CHECK (can_estimate IN (0, 1)),
    total_usd INTEGER NOT NULL,
    comparisons INTEGER NOT NULL DEFAULT 0,
    low_matches INTEGER NOT NULL DEFAULT 0,
    high_matches INTEGER NOT NULL DEFAULT 0,
    scale_direction TEXT NOT NULL DEFAULT '' CHECK (scale_direction IN ('', 'low', 'high')),
    usd_treatment TEXT NOT NULL DEFAULT 'withheld' CHECK (usd_treatment IN ('filed', 'estimated', 'withheld')),
    display_usd INTEGER,
    PRIMARY KEY (manager_party_id, report_period)
) STRICT;

CREATE VIEW effective_institutional_positions AS
SELECT p.*, CAST(p.reported_value AS INTEGER) * s.usd_multiplier AS conventional_usd,
       CASE b.usd_treatment
         WHEN 'filed' THEN CAST(p.reported_value AS INTEGER) * s.usd_multiplier
         WHEN 'estimated' THEN CAST(p.reported_value AS INTEGER) * s.usd_multiplier * 1000
       END AS display_usd
FROM institutional_positions p
JOIN institutional_summaries s USING (accession)
JOIN portfolios b ON b.manager_party_id = p.manager_party_id AND b.report_period = p.report_period
WHERE s.selected = 1 AND p.excluded = 0;

CREATE VIEW latest_beneficial_reports AS
WITH ranked AS (
    SELECT
        report.*,
        filing.form_type,
        filing.filing_date,
        ROW_NUMBER() OVER (
            PARTITION BY
                report.issuer_party_id,
                report.owner_party_id,
                report.security_id
            ORDER BY
                report.event_date DESC,
                filing.filing_date DESC,
                report.accession DESC
        ) AS rank_number
    FROM beneficial_reports report
    JOIN filings filing ON filing.accession = report.accession
    WHERE filing.status = 'processed'
)
SELECT *
FROM ranked
WHERE rank_number = 1;

CREATE VIEW reported_insider_holdings AS
SELECT
    holding.accession,
    holding.row_number,
    holding.owner_ordinal,
    holding.issuer_party_id,
    holding.owner_party_id,
    holding.security_id,
    holding.report_date AS as_of_date,
    holding.is_derivative,
    holding.amount,
    holding.direct_or_indirect,
    holding.nature_of_ownership
FROM insider_holdings holding
JOIN filings filing ON filing.accession = holding.accession
WHERE filing.status = 'processed'
UNION ALL
SELECT
    txn.accession,
    txn.row_number,
    txn.owner_ordinal,
    txn.issuer_party_id,
    txn.owner_party_id,
    txn.security_id,
    CASE
        WHEN txn.transaction_date != ''
        THEN txn.transaction_date
        ELSE txn.report_date
    END AS as_of_date,
    txn.is_derivative,
    txn.shares_after AS amount,
    txn.direct_or_indirect,
    txn.nature_of_ownership
FROM insider_transactions txn
JOIN filings filing ON filing.accession = txn.accession
WHERE filing.status = 'processed'
  AND txn.shares_after != '';

CREATE VIEW latest_insider_holdings AS
WITH ranked AS (
    SELECT
        reported.*,
        filing.filing_date,
        ROW_NUMBER() OVER (
            PARTITION BY
                reported.issuer_party_id,
                reported.owner_party_id,
                reported.security_id,
                reported.is_derivative,
                reported.direct_or_indirect,
                reported.nature_of_ownership
            ORDER BY
                reported.as_of_date DESC,
                filing.filing_date DESC,
                reported.accession DESC,
                reported.row_number DESC
        ) AS rank_number
    FROM reported_insider_holdings reported
    JOIN filings filing ON filing.accession = reported.accession
)
SELECT *
FROM ranked
WHERE rank_number = 1;
