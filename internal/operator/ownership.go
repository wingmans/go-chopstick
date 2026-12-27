package operator

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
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
	fromYear     int
	toYear       int
	reprocess    bool
	noop         bool
}

func runOwnership(ctx context.Context, client *http.Client, cfg ownershipCommandConfig) error {
	summary, err := ImportOwnership(ctx, client,
		ownershipimporter.Config{
			MasterPath: cfg.masterPath, DatabasePath: cfg.databasePath, CIK: cfg.cik,
			Download: cfg.download, FromYear: cfg.fromYear,
			ToYear: cfg.toYear, FormTypes: cfg.formTypes,
			Reprocess: cfg.reprocess, Noop: cfg.noop,
		})
	ctxlog.FromContext(ctx).Info("ownership backfill summary",
		"selected", summary.Selected, "planned", summary.Planned,
		"processed", summary.Processed, "reused", summary.Reused,
		"unsupported", summary.Unsupported, "failed", summary.Failed)

	return err
}

func printOwnershipStatus(ctx context.Context, output io.Writer, cfg OwnershipConfig) error {
	coverage, counts, err := OwnershipStatus(ctx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("inspect ownership database: %w", err)
	}

	writer := bufio.NewWriter(output)
	if len(coverage) == 0 {
		fmt.Fprintln(writer, "No ownership completion runs recorded.")
	} else {
		for _, row := range coverage {
			fmt.Fprintf(writer,
				"%-13s %-8s %s through %s: %d expected, %d processed, "+
					"%d failed, %d unsupported\n",
				ownershipFamilyLabel(row.Family), row.Status,
				row.FromDate, row.ThroughDate, row.Expected, row.Processed,
				row.Failed, row.Unsupported)
		}
	}

	if len(counts) > 0 {
		fmt.Fprintln(writer, "\nDurable filing outcomes:")

		for _, count := range counts {
			fmt.Fprintf(writer, "%-13s %-11s %d\n",
				ownershipFamilyLabel(count.Family), count.Status, count.Count)
		}
	}

	if cfg.MasterPath != "" {
		db, err := ownershipstore.OpenReadOnly(ctx, cfg.DatabasePath)
		if err != nil {
			return err
		}
		defer func() { _ = db.Close() }()

		today := time.Now().UTC()

		rows, err := ownershipimporter.InspectCoverage(ctx, db, cfg.MasterPath, cfg.CacheDir, today)
		if err != nil {
			return fmt.Errorf("inspect indexed ownership filings: %w", err)
		}

		fmt.Fprintf(writer, "\nTwo-quarter ownership coverage from %s (local indexes)\n",
			ownership.AutomaticStart(today).Format(time.DateOnly))

		for _, row := range rows {
			fmt.Fprintf(writer, "%-13s %-8s %d expected, latest indexed filing %s\n",
				ownershipFamilyLabel(row.Family), row.Status, row.Expected, cmp.Or(row.ThroughDate, "none"))
			fmt.Fprintf(writer, "  Raw files    %d cached (%.2f MB), %d missing\n",
				row.Cached, float64(row.Bytes)/1e6, row.Expected-row.Cached)
			fmt.Fprintf(writer, "  Processing   %d processed, %d failed, %d unsupported, %d pending\n",
				row.Processed, row.Failed, row.Unsupported, row.Expected-row.Processed-row.Failed-row.Unsupported)
		}
	}

	return writer.Flush()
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
