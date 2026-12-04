package store

import (
	"context"
	"database/sql"
	"slices"
	"strings"

	"wingman.com/chopstick/internal/ingest/prices/internal/store/dbgen"
)

// DailyPrice contains the closing prices stored for one trading date.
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

// SearchSecurities returns up to 20 symbol or company-name matches.
func (store *Store) SearchSecurities(ctx context.Context, provider, term string) ([]Security, error) {
	rows, err := store.queries.SearchSecurities(ctx, dbgen.SearchSecuritiesParams{
		Provider: provider, Term: strings.ToLower(strings.TrimSpace(term)),
	})
	if err != nil {
		return nil, err
	}

	results := make([]Security, 0, len(rows))
	for _, row := range rows {
		results = append(results, Security{Symbol: row.Symbol, Name: row.Name, CIK: row.Cik})
	}

	return results, nil
}

// DailyPrices returns the latest matching observations in chronological order.
// Bounds are inclusive ISO dates. Empty bounds and a zero limit are unbounded.
func (store *Store) DailyPrices(ctx context.Context, provider, symbol, from, through string, limit int) ([]DailyPrice, error) {
	if through == "" {
		through = "9999-12-31"
	}

	if limit == 0 {
		limit = -1
	}

	params := dbgen.ListDailyPricesParams{
		Provider: provider, Symbol: symbol, FromDate: from, ThroughDate: through, RowLimit: int64(limit),
	}
	if store.barDetails {
		return store.dailyBars(ctx, dbgen.ListDailyBarsParams(params))
	}

	rows, err := store.queries.ListDailyPrices(ctx, params)
	if err != nil {
		return nil, err
	}

	results := make([]DailyPrice, 0, len(rows))
	for _, row := range rows {
		results = append(results, DailyPrice{
			Date: row.ObservationDate, Currency: row.Currency, Close: row.Close,
			AdjustedClose: row.AdjustedClose, Open: pricePointer(row.Open),
		})
	}

	slices.Reverse(results)

	return results, nil
}

func (store *Store) dailyBars(ctx context.Context, params dbgen.ListDailyBarsParams) ([]DailyPrice, error) {
	rows, err := store.queries.ListDailyBars(ctx, params)
	if err != nil {
		return nil, err
	}

	results := make([]DailyPrice, 0, len(rows))
	for _, row := range rows {
		price := DailyPrice{
			Date: row.ObservationDate, Currency: row.Currency, Close: row.Close, AdjustedClose: row.AdjustedClose,
			Open: pricePointer(row.Open), High: pricePointer(row.High), Low: pricePointer(row.Low),
		}
		if row.Volume.Valid {
			price.Volume = &row.Volume.Int64
		}

		results = append(results, price)
	}

	slices.Reverse(results)

	return results, nil
}

// ChartActions returns the corporate actions in an inclusive date window.
func (store *Store) ChartActions(ctx context.Context, provider, symbol, from, through string) ([]DatedAction, error) {
	rows, err := store.queries.ListChartActions(ctx, dbgen.ListChartActionsParams{
		Provider: provider, Symbol: symbol, FromDate: from, ThroughDate: through,
	})
	if err != nil {
		return nil, err
	}

	actions := make([]DatedAction, 0, len(rows))
	for _, row := range rows {
		actions = append(actions, DatedAction{
			Date: row.ActionDate, Type: row.ActionType, Amount: row.Amount.Float64,
			Numerator: row.Numerator.Float64, Denominator: row.Denominator.Float64,
		})
	}

	return actions, nil
}

func pricePointer(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}

	return &value.Float64
}
