package prices

import (
	"context"
	"errors"
	"sort"
	"time"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
)

// pendingWork reads the current state and schedules incomplete work in priority order.
func pendingWork(
	ctx context.Context,
	store *pricestore.Store,
	provider string,
	securities []pricestore.Security,
	bootstrapFrom time.Time,
	through time.Time,
) ([]pricestore.WorkItem, error) {
	if through.Before(bootstrapFrom) {
		return nil, errors.New("work target precedes bootstrap start")
	}

	items := make([]pricestore.WorkItem, 0, len(securities))

	for _, security := range securities {
		state, err := store.ReadSyncState(ctx, provider, security.Symbol)
		if err != nil {
			return nil, err
		}

		if item, pending := planWork(provider, security, state, bootstrapFrom, through); pending {
			items = append(items, item)
		}
	}

	sort.Slice(items, func(left, right int) bool {
		leftPriority := workPriority(items[left].Kind)
		rightPriority := workPriority(items[right].Kind)

		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}

		if !items[left].EligibleAt.Equal(items[right].EligibleAt) {
			return items[left].EligibleAt.Before(items[right].EligibleAt)
		}

		return items[left].Security.Symbol < items[right].Security.Symbol
	})

	return items, nil
}

func planWork(
	provider string,
	security pricestore.Security,
	state pricestore.SyncState,
	bootstrapFrom time.Time,
	through time.Time,
) (pricestore.WorkItem, bool) {
	item := pricestore.WorkItem{
		Provider:     provider,
		Security:     security,
		Through:      through,
		EligibleAt:   state.NextAttempt,
		LeaseUntil:   state.LeaseUntil,
		FailureCount: state.FailureCount,
		LastError:    state.LastError,
	}

	switch {
	case !state.HasPrices || !state.BootstrapComplete || state.CoveredFrom == "" ||
		state.CoveredFrom > bootstrapFrom.UTC().Format(dateLayout):
		item.Kind = pricestore.WorkBootstrap
		item.From = bootstrapFrom
	case state.ReconciliationRequired:
		item.Kind = pricestore.WorkReconcile
		item.From = bootstrapFrom
	case state.RepairPending:
		item.Kind = pricestore.WorkRepair
		item.From = dateOrZero(state.RepairFrom)
		item.Through = dateOrZero(state.RepairThrough)
	case state.CoveredThrough == "" || state.CoveredThrough < through.UTC().Format(dateLayout):
		item.Kind = pricestore.WorkIncremental
		item.From = bootstrapFrom

		if state.ObservedThrough != "" {
			// Re-fetch the most recent observation. This catches a provider
			// correction or a candle that was incomplete when first seen.
			item.From = dateOrZero(state.ObservedThrough)
		} else if state.CoveredThrough != "" {
			item.From = dateOrZero(state.CoveredThrough)
		}
	default:
		return pricestore.WorkItem{}, false
	}

	return item, true
}

func workPriority(kind pricestore.WorkKind) int {
	switch kind {
	case pricestore.WorkBootstrap:
		return 0
	case pricestore.WorkRepair:
		return 1
	case pricestore.WorkReconcile:
		return 2
	case pricestore.WorkIncremental:
		return 3
	default:
		return 4
	}
}

func retryDelay(failureCount int) time.Duration {
	shift := min(max(failureCount-1, 0), 6)

	return time.Minute * time.Duration(1<<shift)
}

func dateOrZero(value string) time.Time {
	parsed, _ := time.Parse(dateLayout, value)

	return parsed
}
