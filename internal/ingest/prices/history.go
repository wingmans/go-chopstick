package prices

import (
	"context"
	"wingmans/chopstick/internal/ingest/prices/internal/store"
)

// Security identifies a provider symbol. Price-only benchmarks have no issuer CIK.
type Security struct {
	CIK    string
	Symbol string
	Name   string
}

// DailyPrice contains the prices stored for one trading date.
type DailyPrice struct {
	Date          string
	Currency      string
	Close         float64
	AdjustedClose float64
	Open          *float64
	High          *float64
	Low           *float64
	Volume        *int64
}

// DatedAction is a stored dividend or split on an ISO trading date.
type DatedAction struct {
	Date        string
	Type        string
	Amount      float64
	Numerator   float64
	Denominator float64
}

// HistoryReader reads one provider's security catalog and stored prices.
type HistoryReader struct {
	store    *store.Store
	provider string
}

type StockSplit = store.StockSplit

// StockSplits returns issuer-linked actions after the previous close through
// the current close, including the number of symbols for each issuer.
func (reader *HistoryReader) StockSplits(ctx context.Context, previous, period string) ([]StockSplit, error) {
	return reader.store.StockSplits(ctx, reader.provider, previous, period)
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
	rows, err := reader.store.SearchSecurities(ctx, reader.provider, term)
	if err != nil {
		return nil, err
	}

	securities := make([]Security, len(rows))
	for index, row := range rows {
		securities[index] = Security(row)
	}

	return securities, nil
}

// DailyPrices returns matching daily observations in chronological order.
// Bounds are inclusive ISO dates. Empty bounds and a zero limit are unbounded.
func (reader *HistoryReader) DailyPrices(ctx context.Context, symbol, from, through string, limit int) ([]DailyPrice, error) {
	rows, err := reader.store.DailyPrices(ctx, reader.provider, symbol, from, through, limit)
	if err != nil {
		return nil, err
	}

	history := make([]DailyPrice, len(rows))
	for index, row := range rows {
		history[index] = DailyPrice(row)
	}

	return history, nil
}

// ChartActions returns the stored dividends and splits in the date window.
func (reader *HistoryReader) ChartActions(ctx context.Context, symbol, from, through string) ([]DatedAction, error) {
	rows, err := reader.store.ChartActions(ctx, reader.provider, symbol, from, through)
	if err != nil {
		return nil, err
	}

	actions := make([]DatedAction, len(rows))
	for index, row := range rows {
		actions[index] = DatedAction(row)
	}

	return actions, nil
}
