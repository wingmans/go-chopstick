CREATE TABLE filing_views (
    cik TEXT NOT NULL,
    accession TEXT NOT NULL,
    form_type TEXT NOT NULL,
    filing_date TEXT NOT NULL,
    report_date TEXT NOT NULL,
    company TEXT NOT NULL,
    status TEXT NOT NULL,
    fact_count INTEGER NOT NULL,
    review_key TEXT NOT NULL DEFAULT '',
    is_review_dismissed INTEGER NOT NULL DEFAULT 0 CHECK (is_review_dismissed IN (0, 1)),
    schema_version INTEGER NOT NULL,
    payload BLOB NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (cik, accession),
    CONSTRAINT chk_filing_views_status CHECK (status IN ('complete', 'no_xbrl', 'unsupported', 'partial'))
) STRICT;

CREATE INDEX idx_filing_views_filing_date_accession
    ON filing_views (filing_date DESC, accession DESC);

CREATE INDEX idx_filing_views_cik_filing_date_accession
    ON filing_views (cik, filing_date, accession);

CREATE TABLE dividend_views (
    cik TEXT NOT NULL PRIMARY KEY,
    company TEXT NOT NULL,
    schema_version INTEGER NOT NULL,
    payload BLOB NOT NULL,
    updated_at TEXT NOT NULL
) STRICT;

CREATE TABLE dividend_events (
    cik TEXT NOT NULL,
    id TEXT NOT NULL,
    declaration_date TEXT,
    ex_dividend_date TEXT,
    record_date TEXT,
    payable_date TEXT,
    amount_per_share TEXT,
    currency TEXT,
    type TEXT NOT NULL,
    status TEXT NOT NULL,
    confidence TEXT NOT NULL,
    payload BLOB NOT NULL,
    PRIMARY KEY (cik, id),
    FOREIGN KEY (cik) REFERENCES dividend_views (cik) ON DELETE CASCADE
) STRICT;

CREATE INDEX idx_dividend_events_cik_payable_date_ex_dividend_date
    ON dividend_events (cik, payable_date, ex_dividend_date);

CREATE TABLE dividend_observations (
    cik TEXT NOT NULL,
    id TEXT NOT NULL,
    kind TEXT NOT NULL,
    period TEXT NOT NULL,
    context_id TEXT,
    context_start TEXT,
    context_end TEXT,
    accession TEXT NOT NULL,
    value TEXT NOT NULL,
    unit TEXT,
    form_type TEXT NOT NULL,
    filing_date TEXT NOT NULL,
    payload BLOB NOT NULL,
    PRIMARY KEY (cik, id),
    FOREIGN KEY (cik) REFERENCES dividend_views (cik) ON DELETE CASCADE
) STRICT;

CREATE INDEX idx_dividend_observations_cik_period_filing_date
    ON dividend_observations (cik, period, filing_date);
