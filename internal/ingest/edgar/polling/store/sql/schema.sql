CREATE TABLE processed_accessions (
    accession_number TEXT NOT NULL PRIMARY KEY,
    cik TEXT NOT NULL,
    company_name TEXT NOT NULL,
    form_type TEXT NOT NULL,
    filing_date TEXT NOT NULL,
    filing_path TEXT NOT NULL,
    filing_url TEXT NOT NULL,
    source_feed TEXT NOT NULL,
    processed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
) STRICT;

CREATE INDEX idx_processed_accessions_filing_date_accession_number
    ON processed_accessions (filing_date DESC, accession_number DESC);

CREATE TABLE dead_letters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    received_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    feed_url TEXT NOT NULL,
    title TEXT NOT NULL,
    link TEXT NOT NULL,
    raw_entry TEXT NOT NULL,
    reason TEXT NOT NULL
) STRICT;

CREATE TABLE outbox_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT NOT NULL CONSTRAINT uq_outbox_messages_event_id UNIQUE,
    subject TEXT NOT NULL,
    payload BLOB NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    published_at TEXT,
    attempt_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    CONSTRAINT chk_outbox_messages_attempt_count CHECK (attempt_count >= 0)
) STRICT;

CREATE TABLE work_failures (
    stage TEXT NOT NULL,
    accession_number TEXT NOT NULL,
    subject TEXT NOT NULL,
    payload BLOB NOT NULL,
    attempt_count INTEGER NOT NULL DEFAULT 0,
    first_failed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_failed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_error TEXT NOT NULL,
    resolved_at TEXT,
    PRIMARY KEY (stage, accession_number),
    CONSTRAINT chk_work_failures_attempt_count CHECK (attempt_count >= 0)
) STRICT;
