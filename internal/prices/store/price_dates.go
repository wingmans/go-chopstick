package store

import (
	"context"
	"database/sql"

	"wingman.com/chopstick/internal/platform/sqlite"
)

// PriceDates describes actual stored observations for a provider symbol.
type PriceDates struct {
	First          string
	Latest         string
	RecentWeekdays int
}

// InspectPriceDates reads price dates and counts weekday observations in the
// inclusive ISO date range. The price primary key supports each symbol lookup.
func InspectPriceDates(ctx context.Context, path, provider, from, through string) (map[string]PriceDates, error) {
	dsn, err := sqlite.ReadOnlyDSN(path)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()

	if err := sqlite.CheckSchema(ctx, db, marketSchemaVersion); err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx, `
		SELECT s.symbol,
		       COALESCE((SELECT MIN(p.observation_date) FROM market_prices AS p
		                 WHERE p.provider = s.provider AND p.symbol = s.symbol), ''),
		       COALESCE((SELECT MAX(p.observation_date) FROM market_prices AS p
		                 WHERE p.provider = s.provider AND p.symbol = s.symbol), ''),
		       (SELECT COUNT(*) FROM market_prices AS p
		        WHERE p.provider = s.provider AND p.symbol = s.symbol
		          AND p.observation_date BETWEEN ? AND ?
		          AND strftime('%w', p.observation_date) BETWEEN '1' AND '5')
		FROM market_securities AS s
		WHERE s.provider = ?`, from, through, provider)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	result := make(map[string]PriceDates)

	for rows.Next() {
		var symbol string

		var dates PriceDates
		if err := rows.Scan(&symbol, &dates.First, &dates.Latest, &dates.RecentWeekdays); err != nil {
			return nil, err
		}

		result[symbol] = dates
	}

	return result, rows.Err()
}
