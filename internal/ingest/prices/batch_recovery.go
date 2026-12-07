package prices

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	pricestore "wingman.com/chopstick/internal/ingest/prices/internal/store"
)

// batchRecovery contains observations reconstructed from retained batches.
type batchRecovery struct {
	From    time.Time
	Through time.Time
	Prices  []pricestore.Price
	Actions []pricestore.CorporateAction
	Paths   []string
}

// Recover reconstructs a covered prefix represented by retained CSV batches.
func (store *csvBatchStore) Recover(
	ctx context.Context,
	item pricestore.WorkItem,
) (batchRecovery, error) {
	batches, err := store.list(item)
	if err != nil {
		return batchRecovery{}, err
	}

	batches = slices.DeleteFunc(batches, func(batch storedBatch) bool {
		return batch.item.Through.After(item.Through)
	})

	selected, from, through := recoveryChain(item, batches)
	data, err := store.mergeBatchRows(ctx, selected)
	data.From, data.Through = from, through

	return data, err
}

func (store *csvBatchStore) readRetainedRows(ctx context.Context, item pricestore.WorkItem) (batchRecovery, error) {
	batches, err := store.list(item)
	if err != nil {
		return batchRecovery{}, err
	}

	batches = slices.DeleteFunc(batches, func(batch storedBatch) bool {
		return batch.item.Through.Before(item.From) || batch.item.From.After(item.Through)
	})

	// As with recovery, repairs override overlapping provider observations.
	slices.SortStableFunc(batches, func(a, b storedBatch) int {
		return cmp.Or(
			cmp.Compare(reprocessOrder(a.item.Kind), reprocessOrder(b.item.Kind)),
			a.item.Through.Compare(b.item.Through),
			strings.Compare(a.path, b.path),
		)
	})

	data, err := store.mergeBatchRows(ctx, batches)
	if err != nil {
		return batchRecovery{}, err
	}

	data.Prices = slices.DeleteFunc(data.Prices, func(price pricestore.Price) bool {
		return price.Date.Before(item.From) || price.Date.After(item.Through)
	})
	data.Actions = slices.DeleteFunc(data.Actions, func(action pricestore.CorporateAction) bool {
		return action.Date.Before(item.From) || action.Date.After(item.Through)
	})

	return data, nil
}

func reprocessOrder(kind pricestore.WorkKind) int {
	if kind == pricestore.WorkRepair {
		return 1
	}

	return 0
}

func (store *csvBatchStore) mergeBatchRows(ctx context.Context, selected []storedBatch) (batchRecovery, error) {
	priceByDate := make(map[string]pricestore.Price)
	actionByID := make(map[string]pricestore.CorporateAction)
	paths := make([]string, 0, len(selected))

	for _, batch := range selected {
		prices, actions, err := store.Read(ctx, batch.item, batch.path)
		if err != nil {
			return batchRecovery{}, fmt.Errorf(
				"recover Yahoo CSV batch %s: %w", batch.path, err,
			)
		}

		for _, price := range prices {
			date := price.Date.Format(dateLayout)
			prior := priceByDate[date]
			price.High = cmp.Or(price.High, prior.High)
			price.Low = cmp.Or(price.Low, prior.Low)
			price.Volume = cmp.Or(price.Volume, prior.Volume)
			priceByDate[date] = price
		}

		for _, action := range actions {
			actionByID[action.SourceID] = action
		}

		paths = append(paths, batch.path)
	}

	prices := make([]pricestore.Price, 0, len(priceByDate))
	for _, price := range priceByDate {
		prices = append(prices, price)
	}

	sort.Slice(prices, func(left, right int) bool {
		return prices[left].Date.Before(prices[right].Date)
	})

	actions := make([]pricestore.CorporateAction, 0, len(actionByID))
	for _, action := range actionByID {
		actions = append(actions, action)
	}

	sort.Slice(actions, func(left, right int) bool {
		if !actions[left].Date.Equal(actions[right].Date) {
			return actions[left].Date.Before(actions[right].Date)
		}

		return actions[left].SourceID < actions[right].SourceID
	})

	return batchRecovery{
		Prices:  prices,
		Actions: actions,
		Paths:   paths,
	}, nil
}

func recoveryChain(
	item pricestore.WorkItem,
	batches []storedBatch,
) ([]storedBatch, time.Time, time.Time) {
	if item.Kind == pricestore.WorkIncremental {
		for _, batch := range batches {
			if batch.item.Kind == item.Kind && batch.item.From.Equal(item.From) &&
				batch.item.Through.Equal(item.Through) {
				return []storedBatch{batch}, item.From, item.Through
			}
		}

		return nil, time.Time{}, time.Time{}
	}

	baseIndex := -1

	for index, batch := range batches {
		isSnapshot := batch.item.Kind == pricestore.WorkBootstrap ||
			batch.item.Kind == pricestore.WorkReconcile
		if !isSnapshot || batch.item.From.After(item.From) {
			continue
		}

		if baseIndex == -1 ||
			batch.item.Through.After(batches[baseIndex].item.Through) {
			baseIndex = index
		}
	}

	if baseIndex == -1 {
		return nil, time.Time{}, time.Time{}
	}

	selected := []storedBatch{batches[baseIndex]}
	coveredFrom := batches[baseIndex].item.From
	coveredThrough := batches[baseIndex].item.Through

	for {
		nextIndex := -1

		for index, batch := range batches {
			if batch.item.Kind != pricestore.WorkIncremental ||
				!batch.item.Through.After(coveredThrough) ||
				batch.item.From.After(coveredThrough.AddDate(0, 0, 1)) {
				continue
			}

			if nextIndex == -1 ||
				batch.item.Through.After(batches[nextIndex].item.Through) {
				nextIndex = index
			}
		}

		if nextIndex == -1 {
			break
		}

		selected = append(selected, batches[nextIndex])
		coveredThrough = batches[nextIndex].item.Through
	}

	// Repairs are applied last so their corrected observations win when rows
	// are folded into the recovered batch.
	for _, batch := range batches {
		if batch.item.Kind == pricestore.WorkRepair &&
			!batch.item.From.Before(coveredFrom) &&
			!batch.item.Through.After(coveredThrough) {
			selected = append(selected, batch)
		}
	}

	return selected, coveredFrom, coveredThrough
}
