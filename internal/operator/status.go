package operator

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/daemon"
)

// Status reports the live ingest worker's pipeline and queues.
func Status(ctx context.Context, output io.Writer, address string, verbose bool) error {
	status, err := daemon.PipelineStatus(ctx, address)
	if err != nil {
		return err
	}

	return writeStatus(output, status, verbose)
}

func indexPreview(p daemon.IndexImportStatus) string {
	line := fmt.Sprintf("  %-22s%s files=%d examined=%d queued=%d duplicates=%d", "last preview", p.State, p.Files, p.Examined, p.Queued, p.Duplicates)
	if p.Error != "" {
		line += ": " + p.Error
	}

	return line
}

func writeStatus(output io.Writer, status *daemon.Status, verbose bool) error {
	var report strings.Builder

	fmt.Fprintln(&report, "Chop status")
	fmt.Fprintln(&report)
	fmt.Fprintf(&report, "  %-22s%s\n", "started", status.StartedAt.Format(time.RFC3339))
	fmt.Fprintf(&report, "  %-22s%s\n", "web URL", WebURL(status.HTTPAddress))
	fmt.Fprintf(&report, "  %-22s%d\n", "accessions", status.Pipeline.Accessions)
	fmt.Fprintf(&report, "  %-22s%d\n", "failures", status.Pipeline.Failures)

	if verbose {
		fmt.Fprintf(&report, "  %-22s%d\n", "outbox pending", status.Pipeline.OutboxPending)
		fmt.Fprintf(&report, "  %-22s%d\n", "outbox published", status.Pipeline.OutboxPublished)
		fmt.Fprintf(&report, "  %-22s%d\n", "stream messages", status.StreamMessages)
		fmt.Fprintf(&report, "  %-22s%d\n", "stream bytes", status.StreamBytes)
	}

	if status.LastPreview != nil {
		fmt.Fprintln(&report, indexPreview(*status.LastPreview))
	}

	if status.IndexImport != nil {
		fmt.Fprintf(&report, "  %-22s%s (%s)\n", "index import",
			status.IndexImport.State, status.IndexImport.Phase)
		fmt.Fprintf(&report, "  %-22sfiles=%d examined=%d queued=%d duplicates=%d\n",
			"import progress",
			status.IndexImport.Files, status.IndexImport.Examined,
			status.IndexImport.Queued, status.IndexImport.Duplicates)
	}

	if len(status.Consumers) > 0 {
		fmt.Fprintf(&report, "\n  %-22s %10s %10s", "Queue", "Remaining", "In flight")

		if verbose {
			fmt.Fprintf(&report, " %10s", "Pending")
		}

		fmt.Fprintln(&report)
	}

	for _, consumer := range status.Consumers {
		remaining := consumer.Pending + uint64(max(consumer.InFlight, 0))
		fmt.Fprintf(&report, "  %-22s %10d %10d", queueName(consumer.Name), remaining, consumer.InFlight)

		if verbose {
			fmt.Fprintf(&report, " %10d", consumer.Pending)
		}

		fmt.Fprintln(&report)
	}

	fmt.Fprintf(&report, "%d queues, %d accessions, %d failures\n", len(status.Consumers), status.Pipeline.Accessions, status.Pipeline.Failures)

	_, err := io.WriteString(output, report.String())

	return err
}

func queueName(durable string) string {
	switch durable {
	case events.SelectionDurable:
		return "Selection"
	case events.SubmissionDurable:
		return "Downloads"
	case events.RequestedDurable:
		return "News downloads"
	case events.OwnershipHistoryDurable:
		return "Ownership history"
	case events.ExtractionDurable:
		return "Financial processing"
	case events.OwnershipProcessDurable:
		return "Ownership processing"
	default:
		return durable
	}
}

// WebURL formats the configured web address for operator reports.
func WebURL(address string) string {
	if strings.HasPrefix(address, "http://") ||
		strings.HasPrefix(address, "https://") {
		return address
	}

	return "http://" + address
}
