package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"

	appconfig "wingmans/chopstick/internal/config"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestOwnershipResume(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	dir := appdata.Dir(t.TempDir())
	cfg := appconfig.Defaults(dir)
	cfg.NATSURL = startTestJetStream(t)
	cfg.CommandAddress = availableAddress(t)

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	const (
		old   = "0000000100-26-000001"
		batch = "0000000100-26-000002"
		live  = "0000000100-26-000003"
	)

	var historical, scheduled atomic.Int32

	firstRun, interrupt := context.WithCancel(ctx)
	defer interrupt()

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimSuffix(filepath.Base(r.URL.Path), ".txt") {
		case live:
			scheduled.Add(1)

			_, _ = fmt.Fprintf(w, ownershipSubmission, live, live)
		case old:
			historical.Add(1)

			_, _ = fmt.Fprintf(w, ownershipSubmission, old, old)
		case batch:
			if firstRun.Err() == nil {
				interrupt()
				<-r.Context().Done()

				return
			}

			historical.Add(1)

			_, _ = fmt.Fprintf(w, ownershipSubmission, batch, batch)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(gateway.Close)

	t.Setenv(appdata.EnvName, string(dir))
	t.Setenv("CHOP_NATS_URL", cfg.NATSURL)
	t.Setenv(outbound.GatewayURLEnv, gateway.URL)
	t.Setenv(outbound.GatewayUserEnv, "fixture")
	t.Setenv(outbound.GatewayPassEnv, "fixture")

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	catalog, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()

	seedOwnershipQueue(t, ctx, catalog, bus, old, batch, live)

	if err := os.MkdirAll(filepath.Dir(cfg.MasterPath), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(cfg.MasterPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	start := func(ctx context.Context, cfg appconfig.Config, logger *slog.Logger) error {
		return runIngest(ctx, cfg.Ingest(), outbound.Config{GatewayURL: gateway.URL}, logger)
	}

	stop := runTestService(t, ctx, cfg, start)

	pending := func(durable string, want uint64) bool {
		info, err := bus.JetStream().ConsumerInfo(events.StreamName, durable)

		return err == nil && info.NumPending == want && info.NumAckPending == 0
	}

	waitForService(t, ctx, "history transfer and scheduled download", func() bool {
		return pending(events.OwnershipHistoryDurable, 2) && pending(events.OwnershipProcessDurable, 1)
	})

	stop()

	if historical.Load() != 0 || scheduled.Load() != 1 {
		t.Fatalf("historical requests %d, scheduled %d", historical.Load(), scheduled.Load())
	}

	if failures, err := catalog.WorkFailures(ctx, "download"); err != nil || len(failures) != 1 {
		t.Fatalf("transfer must preserve failures: %v, %v", failures, err)
	}

	runTestService(t, ctx, cfg, start)

	resume := func(ctx context.Context) error {
		var model cli

		defaults := environmentDefaults()

		parser, err := newParser(&model, defaults)
		if err != nil {
			t.Fatal(err)
		}

		parsed, err := parser.Parse([]string{"ownership", "resume"})
		if err != nil {
			t.Fatal(err)
		}

		return runCommand(parsed, ctx, &commandRuntime{commandDefaults: defaults, Logger: slog.New(slog.DiscardHandler)})
	}

	if err := resume(firstRun); !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted download: %v", err)
	}

	for range 2 {
		if err := resume(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if historical.Load() != 2 || scheduled.Load() != 1 || !pending(events.OwnershipHistoryDurable, 0) ||
		!pending(events.OwnershipProcessDurable, 3) {
		t.Fatalf("after resume: historical requests %d, scheduled %d", historical.Load(), scheduled.Load())
	}

	if failures, err := catalog.WorkFailures(ctx, "download"); err != nil || len(failures) != 0 {
		t.Fatalf("download failures: %v, %v", failures, err)
	}
}

// Simulate a selection already waiting in the old shared download queue.
func seedOwnershipQueue(t *testing.T, ctx context.Context, catalog *pollingstore.Store,
	bus *events.NATS, old, batch, live string,
) {
	t.Helper()

	event := func(id, mode string) events.Event {
		return events.Event{
			AccessionNumber: id, CIK: "100", FormType: "4", FilingDate: "2026-02-15",
			SourceFeed: "BATCH", SelectionMode: mode, FilingPath: "edgar/data/100/" + id + ".txt",
		}
	}

	if _, err := polling.RecordDiscoveries(ctx, catalog, []events.Event{
		event(old, ""), event(batch, ""), event(live, "scheduled"),
	}); err != nil {
		t.Fatal(err)
	}

	// Acknowledge the first discovery locally as already published.
	rows, err := catalog.PendingOutboxMessages(ctx)
	if err != nil || len(rows) != 3 {
		t.Fatalf("discoveries = %v, %v", rows, err)
	}

	if err := catalog.MarkOutboxPublished(ctx, rows[0].ID); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(event(old, "automatic"))
	if err != nil {
		t.Fatal(err)
	}

	subject := events.SubjectFor(events.SelectedSubject, "4")
	if err := bus.Publish(ctx, subject, "old-work", payload); err != nil {
		t.Fatal(err)
	}

	if _, err := catalog.RecordWorkFailure(ctx, "download", old, subject, payload, errors.New("previous timeout")); err != nil {
		t.Fatal(err)
	}

	if err := polling.PublishPending(ctx, catalog, bus); err != nil {
		t.Fatal(err)
	}
}
