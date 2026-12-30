CREATE TABLE entities (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    lei TEXT NOT NULL,
    source TEXT NOT NULL
) STRICT;

CREATE TABLE securities (
    id TEXT NOT NULL PRIMARY KEY,
    isin TEXT CONSTRAINT uq_securities_isin UNIQUE,
    cusip TEXT NOT NULL,
    figi TEXT NOT NULL,
    kind TEXT NOT NULL,
    share_class TEXT NOT NULL,
    summary TEXT,
    first_seen_on TEXT NOT NULL,
    source TEXT NOT NULL,
    underlying_security_id TEXT REFERENCES securities(id) DEFERRABLE INITIALLY DEFERRED,
    underlying_units INTEGER NOT NULL,
    depositary_units INTEGER NOT NULL,
    underlying_source TEXT NOT NULL
) STRICT;

CREATE TABLE listings (
    id TEXT NOT NULL PRIMARY KEY,
    security_id TEXT NOT NULL REFERENCES securities(id),
    ticker TEXT NOT NULL,
    mic TEXT NOT NULL,
    figi TEXT NOT NULL,
    valid_from TEXT NOT NULL,
    valid_to TEXT NOT NULL,
    source TEXT NOT NULL,
    end_source TEXT NOT NULL DEFAULT '',
    -- Normalize calendar dates so overflowed days fail the round-trip check.
    CONSTRAINT chk_listings_valid_period CHECK (
        valid_from >= '0001-01-01' AND date(valid_from, '+0 days') IS valid_from
        AND (valid_to = '' OR (valid_from < valid_to AND date(valid_to, '+0 days') IS valid_to))
    )
) STRICT;

CREATE INDEX idx_listings_mic_ticker_valid_from ON listings(mic, ticker, valid_from);
CREATE INDEX idx_listings_security_id_valid_from ON listings(security_id, valid_from);

CREATE TABLE associations (
    id TEXT NOT NULL PRIMARY KEY,
    security_id TEXT NOT NULL REFERENCES securities(id),
    entity_id TEXT NOT NULL REFERENCES entities(id),
    cik TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT NOT NULL,
    valid_from TEXT NOT NULL,
    valid_to TEXT NOT NULL,
    verified_on TEXT NOT NULL,
    source TEXT NOT NULL,
    end_source TEXT NOT NULL DEFAULT '',
    CONSTRAINT chk_associations_valid_period CHECK (
        valid_from >= '0001-01-01' AND date(valid_from, '+0 days') IS valid_from
        AND (valid_to = '' OR (valid_from < valid_to AND date(valid_to, '+0 days') IS valid_to))
    ),
    CONSTRAINT chk_associations_status CHECK (status IN ('confirmed', 'candidate'))
) STRICT;

CREATE INDEX idx_associations_security_id_valid_from ON associations(security_id, valid_from);
CREATE INDEX idx_associations_cik_valid_from ON associations(cik, valid_from);

CREATE TABLE receipts (
    batch_id TEXT NOT NULL PRIMARY KEY
) STRICT;

CREATE TABLE attempts (
    batch_id TEXT NOT NULL PRIMARY KEY,
    started_at TEXT NOT NULL,
    finished_at TEXT,
    attempt_count INTEGER NOT NULL,
    processed_count INTEGER NOT NULL DEFAULT 0,
    total_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    CONSTRAINT chk_attempts_attempt_count CHECK (attempt_count >= 0),
    CONSTRAINT chk_attempts_processed_count CHECK (processed_count >= 0),
    CONSTRAINT chk_attempts_total_count CHECK (total_count >= 0)
) STRICT;

CREATE TABLE codes (
    code TEXT NOT NULL PRIMARY KEY
        CONSTRAINT chk_codes_code CHECK (length(CAST(code AS BLOB)) = 4 AND code GLOB '[0-9][0-9][0-9][0-9]'),
    label TEXT NOT NULL
) STRICT;

CREATE TABLE filers (
    cik TEXT NOT NULL,
    observed_on TEXT NOT NULL,
    name TEXT NOT NULL,
    search_name TEXT NOT NULL,
    entity_type TEXT,
    sic_code TEXT,
    sic_label TEXT,
    phone TEXT,
    website TEXT,
    ir_website TEXT,
    fiscal_year_end TEXT CONSTRAINT chk_filers_fiscal_year_end
        CHECK (fiscal_year_end IS NULL OR strftime('%m-%d', '2000-' || fiscal_year_end, '+0 days') IS fiscal_year_end),
    business_street1 TEXT,
    business_street2 TEXT,
    business_city TEXT,
    business_region_code TEXT,
    business_region TEXT,
    business_postal_code TEXT,
    business_country TEXT,
    mailing_street1 TEXT,
    mailing_street2 TEXT,
    mailing_city TEXT,
    mailing_region_code TEXT,
    mailing_region TEXT,
    mailing_postal_code TEXT,
    mailing_country TEXT,
    PRIMARY KEY (cik, observed_on)
) STRICT;

CREATE INDEX idx_filers_observed_on ON filers(observed_on);
CREATE INDEX idx_filers_search_name_observed_on_cik ON filers(search_name, observed_on, cik);
CREATE INDEX idx_filers_sic_code_observed_on_cik ON filers(sic_code, observed_on, cik);

CREATE TABLE filing_profiles (
    cik TEXT NOT NULL,
    filed_on TEXT NOT NULL,
    accession TEXT NOT NULL,
    website TEXT,
    ir_website TEXT,
    fiscal_year_end TEXT CONSTRAINT chk_filing_profiles_fiscal_year_end
        CHECK (fiscal_year_end IS NULL OR strftime('%m-%d', '2000-' || fiscal_year_end, '+0 days') IS fiscal_year_end),
    PRIMARY KEY (cik, filed_on, accession)
) STRICT;

CREATE TABLE names (
    cik TEXT NOT NULL,
    observed_on TEXT NOT NULL,
    name TEXT NOT NULL,
    valid_from TEXT NOT NULL DEFAULT '',
    valid_to TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (cik, observed_on, name, valid_from, valid_to),
    FOREIGN KEY (cik, observed_on) REFERENCES filers(cik, observed_on) ON DELETE CASCADE
) STRICT;

CREATE TABLE imports (
    source TEXT NOT NULL,
    observed_on TEXT NOT NULL,
    source_url TEXT NOT NULL,
    synced_at TEXT,
    imported_at TEXT,
    last_error TEXT,
    row_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (source, observed_on),
    CONSTRAINT chk_imports_row_count CHECK (row_count >= 0)
) STRICT;

CREATE TABLE indexes (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    provider TEXT NOT NULL
) STRICT;

CREATE TABLE index_snapshots (
    id INTEGER PRIMARY KEY,
    index_id TEXT NOT NULL REFERENCES indexes(id),
    observed_on TEXT NOT NULL,
    source_url TEXT NOT NULL,
    CONSTRAINT uq_index_snapshots_index_id_observed_on UNIQUE (index_id, observed_on),
    CONSTRAINT chk_index_snapshots_observed_on CHECK (
        observed_on >= '0001-01-01' AND date(observed_on, '+0 days') IS observed_on
    )
) STRICT;

CREATE TABLE index_members (
    snapshot_id INTEGER NOT NULL REFERENCES index_snapshots(id),
    ticker TEXT NOT NULL,
    cik TEXT NOT NULL,
    name TEXT NOT NULL,
    mic TEXT,
    isin TEXT,
    PRIMARY KEY (snapshot_id, ticker)
) STRICT;

CREATE TABLE event_sources (
    id INTEGER PRIMARY KEY,
    source TEXT NOT NULL,
    source_key TEXT NOT NULL,
    cik TEXT NOT NULL,
    company TEXT NOT NULL,
    form_type TEXT NOT NULL,
    source_url TEXT NOT NULL,
    raw_path TEXT NOT NULL,
    sha256 TEXT NOT NULL,
    filing_date TEXT NOT NULL,
    disclosed_on TEXT NOT NULL,
    disclosure_precision TEXT NOT NULL,
    CONSTRAINT uq_event_sources_source_source_key UNIQUE (source, source_key)
) STRICT;

CREATE TABLE event_extractions (
    id INTEGER PRIMARY KEY,
    source_id INTEGER NOT NULL REFERENCES event_sources(id),
    parser_version TEXT NOT NULL,
    processed_at TEXT NOT NULL,
    superseded_at TEXT,
    correction_reason TEXT,
    outcome TEXT NOT NULL,
    diagnostic TEXT,
    CONSTRAINT chk_event_extractions_outcome CHECK (outcome IN ('processed', 'empty', 'review', 'failed'))
) STRICT;

CREATE INDEX idx_event_extractions_source_id_id ON event_extractions(source_id, id DESC);
CREATE UNIQUE INDEX uq_event_extractions_source_id ON event_extractions(source_id)
    WHERE outcome != 'failed' AND superseded_at IS NULL;

CREATE TABLE events (
    id TEXT NOT NULL PRIMARY KEY,
    kind TEXT NOT NULL,
    reconciliation_key TEXT NOT NULL,
    CONSTRAINT uq_events_kind_reconciliation_key UNIQUE (kind, reconciliation_key)
) STRICT;

CREATE TABLE event_observations (
    id INTEGER PRIMARY KEY,
    extraction_id INTEGER NOT NULL REFERENCES event_extractions(id),
    event_id TEXT NOT NULL REFERENCES events(id),
    related_event_id TEXT REFERENCES events(id),
    milestone TEXT NOT NULL,
    status TEXT NOT NULL,
    local_date TEXT NOT NULL,
    local_time TEXT NOT NULL,
    time_zone TEXT NOT NULL,
    exchange TEXT NOT NULL,
    document_sequence TEXT NOT NULL,
    document_name TEXT NOT NULL,
    evidence TEXT NOT NULL,
    terms TEXT NOT NULL,
    is_revision INTEGER NOT NULL,
    is_context_required INTEGER NOT NULL,
    CONSTRAINT chk_event_observations_status CHECK (status IN ('scheduled', 'occurred', 'postponed', 'cancelled', 'review')),
    CONSTRAINT chk_event_observations_terms CHECK (json_valid(terms) AND json_type(terms) = 'object'),
    CONSTRAINT chk_event_observations_is_revision CHECK (is_revision IN (0, 1)),
    CONSTRAINT chk_event_observations_is_context_required CHECK (is_context_required IN (0, 1))
) STRICT;

CREATE INDEX idx_event_observations_event_id ON event_observations(event_id);
CREATE INDEX idx_event_observations_extraction_id ON event_observations(extraction_id);

CREATE TABLE event_participants (
    id INTEGER PRIMARY KEY,
    observation_id INTEGER NOT NULL REFERENCES event_observations(id),
    role TEXT NOT NULL,
    name TEXT NOT NULL,
    search_name TEXT NOT NULL,
    cik TEXT NOT NULL,
    entity_id TEXT REFERENCES entities(id),
    security_id TEXT REFERENCES securities(id),
    listing_id TEXT REFERENCES listings(id)
) STRICT;

CREATE INDEX idx_event_participants_observation_id ON event_participants(observation_id);
