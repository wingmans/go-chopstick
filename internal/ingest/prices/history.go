package prices

import (
	"context"

	"wingman.com/chopstick/internal/ingest/prices/internal/store"
)

type (
	Security    = store.Security
	DailyPrice  = store.DailyPrice
	DatedAction = store.DatedAction
)

// HistoryReader reads one provider's security catalog and stored prices.
type HistoryReader struct {
	store    *store.Store
	provider string
}

// OpenHistory opens the provisioned market database read-only.
func OpenHistory(ctx context.Context, database, provider string) (*HistoryReader, error) {
	db, err := store.OpenReadOnly(ctx, database)
	if err != nil {
		return nil, err
	}

	return &HistoryReader{store: db, provider: provider}, nil
}

func (reader *HistoryReader) Close() error {
	return reader.store.Close()
}

func (reader *HistoryReader) Search(ctx context.Context, term string) ([]Security, error) {
	return reader.store.SearchSecurities(ctx, reader.provider, term)
}

// DailyPrices returns matching daily observations in chronological order.
// Bounds are inclusive ISO dates. Empty bounds and a zero limit are unbounded.
func (reader *HistoryReader) DailyPrices(ctx context.Context, symbol, from, through string, limit int) ([]DailyPrice, error) {
	return reader.store.DailyPrices(ctx, reader.provider, symbol, from, through, limit)
}

// ChartActions returns the stored dividends and splits in the date window.
func (reader *HistoryReader) ChartActions(ctx context.Context, symbol, from, through string) ([]DatedAction, error) {
	return reader.store.ChartActions(ctx, reader.provider, symbol, from, through)
}
