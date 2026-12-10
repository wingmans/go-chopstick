CREATE TABLE entities (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    lei TEXT NOT NULL,
    source TEXT NOT NULL
) STRICT;

CREATE TABLE securities (
    id TEXT PRIMARY KEY,
    isin TEXT NOT NULL UNIQUE,
    cusip TEXT NOT NULL,
    figi TEXT NOT NULL,
    kind TEXT NOT NULL,
    share_class TEXT NOT NULL,
    first_seen TEXT NOT NULL,
    source TEXT NOT NULL,
    underlying_id TEXT REFERENCES securities(id) DEFERRABLE INITIALLY DEFERRED,
    underlying_units INTEGER NOT NULL,
    depositary_units INTEGER NOT NULL,
    underlying_source TEXT NOT NULL
) STRICT;

CREATE TABLE listings (
    id TEXT PRIMARY KEY,
    security_id TEXT NOT NULL REFERENCES securities(id),
    ticker TEXT NOT NULL,
    mic TEXT NOT NULL,
    figi TEXT NOT NULL,
    valid_from TEXT NOT NULL,
    valid_to TEXT NOT NULL,
    source TEXT NOT NULL,
    end_source TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX listings_by_identity ON listings(mic, ticker, valid_from);
CREATE INDEX listings_by_security ON listings(security_id, valid_from);

CREATE TABLE associations (
    id TEXT PRIMARY KEY,
    security_id TEXT NOT NULL REFERENCES securities(id),
    entity_id TEXT NOT NULL REFERENCES entities(id),
    cik TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT NOT NULL,
    valid_from TEXT NOT NULL,
    valid_to TEXT NOT NULL,
    verified_on TEXT NOT NULL,
    source TEXT NOT NULL,
    end_source TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX associations_by_security ON associations(security_id, valid_from);
CREATE INDEX associations_by_cik ON associations(cik, valid_from);

CREATE TABLE receipts (
    batch_id TEXT PRIMARY KEY
) STRICT;

CREATE TABLE attempts (
    batch_id TEXT PRIMARY KEY,
    started_at TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT '',
    attempts INTEGER NOT NULL,
    processed INTEGER NOT NULL DEFAULT 0,
    total INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE TABLE codes (
    code TEXT PRIMARY KEY
        CHECK (length(CAST(code AS BLOB)) = 4 AND code GLOB '[0-9][0-9][0-9][0-9]'),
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

CREATE INDEX filers_by_date ON filers(observed_on);
CREATE INDEX filers_by_name ON filers(search_name, observed_on, cik);
CREATE INDEX filers_by_sic ON filers(sic_code, observed_on, cik);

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
    PRIMARY KEY (source, observed_on)
) STRICT;
