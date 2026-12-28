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

// Replay reads the flat submission cache, including files acquired before
// an index was available. A cache scan cannot establish index coverage.
func Replay(ctx context.Context, db *store.Store, directory string) (Summary, error) {
	var summary Summary

	entries, err := os.ReadDir(directory)
	if err != nil {
		return summary, fmt.Errorf("read filing cache: %w", err)
	}

	logger := ctxlog.FromContext(ctx)
	last := time.Now()

	for i, entry := range entries {
		if err := ctx.Err(); err != nil {
			return summary, err
		}

		if time.Since(last) >= 10*time.Second {
			logger.Info("ownership replay", "scanned", i, "entries", len(entries),
				"processed", summary.Processed, "reused", summary.Reused, "failed", summary.Failed)

			last = time.Now()
		}

		name := entry.Name()
		if !entry.Type().IsRegular() || filepath.Ext(name) != ".txt" {
			continue
		}

		if _, err := ownership.AccessionFromPath(name); err != nil {
			continue
		}

		record, err := cachedRecord(ctx, directory, name)
		if err != nil {
			if ctx.Err() != nil {
				return summary, ctx.Err()
			}

			logger.Warn("read cached submission", "file", name, "error", err)

			summary.Failed++

			continue
		}

		if record.FormType == "" {
			continue
		}

		summary.Selected++

		decision, _, err := ProcessRetained(ctx, db, directory, record)
		if err != nil {
			return summary, fmt.Errorf("replay %s: %w", name, err)
		}

		incrementSummary(&summary, decision)
	}

	if summary.Failed > 0 {
		return summary, &BatchError{Count: summary.Failed}
	}

	return summary, nil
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
