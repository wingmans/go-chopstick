package prices

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"wingmans/chopstick/internal/platform/ctxlog"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
	sourceyahoo "wingmans/chopstick/internal/ingest/prices/internal/yahoo"
)

const (
	defaultLeaseDuration = 15 * time.Minute

	// Seven calendar days covers weekends, market holidays, weather closures,
	// and the four-session September 2001 exchange closure. A larger hole in
	// an otherwise active series is safer to retry than to mark as covered.
	maxPriceGap = 7 * 24 * time.Hour
)

// fetchResult is one normalized provider response.
type fetchResult struct {
	Prices  []pricestore.Price
	Actions []pricestore.CorporateAction
}

// priceFetcher retrieves one provider work range.
type priceFetcher interface {
	Fetch(
		ctx context.Context,
		ticker string,
		from time.Time,
		through time.Time,
	) (fetchResult, error)
}

// batchStore stages normalized observations and can recover a lost database.
type batchStore interface {
	Write(
		ctx context.Context,
		item pricestore.WorkItem,
		prices []pricestore.Price,
		actions []pricestore.CorporateAction,
	) (string, error)
	Read(
		ctx context.Context,
		item pricestore.WorkItem,
		path string,
	) ([]pricestore.Price, []pricestore.CorporateAction, error)
	Recover(
		ctx context.Context,
		item pricestore.WorkItem,
	) (batchRecovery, error)
}

// syncConfig describes one desired synchronization boundary.
type syncConfig struct {
	Provider      string
	Securities    []pricestore.Security
	BootstrapFrom time.Time
	Through       time.Time
	MaxItems      int
	MaxDuration   time.Duration
	LeaseDuration time.Duration
}

// syncSummary reports the work performed by one bounded run.
type syncSummary struct {
	Pending       int
	Attempted     int
	Completed     int
	Failed        int
	AwaitingClose int
	Recovered     int
	Prices        int
	Actions       int
	Deferred      int
	NextEligible  time.Time
}

// syncRunner coordinates provider fetches, CSV batches, and durable work state.
type syncRunner struct {
	Store       *pricestore.Store
	Fetcher     priceFetcher
	Batches     batchStore
	Now         func() time.Time
	BeforeFetch func(context.Context) error
}

// RunBatch performs one bounded pass over the currently pending work.
func (runner syncRunner) RunBatch(
	ctx context.Context,
	cfg syncConfig,
) (syncSummary, error) {
	if err := runner.validate(cfg); err != nil {
		return syncSummary{}, err
	}

	return runner.runBatch(ctx, cfg, time.Time{})
}

// Sync runs bounded passes for work eligible at the start of the run.
func (runner syncRunner) Sync(ctx context.Context, cfg syncConfig) (syncSummary, error) {
	if err := runner.validate(cfg); err != nil {
		return syncSummary{}, err
	}

	var total syncSummary

	retryCutoff := runner.now()

	for {
		summary, err := runner.runBatch(ctx, cfg, retryCutoff)
		addSummary(&total, summary)

		if err != nil {
			return total, err
		}

		items, err := pendingWork(
			ctx, runner.Store,
			cfg.Provider,
			cfg.Securities,
			cfg.BootstrapFrom,
			cfg.Through,
		)
		if err != nil {
			return total, err
		}

		total.Pending = len(items)
		if len(items) == 0 || (summary.Attempted == 0 && summary.Recovered == 0) {
			return total, nil
		}
	}
}

func (runner syncRunner) runBatch(ctx context.Context, cfg syncConfig, retryCutoff time.Time) (syncSummary, error) {
	startedAt := runner.now()

	items, err := pendingWork(
		ctx, runner.Store,
		cfg.Provider,
		cfg.Securities,
		cfg.BootstrapFrom,
		cfg.Through,
	)
	if err != nil {
		return syncSummary{}, err
	}

	summary := syncSummary{Pending: len(items)}
	leaseDuration := cfg.LeaseDuration

	if leaseDuration == 0 {
		leaseDuration = defaultLeaseDuration
	}

	for _, item := range items {
		now := runner.now()
		if limitReached(summary.Attempted, cfg.MaxItems) ||
			durationReached(startedAt, now, cfg.MaxDuration) {
			break
		}

		retryAt := now
		if !retryCutoff.IsZero() {
			retryAt = retryCutoff
		}

		if item.EligibleAt.After(retryAt) || item.LeaseUntil.After(now) {
			summary.Deferred++
			summary.NextEligible = earlier(
				summary.NextEligible,
				later(item.EligibleAt, item.LeaseUntil),
			)

			continue
		}

		recovered := runner.retainedWork(ctx, item)
		if recovered.Through.IsZero() && runner.BeforeFetch != nil {
			if err := runner.BeforeFetch(ctx); err != nil {
				return summary, err
			}
		}

		claimed, claimErr := runner.Store.Claim(
			ctx,
			item,
			now,
			now.Add(leaseDuration),
		)
		if claimErr != nil {
			return summary, claimErr
		}

		if !claimed {
			continue
		}

		if !recovered.Through.IsZero() {
			covered := item
			covered.From, covered.Through = recovered.From, recovered.Through

			if _, err := runner.Store.SaveSyncResult(ctx, covered, recovered.Prices, recovered.Actions, runner.now()); err != nil {
				if failErr := runner.fail(ctx, item, err, &summary); failErr != nil {
					return summary, errors.Join(err, failErr)
				}

				continue
			}

			summary.Completed++
			summary.Recovered++
			summary.Prices += len(recovered.Prices)
			summary.Actions += len(recovered.Actions)

			ctxlog.FromContext(ctx).Debug(
				"recovered market data from retained CSV batches",
				"ticker", item.Security.Symbol,
				"through", recovered.Through.Format(time.DateOnly),
				"batch_files", len(recovered.Paths),
				"observations", len(recovered.Prices),
				"corporate_actions", len(recovered.Actions),
			)

			continue
		}

		summary.Attempted++

		result, fetchErr := runner.fetch(ctx, item)
		if fetchErr == nil {
			fetchErr = validateFetchedPrices(item, result.Prices)
			if fetchErr != nil {
				ctxlog.FromContext(ctx).Error(
					"Yahoo market-data coverage validation failed",
					"ticker", item.Security.Symbol,
					"work_type", item.Kind,
					"error", fetchErr,
				)
			}
		}

		if fetchErr != nil {
			if err := runner.fail(ctx, item, fetchErr, &summary); err != nil {
				return summary, errors.Join(fetchErr, err)
			}

			continue
		}

		path, batchErr := runner.Batches.Write(
			ctx,
			item,
			result.Prices,
			result.Actions,
		)
		if batchErr == nil {
			result.Prices, result.Actions, batchErr = runner.Batches.Read(
				ctx,
				item,
				path,
			)
		}

		if batchErr == nil {
			batchErr = validateFetchedPrices(item, result.Prices)
		}

		if batchErr != nil {
			if err := runner.fail(ctx, item, batchErr, &summary); err != nil {
				return summary, errors.Join(batchErr, err)
			}

			continue
		}

		actionsChanged, saveErr := runner.Store.SaveSyncResult(
			ctx,
			item,
			result.Prices,
			result.Actions,
			runner.now(),
		)
		if saveErr != nil {
			if err := runner.fail(ctx, item, saveErr, &summary); err != nil {
				return summary, errors.Join(saveErr, err)
			}

			continue
		}

		summary.Completed++
		summary.Prices += len(result.Prices)
		summary.Actions += len(result.Actions)

		ctxlog.FromContext(ctx).Debug(
			"stored Yahoo market data",
			"ticker", item.Security.Symbol,
			"work_type", item.Kind,
			"observations", len(result.Prices),
			"corporate_actions", len(result.Actions),
			"batch_file", path,
			"reconciliation_queued", actionsChanged &&
				item.Kind != pricestore.WorkBootstrap &&
				item.Kind != pricestore.WorkReconcile,
		)
	}

	return summary, nil
}

func (runner syncRunner) validate(cfg syncConfig) error {
	switch {
	case runner.Store == nil:
		return errors.New("market store is required")
	case runner.Fetcher == nil:
		return errors.New("market fetcher is required")
	case runner.Batches == nil:
		return errors.New("market CSV batch store is required")
	case runner.Now == nil:
		return errors.New("market clock is required")
	case cfg.Provider == "":
		return errors.New("market provider is required")
	case cfg.Through.Before(cfg.BootstrapFrom):
		return errors.New("market target precedes bootstrap start")
	case cfg.MaxItems < 0:
		return errors.New("market item limit must not be negative")
	case cfg.MaxDuration < 0:
		return errors.New("market duration limit must not be negative")
	case cfg.LeaseDuration < 0:
		return errors.New("market lease duration must not be negative")
	default:
		return nil
	}
}

func (runner syncRunner) now() time.Time {
	return runner.Now().UTC()
}

func (runner syncRunner) retainedWork(ctx context.Context, item pricestore.WorkItem) batchRecovery {
	if item.Kind != pricestore.WorkBootstrap && item.Kind != pricestore.WorkIncremental {
		return batchRecovery{}
	}

	recovery, err := runner.Batches.Recover(ctx, item)
	if err == nil && !recovery.Through.IsZero() {
		covered := item
		covered.From, covered.Through = recovery.From, recovery.Through
		err = validateFetchedPrices(covered, recovery.Prices)
	}

	if err != nil {
		ctxlog.FromContext(ctx).Warn("retained Yahoo CSV batches could not be recovered",
			"ticker", item.Security.Symbol, "error", err,
		)

		return batchRecovery{}
	}

	return recovery
}

func validateFetchedPrices(item pricestore.WorkItem, prices []pricestore.Price) error {
	from := calendarDate(item.From)
	through := calendarDate(item.Through)

	for _, price := range prices {
		if !price.Valid() {
			return fmt.Errorf("%s returned an invalid daily bar on %s", item.Security.Symbol, price.Date.Format(time.DateOnly))
		}
	}

	if len(prices) == 0 {
		if through.Sub(from) > maxPriceGap {
			return fmt.Errorf(
				"%s returned no prices from %s through %s",
				item.Security.Symbol,
				from.Format(time.DateOnly),
				through.Format(time.DateOnly),
			)
		}

		return nil
	}

	first := calendarDate(prices[0].Date)
	if first.Before(from) || first.After(through) {
		return fmt.Errorf(
			"%s returned price date %s outside %s through %s",
			item.Security.Symbol,
			first.Format(time.DateOnly),
			from.Format(time.DateOnly),
			through.Format(time.DateOnly),
		)
	}

	if item.Kind != pricestore.WorkBootstrap &&
		item.Kind != pricestore.WorkReconcile &&
		first.Sub(from) > maxPriceGap {
		return fmt.Errorf(
			"%s price series skips work start: %s to %s",
			item.Security.Symbol,
			from.Format(time.DateOnly),
			first.Format(time.DateOnly),
		)
	}

	previous := first

	for index := 1; index < len(prices); index++ {
		current := calendarDate(prices[index].Date)
		if !current.After(previous) {
			return fmt.Errorf(
				"%s price dates are duplicate or unordered at %s",
				item.Security.Symbol,
				current.Format(time.DateOnly),
			)
		}

		if current.After(through) {
			return fmt.Errorf(
				"%s returned price date %s after work target %s",
				item.Security.Symbol,
				current.Format(time.DateOnly),
				through.Format(time.DateOnly),
			)
		}

		if current.Sub(previous) > maxPriceGap && !is1933BankHoliday(item.Security.Symbol, previous, current) {
			return fmt.Errorf(
				"%s price series has a suspicious gap from %s to %s",
				item.Security.Symbol,
				previous.Format(time.DateOnly),
				current.Format(time.DateOnly),
			)
		}

		previous = current
	}

	if through.Sub(previous) > maxPriceGap {
		return fmt.Errorf(
			"%s price series is stale after %s through requested date %s",
			item.Security.Symbol,
			previous.Format(time.DateOnly),
			through.Format(time.DateOnly),
		)
	}

	return nil
}

// The NYSE last traded on March 3 and reopened on March 15. Require both
// sessions so a missing close on either side still fails validation.
func is1933BankHoliday(symbol string, previous, current time.Time) bool {
	return symbol == "^GSPC" &&
		previous.Format(time.DateOnly) == "1933-03-03" &&
		current.Format(time.DateOnly) == "1933-03-15"
}

func calendarDate(value time.Time) time.Time {
	value = value.UTC()

	return time.Date(
		value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC,
	)
}

func (runner syncRunner) fetch(ctx context.Context, item pricestore.WorkItem) (fetchResult, error) {
	ctxlog.FromContext(ctx).Debug(
		"fetching Yahoo market data",
		"ticker", item.Security.Symbol,
		"work_type", item.Kind,
		"from", item.From.Format(time.DateOnly),
		"to", item.Through.Format(time.DateOnly),
	)

	return runner.Fetcher.Fetch(
		ctx,
		item.Security.Symbol,
		item.From,
		item.Through,
	)
}

func (runner syncRunner) fail(
	ctx context.Context,
	item pricestore.WorkItem,
	workErr error,
	summary *syncSummary,
) error {
	now := runner.now()
	level, message := slog.LevelError, "Yahoo market-data work remains pending"

	if awaitingLatestClose(workErr, now) {
		summary.AwaitingClose++
		level, message = slog.LevelWarn, "Retry scheduled for incomplete Yahoo daily close"
	} else {
		summary.Failed++
	}

	nextAttempt := now.Add(retryDelay(item.FailureCount + 1))
	if err := runner.Store.RecordWorkFailure(ctx, item, workErr, now, nextAttempt); err != nil {
		return err
	}

	ctxlog.FromContext(ctx).Log(
		ctx, level, message,
		"ticker", item.Security.Symbol,
		"work_type", item.Kind,
		"error", workErr,
	)

	return nil
}

func awaitingLatestClose(err error, now time.Time) bool {
	missing, ok := errors.AsType[*sourceyahoo.MissingCloseError](err)

	return ok && missing.AtTarget && calendarDate(missing.Date).Equal(DefaultTargetDate(now))
}

func addSummary(total *syncSummary, next syncSummary) {
	total.Attempted += next.Attempted
	total.Completed += next.Completed
	total.Failed += next.Failed
	total.AwaitingClose += next.AwaitingClose
	total.Recovered += next.Recovered
	total.Prices += next.Prices
	total.Actions += next.Actions
	total.Deferred = next.Deferred
	total.NextEligible = next.NextEligible
}

func durationReached(startedAt, now time.Time, limit time.Duration) bool {
	return limit > 0 && !now.Before(startedAt.Add(limit))
}

func limitReached(attempted, limit int) bool {
	return limit > 0 && attempted >= limit
}

func earlier(left, right time.Time) time.Time {
	if left.IsZero() || (!right.IsZero() && right.Before(left)) {
		return right
	}

	return left
}

func later(left, right time.Time) time.Time {
	if right.After(left) {
		return right
	}

	return left
}

type yahooFetcher struct {
	client *sourceyahoo.Client
}

func (fetcher yahooFetcher) Fetch(
	ctx context.Context,
	ticker string,
	from time.Time,
	through time.Time,
) (fetchResult, error) {
	result, err := fetcher.client.Fetch(ctx, ticker, from, through)
	if err != nil {
		return fetchResult{}, err
	}

	return fetchResult{
		Prices:  marketPrices(result.Prices),
		Actions: marketActions(result.Actions),
	}, nil
}

func marketPrices(prices []sourceyahoo.Price) []pricestore.Price {
	result := make([]pricestore.Price, 0, len(prices))
	for _, price := range prices {
		result = append(result, pricestore.Price{
			Date:          price.Date,
			Open:          price.Open,
			High:          price.High,
			Low:           price.Low,
			Volume:        price.Volume,
			Close:         price.Close,
			AdjustedClose: price.AdjClose,
		})
	}

	return result
}

func marketActions(actions []sourceyahoo.CorporateAction) []pricestore.CorporateAction {
	result := make([]pricestore.CorporateAction, 0, len(actions))
	for _, action := range actions {
		result = append(result, pricestore.CorporateAction{
			SourceID:    action.SourceID,
			Date:        action.Date,
			Type:        action.Type,
			Amount:      action.Amount,
			Numerator:   action.Numerator,
			Denominator: action.Denominator,
		})
	}

	return result
}
