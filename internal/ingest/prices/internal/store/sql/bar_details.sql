CREATE TABLE IF NOT EXISTS bar_details (
    provider TEXT NOT NULL,
    symbol TEXT NOT NULL,
    observation_date TEXT NOT NULL,
    high REAL,
    low REAL,
    volume INTEGER,
    PRIMARY KEY (provider, symbol, observation_date),
    FOREIGN KEY (provider, symbol, observation_date)
        REFERENCES prices (provider, symbol, observation_date)
        ON DELETE CASCADE
) STRICT;

-- A revised open or close invalidates details from an older observation.
CREATE TRIGGER IF NOT EXISTS invalidate_bar_details
AFTER UPDATE OF open, close ON prices
WHEN OLD.open IS NOT NEW.open OR OLD.close IS NOT NEW.close
BEGIN
    DELETE FROM bar_details
    WHERE provider = OLD.provider AND symbol = OLD.symbol
      AND observation_date = OLD.observation_date;
END;
