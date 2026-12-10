CREATE TABLE securities (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    cik TEXT NOT NULL,
    name TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (provider, symbol)
) STRICT;

CREATE TABLE prices (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    observation_date TEXT NOT NULL,
    currency TEXT NOT NULL,
    open REAL,
    high REAL,
    low REAL,
    close REAL NOT NULL,
    adjusted_close REAL NOT NULL,
    volume INTEGER,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (provider, symbol, observation_date),
    FOREIGN KEY (provider, symbol)
        REFERENCES securities (provider, symbol),
    -- SQLite treats 1e999 as positive infinity.
    CONSTRAINT chk_prices_open CHECK (open > 0 AND open < 1e999),
    CONSTRAINT chk_prices_close CHECK (close > 0 AND close < 1e999),
    CONSTRAINT chk_prices_adjusted_close CHECK (adjusted_close > 0 AND adjusted_close < 1e999),
    CONSTRAINT chk_prices_high CHECK (high >= max(coalesce(open, close), close) AND high < 1e999),
    CONSTRAINT chk_prices_low CHECK (low > 0 AND low <= min(coalesce(open, close), close)),
    CONSTRAINT chk_prices_volume CHECK (volume >= 0)
) STRICT;

CREATE INDEX idx_prices_provider_observation_date_symbol
    ON prices (provider, observation_date, symbol);

CREATE TABLE corporate_actions (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    source_id TEXT NOT NULL,
    action_date TEXT NOT NULL,
    action_type TEXT NOT NULL,
    amount REAL,
    numerator REAL,
    denominator REAL,
    reconciled_at TEXT,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (provider, symbol, source_id),
    FOREIGN KEY (provider, symbol)
        REFERENCES securities (provider, symbol),
    CONSTRAINT chk_corporate_actions_values CHECK (
        (action_type = 'dividend' AND amount IS NOT NULL AND amount > 0 AND amount < 1e999
            AND numerator IS NULL AND denominator IS NULL)
        OR (action_type = 'split' AND amount IS NULL
            AND numerator IS NOT NULL AND numerator > 0 AND numerator < 1e999
            AND denominator IS NOT NULL AND denominator > 0 AND denominator < 1e999)
    )
) STRICT;

CREATE INDEX idx_corporate_actions_provider_symbol_action_date
    ON corporate_actions
    (provider, symbol, action_date);

CREATE TABLE sync_states (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    is_bootstrap_complete INTEGER NOT NULL DEFAULT 0,
    covered_from TEXT,
    covered_through TEXT,
    observed_from TEXT,
    observed_through TEXT,
    is_reconciliation_required INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TEXT,
    failure_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    lease_expires_at TEXT,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (provider, symbol),
    FOREIGN KEY (provider, symbol)
        REFERENCES securities (provider, symbol),
    CONSTRAINT chk_sync_states_is_bootstrap_complete CHECK (is_bootstrap_complete IN (0, 1)),
    CONSTRAINT chk_sync_states_is_reconciliation_required CHECK (is_reconciliation_required IN (0, 1)),
    CONSTRAINT chk_sync_states_failure_count CHECK (failure_count >= 0)
) STRICT;

CREATE TABLE repairs (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    from_date TEXT NOT NULL,
    through_date TEXT NOT NULL,
    completed_at TEXT,
    created_at TEXT NOT NULL,
    PRIMARY KEY (provider, symbol, from_date, through_date),
    FOREIGN KEY (provider, symbol)
        REFERENCES securities (provider, symbol),
    CONSTRAINT chk_repairs_date_range CHECK (from_date <= through_date)
) STRICT;
