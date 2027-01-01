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
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"

	"golang.org/x/net/html"
)

const (
	sicSource = "sic-codes"
	sicURL    = "https://www.sec.gov/search-filings/standard-industrial-classification-sic-code-list"
)

// SECSources returns the list of SEC sources to process based on the input source string.
// If the source is empty, it returns all available sources.
func SECSources(source string) ([]string, error) {
	switch source {
	case "":
		return []string{sicSource, submissionsSource}, nil
	case sicSource, submissionsSource:
		return []string{source}, nil
	default:
		return nil, fmt.Errorf("%w: --source must be sic-codes or submissions", ErrInput)
	}
}

// ImportStatus describes one stored SEC snapshot and its import state.
type ImportStatus struct {
	Source     string
	ObservedOn string
	SourceURL  string
	SyncedAt   sql.NullString
	ImportedAt sql.NullString
	LastError  sql.NullString
	RowCount   int64
}

// SourceStatus reports the stored SEC snapshots and their import state.
func (r Register) SourceStatus(ctx context.Context, source string) ([]ImportStatus, error) {
	sources, err := SECSources(source)
	if err != nil {
		return nil, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return nil, setupError(err)
	}

	defer func() { _ = db.Close() }()

	queries := dbgen.New(db)

	var imports []ImportStatus

	for _, source := range sources {
		snapshots, err := queries.ListImportsBySource(ctx, source)
		if err != nil {
			return nil, fmt.Errorf("list imports for %s: %w", source, err)
		}

		for _, snapshot := range snapshots {
			imports = append(imports, ImportStatus(snapshot))
		}
	}

	return imports, nil
}

// Sync imports retained snapshots before downloading today's missing files.
func (r Register) Sync(ctx context.Context, client *http.Client, cache, userAgent, source string, output io.Writer) error {
	sources, err := SECSources(source)
	if err != nil {
		return err
	}

	return r.processSources(ctx, client, cache, userAgent, sources, output)
}

// Reprocess reports the selected sources and optionally replays retained inputs.
func (r Register) Reprocess(ctx context.Context, cache, filings, source string, noop bool, output io.Writer) ([]string, error) {
	sources, err := SECSources(source)
	if err != nil {
		return nil, err
	}

	if !noop {
		if err := r.processSources(ctx, nil, cache, "", sources, output); err != nil {
			return nil, err
		}
	}

	if source != "" {
		return sources, nil
	}

	sources = append(sources, "filing profiles", "calendar", "indexes")
	if noop {
		return sources, nil
	}

	if err := r.reprocessFilings(ctx, filings, output); err != nil {
		return nil, err
	}

	return sources, r.ReprocessIndexes(ctx, "", false, output)
}

func (r Register) processSources(ctx context.Context, client *http.Client, cache, userAgent string, sources []string, output io.Writer) error {
	db, err := sqlite.OpenExisting(ctx, r.Database)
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
		if err := processSEC(ctx, db, queries, client, cache, userAgent, source, output); err != nil {
			return err
		}
	}

	return nil
}

func processSEC(ctx context.Context, db *sql.DB, queries *dbgen.Queries,
	client *http.Client, cache, userAgent, source string, output io.Writer,
) error {
	sourceURL, extension, format := sicURL, ".html", "HTML"
	if source == submissionsSource {
		sourceURL, extension, format = submissionsURL, ".zip", "ZIP"
	}

	completed := make(map[string]bool)

	if client != nil {
		imports, err := queries.ListImportsBySource(ctx, source)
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
	// codes holds the newest SIC list. Submissions retain every observation.
	if source == sicSource {
		slices.Reverse(entries)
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
			snapshot := dbgen.RecordImportParams{Source: source, ObservedOn: date, SourceURL: sourceURL}
			if err := importSEC(ctx, db, queries, filepath.Join(cache, entry.Name()), snapshot, output); err != nil {
				return err
			}
		}

		if source == sicSource {
			break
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

	snapshot := dbgen.RecordImportParams{Source: source, ObservedOn: today, SourceURL: sourceURL}
	if source == submissionsSource {
		bulkClient := *client
		bulkClient.Timeout = 30 * time.Minute
		client = &bulkClient
	}

	if err := downloadSEC(ctx, client, sourceURL, userAgent, path); err != nil {
		return recordSECImportFailure(ctx, queries, snapshot, err)
	}

	snapshot.SyncedAt = sql.NullString{String: timestamp(), Valid: true}

	return importSEC(ctx, db, queries, path, snapshot, output)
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

// importSEC imports the SEC snapshot from the given path into the database and records the import status.
func importSEC(ctx context.Context, db *sql.DB, queries *dbgen.Queries,
	path string, snapshot dbgen.RecordImportParams, output io.Writer,
) error {
	started := time.Now()

	count, size, err := storeSECSnapshot(ctx, db, queries, path, snapshot)
	if err != nil {
		return recordSECImportFailure(ctx, queries, snapshot, err)
	}

	if snapshot.Source == submissionsSource {
		fmt.Fprintf(output, "SEC submissions %s: stored %d filers from %d bytes in %s\n",
			snapshot.ObservedOn, count, size, time.Since(started).Round(time.Millisecond))
	} else {
		fmt.Fprintf(output, "SEC SIC %s: stored %d codes\n", snapshot.ObservedOn, count)
	}

	return nil
}

// storeSECSnapshot stores the SEC snapshot in the database within a transaction and returns the count and size of stored records.
func storeSECSnapshot(ctx context.Context, db *sql.DB, queries *dbgen.Queries,
	path string, snapshot dbgen.RecordImportParams,
) (int, int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("begin import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txQueries := queries.WithTx(tx)

	var (
		count int
		size  int64
	)
	if snapshot.Source == submissionsSource {
		count, size, err = storeSubmissions(ctx, txQueries, path, snapshot.ObservedOn)
	} else {
		count, err = storeSIC(ctx, txQueries, path)
	}

	if err != nil {
		return 0, 0, err
	}

	snapshot.ImportedAt = sql.NullString{String: timestamp(), Valid: true}
	snapshot.RowCount = int64(count)

	if err := txQueries.RecordImport(ctx, snapshot); err != nil {
		return 0, 0, fmt.Errorf("record completed import: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("commit import: %w", err)
	}

	return count, size, nil
}

func recordSECImportFailure(ctx context.Context, queries *dbgen.Queries, snapshot dbgen.RecordImportParams, importErr error) error {
	snapshot.LastError = sql.NullString{String: importErr.Error(), Valid: true}
	err := errors.Join(importErr, queries.RecordImport(ctx, snapshot))

	return fmt.Errorf("SEC %s %s: %w", snapshot.Source, snapshot.ObservedOn, err)
}

// storeSIC stores SIC codes from the given HTML file into the database and returns the count of stored codes.
func storeSIC(ctx context.Context, queries *dbgen.Queries, path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = file.Close() }()

	codes, err := parseSIC(file)
	if err != nil {
		return 0, err
	}

	if err := queries.ClearCodes(ctx); err != nil {
		return 0, err
	}

	for _, code := range codes {
		if err := queries.CreateCode(ctx, code); err != nil {
			return 0, err
		}
	}

	return len(codes), nil
}

func parseSIC(input io.Reader) ([]dbgen.CreateCodeParams, error) {
	document, err := html.Parse(input)
	if err != nil {
		return nil, err
	}

	for table := range document.Descendants() {
		if table.Type != html.ElementNode || table.Data != "table" {
			continue
		}

		codes, err := parseSICTable(table)
		if err != nil || len(codes) > 0 {
			return codes, err
		}
	}

	return nil, errors.New("no codes found in the SEC SIC table")
}

// parseSICTable parses an HTML table node containing SIC codes and returns a slice of InsertCodeParams.
func parseSICTable(table *html.Node) ([]dbgen.CreateCodeParams, error) {
	var codes []dbgen.CreateCodeParams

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
		codes = append(codes, dbgen.CreateCodeParams{Code: code, Label: label})
	}

	return codes, nil
}

// normalizeSIC normalizes a SIC code to a 4-digit string, returning an empty string for invalid codes.
func normalizeSIC(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 4 || strings.TrimLeft(value, "0") == "" || strings.Trim(value, "0123456789") != "" {
		return ""
	}

	return strings.Repeat("0", 4-len(value)) + value
}

// SICOption is an exact code or a prefix offered by the register picker.
type SICOption struct {
	Code  string
	Label string
}

// SICOptions returns a list of SIC options matching the given search term.
func (r Register) SICOptions(ctx context.Context, term string) ([]SICOption, error) {
	term = strings.ToLower(strings.TrimSpace(term))

	prefix := strings.TrimRight(term, "x")
	if len(term) > 4 || strings.Trim(prefix, "0123456789") != "" || (term != prefix && len(prefix) < 2) {
		return nil, nil
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return nil, setupError(err)
	}
	defer func() { _ = db.Close() }()

	codes, err := dbgen.New(db).ListSICCodes(ctx)
	if err != nil {
		return nil, err
	}

	var (
		options   []SICOption
		lastGroup string
	)

	for _, code := range codes {
		if term == "" {
			group := code.Code[:2]
			if group != lastGroup {
				options = append(options, SICOption{Code: group + "xx"})
				lastGroup = group
			}

			continue
		}

		if !strings.HasPrefix(code.Code, prefix) {
			continue
		}

		if len(options) == 0 && (len(prefix) == 2 || len(prefix) == 3) {
			options = append(options, SICOption{Code: prefix + strings.Repeat("x", 4-len(prefix))})
		}

		options = append(options, SICOption{Code: code.Code, Label: code.Label})
	}

	return options, nil
}

// sicCells extracts the text content of each cell in an HTML row and returns them as a slice of strings.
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
