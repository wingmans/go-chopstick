package main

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
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/testhelper"

	appconfig "wingmans/chopstick/internal/config"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestBackfillAndRebuildReuseRetainedSubmission(t *testing.T) {
	dir := appdata.Dir(t.TempDir())

	config := appconfig.Defaults(dir)
	config.NATSURL = testhelper.StartJetStream(t, "../..")

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected upstream request for %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	t.Cleanup(upstream.Close)

	client := outbound.NewClient(outbound.Config{GatewayURL: upstream.URL, Username: "fixture", Password: "fixture"}, 30*time.Second)
	now := time.Now()
	config.FromYear = now.Year()
	config.SetName, config.CIKs = "fixture", []string{"0000789019"}
	config.FormTypes = []string{"8-K"}

	config.BaseURL = upstream.URL
	if err := maintenance.Setup(t.Context(), config); err != nil {
		t.Fatal(err)
	}

	const (
		financial = "0001193125-26-191457"
		atomOnly  = "0000000001-26-000001"
	)

	archivePath := "edgar/data/789019/" + financial + ".txt"

	archives, err := sec.QuarterlyArchives(config.FromYear, now, config.BaseURL)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(config.IndexDirectory, 0o750); err != nil {
		t.Fatal(err)
	}

	for _, archive := range archives {
		line := fmt.Sprintf("789019|Microsoft|8-K|%s|%s\n", now.Format(time.DateOnly), archivePath)
		if err := os.WriteFile(filepath.Join(config.IndexDirectory, archive.FileName), []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	sample, err := os.ReadFile("../../golden/formtypes/sample_8-K.txt")
	if err != nil {
		t.Fatal(err)
	}

	filings, err := os.OpenRoot(config.FilingsDirectory)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = filings.Close() }()

	if err := filings.WriteFile(financial+".txt", sample, 0o600); err != nil {
		t.Fatal(err)
	}

	catalog, err := pollingstore.OpenExisting(t.Context(), config.PollingDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = catalog.Close() }()

	if _, err := catalog.SaveDiscoveries(t.Context(), []events.Event{{
		EventID: "filing.discovered:" + atomOnly, AccessionNumber: atomOnly, SourceFeed: "ATOM",
		FormType: "S-1", FilingDate: now.Format(time.DateOnly),
	}}); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)

	for _, run := range []struct {
		name string
		run  func() error
	}{
		{"backfill", func() error { return maintenance.Backfill(t.Context(), config, client, logger) }},
		{"rebuild", func() error { return maintenance.Rebuild(t.Context(), config, client, logger) }},
	} {
		if err := run.run(); err != nil {
			t.Fatalf("%s: %v", run.name, err)
		}

		if _, err := catalog.GetFiling(t.Context(), atomOnly); err != nil {
			t.Fatalf("%s lost the Atom-only filing: %v", run.name, err)
		}

		analysis, err := filingstore.OpenReadOnly(t.Context(), config.AnalysisDB)
		if err != nil {
			t.Fatal(err)
		}

		_, err = analysis.LoadFilingView(t.Context(), config.CIKs[0], financial)
		_ = analysis.Close()

		if err != nil {
			t.Fatalf("%s did not import the retained submission: %v", run.name, err)
		}
	}
}

func TestCanceledRebuildPreservesFilesAndStream(t *testing.T) {
	ctx := t.Context()
	cfg := appconfig.Defaults(appdata.Dir(t.TempDir()))
	cfg.NATSURL = testhelper.StartJetStream(t, "../..")
	cfg.SetName, cfg.CIKs = "fixture", []string{"0000000123"}

	if err := maintenance.Setup(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	bus, err := events.Connect(ctx, cfg.NATSURL)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	if err := bus.Publish(ctx, events.SubjectFor(events.DiscoverySubject, "10-K"), "retained", []byte("{}")); err != nil {
		t.Fatal(err)
	}

	sentinel := cfg.DataDir.Path("parsed", "keep")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	if err := maintenance.Rebuild(canceled, cfg, nil, slog.New(slog.DiscardHandler)); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled rebuild: %v", err)
	}

	for _, path := range []string{sentinel, cfg.AnalysisDB} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Errorf("lost %s: %v", path, err)
		}
	}

	info, err := bus.JetStream().StreamInfo(events.StreamName)
	if err != nil || info.State.Msgs != 1 {
		t.Errorf("lost retained stream message: %v", err)
	}
}
