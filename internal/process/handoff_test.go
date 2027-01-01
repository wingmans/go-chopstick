package process_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/process"
	"wingmans/chopstick/internal/testhelper"
	"wingmans/chopstick/internal/web/site"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

func TestServicesDrainRetainedFilingsAfterIngestStops(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	cfg, bus, catalog := extractionQueue(t)
	cfg.SetName, cfg.CIKs = "fixture", []string{"0000789019"}
	cfg.MaxAttempts = 1

	const (
		financial   = "0001193125-26-191457"
		owner       = "0000000001-26-000001"
		failedOwner = "0000000001-26-000002"
	)

	sample, err := os.ReadFile("../../golden/formtypes/sample_8-K.txt")
	if err != nil {
		t.Fatal(err)
	}

	archive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch filepath.Base(r.URL.Path) {
		case financial + ".txt":
			_, _ = w.Write(sample)
		case owner + ".txt":
			_, _ = fmt.Fprintf(w, testhelper.OwnershipSubmission, owner, "")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(archive.Close)
	cfg.BaseURL = archive.URL

	filings := []events.Event{
		{AccessionNumber: financial, CIK: "0000789019", FormType: "8-K", FilingDate: "2026-04-29",
			SourceFeed: "ATOM", FilingPath: "edgar/data/789019/" + financial + ".txt"},
		{AccessionNumber: owner, CIK: "0000000100", FormType: "4", FilingDate: "2026-02-15",
			SourceFeed: "ATOM", FilingPath: "edgar/data/100/" + owner + ".txt"},
		{AccessionNumber: failedOwner, CIK: "0000000100", FormType: "4", FilingDate: "2026-02-15",
			SourceFeed: "ATOM", FilingPath: "edgar/data/100/" + failedOwner + ".txt"},
	}
	if _, err := polling.RecordDiscoveries(ctx, catalog, filings); err != nil {
		t.Fatal(err)
	}

	if err := polling.PublishPending(ctx, catalog, bus); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)

	job, err := ingest.OpenBackfill(ctx, bus, cfg.Ingest(), sec.NewRequestGate())
	if err != nil {
		t.Fatal(err)
	}

	err = job.Select(ctx, logger)
	if err == nil {
		err = job.Download(ctx, archive.Client(), logger)
	}

	if err := errors.Join(err, job.Close()); err != nil {
		t.Fatal(err)
	}

	archive.Close()

	failures, err := catalog.WorkFailures(ctx, "download")
	if err != nil || len(failures) != 1 || failures[0].AccessionNumber != failedOwner {
		t.Fatalf("download failures: %+v, %v", failures, err)
	}

	if _, err := os.Stat(filepath.Join(cfg.FilingsDirectory, failedOwner+".txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed download left a final file: %v", err)
	}

	// The raw filing must already be viewable before processing starts.
	viewer, err := site.Open(ctx, site.Config{
		DataDir: cfg.DataDir.Root(), ParsedDir: cfg.ParsedDirectory,
		AnalysisDB: cfg.AnalysisDB, OwnershipDB: cfg.OwnershipDB, PollingDB: cfg.PollingDB,
	}, nil, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = viewer.Close() }()

	page := httptest.NewRecorder()
	viewer.ServeHTTP(page, httptest.NewRequestWithContext(ctx, http.MethodGet, "/viewer/0000789019/"+financial+"/", nil))

	if page.Code != http.StatusOK {
		t.Fatalf("cached filing before processing: HTTP %d", page.Code)
	}

	if err := process.DrainExtraction(ctx, bus, cfg.Processing(), catalog, logger); err != nil {
		t.Fatal(err)
	}

	if err := process.DrainOwnership(ctx, bus, cfg.Processing(), catalog, logger); err != nil {
		t.Fatal(err)
	}

	analysis, err := filingstore.OpenReadOnly(ctx, cfg.AnalysisDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = analysis.Close() }()

	if _, err := analysis.LoadFilingView(ctx, "0000789019", financial); err != nil {
		t.Fatal(err)
	}

	ownership, err := ownershipstore.OpenReadOnly(ctx, cfg.OwnershipDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ownership.Close() }()

	completed, err := ownership.Status(ctx, owner)
	if err != nil || completed.Status != "processed" {
		t.Fatalf("retained Form 4: %+v, %v", completed, err)
	}
}
