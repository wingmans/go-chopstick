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
	"wingmans/chopstick/internal/platform/outbound"
)

func TestCombinedPriceSelection(t *testing.T) {
	root := t.TempDir()
	t.Setenv(appdata.EnvName, root)
	t.Setenv(outbound.GatewayURLEnv, "invalid")

	dir := appdata.Path("sets")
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
		Command: "sync", Sets: []string{"one", "two", "one"}, From: mustDate(t, "2026-12-15"), Through: mustDate(t, "2026-12-16"),
		DatabasePath: appdata.Path("market.db"), BatchDir: appdata.Path("batches"),
	}

	var output bytes.Buffer

	got, err := loadSecurities(cfg, &output)
	if err != nil || len(got) != 3 || got[0].Symbol != "BF-B" || got[1].Symbol != "BF-A" || got[2].Symbol != "^NDX" ||
		!strings.Contains(output.String(), "unique stocks=2, overlapping entries=2, benchmarks=1") {
		t.Fatalf("merged securities %+v, output %s, err=%v", got, &output, err)
	}

	cfg.Tickers = []string{"BF.A"}

	got, err = loadSecurities(cfg, io.Discard)
	if err != nil || len(got) != 1 || got[0].Symbol != "BF-A" {
		t.Fatalf("filtered securities %+v err=%v", got, err)
	}

	if err := Setup(t.Context(), cfg.DatabasePath, cfg.BatchDir); err != nil {
		t.Fatal(err)
	}

	writeSet("two", "BF-B", "0000000043")

	for _, test := range []struct{ name, problem string }{
		{"two", "conflicting CIKs for BF-B in one"},
		{"russell2500", "chop constituents sync --index russell2500"},
		{"../one", "--set requires"},
		{"missing", "Price set is unavailable"},
	} {
		cfg.Sets = []string{"one", test.name}

		err := Run(t.Context(), cfg, io.Discard, slog.New(slog.DiscardHandler), time.Now)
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
