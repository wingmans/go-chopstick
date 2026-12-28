package operator

import (
	"strings"
	"testing"
	"time"

	ownershipimporter "wingmans/chopstick/internal/edgar/ownership/importer"
)

func TestReplayProgress(t *testing.T) {
	t.Parallel()

	p := ownershipimporter.ReplayProgress{
		Scanned: 24_500, Total: 129_926,
		Processed: 21_800, Reused: 2_000, Failed: 1,
	}

	const want = "Replay 24,500/129,926 (18.9%)  processed 21,800  reused 2,000  failed 1  162.7 filings/s  elapsed 02:14  ETA 11:43"

	if got := formatReplay(p, 134*time.Second, 150); got != want {
		t.Fatalf("progress output:\n%s\nwant:\n%s", got, want)
	}
}

func TestReplayProgressOnRestartAndCompletion(t *testing.T) {
	t.Parallel()

	p := ownershipimporter.ReplayProgress{
		Scanned: 9_999, Total: 10_000,
		Reused: 9_999,
	}

	got := formatReplay(p, time.Second, 500)
	if !strings.Contains(got, "99.9%") || !strings.Contains(got, "0.0 filings/s") || !strings.HasSuffix(got, "—") {
		t.Fatalf("reuse inflated throughput or predicted ETA: %s", got)
	}

	p.Scanned, p.Unsupported = p.Total, 1

	got = formatReplay(p, 25*time.Hour+3*time.Second, 0)
	for _, want := range []string{"100.0%", "unsupported 1", "25:00:03", "ETA 00:00"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}

	if got := formatReplay(ownershipimporter.ReplayProgress{}, 0, 0); !strings.Contains(got, "No cache entries") {
		t.Fatalf("empty cache: %s", got)
	}
}
