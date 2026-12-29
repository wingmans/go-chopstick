// Package report reports expected local EDGAR processing coverage.
package report

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"
	"wingmans/chopstick/internal/edgar/sec"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

const SchemaVersion = 1

type Config struct {
	MasterPath  string
	IndexesDir  string
	FilingsDir  string
	ParsedDir   string
	AnalysisDB  string
	Filter      sec.IndexFilter
	SetName     string
	FromYear    int
	ToYear      int
	Taxonomy    filingview.Taxonomy
	GeneratedAt time.Time
}

type Report struct {
	SchemaVersion int                  `json:"schema_version"`
	GeneratedAt   string               `json:"generated_at"`
	Selection     Selection            `json:"selection"`
	Summary       Summary              `json:"summary"`
	Filings       []Filing             `json:"filings"`
	Acquisition   []AcquisitionRequest `json:"acquisition"`
}

type Selection struct {
	SetName   string   `json:"set"`
	CIK       string   `json:"cik,omitempty"`
	CIKs      []string `json:"ciks,omitempty"`
	FormTypes []string `json:"form_types,omitempty"`
	FromYear  int      `json:"from_year,omitempty"`
	ToYear    int      `json:"to_year,omitempty"`
}

type Summary struct {
	Expected             int            `json:"expected"`
	Downloaded           int            `json:"downloaded"`
	Parsed               int            `json:"parsed"`
	Missing              int            `json:"missing"`
	Unparsed             int            `json:"unparsed"`
	MissingMetrics       int            `json:"filings_with_missing_metrics"`
	MissingMetricsByTier map[string]int `json:"filings_with_missing_metrics_by_tier,omitempty"`
}

type Filing struct {
	FiledUnderCIK              string              `json:"filed_under_cik,omitempty"`
	CIK                        string              `json:"cik"`
	Company                    string              `json:"company"`
	Accession                  string              `json:"accession"`
	FormType                   string              `json:"form_type"`
	DateFiled                  string              `json:"date_filed"`
	FilingPath                 string              `json:"filing_path"`
	SourcePath                 string              `json:"source_path"`
	ParsedPath                 string              `json:"parsed_path"`
	RawAvailable               bool                `json:"raw_available"`
	Status                     string              `json:"status"`
	MissingMetric              []string            `json:"missing_metrics,omitempty"`
	MissingByTier              map[string][]string `json:"missing_metrics_by_tier,omitempty"`
	MissingRelatedEvidence     map[string][]string `json:"missing_metric_related_evidence,omitempty"`
	MissingDimensionalEvidence map[string][]string `json:"missing_metric_dimensional_evidence,omitempty"`
	Metrics                    map[string]string   `json:"metrics,omitempty"`
}

type AcquisitionRequest struct {
	Kind        string   `json:"kind"`
	Year        int      `json:"year"`
	Quarters    []int    `json:"quarters,omitempty"`
	CIK         string   `json:"cik,omitempty"`
	FormTypes   []string `json:"form_types,omitempty"`
	Years       []int    `json:"years,omitempty"`
	Description string   `json:"description"`
}

// Build generates a coverage report based on the provided configuration.
func Build(ctx context.Context, config Config) (Report, error) {
	if config.MasterPath == "" {
		return Report{}, errors.New("master index is required")
	}

	if config.AnalysisDB == "" {
		return Report{}, errors.New("analysis database is required")
	}

	if config.Taxonomy.TaxonomyVersion == "" {
		return Report{}, errors.New("taxonomy is required")
	}

	if config.FromYear != 0 && config.ToYear != 0 && config.FromYear > config.ToYear {
		return Report{}, errors.New("from year must not be after to year")
	}

	analysis, err := filingstore.OpenReadOnly(ctx, config.AnalysisDB)
	if err != nil {
		return Report{}, filingstore.SetupError(config.AnalysisDB, err)
	}
	defer func() { _ = analysis.Close() }()

	file, err := os.Open(config.MasterPath)
	if err != nil {
		return Report{}, fmt.Errorf("open master index: %w", err)
	}
	defer func() { _ = file.Close() }()

	selection := Selection{
		SetName: config.SetName, CIK: config.Filter.CIK,
		CIKs:      append([]string(nil), config.Filter.CIKs...),
		FormTypes: append([]string(nil), config.Filter.FormTypes...),
		FromYear:  config.FromYear, ToYear: config.ToYear,
	}

	report := Report{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   config.GeneratedAt.UTC().Format(time.RFC3339),
		Selection:     selection,
		Summary: Summary{
			Expected: 0, Downloaded: 0, Parsed: 0, Missing: 0,
			Unparsed: 0, MissingMetrics: 0, MissingMetricsByTier: nil,
		},
		Filings:     nil,
		Acquisition: nil,
	}
	if config.GeneratedAt.IsZero() {
		report.GeneratedAt = ""
	}

	reader := sec.NewIndexReader(file, config.Filter)
	seen := make(map[string]struct{})

	for {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}

		record, readErr := reader.Next()
		if errors.Is(readErr, io.EOF) {
			break
		}

		if readErr != nil {
			return Report{}, fmt.Errorf("read master index: %w", readErr)
		}

		if !inYearRange(record.DateFiled.Year(), config.FromYear, config.ToYear) {
			continue
		}

		key := record.CIK + "\x00" + record.FilingPath
		if _, exists := seen[key]; exists {
			continue
		}

		seen[key] = struct{}{}

		filing, inspectErr := inspectFiling(ctx, config, analysis, record)
		if inspectErr != nil {
			return Report{}, inspectErr
		}

		report.Filings = append(report.Filings, filing)
		report.Summary.Expected++

		if filing.RawAvailable {
			report.Summary.Downloaded++
		}

		switch filing.Status {
		case "parsed":
			report.Summary.Parsed++
		case "downloaded":
			report.Summary.Unparsed++
		default:
			report.Summary.Missing++
		}

		if len(filing.MissingMetric) > 0 {
			report.Summary.MissingMetrics++
		}

		for tier := range filing.MissingByTier {
			if report.Summary.MissingMetricsByTier == nil {
				report.Summary.MissingMetricsByTier = make(map[string]int)
			}

			report.Summary.MissingMetricsByTier[tier]++
		}
	}

	addMissingIndexRequests(&report, config)
	addMissingFilingRequests(&report)
	sortReport(&report)

	return report, nil
}

func sortReport(report *Report) {
	sort.Slice(report.Filings, func(i, j int) bool {
		left, right := report.Filings[i], report.Filings[j]
		if left.CIK != right.CIK {
			return left.CIK < right.CIK
		}

		if left.DateFiled != right.DateFiled {
			return left.DateFiled < right.DateFiled
		}

		return left.Accession < right.Accession
	})
	sort.Slice(report.Acquisition, func(i, j int) bool {
		left, right := report.Acquisition[i], report.Acquisition[j]
		if left.Kind != right.Kind {
			return left.Kind < right.Kind
		}

		if left.Year != right.Year {
			return left.Year < right.Year
		}

		return left.CIK < right.CIK
	})
}

func inYearRange(year, from, to int) bool {
	return (from == 0 || year >= from) && (to == 0 || year <= to)
}
