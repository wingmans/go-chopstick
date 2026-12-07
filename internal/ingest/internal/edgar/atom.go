package edgar

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"wingman.com/chopstick/internal/ingest/internal/edgar/polling"
	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/platform/ctxlog"
)

// AtomConfig configures the continuous SEC Atom source.
type AtomConfig struct {
	Interval    time.Duration
	DBPath      string
	UserAgent   string
	Publisher   events.Publisher
	RequestGate *sec.RequestGate
}

// RunAtom discovers recent filings until the context is cancelled.
func RunAtom(ctx context.Context, cfg AtomConfig) error {
	if cfg.Interval <= 0 {
		return errors.New("poll interval must be positive")
	}

	logger := ctxlog.FromContext(ctx)
	out := make(chan events.Event, 256)

	go emitLogs(ctx, logger, out)

	store, err := pollingstore.OpenExisting(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	worker := NewWorker(NewSECFetcherWithGate(cfg.UserAgent, cfg.RequestGate),
		store, out)
	if err := runCycle(ctx, worker, store, cfg.Publisher); err != nil {
		logger.Warn("polling cycle failed", "error", err)
	}

	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if !errors.Is(ctx.Err(), context.Canceled) {
				return ctx.Err()
			}

			return nil
		case <-ticker.C:
			if err := runCycle(ctx, worker, store, cfg.Publisher); err != nil {
				logger.Warn("polling cycle failed", "error", err)
			}
		}
	}
}

func runCycle(ctx context.Context, worker *Worker, store *pollingstore.Store,
	publisher events.Publisher,
) error {
	if err := polling.PublishPending(ctx, store, publisher); err != nil {
		return err
	}

	if err := worker.RunOnce(ctx); err != nil {
		return err
	}

	return polling.PublishPending(ctx, store, publisher)
}

func emitLogs(ctx context.Context, logger *slog.Logger, out <-chan events.Event) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-out:
			logger.Debug("polling event emitted", "accession", event.AccessionNumber,
				"cik", event.CIK, "form", event.FormType, "date", event.FilingDate)
		}
	}
}
