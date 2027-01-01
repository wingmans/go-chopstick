package prices

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestCombinedPriceSelection(t *testing.T) {
	root := t.TempDir()

	dir := appdata.Dir(root).Path("sets")
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}

	writeSet := func(name, first, cik string) {
		t.Helper()

		const manifest = `{"name":%q,"as_of":"2026-12-16","source":"test","benchmark":"^NDX","members":[
			{"ticker":%q,"name":"Class B","cik":%q},
			{"ticker":"BF-A","name":"Class A","cik":"0000000042"}]}`
		if err := os.WriteFile(filepath.Join(dir, name+".json"), fmt.Appendf(nil, manifest, name, first, cik), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeSet("one", "BF.B", "0000000042")
	writeSet("two", "BF-B", "0000000042")

	cfg := Config{
		DataDir: appdata.Dir(root),
		Command: "sync", Sets: []string{"one", "two", "one"}, From: mustDate(t, "2026-12-15"), Through: mustDate(t, "2026-12-16"),
		DatabasePath: appdata.Dir(root).Path("market.db"), BatchDir: appdata.Dir(root).Path("batches"),
	}

	var output, diag bytes.Buffer

	got, _, err := loadSecurities(cfg, &output, &diag)
	if err != nil || len(got) != 3 || got[0].Symbol != "BF-B" || got[1].Symbol != "BF-A" || got[2].Symbol != "^NDX" ||
		!strings.Contains(output.String(), "unique stocks=2, overlapping entries=2, benchmarks=1") {
		t.Fatalf("merged securities %+v, output %s, err=%v", got, &output, err)
	}

	cfg.Tickers = []string{"BF.A"}

	got, _, err = loadSecurities(cfg, io.Discard, io.Discard)
	if err != nil || len(got) != 1 || got[0].Symbol != "BF-A" {
		t.Fatalf("filtered securities %+v err=%v", got, err)
	}

	if err := Setup(t.Context(), cfg.DatabasePath, cfg.BatchDir); err != nil {
		t.Fatal(err)
	}

	writeSet("two", "BF-B", "0000000043")

	checkConflictingIssuerStatus(t, cfg)

	for _, names := range [][]string{{"one", "two", "one"}, {"two", "one", "two"}} {
		cfg.Sets = names
		cfg.Tickers = []string{"BF.A", "BF.B"}

		output.Reset()
		diag.Reset()

		got, _, err := loadSecurities(cfg, &output, &diag)
		if err != nil || len(got) != 1 || got[0].Symbol != "BF-A" ||
			!strings.Contains(diag.String(), "skipped 1") || !strings.Contains(diag.String(), "BF-B") {
			t.Errorf("mixed %v: %+v %s %v", names, got, &output, err)
		}

		cfg.Tickers = []string{"BF.A"}
		if got, _, err := loadSecurities(cfg, io.Discard, io.Discard); err != nil || len(got) != 1 || got[0].Symbol != "BF-A" {
			t.Errorf("unaffected: %+v %v", got, err)
		}

		cfg.Tickers = []string{"BF.B"}

		output.Reset()
		diag.Reset()

		if err := Run(t.Context(), cfg, nil, &output, &diag, slog.New(slog.DiscardHandler), time.Now); err != nil ||
			!strings.Contains(diag.String(), "skipped 1") || !strings.HasSuffix(output.String(), "skipped 1: BF-B\n") {
			t.Errorf("conflicts only: %s %v", &output, err)
		}
	}

	cfg.Sets = []string{"one", "two"}

	cfg.Tickers = []string{"BF.A"}
	for _, command := range []string{"fetch", "repair", "reprocess"} {
		cfg.Command = command

		err := Run(t.Context(), cfg, nil, io.Discard, io.Discard, slog.New(slog.DiscardHandler), time.Now)
		if err == nil || !strings.Contains(err.Error(), "conflicting CIKs for BF-B in one") {
			t.Errorf("%s should reject conflicting issuers, got %v", command, err)
		}
	}

	cfg.Command = "sync"
	for _, test := range []struct{ name, problem string }{
		{"russell2500", "chop constituents sync --index russell2500"},
		{"../one", "--set requires"},
		{"missing", "Price set is unavailable"},
	} {
		cfg.Sets = []string{"one", test.name}

		err := Run(t.Context(), cfg, nil, io.Discard, io.Discard, slog.New(slog.DiscardHandler), time.Now)
		if err == nil || !strings.Contains(err.Error(), test.problem) {
			t.Errorf("sets %v: %v", cfg.Sets, err)
		}
	}

	history, err := OpenHistory(t.Context(), cfg.DatabasePath, Provider)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = history.Close() }()

	if found, err := history.Search(t.Context(), "BF"); err != nil || len(found) != 0 {
		t.Fatalf("registered securities after failed selection: %+v, %v", found, err)
	}
}

func checkConflictingIssuerStatus(t *testing.T, status Config) {
	t.Helper()

	var output, diag bytes.Buffer

	status.Command = "status"
	status.Tickers = []string{"BF.B"}

	for _, names := range [][]string{{"one", "two"}, {"two", "one"}} {
		status.Sets = names

		got, _, err := loadSecurities(status, io.Discard, io.Discard)
		if err != nil || len(got) != 1 || got[0].Symbol != "BF-B" || got[0].CIK != "" || got[0].Name != "" {
			t.Fatalf("status chose an issuer for %v: %+v err=%v", names, got, err)
		}

		output.Reset()
		diag.Reset()

		if err := Run(t.Context(), status, nil, &output, &diag, slog.New(slog.DiscardHandler), time.Now); err != nil {
			t.Fatal(err)
		}

		if strings.Count(diag.String(), "Warning: conflicting CIKs for BF-B") != 1 ||
			!strings.Contains(diag.String(), `one ("0000000042")`) ||
			!strings.Contains(diag.String(), `two ("0000000043")`) {
			t.Errorf("diagnostics: %s", &diag)
		}

		if strings.Contains(output.String(), "Warning:") {
			t.Errorf("diagnostic on stdout: %s", &output)
		}

		for _, want := range []string{
			"BF-B bootstrap", "1 of 1 selected symbols require work",
		} {
			if !strings.Contains(output.String(), want) {
				t.Errorf("missing %q in %s", want, &output)
			}
		}
	}
}

func TestSetManifestRejectsPathsAndMissingSets(t *testing.T) {
	dir := appdata.Dir(t.TempDir())
	if _, err := SetManifestPath(dir, "../demo"); err == nil || !strings.Contains(err.Error(), "set name") {
		t.Fatalf("unsafe set: %v", err)
	}

	if _, err := SetManifestPath(dir, "missing"); err == nil || !strings.Contains(err.Error(), "missing.json") {
		t.Fatalf("missing set: %v", err)
	}
}
