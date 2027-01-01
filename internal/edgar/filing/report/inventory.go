package report

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

// inspectFiling inspects a single filing and returns its status and metrics.
func inspectFiling(
	ctx context.Context,
	config Config,
	analysis *filingstore.Store,
	record sec.EdgarIndex,
) (Filing, error) {
	if err := ctx.Err(); err != nil {
		return Filing{}, err
	}

	accession := accessionFromPath(record.FilingPath)

	var (
		sourcePath, parsedPath string
		sourceErr              error
	)
	if config.FilingsDir != "" {
		sourcePath, sourceErr = sec.LocalFilingPath(config.FilingsDir, record.FilingPath)
	}

	if config.ParsedDir != "" {
		parsedPath = parsedViewPath(config.ParsedDir, record.CIK, accession)
	}

	result := Filing{
		CIK: record.CIK, Company: record.CompanyName, Accession: accession,
		FormType: record.FormType, DateFiled: record.DateFiled.Format("2006-01-02"),
		FilingPath: record.FilingPath, SourcePath: sourcePath,
		ParsedPath: parsedPath, Status: "missing", MissingMetric: nil,
		MissingByTier: nil, MissingRelatedEvidence: nil,
		MissingDimensionalEvidence: nil, Metrics: nil,
	}

	if sourceErr != nil {
		result.Status = "invalid_source_path"

		return result, sourceErr
	}

	if sourcePath != "" {
		size, err := sec.RawFilingSize(config.FilingsDir, record.FilingPath)
		if err != nil {
			result.Status = "source_error"
		} else {
			result.RawAvailable = size > 0
		}
	}

	if result.Status == "source_error" {
		return result, nil
	}

	view, err := analysis.LoadIndexedFilingView(ctx, record.CIK, accession)
	if err == nil {
		result.Status = "parsed"

		selected, _ := constituents.NormalizeCIK(record.CIK)
		if selected != view.Metadata.CIK {
			result.FiledUnderCIK = view.Metadata.CIK
			if config.ParsedDir != "" {
				parsedPath = parsedViewPath(config.ParsedDir, view.Metadata.CIK, accession)
				result.ParsedPath = parsedPath
			}
		}

		result.Metrics, result.MissingMetric, result.MissingByTier, result.MissingRelatedEvidence = metricPresence(view, config.Taxonomy)
		if parsedPath != "" {
			result.MissingDimensionalEvidence = metricDimensionalEvidence(parsedSourcePath(parsedPath), result.MissingMetric)
		}

		return result, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		result.Status = "parsed_error"

		return result, nil
	}

	if result.RawAvailable {
		result.Status = "downloaded"
	}

	return result, nil
}

// addMissingIndexRequests adds acquisition requests for any missing quarterly index files within the specified range of years.
func addMissingIndexRequests(report *Report, config Config) {
	if config.IndexesDir == "" || config.Filter.FromYear == 0 || config.Filter.ToYear == 0 {
		return
	}

	for year := config.Filter.FromYear; year <= config.Filter.ToYear; year++ {
		missing := make([]int, 0, 4)

		for quarter := 1; quarter <= 4; quarter++ {
			path := filepath.Join(config.IndexesDir,
				fmt.Sprintf("%d-QTR%d.tsv", year, quarter))
			if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
				missing = append(missing, quarter)
			}
		}

		if len(missing) == 0 {
			continue
		}

		report.Acquisition = append(report.Acquisition, AcquisitionRequest{
			Kind: "index", Year: year, Quarters: missing,
			CIK: "", FormTypes: nil, Years: nil,
			Description: "download missing quarterly index files before refreshing master.tsv",
		})
	}
}

// addMissingFilingRequests adds acquisition requests for any missing filings in the report.
func addMissingFilingRequests(report *Report) {
	grouped := make(map[string]*AcquisitionRequest)

	for _, filing := range report.Filings {
		if filing.Status != "missing" {
			continue
		}

		key := filing.CIK + "\x00" + filing.FormType + "\x00" + filing.DateFiled[:4]
		request := grouped[key]

		if request == nil {
			year := yearFromDate(filing.DateFiled)
			request = &AcquisitionRequest{
				Kind: "filings", CIK: filing.CIK,
				FormTypes: []string{filing.FormType}, Years: []int{year},
				Year: 0, Quarters: nil,
				Description: "download missing filing from the local master record",
			}
			grouped[key] = request
		}
	}

	for _, request := range grouped {
		report.Acquisition = append(report.Acquisition, *request)
	}
}

func accessionFromPath(path string) string {
	name := filepath.Base(filepath.FromSlash(path))

	return strings.TrimSuffix(name, filepath.Ext(name))
}

// parsedViewPath constructs the path to the parsed filing view JSON file based on the directory, CIK, and accession.
func parsedViewPath(directory, cik, accession string) string {
	normalized, err := constituents.NormalizeCIK(cik)
	if err != nil {
		normalized = cik
	}

	return filepath.Join(directory, normalized, accession, "filing-view.json")
}

func parsedSourcePath(viewPath string) string {
	return filepath.Join(filepath.Dir(viewPath), "filing.json")
}

// yearFromDate extracts the year from a date string in the format "YYYY-MM-DD".
func yearFromDate(date string) int {
	if len(date) < 4 {
		return 0
	}

	year := 0

	_, _ = fmt.Sscanf(date[:4], "%d", &year)

	return year
}
