package operator

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"

	ownershipimporter "wingmans/chopstick/internal/edgar/ownership/importer"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

type ownershipCommandConfig struct {
	cik          string
	masterPath   string
	databasePath string
	download     sec.FilingDownloadConfig
	formTypes    []string
	fromDate     time.Time
	fromYear     int
	toYear       int
	reprocess    bool
	noop         bool
}

func runOwnership(ctx context.Context, client *http.Client, cfg ownershipCommandConfig) error {
	summary, err := ImportOwnership(ctx, client,
		ownershipimporter.Config{
			MasterPath: cfg.masterPath, DatabasePath: cfg.databasePath, CIK: cfg.cik,
			Download: cfg.download, FromYear: cfg.fromYear, FromDate: cfg.fromDate,
			ToYear: cfg.toYear, FormTypes: cfg.formTypes,
			Reprocess: cfg.reprocess, Noop: cfg.noop,
		})
	ctxlog.FromContext(ctx).Info("ownership backfill summary",
		"selected", summary.Selected, "planned", summary.Planned,
		"processed", summary.Processed, "reused", summary.Reused,
		"unsupported", summary.Unsupported, "failed", summary.Failed)

	return err
}

func ReplayOwnership(ctx context.Context, output io.Writer, database, directory string) error {
	db, err := ownershipstore.OpenExisting(ctx, database)
	if err != nil {
		return ownershipstore.SetupError(database, err)
	}

	started := time.Now()
	last, scanned := started, 0
	report := func(p ownershipimporter.ReplayProgress) {
		now := time.Now()
		// Use the recent scan speed for ETA so a fast pass over reused
		// filings stops influencing it once new processing resumes.
		speed := float64(p.Scanned-scanned) / now.Sub(last).Seconds()
		ctxlog.FromContext(ctx).Info(formatReplay(p, now.Sub(started), speed))
		last, scanned = now, p.Scanned
	}

	progress, replayErr := ownershipimporter.Replay(ctx, db, directory, report)
	elapsed := time.Since(started)

	closeErr := db.Close()
	if progress.Total == 0 && replayErr != nil {
		return errors.Join(replayErr, closeErr)
	}

	_, writeErr := fmt.Fprintln(output, formatReplay(progress, elapsed, 0))

	return errors.Join(replayErr, closeErr, writeErr)
}

func formatReplay(p ownershipimporter.ReplayProgress, elapsed time.Duration, entriesPerSecond float64) string {
	if p.Total == 0 {
		return "Ownership replay\n  No cache entries found."
	}

	percent := 100 * float64(p.Scanned) / float64(p.Total)
	if p.Scanned < p.Total {
		percent = min(percent, 99.9)
	}

	eta := "—"

	switch {
	case p.Scanned == p.Total:
		eta = "00:00"
	case entriesPerSecond > 0 && p.Processed > 0:
		remaining := float64(p.Total-p.Scanned) / entriesPerSecond
		eta = replayTime(max(time.Second, time.Duration(remaining*float64(time.Second))))
	}

	var rate float64
	if elapsed > 0 {
		rate = float64(p.Processed) / elapsed.Seconds()
	}

	var out strings.Builder
	fmt.Fprintln(&out, "Ownership replay")
	fmt.Fprintf(&out, "  Progress    %9s / %s  (%.1f%%)\n", replayCount(p.Scanned), replayCount(p.Total), percent)
	fmt.Fprintf(&out, "  Processed   %9s\n", replayCount(p.Processed))
	fmt.Fprintf(&out, "  Reused      %9s\n", replayCount(p.Reused))
	fmt.Fprintf(&out, "  Failed      %9s\n", replayCount(p.Failed))

	if p.Unsupported > 0 {
		fmt.Fprintf(&out, "  Unsupported %9s\n", replayCount(p.Unsupported))
	}

	fmt.Fprintf(&out, "  Throughput  %9.1f filings/sec\n", rate)
	fmt.Fprintf(&out, "  Elapsed     %9s\n", replayTime(elapsed))
	fmt.Fprintf(&out, "  ETA         %9s", eta)

	return out.String()
}

func replayCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}

	return s
}

func replayTime(d time.Duration) string {
	seconds := int64(d.Round(time.Second) / time.Second)
	if seconds >= 3600 {
		return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}

	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func printOwnershipStatus(ctx context.Context, output io.Writer, cfg OwnershipConfig) error {
	db, err := ownershipstore.OpenReadOnly(ctx, cfg.DatabasePath)
	if err != nil {
		return ownershipstore.SetupError(cfg.DatabasePath, err)
	}
	defer func() { _ = db.Close() }()

	w := bufio.NewWriter(output)
	today := time.Now().UTC()
	from := ""

	if !cfg.FromDate.IsZero() {
		from = cfg.FromDate.Format(time.DateOnly)
	}

	if cfg.Verbose {
		rows, err := ownershipimporter.InspectCoverage(ctx, db, cfg.MasterPath, cfg.CacheDir, cfg.FromDate, today)
		if err != nil {
			return fmt.Errorf("inspect indexed ownership filings: %w", err)
		}

		printIndexedCoverage(w, rows, from)
	}

	counts, err := db.Counts(ctx, from, today.Format(time.DateOnly))
	if err != nil {
		return err
	}

	if !cfg.Verbose {
		var first, last string

		for _, row := range counts {
			if row.FirstFiled != "" && (first == "" || row.FirstFiled < first) {
				first = row.FirstFiled
			}

			last = max(last, row.LastFiled)
		}

		printOwnershipRange(w, cmp.Or(from, first), last)
	}

	if len(counts) == 0 {
		fmt.Fprintln(w, "\nNo stored ownership filings in this range.")
	} else {
		fmt.Fprintf(w, "\n  %-15s %-12s %9s\n", "All sources", "Outcome", "Count")

		for _, row := range counts {
			fmt.Fprintf(w, "  %-15s %-12s %9d\n", ownershipFamilyLabel(row.Family), row.Status, row.Count)
		}
	}

	if cfg.Verbose && from == "" {
		coverage, err := db.LatestCoverage(ctx, ownership.ParserVersion)
		if err != nil {
			return err
		}

		if len(coverage) > 0 {
			fmt.Fprintln(w, "\nLast full backfill by family")
		}

		for _, row := range coverage {
			fmt.Fprintf(w, "  %-13s %s to %s   %-8s  %d of %d processed\n",
				ownershipFamilyLabel(row.Family), row.FromDate, row.ThroughDate, row.Status, row.Processed, row.Expected)
		}
	}

	return w.Flush()
}

func printOwnershipRange(w io.Writer, first, last string) {
	fmt.Fprintln(w, "Ownership coverage")
	fmt.Fprintf(w, "  From       %s\n  Through    %s\n", cmp.Or(first, "none"), cmp.Or(last, "none"))
}

func printIndexedCoverage(w io.Writer, rows []ownershipimporter.FamilyCoverage, from string) {
	var first, last string

	for _, row := range rows {
		if row.FromDate != "" && (first == "" || row.FromDate < first) {
			first = row.FromDate
		}

		last = max(last, row.ThroughDate)
	}

	printOwnershipRange(w, cmp.Or(from, first), last)

	if last == "" {
		fmt.Fprintln(w, "\nNo matching filings in local indexes.")

		return
	}

	fmt.Fprintf(w, "\n  %-12s %9s %9s %10s %9s %9s\n", "Indexed", "Expected", "Cached", "Processed", "Pending", "Status")

	for _, r := range rows {
		pending := r.Expected - r.Processed - r.Failed - r.Unsupported
		fmt.Fprintf(w, "  %-12s %9d %9d %10d %9d %9s\n",
			ownershipFamilyLabel(r.Family), r.Expected, r.Cached, r.Processed, pending, r.Status)
	}

	fmt.Fprintf(w, "\n  %-12s %10s %9s %8s %12s %10s\n", "Indexed", "Latest", "Missing", "Failed", "Unsupported", "Raw MB")

	for _, r := range rows {
		fmt.Fprintf(w, "  %-12s %10s %9d %8d %12d %10.2f\n", ownershipFamilyLabel(r.Family),
			cmp.Or(r.ThroughDate, "none"), r.Expected-r.Cached, r.Failed, r.Unsupported, float64(r.Bytes)/1e6)
	}
}

func ownershipFamilyLabel(family string) string {
	switch family {
	case ownership.FamilyInstitutional:
		return "13F"
	case ownership.FamilyInsider:
		return "Forms 3/4/5"
	case ownership.FamilyBeneficial:
		return "13D/G"
	default:
		return family
	}
}
