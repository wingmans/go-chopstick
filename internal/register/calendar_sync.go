package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"

	polling "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

type CalendarScope struct {
	From, MasterPath, PollingDB, CacheDir string
	CIKs                                  []string
}

type calendarFiling struct {
	accession, form, date, path string
	company                     calendar.Company
	indexed                     bool
}

var calendarAccession = regexp.MustCompile(`^[0-9]{10}-[0-9]{2}-[0-9]{6}$`)

type calendarCount struct {
	indexed, cached, missing, done, empty, review, failed int
}

// CalendarStatus inventories filing metadata and reports retained outcomes.
func (r Register) CalendarStatus(ctx context.Context, scope CalendarScope, output io.Writer) error {
	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}
	defer func() { _ = db.Close() }()

	return runCalendar(ctx, db, dbgen.New(db), scope, nil, true, output)
}

// ImportCalendar acquires pending filings. A nil downloader imports offline.
func (r Register) ImportCalendar(ctx context.Context, scope CalendarScope, downloader *sec.FilingDownloader, output io.Writer) error {
	if err := validateCalendarScope(scope); err != nil {
		return err
	}

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	lock, err := appdata.AcquireLock(filepath.Join(filepath.Dir(r.Database), "register-calendar.lock"))
	if err != nil {
		return fmt.Errorf("lock calendar import: %w", err)
	}
	defer func() { _ = lock.Close() }()

	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		return err
	}

	defer func() { _ = queries.Close() }()

	return runCalendar(ctx, db, queries, scope, downloader, false, output)
}

func validateCalendarScope(scope CalendarScope) error {
	if !validDate(scope.From) || len(scope.CIKs) == 0 {
		return fmt.Errorf("%w: calendar requires a YYYY-MM-DD start date and at least one CIK", ErrInput)
	}

	return nil
}

func runCalendar(ctx context.Context, db *sql.DB, queries *dbgen.Queries,
	scope CalendarScope, downloader *sec.FilingDownloader, statusOnly bool, output io.Writer,
) error {
	if err := validateCalendarScope(scope); err != nil {
		return err
	}

	filings, companies, err := calendarFilings(ctx, scope)
	if err != nil {
		return err
	}

	rows, err := queries.ListEventSourceStates(ctx)
	if err != nil {
		return err
	}

	states := make(map[string]dbgen.ListEventSourceStatesRow, len(rows))
	for _, row := range rows {
		states[row.SourceKey] = row
	}

	counts := make(map[string]calendarCount)
	failures := 0
	extractor := calendar.NewExtractor()

	for _, filing := range filings {
		if err := ctx.Err(); err != nil {
			return err
		}

		count := counts[filing.form]
		if filing.indexed {
			count.indexed++
		}

		state := states[filing.accession]
		if !statusOnly && state.Outcome != "" && state.Outcome != "failed" {
			count.cached++
			countOutcome(&count, state.Outcome)
			counts[filing.form] = count

			continue
		}

		path, err := sec.LocalFilingPath(scope.CacheDir, filing.path)
		if err != nil {
			return err
		}

		if statusOnly {
			cached, err := cachedCalendarFile(path)
			if err != nil {
				return err
			}

			if cached {
				count.cached++
			} else {
				count.missing++
			}

			countOutcome(&count, state.Outcome)

			if state.Diagnostic.Valid {
				fmt.Fprintf(output, "%s %s: %s\n", filing.form, filing.accession, state.Diagnostic.String)
			}
		} else {
			outcome, cached, err := importCalendarFiling(ctx, db, queries, downloader, extractor, filing, path, companies)
			if err != nil {
				return err
			}

			if cached {
				count.cached++
			} else {
				count.missing++
			}

			countOutcome(&count, outcome)

			if outcome == "failed" {
				failures++

				fmt.Fprintf(output, "%s %s: failed\n", filing.form, filing.accession)
			}
		}

		counts[filing.form] = count
	}

	if len(counts) == 0 {
		fmt.Fprintln(output, "No filings match this calendar scope.")
	} else {
		const columns = "%-8s\t%v\t%v\t%v\t%v\t%v\t%v\t%v\t\n"
		table := tabwriter.NewWriter(output, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintf(table, columns, "Form", "Indexed", "Cached", "Missing", "Processed", "Empty", "Review", "Failed")

		for _, form := range calendar.Forms() {
			if count, ok := counts[form]; ok {
				fmt.Fprintf(table, columns, form, count.indexed, count.cached, count.missing,
					count.done, count.empty, count.review, count.failed)
			}
		}

		if err := table.Flush(); err != nil {
			return err
		}
	}

	if failures > 0 {
		return fmt.Errorf("%d calendar filings failed. Run calendar status for diagnostics", failures)
	}

	return nil
}

func countOutcome(count *calendarCount, outcome string) {
	switch outcome {
	case "processed":
		count.done++
	case "empty":
		count.empty++
	case "review":
		count.review++
	case "failed":
		count.failed++
	}
}

func cachedCalendarFile(path string) (bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("calendar source is not a regular file: %s", path)
	}

	return true, nil
}

func importCalendarFiling(ctx context.Context, db *sql.DB, queries *dbgen.Queries, downloader *sec.FilingDownloader,
	extractor calendar.Extractor, filing calendarFiling, path string, companies []calendar.Company,
) (string, bool, error) {
	cached, err := cachedCalendarFile(path)
	if err != nil {
		return "", false, err
	}

	if !cached {
		if downloader == nil {
			return "", false, nil
		}

		if err = downloader.Download(ctx, sec.EdgarIndex{FilingPath: filing.path}); err != nil {
			outcome, saveErr := recordCalendarExtraction(ctx, db, queries, filing, path, calendar.Extraction{}, "failed", err)

			return outcome, false, saveErr
		}
	}

	var result calendar.Extraction

	err = sec.NormalizeLocalFiling(path)
	if err == nil {
		result, err = extractor.Extract(ctx, path, filing.company, companies)
	}

	if err == nil && (result.Accession != filing.accession || result.Form != filing.form) {
		err = fmt.Errorf("submission header identifies %s %s", result.Form, result.Accession)
	}

	outcome := "processed"

	switch {
	case err != nil:
		outcome = "failed"
	case len(result.Observations) == 0:
		outcome = "empty"
	case slices.ContainsFunc(result.Observations, func(obs calendar.Observation) bool { return obs.Status == "review" }):
		outcome = "review"
	}

	outcome, err = recordCalendarExtraction(ctx, db, queries, filing, path, result, outcome, err)

	return outcome, true, err
}

func calendarFilings(ctx context.Context, scope CalendarScope) ([]calendarFiling, []calendar.Company, error) {
	forms := calendar.Forms()
	filings := make(map[string]calendarFiling)

	err := readCalendarIndex(ctx, scope, forms, filings)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}

	masterMissing := errors.Is(err, os.ErrNotExist)

	catalog, err := polling.OpenReadOnly(ctx, scope.PollingDB)
	switch {
	case err == nil:
		defer func() { _ = catalog.Close() }()

		err = catalog.WalkCalendarFilings(ctx, scope.From, scope.CIKs, forms, func(f polling.Filing) error {
			if _, indexed := filings[f.AccessionNumber]; !indexed && calendarAccession.MatchString(f.AccessionNumber) &&
				filepath.Base(f.FilingPath) == f.AccessionNumber+".txt" {
				filings[f.AccessionNumber] = calendarFiling{
					accession: f.AccessionNumber, form: f.FormType, date: f.FilingDate, path: f.FilingPath,
					company: calendar.Company{CIK: f.CIK, Name: f.CompanyName},
				}
			}

			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	case masterMissing, !errors.Is(err, os.ErrNotExist):
		return nil, nil, err
	}

	result := make([]calendarFiling, 0, len(filings))
	for _, filing := range filings {
		result = append(result, filing)
	}

	slices.SortFunc(result, func(a, b calendarFiling) int {
		if order := strings.Compare(a.date, b.date); order != 0 {
			return order
		}

		return strings.Compare(a.accession, b.accession)
	})

	names := make(map[string]calendar.Company)
	for _, record := range result {
		names[record.company.CIK] = record.company
	}

	companies := make([]calendar.Company, 0, len(names))
	for _, company := range names {
		companies = append(companies, company)
	}

	slices.SortFunc(companies, func(a, b calendar.Company) int { return strings.Compare(a.CIK, b.CIK) })

	return result, companies, nil
}

func readCalendarIndex(ctx context.Context, scope CalendarScope, forms []string, filings map[string]calendarFiling) error {
	file, err := os.Open(scope.MasterPath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	from, _ := time.Parse(time.DateOnly, scope.From)
	reader := sec.NewIndexReader(file, sec.IndexFilter{FromYear: from.Year(), CIKs: scope.CIKs, FormTypes: forms})

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return err
		}

		accession, raw := strings.CutSuffix(filepath.Base(record.FilingPath), ".txt")
		if record.DateFiled.Before(from) || !raw || !calendarAccession.MatchString(accession) {
			continue
		}

		cik, err := normalizeCIK(record.CIK)
		if err != nil {
			return err
		}

		previous, exists := filings[accession]
		if !exists || record.FilingPath < previous.path {
			filings[accession] = calendarFiling{
				accession: accession, form: record.FormType, date: record.DateFiled.Format(time.DateOnly),
				path: record.FilingPath, company: calendar.Company{CIK: cik, Name: record.CompanyName}, indexed: true,
			}
		}
	}
}
