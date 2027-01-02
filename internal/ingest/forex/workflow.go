package forex

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/forex/internal/store"
	"wingmans/chopstick/internal/platform/xerr"
)

// SeriesStatus combines the full downloaded history and a coverage window.
type SeriesStatus struct {
	Series

	Coverage Coverage
}

// StatusReport describes coverage for the selected stored currency pairs.
type StatusReport struct {
	From    string
	Through string
	Series  []SeriesStatus
}

// CheckPairs reads coverage for matching stored series.
func CheckPairs(ctx context.Context, path string, filter Config, now time.Time) (StatusReport, error) {
	config, err := coverageWindow(filter, now)
	if err != nil {
		return StatusReport{}, err
	}

	config, err = normalizeFilter(config)
	if err != nil {
		return StatusReport{}, err
	}

	db, err := store.OpenReadOnly(ctx, path)
	if err != nil {
		return StatusReport{}, databaseError(path, err)
	}
	defer func() { _ = db.Close() }()

	series, err := db.Inventory(ctx)
	if err != nil {
		return StatusReport{}, err
	}

	report := StatusReport{From: config.StartPeriod, Through: config.EndPeriod}

	for _, item := range series {
		pair := Pair{Currency: item.Currency, Denomination: item.Denomination}
		if !matchesPair(config, pair) {
			continue
		}

		selected := config
		selected.Currency, selected.CurrencyDenom = pair.Currency, pair.Denomination

		coverage, err := status(ctx, db, selected)
		if err != nil {
			return report, err
		}

		report.Series = append(report.Series, SeriesStatus{Series: Series(item), Coverage: coverage})
	}

	return report, nil
}

// SyncResult reports one completed synchronization and its stored history.
type SyncResult struct {
	Config   Config
	Coverage Coverage
	Stored   int
	History  *Series
}

// SyncPairs synchronizes matching stored series or starts an explicit pair.
// It reports each completed pair and returns the number selected.
func SyncPairs(ctx context.Context, client *http.Client, path, cacheRoot string, filter Config, now time.Time,
	report func(SyncResult),
) (int, error) {
	filter, err := normalizeFilter(filter)
	if err != nil {
		return 0, err
	}

	// Validate even when no pairs match. Each pair still needs its own start date.
	if _, err := coverageWindow(filter, now); err != nil {
		return 0, err
	}

	series, err := Inventory(ctx, path)
	if err != nil {
		return 0, err
	}

	available := make([]Pair, len(series))
	for i, item := range series {
		available[i] = Pair{Currency: item.Currency, Denomination: item.Denomination}
	}

	pairs := selectPairs(filter, available)

	var failures error

	for _, pair := range pairs {
		config := filter
		config.Currency, config.CurrencyDenom = pair.Currency, pair.Denomination

		if err := syncSelectedPair(ctx, client, path, cacheRoot, config, now, report); err != nil {
			if ctx.Err() != nil {
				return len(pairs), errors.Join(failures, ctx.Err())
			}

			failures = errors.Join(failures, fmt.Errorf("sync %s/%s: %w", pair.Currency, pair.Denomination, err))
		}
	}

	return len(pairs), failures
}

func syncSelectedPair(ctx context.Context, client *http.Client, path, cacheRoot string, filter Config, now time.Time,
	report func(SyncResult),
) error {
	config, err := syncWindow(ctx, path, filter, now)
	if err != nil {
		return err
	}

	if filter.Noop {
		if report != nil {
			report(SyncResult{Config: config})
		}

		return nil
	}

	coverage, stored, err := Sync(ctx, client, path, cacheRoot, config)
	if err != nil {
		return err
	}

	result := SyncResult{Config: config, Coverage: coverage, Stored: stored}
	series, err := Inventory(ctx, path)

	for _, item := range series {
		if item.Currency == config.Currency && item.Denomination == config.CurrencyDenom {
			result.History = &item

			break
		}
	}

	if report != nil {
		report(result)
	}

	return err
}

// ReprocessPairs imports retained data for the selected currency pairs.
// It reports each completed pair and returns the number selected.
func ReprocessPairs(ctx context.Context, path, cacheRoot string, filter Config, report func(Pair, int)) (int, error) {
	filter, err := normalizeFilter(filter)
	if err != nil {
		return 0, err
	}

	filter.StartPeriod = strings.TrimSpace(filter.StartPeriod)

	filter.EndPeriod = strings.TrimSpace(filter.EndPeriod)
	if err := filter.ValidateRange(); err != nil {
		return 0, xerr.Wrap(xerr.InvalidInput, "INVALID_FOREX_RANGE", err.Error(), err)
	}

	available, err := RetainedPairs(cacheRoot)
	if err != nil {
		return 0, err
	}

	pairs := selectPairs(filter, available)

	var failures error

	for _, pair := range pairs {
		config := filter
		config.Currency, config.CurrencyDenom = pair.Currency, pair.Denomination

		if filter.Noop {
			if report != nil {
				report(pair, 0)
			}

			continue
		}

		stored, err := Reprocess(ctx, path, cacheRoot, config)
		if err != nil {
			if ctx.Err() != nil {
				return len(pairs), errors.Join(failures, ctx.Err())
			}

			failures = errors.Join(failures, fmt.Errorf("reprocess %s/%s: %w", pair.Currency, pair.Denomination, err))

			continue
		}

		if report != nil {
			report(pair, stored)
		}
	}

	return len(pairs), failures
}

func selectPairs(filter Config, available []Pair) []Pair {
	var selected []Pair

	for _, pair := range available {
		if matchesPair(filter, pair) {
			selected = append(selected, pair)
		}
	}

	if len(selected) == 0 && filter.Currency != "" {
		denomination := filter.CurrencyDenom
		if denomination == "" {
			denomination = "EUR"
		}

		selected = append(selected, Pair{Currency: filter.Currency, Denomination: denomination})
	}

	return selected
}

func matchesPair(filter Config, pair Pair) bool {
	return (filter.Currency == "" || pair.Currency == filter.Currency) &&
		(filter.CurrencyDenom == "" || pair.Denomination == filter.CurrencyDenom)
}

func normalizeFilter(config Config) (Config, error) {
	config.Currency = strings.ToUpper(strings.TrimSpace(config.Currency))
	config.CurrencyDenom = strings.ToUpper(strings.TrimSpace(config.CurrencyDenom))

	if (config.Currency != "" && !IsCurrencyCode(config.Currency)) ||
		(config.CurrencyDenom != "" && !IsCurrencyCode(config.CurrencyDenom)) {
		return Config{}, xerr.New(xerr.InvalidInput, "INVALID_CURRENCY", "currency codes must have three letters")
	}

	return config, nil
}

func syncWindow(ctx context.Context, path string, filter Config, now time.Time) (Config, error) {
	config, err := coverageWindow(filter, now)
	if err != nil || filter.StartPeriod != "" {
		return config, err
	}

	coverage, err := Status(ctx, path, config)
	if err != nil {
		return Config{}, err
	}

	if coverage.Latest != "" {
		config.StartPeriod = coverage.Latest
	}

	return config, nil
}

func coverageWindow(config Config, now time.Time) (Config, error) {
	through, err := calendarBound("to", config.EndPeriod, DefaultTargetDate(now))
	if err != nil {
		return Config{}, err
	}

	from, err := calendarBound("from", config.StartPeriod, through.AddDate(0, -1, 0))
	if err != nil {
		return Config{}, err
	}

	if from.After(through) {
		return Config{}, xerr.New(xerr.InvalidInput, "INVALID_FOREX_RANGE", "--from must be on or before --to")
	}

	config.StartPeriod, config.EndPeriod = from.Format(time.DateOnly), through.Format(time.DateOnly)

	return config, nil
}

func calendarBound(name, value string, fallback time.Time) (time.Time, error) {
	if value == "" {
		return fallback, nil
	}

	date, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid %s date %q: %w", name, value, err)
	}

	return date, nil
}
