package operator

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/daemon"
)

func WriteIndexStatus(output io.Writer, status daemon.IndexStatusResponse) error {
	out := bufio.NewWriter(output)
	fmt.Fprintln(out, "Chop index status")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "  %-22s%s\n", "quarterly cache", status.Directory)
	fmt.Fprintf(out, "  %-22s%s\n", "available periods",
		periodSummary(status.AvailablePeriods))
	fmt.Fprintf(out, "  %-22s%s\n", "missing periods",
		listOrNone(status.MissingPeriods))
	fmt.Fprintf(out, "  %-22s%s (%s)\n", "master index",
		status.MasterPath, status.MasterState)

	imported := periodSummary(status.ImportedPeriods)
	if len(status.ImportedPeriods) == 0 {
		imported = "none recorded"
	}

	fmt.Fprintf(out, "  %-22s%s\n", "imported periods", imported)

	if status.LastImport != nil {
		last := status.LastImport

		selection := last.Periods
		if len(selection) == 0 {
			selection = last.Files
		}

		fmt.Fprintf(out, "  %-22s%s\n", "last committed",
			last.CommittedAt.Format(time.RFC3339))
		fmt.Fprintf(out, "  %-22s%s\n", "last selection", listOrNone(selection))
		fmt.Fprintf(out, "  %-22sfiles=%d examined=%d queued=%d "+
			"duplicates=%d\n", "last result", len(last.Files),
			last.Examined, last.Queued, last.Duplicates)
	}

	if status.LastPreview != nil {
		fmt.Fprintln(out, indexPreview(*status.LastPreview))
	}

	if status.ActiveImport != nil {
		active := status.ActiveImport
		fmt.Fprintf(out, "  %-22s%s (%s)\n", "active import",
			active.State, active.Phase)
		fmt.Fprintf(out, "  %-22sfiles=%d examined=%d queued=%d "+
			"duplicates=%d\n", "active progress", active.Files, active.Examined,
			active.Queued, active.Duplicates)
	}

	fmt.Fprintf(out, "Index quarters: %d available, %d missing, %d imported\n", len(status.AvailablePeriods), len(status.MissingPeriods), len(status.ImportedPeriods))

	return out.Flush()
}

func periodSummary(periods []string) string {
	if len(periods) == 0 {
		return "none"
	}

	if periodsAreContiguous(periods) {
		if len(periods) == 1 {
			return periods[0]
		}

		return fmt.Sprintf("%s through %s (%d quarters)",
			periods[0], periods[len(periods)-1], len(periods))
	}

	return strings.Join(periods, ", ")
}

func periodsAreContiguous(periods []string) bool {
	for index := 1; index < len(periods); index++ {
		if nextPeriod(periods[index-1]) != periods[index] {
			return false
		}
	}

	return true
}

func nextPeriod(period string) string {
	var year, quarter int
	if _, err := fmt.Sscanf(period, "%d-QTR%d", &year, &quarter); err != nil {
		return ""
	}

	if quarter == 4 {
		return fmt.Sprintf("%04d-QTR1", year+1)
	}

	return fmt.Sprintf("%04d-QTR%d", year, quarter+1)
}

func listOrNone(values []string) string {
	if len(values) == 0 {
		return "none"
	}

	return strings.Join(values, ", ")
}

func WriteFailures(output io.Writer, rows []daemon.Failure) error {
	out := bufio.NewWriter(output)
	if len(rows) == 0 {
		fmt.Fprintln(out, "No unresolved pipeline failures. 0 failures shown.")

		return out.Flush()
	}

	fmt.Fprintf(out, "%-10s %-22s %-8s %-19s %s\n", "STAGE", "ACCESSION", "ATTEMPTS", "LAST FAILURE", "ERROR")

	for _, row := range rows {
		fmt.Fprintf(out, "%-10s %-22s %-8d %-19s %s\n", row.Stage,
			row.AccessionNumber, row.Attempts,
			row.LastFailedAt.Format(time.RFC3339), row.LastError)
	}

	fmt.Fprintf(out, "%d unresolved failures shown\n", len(rows))

	return out.Flush()
}
