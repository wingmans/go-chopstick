package operator

import (
	"errors"
	"io"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/daemon"
)

func TestStatusQueues(t *testing.T) {
	t.Parallel()

	status := &daemon.Status{
		HTTPAddress: "127.0.0.1:8083",
		Pipeline:    daemon.PipelineStats{Failures: 5},
		Consumers: []daemon.ConsumerStatus{
			{Name: events.SelectionDurable},
			{Name: events.SubmissionDurable},
			{Name: events.OwnershipHistoryDurable, Pending: 95737, InFlight: 1},
			{Name: events.ExtractionDurable},
			{Name: events.OwnershipProcessDurable, InFlight: 1},
		},
	}

	for _, verbose := range []bool{false, true} {
		var out strings.Builder
		if err := writeStatus(&out, status, verbose); err != nil {
			t.Fatal(err)
		}

		header, table, ok := strings.Cut(strings.TrimPrefix(out.String(), "Chop status\n\n"), "\n\n")
		if !ok || !strings.Contains(header, "failures") || !strings.Contains(header, "http://127.0.0.1:8083") {
			t.Fatalf("missing status fields: %s", out.String())
		}

		for _, field := range []string{"outbox pending", "outbox published", "stream messages", "stream bytes"} {
			if strings.Contains(header, field) != verbose {
				t.Errorf("verbose=%t, unexpected visibility for %s", verbose, field)
			}
		}

		want := `  Queue                   Remaining  In flight
  Selection                       0          0
  Downloads                       0          0
  Ownership history           95738          1
  Financial processing            0          0
  Ownership processing            1          1
`
		if verbose {
			want = `  Queue                   Remaining  In flight    Pending
  Selection                       0          0          0
  Downloads                       0          0          0
  Ownership history           95738          1      95737
  Financial processing            0          0          0
  Ownership processing            1          1          0
`
		}

		if table != want {
			t.Errorf("verbose=%t, unexpected queues: %s", verbose, table)
		}
	}
}

func TestStatusWithoutQueues(t *testing.T) {
	t.Parallel()

	status := &daemon.Status{IndexImport: &daemon.IndexImportStatus{State: "running", Phase: "scan"}}

	var out strings.Builder
	if err := writeStatus(&out, status, false); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out.String(), "Queue") || !strings.Contains(out.String(), "running (scan)") {
		t.Errorf("unexpected status: %s", out.String())
	}

	if err := writeStatus(failedWriter{}, status, true); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("write error = %v", err)
	}
}
