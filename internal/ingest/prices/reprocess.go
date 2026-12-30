package prices

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
)

func reprocessPrices(ctx context.Context, output, diagnostics io.Writer, store *pricestore.Store,
	batches *csvBatchStore, securities []pricestore.Security, cfg config, now func() time.Time,
) error {
	var failures error

	action := "stored"
	if cfg.noop {
		action = "would store"
	}

	var symbols, files, prices, actions int

	for index, security := range securities {
		if err := ctx.Err(); err != nil {
			return errors.Join(failures, err)
		}

		item := pricestore.WorkItem{
			Provider: providerYahoo, Security: security, From: cfg.from, Through: cfg.to,
		}

		data, err := batches.readRetainedRows(ctx, item)
		priceCount, actionCount := len(data.Prices), len(data.Actions)

		if !cfg.noop && err == nil && priceCount+actionCount > 0 {
			err = store.UpsertRetainedRows(ctx, item, data.Prices, data.Actions, now())
		}

		switch {
		case err != nil:
			failures = errors.Join(failures, fmt.Errorf("reprocess %s: %w", security.Symbol, err))
			if cfg.verbose {
				fmt.Fprintf(diagnostics, "[%d/%d] %s: failed: %v\n", index+1, len(securities), security.Symbol, err)
			}
		case priceCount+actionCount == 0:
			if cfg.verbose {
				fmt.Fprintf(diagnostics, "[%d/%d] %s: no retained rows in the selected dates\n", index+1, len(securities), security.Symbol)
			}
		default:
			symbols++
			files += len(data.Paths)
			prices += priceCount
			actions += actionCount

			if cfg.verbose {
				fmt.Fprintf(diagnostics, "[%d/%d] %s: %s %d prices and %d corporate actions (%d CSV batches)\n",
					index+1, len(securities), security.Symbol, action, priceCount, actionCount, len(data.Paths))
			}
		}
	}

	_, err := fmt.Fprintf(output, "Yahoo reprocess %s %d prices and %d corporate actions from %d CSV batches for %d of %d selected symbols\n",
		action, prices, actions, files, symbols, len(securities))

	return errors.Join(failures, err)
}
