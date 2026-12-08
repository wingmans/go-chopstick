package maintenance

import (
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
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/outbound"

	appconfig "wingmans/chopstick/internal/config"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

func TestBackfillAndRebuildReuseRetainedSubmission(t *testing.T) {
	t.Setenv(appdata.EnvName, t.TempDir())
	t.Setenv("EDGAR_SET", "")
	t.Setenv("EDGAR_NATS_URL", startTestJetStream(t))

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected upstream request for %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	t.Cleanup(upstream.Close)
	t.Setenv(outbound.GatewayURLEnv, upstream.URL)
	t.Setenv(outbound.GatewayUserEnv, "fixture")
	t.Setenv(outbound.GatewayPassEnv, "fixture")

	config, err := appconfig.FromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	config.FromYear = now.Year()
	config.SetName, config.CIKs = "fixture", []string{"0000789019"}
	config.FormTypes = []string{"8-K"}

	config.BaseURL = upstream.URL
	if err := Setup(t.Context(), config); err != nil {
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

	sample, err := os.ReadFile("../../../../golden/formtypes/sample_8-K.txt")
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
		{"backfill", func() error { return Backfill(t.Context(), config, logger) }},
		{"rebuild", func() error { return Rebuild(t.Context(), config, logger) }},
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

func TestResetDerivedStatePreservesRetainedInputs(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)

	removed := []string{
		"parsed/filing.json",
		"validation/report.json",
		"tmp/artifact.txt",
		"cache/indexes/master.tsv",
		"cache/indexes/import-state.json",
		"analysis.db-wal",
		"analysis.db-shm",
	}
	preserved := []string{
		"polling.db",
		"cache/filings/submission.txt",
		"cache/indexes/quarterly/2026-QTR1.tsv",
		"cache/index-zips/2026-QTR1.zip",
		"sets/test.json",
		"ownership.db",
		"market.db",
	}

	for _, name := range append(removed, preserved...) {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if err := resetDerivedState(); err != nil {
		t.Fatal(err)
	}

	for _, name := range removed {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Errorf("expected %s to be removed, got %v", name, err)
		}
	}

	for _, name := range preserved {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("expected %s to be preserved: %v", name, err)
		}
	}
}
