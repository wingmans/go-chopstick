package process_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar/polling"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/process"
	"wingmans/chopstick/internal/testhelper"
	"wingmans/chopstick/internal/web/site"

	appconfig "wingmans/chopstick/internal/config"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func extractionQueue(t *testing.T) (appconfig.Config, *events.NATS, *pollingstore.Store) {
	t.Helper()

	ctx := t.Context()
	cfg := appconfig.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = testhelper.StartJetStream(t, "../..")

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(bus.CloseImmediately)

	catalog, err := pollingstore.OpenExisting(ctx, cfg.PollingDB)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = catalog.Close() })

	return cfg, bus, catalog
}

func TestExtractionRecordsWrongAccessionAsFailure(t *testing.T) {
	ctx := t.Context()
	cfg, bus, catalog := extractionQueue(t)
	cfg.MaxAttempts = 1

	const selected = "0001193125-26-191458"

	body, err := os.ReadFile("../../golden/formtypes/sample_8-K.txt")
	if err != nil {
		t.Fatal(err)
	}

	files, err := os.OpenRoot(cfg.FilingsDirectory)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = files.Close() }()

	if err := files.WriteFile(selected+".txt", body, 0o600); err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(events.Event{
		AccessionNumber: selected, FormType: "8-K", FilingDate: "2026-04-29",
		FilingPath: "edgar/data/789019/" + selected + ".txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := bus.Publish(ctx, events.SubjectFor(events.DownloadedSubject, "8-K"), selected, payload); err != nil {
		t.Fatal(err)
	}

	if err := process.DrainExtraction(ctx, bus, cfg.Processing(), catalog, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}

	failures, err := catalog.WorkFailures(ctx, "process")
	if err != nil || len(failures) != 1 || failures[0].AccessionNumber != selected ||
		!strings.Contains(failures[0].LastError, "0001193125-26-191457") {
		t.Fatalf("wrong filing was not recorded as failed: %+v, %v", failures, err)
	}
}

func TestExtractionDrainsPastDefectsAndKeepsReviewAfterRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	cfg, bus, catalog := extractionQueue(t)
	cfg.MaxAttempts = 3

	const (
		broken  = "0000000123-25-000001"
		missing = "0000000123-25-000002"
		good    = "0000000123-25-000003"
	)

	const root = `<xbrl xmlns="http://www.xbrl.org/2003/instance">`

	writeSubmission(t, cfg.FilingsDirectory, broken, root)
	writeSubmission(t, cfg.FilingsDirectory, good, root+"</xbrl>")

	for _, accession := range []string{broken, missing, good} {
		publishExtraction(ctx, t, bus, accession, accession)
	}

	if list := drainAndReadReview(ctx, t, cfg, bus, catalog); !strings.Contains(list, broken) || strings.Contains(list, good) {
		t.Error("review list must include only the defective filing after acknowledgement")
	}

	failures, err := catalog.WorkFailures(ctx, "process")
	if err != nil || len(failures) != 1 || failures[0].AccessionNumber != missing ||
		failures[0].Attempts != 1 ||
		!strings.Contains(failures[0].LastError, "extraction blocked for "+missing) {
		t.Errorf("expected only a missing-source failure: %+v, %v", failures, err)
	}

	db, err := filingstore.OpenReadOnly(ctx, cfg.AnalysisDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.LoadFilingView(ctx, "123", good); err != nil {
		t.Fatalf("unrelated filing: %v", err)
	}

	publishExtraction(ctx, t, bus, broken, "reuse")

	if !strings.Contains(drainAndReadReview(ctx, t, cfg, bus, catalog), broken) {
		t.Error("reuse cleared the outstanding defect")
	}

	writeSubmission(t, cfg.FilingsDirectory, broken, root+"</xbrl>")
	writeSubmission(t, cfg.FilingsDirectory, missing, root+"</xbrl>")
	publishExtraction(ctx, t, bus, broken, "repaired")

	if n, err := polling.RetryWorkFailures(ctx, catalog, "process", bus); err != nil || n != 1 {
		t.Fatalf("manual retry: %d, %v", n, err)
	}

	if list := drainAndReadReview(ctx, t, cfg, bus, catalog); strings.Contains(list, broken) || strings.Contains(list, missing) {
		t.Error("clean replay left a review open")
	}

	if view, err := db.LoadFilingView(ctx, "123", broken); err != nil || view.Counts.Status != "complete" {
		t.Fatalf("repaired filing status: %s, %v", view.Counts.Status, err)
	}

	if failures, err := catalog.WorkFailures(ctx, "process"); err != nil || len(failures) != 0 {
		t.Fatalf("failures after recovery: %+v, %v", failures, err)
	}
}

func publishExtraction(ctx context.Context, t *testing.T, bus *events.NATS, accession, id string) {
	t.Helper()

	payload, err := json.Marshal(events.Event{
		AccessionNumber: accession, FormType: "10-K", FilingDate: "2025-01-31",
		FilingPath: "edgar/data/123/" + accession + ".txt",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := bus.Publish(ctx, events.SubjectFor(events.DownloadedSubject, "10-K"), id, payload); err != nil {
		t.Fatal(err)
	}
}

func writeSubmission(t *testing.T, dir, accession, xml string) {
	t.Helper()

	text := "<SEC-DOCUMENT>" + accession + ".txt\n<SEC-HEADER>\nACCESSION NUMBER: " + accession +
		"\nCONFORMED SUBMISSION TYPE: 10-K\nCENTRAL INDEX KEY: 0000000123\nFILED AS OF DATE: 20250131\n" +
		"CONFORMED PERIOD OF REPORT: 20241231\n</SEC-HEADER>\n<DOCUMENT>\n<TYPE>XML\n<SEQUENCE>1\n" +
		"<FILENAME>test_htm.xml\n<TEXT>\n<XML>\n" + xml + "\n</XML>\n</TEXT>\n</DOCUMENT>\n</SEC-DOCUMENT>\n"
	if err := os.WriteFile(filepath.Join(dir, accession+".txt"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func drainAndReadReview(ctx context.Context, t *testing.T, cfg appconfig.Config, bus *events.NATS, catalog *pollingstore.Store) string {
	t.Helper()

	if err := process.DrainExtraction(ctx, bus, cfg.Processing(), catalog, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}

	server, err := site.Open(ctx, site.Config{AnalysisDB: cfg.AnalysisDB}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Close() }()

	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodGet, "/filings?review=1", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("review status %d", response.Code)
	}

	return response.Body.String()
}
