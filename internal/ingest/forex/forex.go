// Package forex stores and checks daily ECB exchange-rate observations.
package forex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"wingman.com/chopstick/internal/ingest/forex/internal/ecb"
	"wingman.com/chopstick/internal/ingest/forex/internal/store"
	"wingman.com/chopstick/internal/platform/ctxlog"
)

// Pair identifies a currency and its denomination.
type Pair struct {
	Currency     string
	Denomination string
}

// Series describes the downloaded date range of a currency pair.
type Series struct {
	Currency     string
	Denomination string
	First        string
	Latest       string
	Observations int
}

// Observation is one published daily rate for a currency pair.
type Observation struct {
	Date  string
	Value float64
}

// Coverage describes the stored observations and possible publication gaps.
type Coverage struct {
	Latest   string
	Stored   int
	Missing  []string
	observed map[string]struct{}
}

// DefaultTargetDate estimates the latest published rate date in Frankfurt.
func DefaultTargetDate(now time.Time) time.Time {
	if location, err := time.LoadLocation("Europe/Berlin"); err == nil {
		now = now.In(location)
	} else {
		now = now.UTC()
	}

	if now.Hour() < 16 {
		now = now.AddDate(0, 0, -1)
	}

	for !publicationDay(now) {
		now = now.AddDate(0, 0, -1)
	}

	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// Inventory lists the downloaded ranges for the currency pairs in the database.
func Inventory(ctx context.Context, path string) ([]Series, error) {
	db, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.Inventory(ctx)
	if err != nil {
		return nil, err
	}

	series := make([]Series, len(rows))
	for index, row := range rows {
		series[index] = Series(row)
	}

	return series, nil
}

// ReadObservations reads a stored currency series without contacting ECB.
func ReadObservations(ctx context.Context, path, currency, denomination string) ([]Observation, error) {
	db, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	rows, err := db.ReadObservations(ctx, store.Pair{Currency: currency, Denomination: denomination})
	if err != nil {
		return nil, err
	}

	observations := make([]Observation, len(rows))
	for index, row := range rows {
		observations[index] = Observation(row)
	}

	return observations, nil
}

// Status reads the database without creating it or contacting ECB.
func Status(ctx context.Context, path string, config Config) (Coverage, error) {
	db, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		return Coverage{}, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	return status(ctx, db, config)
}

func status(ctx context.Context, db *store.Store, config Config) (Coverage, error) {
	from, fromErr := time.Parse(time.DateOnly, config.StartPeriod)

	through, throughErr := time.Parse(time.DateOnly, config.EndPeriod)
	if fromErr != nil || throughErr != nil || through.Before(from) {
		return Coverage{}, errors.New("forex status requires a valid start and end date")
	}

	stored, err := db.ReadCoverage(ctx, pairFor(config), config.StartPeriod, config.EndPeriod)
	if err != nil {
		return Coverage{}, fmt.Errorf("read forex coverage: %w", err)
	}

	result := Coverage{Latest: stored.Latest, Stored: len(stored.Dates), observed: stored.Dates}

	for date := from; !date.After(through); date = date.AddDate(0, 0, 1) {
		key := date.Format(time.DateOnly)
		if _, exists := stored.Dates[key]; !exists && publicationDay(date) {
			result.Missing = append(result.Missing, key)
		}
	}

	return result, nil
}

func pairFor(config Config) store.Pair {
	return store.Pair{Currency: config.Currency, Denomination: config.CurrencyDenom}
}

func saveObservations(ctx context.Context, db *store.Store, config Config, observations []ecb.Observation) error {
	stored := make([]store.Observation, len(observations))
	for index, observation := range observations {
		stored[index] = store.Observation(observation)
	}

	return db.Save(ctx, pairFor(config), stored)
}

// Sync restores cached observations before requesting dates still missing.
func Sync(ctx context.Context, client *http.Client, path, cacheRoot string, config Config) (Coverage, int, error) {
	db, err := store.OpenExisting(ctx, path)
	if err != nil {
		return Coverage{}, 0, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	directory, lock, err := lockCache(cacheRoot, config)
	if err != nil {
		return Coverage{}, 0, err
	}
	defer func() { _ = lock.Close() }()

	coverage, err := status(ctx, db, config)
	if err != nil || len(coverage.Missing) == 0 {
		return coverage, 0, err
	}

	stored, err := importCachedObservations(ctx, db, directory, config, coverage.observed)
	if err != nil {
		return coverage, 0, err
	}

	if stored != 0 {
		ctxlog.FromContext(ctx).DebugContext(ctx, "restored cached ECB rates", "observations", stored)

		coverage, err = status(ctx, db, config)
		if err != nil {
			return coverage, stored, err
		}
	}

	for _, gap := range missingRanges(coverage) {
		request := config
		request.StartPeriod, request.EndPeriod = gap.from, gap.through

		count, err := fetchAndStore(ctx, client, db, directory, request)
		if err != nil {
			return coverage, stored, err
		}

		stored += count
	}

	coverage, err = status(ctx, db, config)

	return coverage, stored, err
}

// Reprocess imports retained ECB responses without using the network.
func Reprocess(ctx context.Context, path, cacheRoot string, config Config) (int, error) {
	db, err := store.OpenExisting(ctx, path)
	if err != nil {
		return 0, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	directory, lock, err := lockCache(cacheRoot, config)
	if err != nil {
		return 0, err
	}
	defer func() { _ = lock.Close() }()

	return importCachedObservations(ctx, db, directory, config, nil)
}

func fetchAndStore(ctx context.Context, client *http.Client, db *store.Store, directory string, request Config) (int, error) {
	logger := ctxlog.FromContext(ctx)
	logger.DebugContext(ctx, "fetching ECB rates", "currency", request.Currency,
		"denomination", request.CurrencyDenom, "from", request.StartPeriod, "through", request.EndPeriod)

	providerRequest := request.ecbRequest()

	raw, err := ecb.FetchXML(ctx, client, providerRequest)
	if err != nil {
		return 0, err
	}

	var observations []ecb.Observation
	if raw != nil {
		observations, err = ecb.ParseObservations(bytes.NewReader(raw), providerRequest)
		if err != nil {
			return 0, err
		}
	}

	if len(observations) == 0 {
		logger.WarnContext(ctx, "ECB returned no rates for the requested dates", "from", request.StartPeriod,
			"through", request.EndPeriod)

		return 0, nil
	}

	if err := writeCache(directory, request, raw); err != nil {
		return 0, fmt.Errorf("retain ECB response in %s: %w", directory, err)
	}

	if err := saveObservations(ctx, db, request, observations); err != nil {
		return 0, fmt.Errorf("save ECB rates: %w", err)
	}

	return len(observations), nil
}

type dateRange struct {
	from    string
	through string
}

const maxRequestYears = 1

func missingRanges(coverage Coverage) []dateRange {
	var (
		ranges []dateRange
		limit  string
	)

	for _, date := range coverage.Missing {
		if len(ranges) == 0 || date >= limit || nextCoverageDate(ranges[len(ranges)-1].through, coverage.observed) != date {
			start, _ := time.Parse(time.DateOnly, date)
			limit = start.AddDate(maxRequestYears, 0, 0).Format(time.DateOnly)

			ranges = append(ranges, dateRange{from: date, through: date})
		} else {
			ranges[len(ranges)-1].through = date
		}
	}

	return ranges
}

func nextCoverageDate(previous string, observed map[string]struct{}) string {
	day, _ := time.Parse(time.DateOnly, previous)
	for day = day.AddDate(0, 0, 1); ; day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		if _, exists := observed[date]; exists || publicationDay(day) {
			return date
		}
	}
}

// PrintCoverage writes the freshness summary for a single currency pair.
func PrintCoverage(out io.Writer, config Config, coverage Coverage, verbose bool) {
	latest := coverage.Latest
	if latest == "" {
		latest = "none"
	}

	fmt.Fprintf(out, "ECB forex (%s/%s):\n  Checked %s through %s\n  Latest through target %s\n",
		config.Currency, config.CurrencyDenom, config.StartPeriod, config.EndPeriod, latest)
	fmt.Fprintf(out, "  Observations in checked window %d\n  Possible missing dates in window %d\n",
		coverage.Stored, len(coverage.Missing))

	if verbose {
		for _, date := range coverage.Missing {
			fmt.Fprintf(out, "    %s\n", date)
		}
	}
}
