CREATE TABLE forex_rates (
    currency TEXT NOT NULL,
    denomination TEXT NOT NULL,
    observation_date TEXT NOT NULL,
    rate REAL NOT NULL CHECK (rate > 0),
    PRIMARY KEY (currency, denomination, observation_date)
);
