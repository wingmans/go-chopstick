package edgar

import (
	"context"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/ingest/internal/edgar/polling"
	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
	"wingman.com/chopstick/internal/platform/ctxlog"
)

type Fetcher interface {
	FetchLatest(ctx context.Context) ([]events.Event, error)
}

type DeadLetterProvider interface {
	DeadLetters() []pollingstore.DeadLetter
}

type Worker struct {
	fetcher Fetcher
	store   *pollingstore.Store
	out     chan<- events.Event
}

func NewWorker(
	fetcher Fetcher,
	store *pollingstore.Store,
	out chan<- events.Event,
) *Worker {
	return &Worker{
		fetcher: fetcher,
		store:   store,
		out:     out,
	}
}

// RunOnce performs a single polling cycle: it fetches the latest events,
// processes dead letters, deduplicates the events, and emits the new ones.
func (w *Worker) RunOnce(ctx context.Context) error {
	logger := ctxlog.FromContext(ctx)
	logger.Debug("polling cycle started")

	events, err := w.fetcher.FetchLatest(ctx)
	if err != nil {
		return err
	}

	if provider, ok := w.fetcher.(DeadLetterProvider); ok {
		for _, letter := range provider.DeadLetters() {
			if err := w.store.SaveDeadLetter(ctx, letter); err != nil {
				return err
			}
		}
	}

	logger.Debug("polling feed fetched", "events", len(events))

	fresh, err := polling.RecordDiscoveries(ctx, w.store, events)
	if err != nil {
		return err
	}

	logger.Debug("polling events deduplicated", "new_events", len(fresh))

	for _, ev := range fresh {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case w.out <- ev:
			logger.Debug("polling event emitted", "accession", ev.AccessionNumber)
		}
	}

	return nil
}
