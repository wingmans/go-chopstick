package operator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/filing/workflow"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/importer"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/ctxlog"
	"wingmans/chopstick/internal/platform/xerr"
	"wingmans/chopstick/internal/register"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

// ArtifactsConfig identifies one filing and an artifact operation.
type ArtifactsConfig struct {
	Noop         bool
	Operation    string
	CIK          string
	Accession    string
	ParsedDir    string
	FilingsDir   string
	ArtifactsDir string
	Address      string
	Types        []string
	Filenames    []string
	All          bool
}

// Artifacts inspects or serves disposable source-document artifacts.
func Artifacts(ctx context.Context, output io.Writer, cfg ArtifactsConfig) error {
	normalizedCIK, err := constituents.NormalizeCIK(cfg.CIK)
	if err != nil {
		return fmt.Errorf("--cik: %w", err)
	}

	cfg.CIK = normalizedCIK
	cfg.Accession = strings.TrimSpace(cfg.Accession)

	if cfg.Accession == "" || filepath.Base(cfg.Accession) != cfg.Accession {
		return errors.New("--accession must be a safe accession number")
	}

	if cfg.Operation == "extract" && !cfg.All && len(cfg.Types) == 0 &&
		len(cfg.Filenames) == 0 {
		return errors.New("extract requires --type, --document, or --all")
	}

	if cfg.Operation == "serve" {
		if err := validateViewerAddress(cfg.Address); err != nil {
			return err
		}
	}

	return runArtifacts(ctx, output, cfg)
}

// OwnershipConfig selects an ownership backfill or status operation.
type OwnershipConfig struct {
	FromDate     time.Time
	Verbose      bool
	Operation    string
	CIK          *string
	MasterPath   string
	DatabasePath string
	CacheDir     string
	UserAgent    string
	BaseURL      string
	FormTypes    []string
	FromYear     int
	ToYear       int
	Reprocess    bool
	Noop         bool
}

// Ownership runs an ownership backfill or prints ownership status.
func Ownership(ctx context.Context, client *http.Client, output io.Writer,
	cfg OwnershipConfig,
) error {
	if cfg.Operation == "status" {
		if strings.TrimSpace(cfg.DatabasePath) == "" {
			return errors.New("--database cannot be empty")
		}

		return printOwnershipStatus(ctx, output, cfg)
	}

	if cfg.FromYear < sec.EarliestPipelineYear {
		return fmt.Errorf("--from-year must be %d or later",
			sec.EarliestPipelineYear)
	}

	if cfg.ToYear != 0 && cfg.ToYear < cfg.FromYear {
		return errors.New("--to-year cannot be before --from-year")
	}

	if strings.TrimSpace(cfg.MasterPath) == "" || (!cfg.Noop &&
		(strings.TrimSpace(cfg.DatabasePath) == "" || strings.TrimSpace(cfg.CacheDir) == "")) {
		return errors.New("ownership paths cannot be empty")
	}

	if !cfg.Noop && strings.TrimSpace(cfg.UserAgent) == "" {
		return errors.New("CHOP_SEC_USER_AGENT cannot be empty")
	}

	forms, err := normalizeOwnershipForms(cfg.FormTypes)
	if err != nil {
		return err
	}

	var cik string
	if cfg.CIK != nil {
		cik, err = constituents.NormalizeCIK(*cfg.CIK)
		if err != nil {
			return fmt.Errorf("--cik: %w", err)
		}
	}

	return runOwnership(ctx, client, output, importer.Config{
		CIK:          cik,
		MasterPath:   cfg.MasterPath,
		DatabasePath: cfg.DatabasePath,
		Download: sec.FilingDownloadConfig{
			Directory: cfg.CacheDir, UserAgent: cfg.UserAgent,
			BaseURL: cfg.BaseURL, Noop: cfg.Noop,
		},
		FormTypes: forms, FromDate: cfg.FromDate, FromYear: cfg.FromYear, ToYear: cfg.ToYear,
		Reprocess: cfg.Reprocess, Noop: cfg.Noop,
	})
}

func normalizeOwnershipForms(values []string) ([]string, error) {
	seen := make(map[string]bool)
	result := make([]string, 0, len(values))

	for _, raw := range values {
		form := ownership.NormalizeFormType(raw)
		if !ownership.RecognizesForm(form) {
			return nil, fmt.Errorf("unrecognized ownership form %q", raw)
		}

		if !seen[form] {
			seen[form] = true
			result = append(result, form)
		}
	}

	return result, nil
}

// TaxonomyConfig selects local filing views for taxonomy inspection.
type TaxonomyConfig struct {
	Noop         bool
	Operation    string
	File         string
	TaxonomyPath string
	ParsedDir    string
	Filter       sec.IndexFilter
	SetName      string
	FromYear     int
	ToYear       int
	Format       string
	OutputPath   string
}

// DownloadIndex downloads and stitches SEC quarterly indexes.
func DownloadIndex(ctx context.Context, client *http.Client, output io.Writer, logger *slog.Logger,
	cfg sec.Config,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)
	logger.Info("starting SEC index refresh",
		"from_year", cfg.SinceYear, "directory", cfg.Directory,
		"stitch", cfg.Stitch, "noop", cfg.Noop)

	archives, err := cfg.Archives()
	if err != nil {
		return err
	}

	if !cfg.Noop {
		if err := sec.DownloadIndex(ctx, client, cfg); err != nil {
			return err
		}

		_, err = fmt.Fprintf(output, "Index refresh complete. Selected quarters: %d\n", len(archives))

		return err
	}

	w := bufio.NewWriter(output)

	for _, archive := range archives {
		if err := ctx.Err(); err != nil {
			return err
		}

		zipDir := cfg.ZipDirectory
		if zipDir == "" {
			zipDir = cfg.Directory
		}

		zip := filepath.Join(zipDir, strings.TrimSuffix(archive.FileName, ".tsv")+".zip")
		fmt.Fprintf(w, "Would download %s to %s and extract %s\n", archive.URL, zip, filepath.Join(cfg.Directory, archive.FileName))
	}

	if cfg.Stitch {
		path := cfg.MasterPath
		if path == "" {
			path = filepath.Join(cfg.Directory, "master.tsv")
		}

		fmt.Fprintf(w, "Would stitch indexes into %s\n", path)
	}

	fmt.Fprintf(w, "Would refresh %d index quarters\n", len(archives))

	return w.Flush()
}

// DownloadFilingsConfig selects a finite filing download and parse workflow.
type DownloadFilingsConfig struct {
	DataDir    appdata.Dir
	MasterPath string
	AnalysisDB string
	Download   sec.FilingDownloadConfig
	Filter     sec.IndexFilter
	SetName    string
	Reprocess  bool
}

// DownloadFilings runs the finite filing workflow.
func DownloadFilings(ctx context.Context, client *http.Client, output io.Writer, logger *slog.Logger,
	cfg DownloadFilingsConfig,
) error {
	ctx = ctxlog.WithLogger(ctx, logger)
	logger.Info("starting EDGAR filing workflow",
		"master", cfg.MasterPath, "directory", cfg.Download.Directory,
		"cik", cfg.Filter.CIK, "set", cfg.SetName,
		"set_members", len(cfg.Filter.CIKs),
		"form_types", cfg.Filter.FormTypes, "year", cfg.Filter.Year,
		"from_year", cfg.Filter.FromYear, "to_year", cfg.Filter.ToYear,
		"noop", cfg.Download.Noop, "reprocess", cfg.Reprocess)

	processing := workflow.ProcessingConfig{
		Directory:      cfg.DataDir.Path("parsed"),
		AnalysisDBPath: cfg.AnalysisDB,
		Register:       register.At(cfg.DataDir.Root()),
		Reprocess:      cfg.Reprocess,
	}

	summary, err := workflow.ProcessFilings(ctx, client, cfg.MasterPath, cfg.Download, processing, cfg.Filter)

	return processingResult(output, cfg.Download.Noop, summary, err)
}

// ProcessSubmissions runs the finite local parsing workflow.
func ProcessSubmissions(ctx context.Context, output io.Writer, logger *slog.Logger, cfg ParseConfig) error {
	ctx = ctxlog.WithLogger(ctx, logger)

	source := slog.String("master", cfg.MasterPath)
	switch {
	case len(cfg.Files) > 0:
		source = slog.Int("files", len(cfg.Files))
	case cfg.Reprocess:
		source = slog.String("directory", cfg.DataDir.Path("cache", "filings"))
	}

	logger.Info("starting EDGAR parse workflow",
		source, "cik", cfg.Filter.CIK,
		"set_members", len(cfg.Filter.CIKs),
		"form_types", cfg.Filter.FormTypes, "year", cfg.Filter.Year,
		"from_year", cfg.Filter.FromYear, "to_year", cfg.Filter.ToYear,
		"noop", cfg.Noop, "reprocess", cfg.Reprocess)

	return parse(ctx, output, cfg)
}

// BuildFilter resolves constituent and year selections into an index filter.
func BuildFilter(dir appdata.Dir, cik, setName string, formTypes []string, year string,
	fromYear, toYear int,
) (sec.IndexFilter, error) {
	forms, err := filingforms.ValidateSupportedFormTypes(formTypes)
	if err != nil {
		return sec.IndexFilter{}, err
	}

	filter := sec.IndexFilter{CIK: cik, FormTypes: forms}
	if err := applySet(&filter, dir, setName); err != nil {
		return sec.IndexFilter{}, err
	}

	if err := applyYears(&filter, year, fromYear, toYear); err != nil {
		return sec.IndexFilter{}, err
	}

	return filter, nil
}

func applySet(filter *sec.IndexFilter, dir appdata.Dir, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}

	if filepath.Base(name) != name || filepath.Ext(name) != "" {
		return errors.New("--set must be a set name, not a path")
	}

	set, err := constituents.LoadJSON(dir.Path("sets", name+".json"))
	if err != nil {
		return err
	}

	filter.CIKs = set.CIKs()

	return nil
}

func applyYears(filter *sec.IndexFilter, year string,
	fromYear, toYear int,
) error {
	if strings.TrimSpace(year) != "" {
		if fromYear != 0 || toYear != 0 {
			return errors.New(
				"--year cannot be combined with --from-year or --to-year")
		}

		parsed, err := strconv.Atoi(strings.TrimSpace(year))
		if err != nil || parsed < 1000 || parsed > 9999 {
			return errors.New("--year must be a four-digit year")
		}

		filter.Year = parsed

		return nil
	}

	if fromYear != 0 && (fromYear < sec.EarliestYear || fromYear > 9999) {
		return errors.New("--from-year must be a valid EDGAR year")
	}

	if toYear != 0 && (toYear < sec.EarliestYear || toYear > 9999) {
		return errors.New("--to-year must be a valid EDGAR year")
	}

	if fromYear != 0 && toYear != 0 && fromYear > toYear {
		return errors.New("--from-year must not be after --to-year")
	}

	filter.FromYear = fromYear
	filter.ToYear = toYear

	return nil
}

// ClassifyError maps command failures onto the stable CLI error vocabulary.
func ClassifyError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}

	if _, ok := errors.AsType[*xerr.Error](err); ok {
		return err
	}

	if _, ok := errors.AsType[*events.PublishAckTimeoutError](err); ok {
		return xerr.Wrap(xerr.Unavailable, "NATS_PUBLISH_TIMEOUT",
			"NATS publication timed out", err)
	}

	switch {
	case errors.Is(err, context.Canceled) ||
		errors.Is(ctx.Err(), context.Canceled):
		return xerr.Wrap(xerr.Canceled, "COMMAND_CANCELED",
			"command was canceled", err)
	case errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(ctx.Err(), context.DeadlineExceeded):
		return xerr.Wrap(xerr.DeadlineExceeded, "COMMAND_TIMEOUT",
			"command timed out", err)
	case errors.Is(err, os.ErrNotExist):
		return xerr.Wrap(xerr.NotFound, "LOCAL_DATA_NOT_FOUND",
			"required local data was not found", err)
	default:
		if httpError, ok := errors.AsType[*sec.HTTPError](err); ok {
			return xerr.Wrap(xerr.Unavailable, "EDGAR_REJECTED_REQUEST",
				"EDGAR rejected the request", err).WithDetails(map[string]any{
				"url": httpError.URL, "status_code": httpError.StatusCode,
				"status": httpError.Status,
			})
		}

		if _, ok := errors.AsType[net.Error](err); ok {
			return xerr.Wrap(xerr.Unavailable, "EXTERNAL_SERVICE_UNAVAILABLE",
				"an external service is unavailable", err)
		}

		return xerr.Wrap(xerr.Internal, "CHOP_COMMAND_FAILED",
			"Chop command failed", err)
	}
}
