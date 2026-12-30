package importer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"
)

// ReplayProgress counts all cache entries scanned, including non-ownership files.
type ReplayProgress struct {
	Summary

	Scanned, Total int
}

// Replay reads the flat submission cache, including files acquired before
// an index was available. A cache scan cannot establish index coverage.
func Replay(ctx context.Context, db *store.Store, directory string, noop bool, report func(ReplayProgress)) (ReplayProgress, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return ReplayProgress{}, fmt.Errorf("read filing cache: %w", err)
	}

	progress := ReplayProgress{Total: len(entries)}
	logger := ctxlog.FromContext(ctx)
	last := time.Now()

	for i, entry := range entries {
		progress.Scanned = i
		if err := ctx.Err(); err != nil {
			return progress, err
		}

		if report != nil && time.Since(last) >= 10*time.Second {
			report(progress)

			last = time.Now()
		}

		name := entry.Name()
		if !entry.Type().IsRegular() || filepath.Ext(name) != ".txt" {
			continue
		}

		accession, err := ownership.AccessionFromPath(name)
		if err != nil {
			continue
		}

		// The cache filename is enough to resume a completed accession.
		needed, err := db.NeedsImport(ctx, accession, ownership.ParserVersion)
		if err != nil {
			return progress, err
		}

		if !needed {
			progress.Selected++
			progress.Reused++

			continue
		}

		record, err := cachedRecord(ctx, directory, name)
		if err != nil {
			if ctx.Err() != nil {
				return progress, ctx.Err()
			}

			logger.Warn("read cached submission", "file", name, "error", err)

			progress.Failed++

			continue
		}

		if record.FormType == "" {
			continue
		}

		progress.Selected++

		if noop {
			progress.Planned++

			continue
		}

		outcome := filingOutcome(record, accession)

		decision, _, err := parseAndSave(ctx, db, directory, record, outcome, Timings{})
		if err != nil {
			return progress, fmt.Errorf("replay %s: %w", name, err)
		}

		incrementSummary(&progress.Summary, decision)
	}

	progress.Scanned = progress.Total
	if progress.Failed > 0 {
		return progress, &BatchError{Count: progress.Failed}
	}

	return progress, nil
}

func cachedRecord(ctx context.Context, directory, name string) (sec.EdgarIndex, error) {
	meta, err := parser.ReadSubmissionMetadata(ctx, filepath.Join(directory, name))
	if err != nil {
		return sec.EdgarIndex{}, err
	}

	if !ownership.RecognizesForm(meta.FormType) {
		return sec.EdgarIndex{}, nil
	}

	if meta.Accession+".txt" != name {
		return sec.EdgarIndex{}, fmt.Errorf("submission accession %q does not match filename", meta.Accession)
	}

	date, err := time.Parse("20060102", meta.FilingDate)
	if err != nil {
		return sec.EdgarIndex{}, fmt.Errorf("filing date: %w", err)
	}

	return sec.EdgarIndex{CIK: meta.CIK, FormType: meta.FormType, FilingPath: name, DateFiled: date}, nil
}
