CREATE TABLE rates (
    currency TEXT NOT NULL,
    denomination TEXT NOT NULL,
    observation_date TEXT NOT NULL,
    rate REAL NOT NULL CONSTRAINT chk_rates_rate CHECK (rate > 0 AND rate < 1e999),
    PRIMARY KEY (currency, denomination, observation_date)
) STRICT;
