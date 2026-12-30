package operator

import (
	"errors"
	"io"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/daemon"
)

func TestIndexGapsAndFailureTables(t *testing.T) {
	status := daemon.IndexStatusResponse{AvailablePeriods: []string{"2025-QTR4", "2026-QTR1"}, ImportedPeriods: []string{"2025-QTR2", "2025-QTR4"}}

	var out strings.Builder
	if err := WriteIndexStatus(&out, status); err != nil ||
		!strings.Contains(out.String(), "2025-QTR4 through 2026-QTR1") || !strings.Contains(out.String(), "2025-QTR2, 2025-QTR4") {
		t.Errorf("index: %s %v", &out, err)
	}

	if err := WriteIndexStatus(failedWriter{}, status); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("index write: %v", err)
	}

	for _, rows := range [][]daemon.Failure{nil, {{Stage: "process", AccessionNumber: "0000000123-26-000001", LastError: "broken input"}}} {
		out.Reset()

		if err := WriteFailures(&out, rows); err != nil {
			t.Fatal(err)
		}

		if (len(rows) == 0) != strings.Contains(out.String(), "No unresolved") || (len(rows) > 0) != strings.Contains(out.String(), "broken input") {
			t.Errorf("failures: %s", &out)
		}

		if err := WriteFailures(failedWriter{}, rows); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("failure table write: %v", err)
		}
	}
}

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

		want += "5 queues, 0 accessions, 5 failures\n"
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
