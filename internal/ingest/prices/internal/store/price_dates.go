package store

import (
	"context"
	"wingmans/chopstick/internal/ingest/prices/internal/store/dbgen"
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
	store, err := OpenReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = store.Close() }()

	rows, err := store.queries.ListPriceDateRanges(ctx, dbgen.ListPriceDateRangesParams{
		Provider: provider, FromDate: from, ThroughDate: through,
	})
	if err != nil {
		return nil, err
	}

	result := make(map[string]PriceDates, len(rows))
	for _, row := range rows {
		result[row.Symbol] = PriceDates{
			First: row.FirstDate, Latest: row.LatestDate, RecentWeekdays: int(row.RecentWeekdays),
		}
	}

	return result, nil
}
