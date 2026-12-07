// Package importer coordinates ownership downloads, parsing, and
// completion accounting.
package importer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"wingman.com/chopstick/internal/edgar/ownership"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/edgar/sec"
	"wingman.com/chopstick/internal/platform/ctxlog"
)

// Config controls one streaming ownership import and completion pass.
type Config struct {
	MasterPath   string
	DatabasePath string
	Download     sec.FilingDownloadConfig
	FromYear     int
	ToYear       int
	FormTypes    []string
	Reprocess    bool
	Noop         bool
	Limit        int
}

// Summary reports workflow decisions. Selected counts index rows, while all
// other fields count processing decisions after durable accession deduplication.
type Summary struct {
	Selected    int
	Processed   int
	Reused      int
	Unsupported int
	Failed      int
	Planned     int
}

// Timings records the serial phases used to handle one ownership filing.
type Timings struct {
	Lookup   time.Duration
	Download time.Duration
	Parse    time.Duration
	Store    time.Duration
}

// BatchError reports a completed batch with one or more filing failures.
type BatchError struct {
	Count int
}

func (failure *BatchError) Error() string {
	return fmt.Sprintf("%d ownership filings failed", failure.Count)
}

// Decision describes the durable result of processing one candidate.
type Decision int

const (
	DecisionProcessed Decision = iota
	DecisionReused
	DecisionUnsupported
	DecisionFailed
)

func (decision Decision) String() string {
	switch decision {
	case DecisionProcessed:
		return "processed"
	case DecisionReused:
		return "reused"
	case DecisionUnsupported:
		return "unsupported"
	case DecisionFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// Run processes every recognized ownership form in the selected index range.
func Run(ctx context.Context, client *http.Client,
	config Config,
) (Summary, error) {
	var summary Summary
	if err := validateConfig(config); err != nil {
		return summary, err
	}

	var store *ownershipstore.Store

	if !config.Noop {
		var err error

		store, err = ownershipstore.OpenExisting(ctx, config.DatabasePath)
		if err != nil {
			return summary, ownershipstore.SetupError(config.DatabasePath, err)
		}

		defer func() { _ = store.Close() }()
	}

	file, err := os.Open(config.MasterPath)
	if err != nil {
		return summary, fmt.Errorf("open ownership master index: %w", err)
	}
	defer func() { _ = file.Close() }()

	if config.Noop {
		return plan(ctx, file, config)
	}

	downloader, err := sec.NewFilingDownloader(client, config.Download)
	if err != nil {
		return summary, err
	}

	session, err := store.BeginImportSession(ctx)
	if err != nil {
		return summary, err
	}
	defer func() { _ = session.Close(context.WithoutCancel(ctx)) }()

	started := time.Now().UTC()
	reader := sec.NewIndexReader(file, sec.IndexFilter{
		FromYear: config.FromYear, ToYear: config.ToYear,
	})
	enabled := enabledForms(config.FormTypes)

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

		form := ownership.NormalizeFormType(record.FormType)
		if !ownership.RecognizesForm(form) ||
			(len(enabled) > 0 && !enabled[form]) {
			continue
		}

		if config.Limit > 0 && summary.Selected >= config.Limit {
			break
		}

		summary.Selected++

		result, err := process(ctx, store, session, downloader, config, record)
		if err != nil {
			return summary, err
		}

		incrementSummary(&summary, result)
	}

	if len(config.FormTypes) == 0 && config.Limit == 0 {
		if err := recordCoverage(ctx, store, config, started); err != nil {
			return summary, err
		}
	}

	if summary.Failed > 0 {
		return summary, &BatchError{Count: summary.Failed}
	}

	return summary, nil
}

func process(ctx context.Context, store *ownershipstore.Store, session *ownershipstore.ImportSession,
	downloader *sec.FilingDownloader, config Config, record sec.EdgarIndex,
) (Decision, error) {
	accession, err := ownership.AccessionFromPath(record.FilingPath)
	if err != nil {
		return DecisionFailed, err
	}

	firstSeen, err := session.MarkSeen(ctx, accession)
	if err != nil {
		return DecisionFailed, err
	}

	if !firstSeen {
		return DecisionReused, nil
	}

	return ProcessOne(ctx, store, downloader, config, record)
}

// ProcessOne processes one recognized ownership event without batch-local
// deduplication. Durable accession state still makes the operation idempotent.
func ProcessOne(ctx context.Context, store *ownershipstore.Store,
	downloader *sec.FilingDownloader, config Config,
	record sec.EdgarIndex,
) (Decision, error) {
	decision, _, err := ProcessOneWithTimings(ctx, store, downloader, config, record)

	return decision, err
}

// ProcessOneWithTimings processes one ownership event and reports its phase
// timings without changing the filing transaction or decision semantics.
func ProcessOneWithTimings(ctx context.Context, store *ownershipstore.Store,
	downloader *sec.FilingDownloader, config Config,
	record sec.EdgarIndex,
) (Decision, Timings, error) {
	var timings Timings

	outcome, needed, err := prepareOutcome(ctx, store, record, config.Reprocess, &timings)
	if err != nil {
		return DecisionFailed, timings, err
	}

	if !needed {
		return DecisionReused, timings, nil
	}

	started := time.Now()
	if err := downloader.Download(ctx, record); err != nil {
		timings.Download = time.Since(started)

		started = time.Now()
		failureErr := recordFailure(ctx, store, record, outcome, err)
		timings.Store = time.Since(started)

		return DecisionFailed, timings, failureErr
	}

	timings.Download = time.Since(started)

	return parseAndSave(ctx, store, config.Download.Directory, record, outcome, timings)
}

// ProcessRetained applies an acquisition outcome using the local filing cache.
func ProcessRetained(ctx context.Context, store *ownershipstore.Store, directory string,
	record sec.EdgarIndex, acquisitionError string,
) (Decision, Timings, error) {
	var timings Timings

	outcome, needed, err := prepareOutcome(ctx, store, record, false, &timings)
	if err != nil {
		return DecisionFailed, timings, err
	}

	if !needed {
		return DecisionReused, timings, nil
	}

	if acquisitionError != "" {
		started := time.Now()
		err := recordFailure(ctx, store, record, outcome, errors.New(acquisitionError))
		timings.Store = time.Since(started)

		return DecisionFailed, timings, err
	}

	path, err := sec.LocalFilingPath(directory, record.FilingPath)
	if err != nil {
		return DecisionFailed, timings, err
	}

	if _, err := os.Stat(path); err != nil {
		return DecisionFailed, timings, fmt.Errorf("read retained ownership filing: %w", err)
	}

	return parseAndSave(ctx, store, directory, record, outcome, timings)
}

func prepareOutcome(ctx context.Context, store *ownershipstore.Store,
	record sec.EdgarIndex, reprocess bool, timings *Timings,
) (ownershipstore.Outcome, bool, error) {
	form := ownership.NormalizeFormType(record.FormType)
	if !ownership.RecognizesForm(form) {
		return ownershipstore.Outcome{}, false, fmt.Errorf(
			"form %q is not a recognized ownership form", record.FormType)
	}

	accession, err := ownership.AccessionFromPath(record.FilingPath)
	if err != nil {
		return ownershipstore.Outcome{}, false, err
	}

	family, _ := ownership.Family(form)

	outcome := ownershipstore.Outcome{
		Accession: accession, FormType: form, Family: family,
		FilingDate:    record.DateFiled.Format("2006-01-02"),
		SourcePath:    record.FilingPath,
		ParserVersion: ownership.ParserVersion,
	}

	if !reprocess {
		started := time.Now()
		needsImport, err := store.NeedsImport(ctx, accession,
			ownership.ParserVersion)

		timings.Lookup = time.Since(started)

		if err != nil {
			return ownershipstore.Outcome{}, false, err
		}

		if !needsImport {
			return outcome, false, nil
		}
	}

	return outcome, true, nil
}

func parseAndSave(ctx context.Context, store *ownershipstore.Store, directory string,
	record sec.EdgarIndex, outcome ownershipstore.Outcome, timings Timings,
) (Decision, Timings, error) {
	path, err := sec.LocalFilingPath(directory,
		record.FilingPath)
	if err != nil {
		return DecisionFailed, timings, err
	}

	outcome.SourcePath = path

	started := time.Now()
	filing, err := ownership.Parse(ctx, path)
	timings.Parse = time.Since(started)
	outcome.SourceSHA256 = filing.SourceSHA256

	outcome.ReportDate = filing.ReportDate
	if errors.Is(err, ownership.ErrUnsupported) {
		outcome.Status = "unsupported"
		outcome.Diagnostic = err.Error()

		started = time.Now()
		storeErr := store.RecordOutcome(ctx, outcome)
		timings.Store = time.Since(started)

		return DecisionUnsupported, timings, storeErr
	}

	if err != nil {
		started = time.Now()
		failureErr := recordFailure(ctx, store, record, outcome, err)
		timings.Store = time.Since(started)

		return DecisionFailed, timings, failureErr
	}

	if filing.Accession != outcome.Accession || filing.FormType != outcome.FormType {
		err := fmt.Errorf(
			"index identity %s %s does not match submission %s %s",
			outcome.Accession, outcome.FormType, filing.Accession, filing.FormType)

		started = time.Now()
		failureErr := recordFailure(ctx, store, record, outcome, err)
		timings.Store = time.Since(started)

		return DecisionFailed, timings, failureErr
	}

	started = time.Now()
	if err := store.Save(ctx, filing); err != nil {
		timings.Store = time.Since(started)

		return DecisionFailed, timings, err
	}

	timings.Store = time.Since(started)

	return DecisionProcessed, timings, nil
}

func recordFailure(ctx context.Context, store *ownershipstore.Store,
	record sec.EdgarIndex, outcome ownershipstore.Outcome,
	filingErr error,
) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	outcome.Status, outcome.Diagnostic = "failed", filingErr.Error()
	if err := store.RecordOutcome(ctx, outcome); err != nil {
		return errors.Join(filingErr, err)
	}

	logFailure(ctx, record, filingErr)

	return nil
}

func incrementSummary(summary *Summary, result Decision) {
	switch result {
	case DecisionProcessed:
		summary.Processed++
	case DecisionReused:
		summary.Reused++
	case DecisionUnsupported:
		summary.Unsupported++
	case DecisionFailed:
		summary.Failed++
	}
}

func plan(ctx context.Context, source io.Reader,
	config Config,
) (Summary, error) {
	var summary Summary

	seen := make(map[string]struct{})
	reader := sec.NewIndexReader(source, sec.IndexFilter{
		FromYear: config.FromYear, ToYear: config.ToYear,
	})
	enabled := enabledForms(config.FormTypes)

	for {
		if err := ctx.Err(); err != nil {
			return summary, err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return summary, nil
		}

		if err != nil {
			return summary, err
		}

		form := ownership.NormalizeFormType(record.FormType)
		if !ownership.RecognizesForm(form) ||
			(len(enabled) > 0 && !enabled[form]) {
			continue
		}

		if config.Limit > 0 && summary.Selected >= config.Limit {
			return summary, nil
		}

		summary.Selected++

		accession, err := ownership.AccessionFromPath(record.FilingPath)
		if err != nil {
			return summary, err
		}

		if _, duplicate := seen[accession]; duplicate {
			continue
		}

		seen[accession] = struct{}{}
		summary.Planned++
	}
}

func validateConfig(config Config) error {
	if strings.TrimSpace(config.MasterPath) == "" {
		return errors.New("ownership master index path is required")
	}

	if strings.TrimSpace(config.DatabasePath) == "" && !config.Noop {
		return errors.New("ownership database path is required")
	}

	if config.FromYear != 0 && config.FromYear < sec.EarliestPipelineYear {
		return fmt.Errorf("ownership start year must be %d or later",
			sec.EarliestPipelineYear)
	}

	if config.ToYear != 0 && config.ToYear < sec.EarliestPipelineYear {
		return fmt.Errorf("ownership end year must be %d or later",
			sec.EarliestPipelineYear)
	}

	if config.FromYear != 0 && config.ToYear != 0 &&
		config.FromYear > config.ToYear {
		return errors.New("ownership start year is after end year")
	}

	for _, form := range config.FormTypes {
		if !ownership.RecognizesForm(form) {
			return fmt.Errorf("unrecognized ownership form %q", form)
		}
	}

	return nil
}

func enabledForms(forms []string) map[string]bool {
	if len(forms) == 0 {
		return nil
	}

	result := make(map[string]bool, len(forms))
	for _, form := range forms {
		result[ownership.NormalizeFormType(form)] = true
	}

	return result
}

func recordCoverage(ctx context.Context, store *ownershipstore.Store,
	config Config, started time.Time,
) error {
	fromDate := ""
	if config.FromYear != 0 {
		fromDate = fmt.Sprintf("%04d-01-01", config.FromYear)
	}

	throughDate := time.Now().UTC().Format("2006-01-02")
	if config.ToYear != 0 {
		throughDate = fmt.Sprintf("%04d-12-31", config.ToYear)
	}

	counts, err := store.Counts(ctx, fromDate, throughDate)
	if err != nil {
		return err
	}

	byFamily := make(map[string]map[string]int64)
	for _, count := range counts {
		if byFamily[count.Family] == nil {
			byFamily[count.Family] = make(map[string]int64)
		}

		byFamily[count.Family][count.Status] = count.Count
	}

	now := time.Now().UTC()

	for _, family := range []string{
		ownership.FamilyInstitutional, ownership.FamilyInsider,
		ownership.FamilyBeneficial,
	} {
		values := byFamily[family]
		processed := values["processed"]
		failed := values["failed"]
		unsupported := values["unsupported"]

		status := "complete"
		if failed > 0 {
			status = "partial"
		}

		if err := store.SaveCoverage(ctx, ownershipstore.Coverage{
			Family: family, FromDate: fromDate, ThroughDate: throughDate,
			Version:   ownership.ParserVersion,
			Expected:  processed + failed + unsupported,
			Processed: processed, Failed: failed, Unsupported: unsupported,
			Status: status, StartedAt: started, CompletedAt: now,
		}); err != nil {
			return err
		}
	}

	return nil
}

func logFailure(ctx context.Context, record sec.EdgarIndex, err error) {
	ctxlog.FromContext(ctx).Warn("ownership filing failed",
		"path", record.FilingPath, "form_type", record.FormType,
		"error", err)
}
