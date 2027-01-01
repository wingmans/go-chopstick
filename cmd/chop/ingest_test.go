package main

import (
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/appdata"
)

func TestIngestSetManifest(t *testing.T) {
	dir := appdata.Dir(t.TempDir())
	t.Setenv(appdata.EnvName, dir.Root())
	t.Setenv("CHOP_EDGAR_SET", "missing")
	t.Setenv("CHOP_EDGAR_FORM_TYPES", "10-K")

	if got := failedCommand(t, "ingest", "status", "--set=demo", "--manifest=custom.json"); !strings.Contains(got, "--set and --manifest") {
		t.Fatalf("conflicting sources: %s", got)
	}

	writeIngestFixture(t, dir.Path("sets", "demo.json"), `{
        "name":"demo","as_of":"2026-10-01","source":"fixture",
        "members":[{"cik":"0000000001","ticker":"AAA","name":"Demo"}]
    }`)
	writeIngestFixture(t, dir.Path("cache", "indexes", "master.tsv"),
		"1|Demo|10-K|2026-10-01|edgar/data/1/report.txt\n")

	writeIngestFixture(t, dir.Path("cache", "filings", "report.txt"), "cached")

	if code, _, diag := captureCommand(t, "setup", "--market"); code != 0 {
		t.Fatal(diag)
	}

	code, out, diag := captureCommand(t, "ingest", "status", "--set=demo")
	if code != 0 || !strings.Contains(out, "Yahoo prices (demo)") || !strings.Contains(out, "EDGAR (demo,") {
		t.Fatalf("ingest status: exit %d, %s, %s", code, out, diag)
	}
}
