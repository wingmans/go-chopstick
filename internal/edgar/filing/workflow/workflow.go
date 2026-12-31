package workflow

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"
)

// ProcessFilings streams the filtered index, ensures local source files, then
// reuses or rebuilds parsed results. Download-only APIs remain available separately.
func ProcessFilings(ctx context.Context, client *http.Client, master string, download sec.FilingDownloadConfig,
	processing ProcessingConfig, filter sec.IndexFilter,
) (summary ProcessingSummary, err error) {
	defer func() { summary.log(ctx, download.Noop) }()

	if processing.Directory == "" {
		return summary, errors.New("parsed directory is required")
	}

	processing.FilingsDirectory, processing.Noop = download.Directory, download.Noop

	batchProcessing, closeStore, err := attachAnalysisStore(ctx, processing)
	if err != nil {
		return summary, err
	}
	defer func() { err = errors.Join(err, closeStore()) }()

	file, err := os.Open(master)
	if err != nil {
		return summary, err
	}

	defer func() { _ = file.Close() }()

	downloader, err := sec.NewFilingDownloader(client, download)
	if err != nil {
		return summary, err
	}

	process := func(record sec.EdgarIndex) {
		ctxlog.FromContext(ctx).Debug("selected EDGAR filing",
			"cik", record.CIK,
			"form_type", record.FormType,
			"date_filed", record.DateFiled.Format("2006-01-02"),
			"path", record.FilingPath,
		)

		recordProcessing := batchProcessing
		recordProcessing.FormType = record.FormType
		recordProcessing.ExpectedAccession = record.Accession()
		result, err := processIndexRecord(ctx, downloader, download.Directory, recordProcessing, record)
		summary.record(ctx, record.FilingPath, result, err)
	}

	reader := sec.NewIndexReader(file, filter)
	if filter.Accessions != nil {
		records, err := resolveAccessions(ctx, reader, filter.Accessions)
		if err != nil {
			return summary, err
		}

		for _, record := range records {
			if err := ctx.Err(); err != nil {
				return summary, err
			}

			process(record)
		}
	} else {
		for ctx.Err() == nil {
			record, err := reader.Next()
			if errors.Is(err, io.EOF) {
				break
			}

			if err != nil {
				return summary, err
			}

			process(record)
		}
	}

	if err := ctx.Err(); err != nil {
		return summary, err
	}

	return summary, summary.failure()
}

// Resolve a finite list before the first download. Only matching records
// are buffered, and repeated index rows count once per accession.
func resolveAccessions(ctx context.Context, reader *sec.IndexReader, requested map[string]struct{}) ([]sec.EdgarIndex, error) {
	pending := maps.Clone(requested)
	records := make([]sec.EdgarIndex, 0, len(pending))

	for len(pending) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("accessions not found with these filters: %s", strings.Join(slices.Sorted(maps.Keys(pending)), ", "))
		}

		if err != nil {
			return nil, err
		}

		number := record.Accession()
		if _, ok := pending[number]; ok {
			records = append(records, record)

			delete(pending, number)
		}
	}

	return records, nil
}

func processIndexRecord(ctx context.Context, downloader *sec.FilingDownloader, directory string,
	processing ProcessingConfig, record sec.EdgarIndex,
) (ProcessingResult, error) {
	var result ProcessingResult

	started := time.Now()

	if err := downloader.Download(ctx, record); err != nil {
		return result, err
	}

	path, err := sec.LocalFilingPath(directory, record.FilingPath)
	if err != nil {
		return result, err
	}

	if processing.Noop {
		prepare, err := sourceNeedsPreparation(path)
		if err != nil {
			return result, err
		}

		if prepare {
			result.Action = ActionPlanned
			ctxlog.FromContext(ctx).Info("would process after downloading or normalizing source",
				"path", record.FilingPath, "filename", filepath.Base(path), "action", result.Action,
				"form_type", processing.FormType,
				"duration_ms", time.Since(started).Milliseconds())

			return result, nil
		}
	}

	return ProcessSubmission(ctx, path, processing)
}
