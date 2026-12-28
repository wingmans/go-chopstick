package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// Backfill provides the ingest stages of an offline EDGAR backfill.
type Backfill struct {
	cfg   Config
	bus   *events.NATS
	store *pollingstore.Store
	gate  *sec.RequestGate
}

// OpenBackfill opens the ingest state shared by the backfill stages.
func OpenBackfill(ctx context.Context, bus *events.NATS, cfg Config,
	gate *sec.RequestGate,
) (*Backfill, error) {
	store, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		return nil, err
	}

	return &Backfill{cfg: cfg, bus: bus, store: store, gate: gate}, nil
}

// Discover publishes new entries from the retained master index.
func (b *Backfill) Discover(ctx context.Context, logger *slog.Logger) error {
	return edgar.Discover(ctx, b.bus, b.store, b.cfg.DiscoveryConfig, logger)
}

// Replay replaces the queued discovery work with the retained rebuild scope.
func (b *Backfill) Replay(ctx context.Context, logger *slog.Logger) error {
	if err := b.store.ResetWork(ctx); err != nil {
		return err
	}

	return edgar.ReplayDiscoveries(ctx, b.bus, b.store, b.cfg.DiscoveryConfig, logger)
}

// Select drains the filing selection backlog.
func (b *Backfill) Select(ctx context.Context, logger *slog.Logger) error {
	return edgar.RunSelection(ctx, b.bus, edgar.SelectionConfig{
		SetName: b.cfg.SetName, CIKs: b.cfg.CIKs,
		FormTypes: b.cfg.FormTypes, Drain: true,
	}, logger)
}

// Download drains both queues during explicit full backfill and rebuild.
func (b *Backfill) Download(ctx context.Context, client *http.Client, logger *slog.Logger) error {
	if err := b.download(ctx, client, logger, false); err != nil {
		return err
	}

	return b.download(ctx, client, logger, true)
}

// DownloadOwnershipHistory consumes only the separate historical ownership queue.
func (b *Backfill) DownloadOwnershipHistory(ctx context.Context, client *http.Client, logger *slog.Logger) error {
	if err := b.download(ctx, client, logger, true); err != nil {
		return err
	}

	failures, err := b.store.WorkFailures(ctx, "download")
	if err != nil {
		return err
	}

	unresolved := 0

	for _, failure := range failures {
		if strings.HasPrefix(failure.Subject, events.OwnershipHistorySubject+".") {
			unresolved++
		}
	}

	if unresolved > 0 {
		return fmt.Errorf("%d historical ownership downloads failed, inspect with chop failures list --stage download", unresolved)
	}

	return nil
}

// Failures lets processing stages record and resolve backfill failures.
func (b *Backfill) Failures() *FailureStore {
	return &FailureStore{store: b.store}
}

// UnresolvedFailures counts the recorded failures across all backfill stages.
func (b *Backfill) UnresolvedFailures(ctx context.Context) (int, error) {
	failures, err := b.store.WorkFailures(ctx, "")

	return len(failures), err
}

// Close releases the polling database used by the backfill.
func (b *Backfill) Close() error {
	return b.store.Close()
}

func (b *Backfill) download(ctx context.Context, client *http.Client, logger *slog.Logger, history bool) (err error) {
	ownership, err := ownershipstore.OpenReadOnly(ctx, b.cfg.OwnershipDB)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, ownership.Close()) }()

	return edgar.RunSubmission(ctx, b.bus, client, edgar.SubmissionConfig{
		Directory: b.cfg.FilingsDirectory, UserAgent: b.cfg.UserAgent,
		BaseURL: b.cfg.BaseURL, Drain: true, History: history, MaxAttempts: b.cfg.MaxAttempts,
		Store: b.store, Ownership: ownership, RequestGate: b.gate,
	}, logger)
}
