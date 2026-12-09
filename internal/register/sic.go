package register

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"

	"golang.org/x/net/html"
)

const (
	sicSource = "sic-codes"
	sicScheme = "sec-sic"
	sicURL    = "https://www.sec.gov/search-filings/standard-industrial-classification-sic-code-list"
)

func secSources(source string) ([]string, error) {
	switch source {
	case "":
		return []string{sicSource, submissionsSource}, nil
	case sicSource, submissionsSource:
		return []string{source}, nil
	default:
		return nil, fmt.Errorf("%w: --source must be sic-codes or submissions", ErrInput)
	}
}

// SourceStatus reports the stored SEC snapshots and their import state.
func (r Register) SourceStatus(ctx context.Context, source string) ([]dbgen.Import, error) {
	sources, err := secSources(source)
	if err != nil {
		return nil, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return nil, setupError(err)
	}

	defer func() { _ = db.Close() }()

	queries := dbgen.New(db)

	var imports []dbgen.Import

	for _, source := range sources {
		snapshots, err := queries.ImportsBySource(ctx, source)
		if err != nil {
			return nil, err
		}

		imports = append(imports, snapshots...)
	}

	return imports, nil
}

// Sync imports retained snapshots before downloading today's missing files.
func (r Register) Sync(ctx context.Context, client *http.Client, cache, userAgent, source string, output io.Writer) error {
	return r.processSources(ctx, client, cache, userAgent, source, output)
}

// Reprocess imports retained snapshots offline.
func (r Register) Reprocess(ctx context.Context, cache, source string, output io.Writer) error {
	return r.processSources(ctx, nil, cache, "", source, output)
}

func (r Register) processSources(ctx context.Context, client *http.Client, cache, userAgent, source string, output io.Writer) error {
	sources, err := secSources(source)
	if err != nil {
		return err
	}

	db, err := sqlite.OpenExisting(ctx, r.Database, schemaVersion)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	queries, err := dbgen.Prepare(ctx, db)
	if err != nil {
		return err
	}
	defer func() { _ = queries.Close() }()

	for _, source := range sources {
		if err := processSEC(ctx, queries, client, cache, userAgent, source, output); err != nil {
			return err
		}
	}

	return nil
}

func processSEC(ctx context.Context, queries *dbgen.Queries, client *http.Client, cache, userAgent, source string, output io.Writer) error {
	sourceURL, extension, format := sicURL, ".html", "HTML"
	if source == submissionsSource {
		sourceURL, extension, format = submissionsURL, ".zip", "ZIP"
	}

	completed := make(map[string]bool)

	if client != nil {
		imports, err := queries.ImportsBySource(ctx, source)
		if err != nil {
			return err
		}

		for _, snapshot := range imports {
			completed[snapshot.ObservedOn] = snapshot.ImportedAt.Valid && !snapshot.LastError.Valid
		}
	}

	entries, err := os.ReadDir(cache)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	today := time.Now().UTC().Format(time.DateOnly)

	var retained, retainedToday bool

	for _, entry := range entries {
		name, hasPrefix := strings.CutPrefix(entry.Name(), source+"-")

		date, hasSuffix := strings.CutSuffix(name, extension)
		if !entry.Type().IsRegular() || !hasPrefix || !hasSuffix || !validDate(date) {
			continue
		}

		retained = true
		retainedToday = retainedToday || date == today

		if !completed[date] {
			snapshot := dbgen.RecordImportParams{Source: source, ObservedOn: date, SourceUrl: sourceURL}
			if err := importSEC(ctx, queries, filepath.Join(cache, entry.Name()), snapshot, output); err != nil {
				return err
			}
		}
	}

	if client == nil {
		if !retained {
			fmt.Fprintf(output, "No retained SEC %s files.\n", source)
		}

		return nil
	}

	if retainedToday {
		fmt.Fprintf(output, "SEC %s %s: using retained %s\n", source, today, format)

		return nil
	}

	path := filepath.Join(cache, source+"-"+today+extension)

	snapshot := dbgen.RecordImportParams{Source: source, ObservedOn: today, SourceUrl: sourceURL}
	if source == submissionsSource {
		bulkClient := *client
		bulkClient.Timeout = 30 * time.Minute
		client = &bulkClient
	}

	if err := downloadSEC(ctx, client, sourceURL, userAgent, path); err != nil {
		return recordSECImport(ctx, queries, snapshot, err)
	}

	snapshot.SyncedAt = sql.NullString{String: timestamp(), Valid: true}

	return importSEC(ctx, queries, path, snapshot, output)
}

func downloadSEC(ctx context.Context, client *http.Client, sourceURL, userAgent, path string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return err
	}

	request.Header.Set("User-Agent", userAgent)

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return sec.NewHTTPError(response, sourceURL)
	}

	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return err
	}

	file, err := os.CreateTemp(directory, ".incoming-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.Remove(file.Name()) }()

	_, writeErr := io.Copy(file, response.Body)
	if writeErr == nil {
		writeErr = file.Sync()
	}

	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}

func importSEC(ctx context.Context, queries *dbgen.Queries, path string, snapshot dbgen.RecordImportParams, output io.Writer) error {
	started := time.Now()

	var (
		count int
		bytes int64
		err   error
	)
	if snapshot.Source == submissionsSource {
		count, bytes, err = storeSubmissions(ctx, queries, path, snapshot.ObservedOn)
	} else {
		count, err = storeSIC(ctx, queries, path, snapshot.ObservedOn)
	}

	if err == nil {
		snapshot.ImportedAt = sql.NullString{String: timestamp(), Valid: true}
		snapshot.RowCount = int64(count)
	}

	if err := recordSECImport(ctx, queries, snapshot, err); err != nil {
		return err
	}

	if snapshot.Source == submissionsSource {
		fmt.Fprintf(output, "SEC submissions %s: stored %d filers from %d bytes in %s\n",
			snapshot.ObservedOn, count, bytes, time.Since(started).Round(time.Millisecond))
	} else {
		fmt.Fprintf(output, "SEC SIC %s: stored %d codes\n", snapshot.ObservedOn, count)
	}

	return nil
}

func recordSECImport(ctx context.Context, queries *dbgen.Queries, snapshot dbgen.RecordImportParams, err error) error {
	if err != nil {
		snapshot.LastError = sql.NullString{String: err.Error(), Valid: true}
	}

	if err := errors.Join(err, queries.RecordImport(ctx, snapshot)); err != nil {
		return fmt.Errorf("SEC %s %s: %w", snapshot.Source, snapshot.ObservedOn, err)
	}

	return nil
}

func storeSIC(ctx context.Context, queries *dbgen.Queries, path, date string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = file.Close() }()

	codes, err := parseSIC(file, date)
	if err != nil {
		return 0, err
	}

	for _, code := range codes {
		if err := queries.UpsertCode(ctx, code); err != nil {
			return 0, err
		}
	}

	return len(codes), nil
}

func parseSIC(input io.Reader, date string) ([]dbgen.UpsertCodeParams, error) {
	document, err := html.Parse(input)
	if err != nil {
		return nil, err
	}

	for table := range document.Descendants() {
		if table.Type != html.ElementNode || table.Data != "table" {
			continue
		}

		codes, err := parseSICTable(table, date)
		if err != nil || len(codes) > 0 {
			return codes, err
		}
	}

	return nil, errors.New("no codes found in the SEC SIC table")
}

func parseSICTable(table *html.Node, date string) ([]dbgen.UpsertCodeParams, error) {
	var codes []dbgen.UpsertCodeParams

	seen := make(map[string]string)
	header := false

	for row := range table.Descendants() {
		if row.Type != html.ElementNode || row.Data != "tr" {
			continue
		}

		cells := sicCells(row)
		if len(cells) == 3 && strings.EqualFold(cells[0], "SIC Code") && strings.EqualFold(cells[2], "Industry Title") {
			header = true

			continue
		}

		if !header || len(cells) == 0 {
			continue
		}

		if len(cells) != 3 {
			return nil, fmt.Errorf("expected three cells in SEC SIC row, got %d", len(cells))
		}

		code, label := normalizeSIC(cells[0]), cells[2]
		if code == "" || label == "" {
			return nil, fmt.Errorf("invalid SEC SIC row for code %q", cells[0])
		}

		if previous, exists := seen[code]; exists {
			if previous != label {
				return nil, fmt.Errorf("conflicting titles for SEC SIC code %s", code)
			}

			continue
		}

		seen[code] = label
		codes = append(codes, dbgen.UpsertCodeParams{Scheme: sicScheme, SchemeVersion: date, Code: code, Label: label})
	}

	return codes, nil
}

func normalizeSIC(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 4 || strings.TrimLeft(value, "0") == "" || strings.Trim(value, "0123456789") != "" {
		return ""
	}

	return strings.Repeat("0", 4-len(value)) + value
}

func sicCells(row *html.Node) []string {
	var cells []string

	for cell := range row.ChildNodes() {
		if cell.Type != html.ElementNode || (cell.Data != "td" && cell.Data != "th") {
			continue
		}

		var value strings.Builder

		for node := range cell.Descendants() {
			if node.Type == html.TextNode {
				value.WriteString(node.Data)
			}
		}

		cells = append(cells, strings.Join(strings.Fields(value.String()), " "))
	}

	return cells
}
