package ingest

import (
	"context"
	"log/slog"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/ingest/internal/edgar"
	pollingstore "wingman.com/chopstick/internal/ingest/internal/edgar/polling/store"
)

// Backfill provides the ingest stages of an offline EDGAR backfill.
type Backfill struct {
	cfg   config.Config
	bus   *events.NATS
	store *pollingstore.Store
	gate  *sec.RequestGate
}

// OpenBackfill opens the ingest state shared by the backfill stages.
func OpenBackfill(ctx context.Context, bus *events.NATS, cfg config.Config,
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
	return edgar.Discover(ctx, b.bus, b.store, b.cfg, logger)
}

// Select drains the filing selection backlog.
func (b *Backfill) Select(ctx context.Context, logger *slog.Logger) error {
	return edgar.RunSelection(ctx, b.bus, edgar.SelectionConfig{
		SetName: b.cfg.SetName, CIKs: b.cfg.CIKs,
		FormTypes: b.cfg.FormTypes, Drain: true,
	}, logger)
}

// DownloadFinancialFilings drains the financial filing download backlog.
func (b *Backfill) DownloadFinancialFilings(ctx context.Context, logger *slog.Logger) error {
	return edgar.RunSubmission(ctx, b.bus, b.submissionConfig(), logger)
}

// DownloadOwnershipFilings drains the ownership filing download backlog.
func (b *Backfill) DownloadOwnershipFilings(ctx context.Context, logger *slog.Logger) error {
	return edgar.RunOwnershipAcquisition(ctx, b.bus, b.submissionConfig(), b.cfg.OwnershipDB, logger)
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

func (b *Backfill) submissionConfig() edgar.SubmissionConfig {
	return edgar.SubmissionConfig{
		Directory: b.cfg.FilingsDirectory, UserAgent: b.cfg.UserAgent,
		BaseURL: b.cfg.BaseURL, Drain: true, MaxAttempts: b.cfg.MaxAttempts,
		Failures: b.store, RequestGate: b.gate,
	}
}
