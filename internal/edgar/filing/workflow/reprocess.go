package workflow

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"wingmans/chopstick/internal/edgar/filing/forms"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/edgar/sec"
)

// Scan the flat cache once, including submissions received before an index
// listed them. Ownership and other non-financial forms share this directory.
func reprocessCache(ctx context.Context, cfg ProcessingConfig,
	filter sec.IndexFilter, summary *ProcessingSummary,
) error {
	entries, err := os.ReadDir(cfg.FilingsDirectory)
	if err != nil {
		return fmt.Errorf("read filing cache: %w", err)
	}

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}

		name := entry.Name()
		if !entry.Type().IsRegular() || filepath.Ext(name) != ".txt" {
			continue
		}

		path := filepath.Join(cfg.FilingsDirectory, name)

		meta, compressed, err := cachedHeader(ctx, path)
		if meta.FormType != "" && !forms.SupportsFormType(meta.FormType) {
			continue
		}

		if err != nil {
			summary.record(ctx, path, ProcessingResult{}, err)

			continue
		}

		record := sec.EdgarIndex{CIK: meta.CIK, FormType: meta.FormType, FilingPath: name}
		if filter.Year != 0 || filter.FromYear != 0 || filter.ToYear != 0 || !filter.FromDate.IsZero() {
			record.DateFiled, err = time.Parse("20060102", meta.FilingDate)
			if err != nil {
				summary.record(ctx, path, ProcessingResult{}, fmt.Errorf("filing date: %w", err))

				continue
			}
		}

		if !matchesFiler(record, meta.Filers, filter) {
			continue
		}

		if compressed && !cfg.Noop {
			if err := sec.NormalizeLocalFiling(path); err != nil {
				summary.record(ctx, path, ProcessingResult{}, err)

				continue
			}
		}

		cfg.FormType = meta.FormType
		cfg.ExpectedAccession = record.Accession()
		result, err := processSubmission(ctx, path, cfg, meta)
		summary.record(ctx, path, result, err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return summary.failure()
}

// A joint filing can match any listed filer but is stored once under the first.
func matchesFiler(record sec.EdgarIndex, filers []parser.SubmissionFiler, filter sec.IndexFilter) bool {
	if len(filers) == 0 {
		return sec.MatchesIndexFilter(record, filter)
	}

	for _, filer := range filers {
		record.CIK = filer.CIK
		if sec.MatchesIndexFilter(record, filter) {
			return true
		}
	}

	return false
}

// Inspect legacy gzip headers without rewriting skipped files or dry runs.
func cachedHeader(ctx context.Context, path string) (parser.FilingMetadata, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return parser.FilingMetadata{}, false, err
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	header, err := reader.Peek(2)
	if err != nil {
		return parser.FilingMetadata{}, false, err
	}

	compressed := header[0] == 0x1f && header[1] == 0x8b
	if compressed {
		stream, err := gzip.NewReader(reader)
		if err != nil {
			return parser.FilingMetadata{}, false, err
		}
		defer stream.Close()

		reader = bufio.NewReader(stream)
	}

	meta, err := parser.ReadSubmissionHeader(ctx, reader)

	return meta, compressed, err
}
