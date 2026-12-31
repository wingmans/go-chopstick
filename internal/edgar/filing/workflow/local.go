package workflow

import (
	"context"
	"errors"
	"io"
	"os"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/ctxlog"
)

// ProcessLocalSubmissions never downloads; individual failures do not stop a batch.
func ProcessLocalSubmissions(ctx context.Context, paths []string, cfg ProcessingConfig,
) (summary ProcessingSummary, err error) {
	defer func() { summary.log(ctx, cfg.Noop) }()

	batchConfig, closeStore, err := attachAnalysisStore(ctx, cfg)
	if err != nil {
		return summary, err
	}
	defer func() { err = errors.Join(err, closeStore()) }()

	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return summary, err
		}

		result, err := ProcessSubmission(ctx, path, batchConfig)
		summary.record(ctx, path, result, err)

		if err := ctx.Err(); err != nil {
			return summary, err
		}
	}

	return summary, summary.failure()
}

// sourceNeedsPreparation also identifies legacy compressed cache files. They cannot
// be parsed before normalization, and normalization must not occur in a dry run.
func sourceNeedsPreparation(path string) (bool, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}

	if err != nil {
		return false, err
	}

	defer func() { _ = file.Close() }()

	var header [2]byte

	n, err := io.ReadFull(file, header[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return false, err
	}

	return n == 2 && header[0] == 0x1f && header[1] == 0x8b, nil
}

// ProcessLocalFilings selects local submissions from the master index for
// ordinary parsing and from cached SEC headers for forced reprocessing.
func ProcessLocalFilings(ctx context.Context, master, directory string, processing ProcessingConfig,
	filter sec.IndexFilter,
) (summary ProcessingSummary, err error) {
	defer func() { summary.log(ctx, processing.Noop) }()

	var failed ProcessingResult

	batchProcessing, closeStore, err := attachAnalysisStore(ctx, processing)
	if err != nil {
		return summary, err
	}
	defer func() { err = errors.Join(err, closeStore()) }()

	if processing.Reprocess {
		err := reprocessCache(ctx, directory, batchProcessing, filter, &summary)

		return summary, err
	}

	file, err := os.Open(master)
	if err != nil {
		return summary, err
	}

	defer func() { _ = file.Close() }()

	reader := sec.NewIndexReader(file, filter)

	for {
		if err := ctx.Err(); err != nil {
			return summary, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return summary, err
		}

		ctxlog.FromContext(ctx).Debug("selected local EDGAR filing",
			"cik", record.CIK,
			"form_type", record.FormType,
			"date_filed", record.DateFiled.Format("2006-01-02"),
			"path", record.FilingPath,
		)

		path, err := sec.LocalFilingPath(directory, record.FilingPath)
		if err != nil {
			return summary, err
		}

		_, statErr := os.Stat(path)
		if errors.Is(statErr, os.ErrNotExist) {
			ctxlog.FromContext(ctx).Warn("raw filing unavailable, extraction blocked",
				"accession", record.Accession(), "path", record.FilingPath)

			continue
		}

		if statErr != nil {
			summary.record(ctx, record.FilingPath, failed, statErr)

			continue
		}

		prepare, err := sourceNeedsPreparation(path)
		if err != nil {
			summary.record(ctx, record.FilingPath, failed, err)

			continue
		}

		if prepare {
			if processing.Noop {
				summary.record(ctx, record.FilingPath, ProcessingResult{Action: ActionPlanned, Path: path, Filing: nil}, nil)

				continue
			}

			if err := sec.NormalizeLocalFiling(path); err != nil {
				summary.record(ctx, record.FilingPath, failed, err)

				continue
			}
		}

		recordProcessing := batchProcessing
		recordProcessing.FormType = record.FormType
		recordProcessing.ExpectedAccession = record.Accession()
		result, err := ProcessSubmission(ctx, path, recordProcessing)
		summary.record(ctx, record.FilingPath, result, err)
	}

	return summary, summary.failure()
}
