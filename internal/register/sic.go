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

	"golang.org/x/net/html"

	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

const (
	sicSource = "sic-codes"
	sicScheme = "sec-sic"
	sicURL    = "https://www.sec.gov/search-filings/standard-industrial-classification-sic-code-list"
)

// SICStatus reports the stored SEC SIC snapshots and their import status.
func (r Register) SICStatus(ctx context.Context) ([]dbgen.Import, error) {
	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return nil, setupError(err)
	}
	defer func() { _ = db.Close() }()

	return dbgen.New(db).ImportsBySource(ctx, sicSource)
}

// SyncSIC imports retained snapshots before downloading today's missing file.
func (r Register) SyncSIC(ctx context.Context, client *http.Client, cache, userAgent string, output io.Writer) error {
	return r.processSIC(ctx, cache, client, userAgent, output)
}

// ReprocessSIC imports retained snapshots offline.
func (r Register) ReprocessSIC(ctx context.Context, cache string, output io.Writer) error {
	return r.processSIC(ctx, cache, nil, "", output)
}

func (r Register) processSIC(ctx context.Context, cache string, client *http.Client, userAgent string, output io.Writer) error {
	db, err := sqlite.OpenExisting(ctx, r.Database, schemaVersion)
	if err != nil {
		return setupError(err)
	}
	defer func() { _ = db.Close() }()

	queries := dbgen.New(db)
	completed := make(map[string]bool)
	if client != nil {
		imports, err := queries.ImportsBySource(ctx, sicSource)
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
		name, hasPrefix := strings.CutPrefix(entry.Name(), sicSource+"-")
		date, hasSuffix := strings.CutSuffix(name, ".html")
		if !entry.Type().IsRegular() || !hasPrefix || !hasSuffix || !validDate(date) {
			continue
		}

		retained = true
		retainedToday = retainedToday || date == today

		if !completed[date] {
			if err := importSIC(ctx, queries, filepath.Join(cache, entry.Name()), date, sql.NullString{}, output); err != nil {
				return err
			}
		}
	}

	if client == nil {
		if !retained {
			fmt.Fprintln(output, "No retained SEC SIC files.")
		}
		return nil
	}

	if retainedToday {
		fmt.Fprintf(output, "SEC SIC %s: using retained HTML\n", today)
		return nil
	}

	path := filepath.Join(cache, sicSource+"-"+today+".html")
	if err := downloadSIC(ctx, client, userAgent, path); err != nil {
		snapshot := dbgen.RecordImportParams{Source: sicSource, ObservedOn: today, SourceUrl: sicURL}
		return recordSIC(ctx, queries, snapshot, err)
	}

	return importSIC(ctx, queries, path, today, sql.NullString{String: timestamp(), Valid: true}, output)
}

func downloadSIC(ctx context.Context, client *http.Client, userAgent, path string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, sicURL, nil)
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
		return sec.NewHTTPError(response, sicURL)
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

func importSIC(ctx context.Context, queries *dbgen.Queries, path, date string, syncedAt sql.NullString, output io.Writer) error {
	snapshot := dbgen.RecordImportParams{Source: sicSource, ObservedOn: date, SourceUrl: sicURL, SyncedAt: syncedAt}
	count, err := storeSIC(ctx, queries, path, date)
	if err == nil {
		snapshot.ImportedAt = sql.NullString{String: timestamp(), Valid: true}
		snapshot.RowCount = int64(count)
	}
	if err := recordSIC(ctx, queries, snapshot, err); err != nil {
		return err
	}

	fmt.Fprintf(output, "SEC SIC %s: stored %d codes\n", date, count)
	return nil
}

func recordSIC(ctx context.Context, queries *dbgen.Queries, snapshot dbgen.RecordImportParams, err error) error {
	if err != nil {
		snapshot.LastError = sql.NullString{String: err.Error(), Valid: true}
	}
	if err := errors.Join(err, queries.RecordImport(ctx, snapshot)); err != nil {
		return fmt.Errorf("SEC SIC %s: %w", snapshot.ObservedOn, err)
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

		code, label := cells[0], cells[2]
		if len(code) > 4 || strings.TrimLeft(code, "0") == "" || strings.Trim(code, "0123456789") != "" || label == "" {
			return nil, fmt.Errorf("invalid SEC SIC row for code %q", code)
		}
		code = strings.Repeat("0", 4-len(code)) + code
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
