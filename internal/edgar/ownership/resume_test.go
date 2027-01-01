package ownership_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/edgar"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/process"
	"wingmans/chopstick/internal/testhelper"

	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestOwnershipResume(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	const (
		old   = "0000000100-26-000001"
		batch = "0000000100-26-000002"
		live  = "0000000100-26-000003"
	)

	firstRun, interrupt := context.WithCancel(ctx)
	defer interrupt()

	var historical, scheduled atomic.Int32

	archive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var holding string

		accession := strings.TrimSuffix(filepath.Base(r.URL.Path), ".txt")
		switch accession {
		case live:
			scheduled.Add(1)
		case old:
			historical.Add(1)
		case batch:
			if firstRun.Err() == nil {
				interrupt()
				<-r.Context().Done()

				return
			}

			historical.Add(1)

			holding = `<nonDerivativeTable><nonDerivativeHolding>
<securityTitle><value>Common Stock</value></securityTitle>
<postTransactionAmounts><sharesOwnedFollowingTransaction><value>42</value></sharesOwnedFollowingTransaction></postTransactionAmounts>
<ownershipNature><directOrIndirectOwnership><value>D</value></directOrIndirectOwnership></ownershipNature>
</nonDerivativeHolding></nonDerivativeTable>`
		default:
			http.NotFound(w, r)

			return
		}

		_, _ = fmt.Fprintf(w, testhelper.OwnershipSubmission, accession, holding)
	}))
	defer archive.Close()

	cfg := config.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = testhelper.StartJetStream(t, "../../..")
	cfg.BaseURL = archive.URL

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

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

	db, err := store.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	seedOwnershipQueue(t, ctx, catalog, bus, old, batch, live)

	logger := slog.New(slog.DiscardHandler)
	client := archive.Client()
	gate := sec.NewRequestGate()

	backfill, err := ingest.OpenBackfill(ctx, bus, cfg.Ingest(), gate)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = backfill.Close() }()

	if err := backfill.Select(ctx, logger); err != nil {
		t.Fatal(err)
	}

	// Scheduled filings download immediately. Both historical filings wait.
	if err := edgar.RunSubmission(ctx, bus, client, edgar.SubmissionConfig{
		Directory: cfg.FilingsDirectory, UserAgent: cfg.UserAgent, BaseURL: cfg.BaseURL,
		Store: catalog, Ownership: db, RequestGate: gate, Drain: true,
	}, logger); err != nil {
		t.Fatal(err)
	}

	checkPending(t, bus, events.OwnershipHistoryDurable, 2)
	checkPending(t, bus, events.OwnershipProcessDurable, 1)

	if historical.Load() != 0 || scheduled.Load() != 1 {
		t.Fatalf("historical requests %d, scheduled %d", historical.Load(), scheduled.Load())
	}

	if failures, err := catalog.WorkFailures(ctx, "download"); err != nil || len(failures) != 1 {
		t.Fatalf("transfer must preserve failures: %v, %v", failures, err)
	}

	if err := backfill.DownloadOwnershipHistory(firstRun, client, logger); !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted download: %v", err)
	}

	// Fail only the ledger update after the retry publishes the retained filing.
	subject := events.SubjectFor(events.OwnershipHistorySubject, "4")
	if _, err := catalog.RecordWorkFailure(ctx, "download", batch, subject, []byte("{}"), errors.New("prior timeout")); err != nil {
		t.Fatal(err)
	}

	ledger, err := sql.Open("sqlite3", cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ledger.Close() }()

	if _, err := ledger.ExecContext(ctx, `CREATE TRIGGER block_resolution BEFORE UPDATE OF resolved_at ON work_failures
		WHEN OLD.last_error = 'prior timeout' AND NEW.resolved_at IS NOT NULL
		BEGIN SELECT RAISE(ABORT, 'blocked resolution'); END`); err != nil {
		t.Fatal(err)
	}

	if err := backfill.DownloadOwnershipHistory(ctx, client, logger); err == nil || !strings.Contains(err.Error(), "blocked resolution") {
		t.Fatalf("expected failure resolving download: %v", err)
	}

	acquired, err := bus.JetStream().GetLastMsg(events.StreamName, events.SubjectFor(events.OwnershipAcquiredSubject, "4"))
	if err != nil {
		t.Fatal(err)
	}

	var event events.Event
	if err := json.Unmarshal(acquired.Data, &event); err != nil || event.AccessionNumber != batch {
		t.Fatalf("expected publication before resolution: %+v, %v", event, err)
	}

	if _, err := ledger.ExecContext(ctx, "DROP TRIGGER block_resolution"); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := backfill.DownloadOwnershipHistory(ctx, client, logger); err != nil {
			t.Fatal(err)
		}
	}

	checkPending(t, bus, events.OwnershipHistoryDurable, 0)
	checkPending(t, bus, events.OwnershipProcessDurable, 3)

	if historical.Load() != 2 || scheduled.Load() != 1 {
		t.Fatalf("after resume: historical requests %d, scheduled %d", historical.Load(), scheduled.Load())
	}

	if failures, err := catalog.WorkFailures(ctx, "download"); err != nil || len(failures) != 0 {
		t.Fatalf("download failures: %v, %v", failures, err)
	}

	if err := process.DrainOwnership(ctx, bus, cfg.Processing(), catalog, logger); err != nil {
		t.Fatal(err)
	}

	company, err := db.LoadCompanyOwnership(ctx, "100")
	if err != nil || len(company.InsiderHoldings) != 1 || company.InsiderHoldings[0].Accession != batch ||
		company.InsiderHoldings[0].Amount != "42" {
		t.Fatalf("retried holding: %+v, %v", company.InsiderHoldings, err)
	}
}

func checkPending(t *testing.T, bus *events.NATS, durable string, want uint64) {
	t.Helper()

	status, err := ingest.ConsumerStatus(t.Context(), bus, durable)
	if err != nil || status.Pending != want || status.InFlight != 0 {
		t.Fatalf("%s: want %d pending and none in flight, got %+v, %v", durable, want, status, err)
	}
}

// Simulate a selection already waiting in the old shared download queue.
func seedOwnershipQueue(t *testing.T, ctx context.Context, catalog *pollingstore.Store,
	bus *events.NATS, old, batch, live string,
) {
	t.Helper()

	filings := []events.Event{
		{AccessionNumber: old, SelectionMode: "automatic"},
		{AccessionNumber: batch},
		{AccessionNumber: live, SelectionMode: "scheduled"},
	}
	for i := range filings {
		filings[i].CIK = "100"
		filings[i].FormType = "4"
		filings[i].FilingDate = "2026-02-15"
		filings[i].SourceFeed = "BATCH"
		filings[i].FilingPath = "edgar/data/100/" + filings[i].AccessionNumber + ".txt"
	}

	if _, err := polling.RecordDiscoveries(ctx, catalog, filings); err != nil {
		t.Fatal(err)
	}

	rows, err := catalog.PendingOutboxMessages(ctx)
	if err != nil || len(rows) != 3 {
		t.Fatalf("discoveries = %v, %v", rows, err)
	}

	if err := catalog.MarkOutboxPublished(ctx, rows[0].ID); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(filings[0])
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
