// Package sec reads SEC EDGAR feeds and company data and manages downloads
// and local copies of filing indexes and submissions.
package sec

import (
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"wingmans/chopstick/internal/platform/ctxlog"
)

const (
	EarliestYear         = 1993
	EarliestPipelineYear = 2016
	DefaultBaseURL       = "https://www.sec.gov/Archives"
	headerLines          = 11
	separator            = "|"
	requestBudget        = 125 * time.Millisecond
)

// Config contains the inputs used to download the quarterly indexes.
type Config struct {
	Directory     string
	ZipDirectory  string
	MasterPath    string
	SinceYear     int
	UserAgent     string
	RefreshLatest bool
	Stitch        bool
	BaseURL       string
	Noop          bool
	RequestGate   *RequestGate
}

// Archive describes one quarterly EDGAR index archive.
type Archive struct {
	URL      string
	FileName string
}

// QuarterlyArchives returns archives from sinceYear through the current
// quarter, newest first.
func QuarterlyArchives(sinceYear int, now time.Time, baseURL string) ([]Archive, error) {
	if sinceYear < EarliestYear {
		return nil, fmt.Errorf("start year must be %d or later", EarliestYear)
	}

	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	currentYear := now.Year()
	if sinceYear > currentYear {
		return []Archive{}, nil
	}

	currentQuarter := (int(now.Month())-1)/3 + 1
	archives := make([]Archive, 0, (currentYear-sinceYear+1)*4)

	for year := currentYear; year >= sinceYear; year-- {
		lastQuarter := 4
		if year == currentYear {
			lastQuarter = currentQuarter
		}

		for quarter := lastQuarter; quarter >= 1; quarter-- {
			fileName := fmt.Sprintf("%d-QTR%d.tsv", year, quarter)
			archives = append(archives, Archive{
				URL:      fmt.Sprintf("%s/edgar/full-index/%d/QTR%d/master.zip", baseURL, year, quarter),
				FileName: fileName,
			})
		}
	}

	return archives, nil
}

// DownloadIndex downloads and extracts all requested quarterly indexes.
func DownloadIndex(ctx context.Context, client *http.Client, cfg Config) error {
	if strings.TrimSpace(cfg.UserAgent) == "" {
		return errors.New("user agent is required")
	}

	if cfg.Directory == "" {
		return errors.New("directory is required")
	}

	edgarClient := newEDGARClientWithGate(client, cfg.UserAgent,
		cfg.RequestGate)

	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}

	archives, err := QuarterlyArchives(cfg.SinceYear, time.Now(), cfg.BaseURL)
	if err != nil {
		return err
	}

	zipDirectory := cfg.ZipDirectory
	if zipDirectory == "" {
		zipDirectory = cfg.Directory
	}

	masterPath := cfg.MasterPath
	if masterPath == "" {
		masterPath = filepath.Join(cfg.Directory, "master.tsv")
	}

	if cfg.Noop {
		logger := ctxlog.FromContext(ctx)
		for _, archive := range archives {
			logger.Info("would download EDGAR index archive",
				"url", archive.URL,
				"zip_path", filepath.Join(zipDirectory, strings.TrimSuffix(archive.FileName, ".tsv")+".zip"),
				"index_path", filepath.Join(cfg.Directory, archive.FileName),
			)
		}

		if cfg.Stitch {
			logger.Info("would stitch EDGAR indexes", "directory", cfg.Directory, "master_path", masterPath)
		}

		return nil
	}

	for _, directory := range []string{cfg.Directory, zipDirectory, filepath.Dir(masterPath)} {
		if err := os.MkdirAll(directory, 0o750); err != nil {
			return fmt.Errorf("create destination directory %s: %w", directory, err)
		}
	}

	cached := 0
	downloaded := 0
	extracted := 0

	for i, archive := range archives {
		if err := ctx.Err(); err != nil {
			return err
		}

		started := time.Now()
		logger := ctxlog.FromContext(ctx)
		logger.Debug("checking EDGAR index",
			"filename", archive.FileName,
			"completed", i,
			"total", len(archives))

		refresh := cfg.RefreshLatest && i == 0

		network, sourcePath, err := downloadArchive(ctx, edgarClient,
			cfg.Directory, zipDirectory, archive, refresh)
		if err != nil {
			return err
		}

		if _, err := writeChecksumContext(ctx, filepath.Join(cfg.Directory, archive.FileName),
			checksumSource(network), archive.URL); err != nil {
			return err
		}

		attrs := []any{
			"filename", archive.FileName,
			"duration_ms", time.Since(started).Milliseconds(),
		}
		switch {
		case network:
			downloaded++

			logger.Debug("downloaded and extracted EDGAR index",
				append(attrs, "source", "network", "url", archive.URL)...)
		case sourcePath == archive.FileName:
			cached++

			logger.Debug("reused cached EDGAR index",
				append(attrs, "source", "cache", "path", sourcePath)...)
		default:
			extracted++

			logger.Debug("extracted cached EDGAR index",
				append(attrs, "source", "cache", "path", sourcePath)...)
		}

		completed := i + 1
		if network || completed%5 == 0 || completed == len(archives) {
			logger.Info("EDGAR index progress",
				"completed", completed, "total", len(archives),
				"cached", cached, "extracted", extracted,
				"downloaded", downloaded)
		}
	}

	if cfg.Stitch {
		return StitchToContext(ctx, cfg.Directory, masterPath)
	}

	return nil
}

func checksumSource(network bool) string {
	if network {
		return "network"
	}

	return "cache"
}

type contextReader struct {
	done   <-chan struct{}
	err    func() error
	reader io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	select {
	case <-r.done:
		return 0, r.err()
	default:
	}

	return r.reader.Read(buffer)
}

func newContextReader(ctx context.Context, reader io.Reader) io.Reader {
	return contextReader{done: ctx.Done(), err: ctx.Err, reader: reader}
}

// Stitch concatenates all quarterly TSV files in directory into master.tsv.
func Stitch(directory string) error {
	return StitchTo(directory, filepath.Join(directory, "master.tsv"))
}

// StitchTo concatenates all quarterly TSV files in directory into destination.
func StitchTo(directory, destination string) error {
	return StitchToContext(context.Background(), directory, destination)
}

func StitchToContext(ctx context.Context, directory, destination string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	paths, err := filepath.Glob(filepath.Join(directory, "*-QTR*.tsv"))
	if err != nil {
		return fmt.Errorf("find quarterly indexes: %w", err)
	}

	if len(paths) == 0 {
		return fmt.Errorf("no quarterly TSV files found in %s", directory)
	}

	sort.Strings(paths)

	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return fmt.Errorf("create master index directory: %w", err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(destination), ".master-*.part")
	if err != nil {
		return fmt.Errorf("create stitched index: %w", err)
	}

	temporaryName := temporary.Name()
	defer func() { _ = os.Remove(temporaryName) }()

	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			_ = temporary.Close()

			return err
		}

		file, err := os.Open(path)
		if err != nil {
			_ = temporary.Close()

			return fmt.Errorf("open quarterly index %s: %w", path, err)
		}

		_, copyErr := io.Copy(temporary, newContextReader(ctx, file))

		closeErr := file.Close()
		if copyErr != nil {
			_ = temporary.Close()

			return fmt.Errorf("stitch quarterly index %s: %w", path, copyErr)
		}

		if closeErr != nil {
			_ = temporary.Close()

			return fmt.Errorf("close quarterly index %s: %w", path, closeErr)
		}
	}

	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close stitched index: %w", err)
	}

	if err := os.Rename(temporaryName, destination); err != nil {
		return fmt.Errorf("store stitched index %s: %w", destination, err)
	}

	_, err = writeChecksumContext(ctx, destination, "generated", "")

	return err
}

func downloadArchive(ctx context.Context, client edgarClient,
	directory, zipDirectory string, archive Archive, force bool,
) (bool, string, error) {
	indexPath := filepath.Join(directory, archive.FileName)
	if !force {
		if _, err := os.Stat(indexPath); err == nil {
			return false, archive.FileName, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, "", fmt.Errorf("check %s: %w", indexPath, err)
		}
	}

	zipPath := filepath.Join(zipDirectory, strings.TrimSuffix(archive.FileName, ".tsv")+".zip")

	zipPath, network, err := ensureZip(ctx, client, archive, zipPath, force)
	if err != nil {
		return false, "", err
	}

	if err := extractIndexContext(ctx, zipPath, indexPath); err != nil {
		return false, "", fmt.Errorf("extract %s: %w", archive.FileName, err)
	}

	if network {
		return true, "", nil
	}

	path, err := filepath.Rel(zipDirectory, zipPath)
	if err != nil {
		return false, "", fmt.Errorf("relative archive path %s: %w", zipPath, err)
	}

	return false, path, nil
}

func downloadZip(ctx context.Context, client edgarClient, url, destination string) error {
	resp, err := client.get(ctx, url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	temporary, err := os.CreateTemp(filepath.Dir(destination), ".edgar-*.part")
	if err != nil {
		return fmt.Errorf("create temporary archive: %w", err)
	}

	temporaryName := temporary.Name()
	defer func() { _ = os.Remove(temporaryName) }()

	if _, err := io.Copy(temporary, resp.Body); err != nil {
		_ = temporary.Close()

		return fmt.Errorf("save archive %s: %w", url, err)
	}

	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary archive: %w", err)
	}

	if !canOpenZip(temporaryName) {
		return fmt.Errorf("SEC response was not a valid ZIP archive: %s", url)
	}

	if err := os.Rename(temporaryName, destination); err != nil {
		return fmt.Errorf("store archive %s: %w", destination, err)
	}

	return nil
}

func canOpenZip(path string) bool {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return false
	}

	return reader.Close() == nil
}

func ensureZip(ctx context.Context, client edgarClient, archive Archive,
	zipPath string, force bool,
) (string, bool, error) {
	_, err := os.Stat(zipPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", false, fmt.Errorf("check %s: %w", zipPath, err)
	}

	if !force && err == nil && canOpenZip(zipPath) {
		return zipPath, false, nil
	}

	if !force {
		if legacyPath := legacyZipPath(zipPath); legacyPath != "" && canOpenZip(legacyPath) {
			return legacyPath, false, nil
		}
	}

	if err := downloadZip(ctx, client, archive.URL, zipPath); err != nil {
		return "", false, err
	}

	return zipPath, true, nil
}

func legacyZipPath(zipPath string) string {
	cacheDirectory := filepath.Join("data", "cache", "index-zips")
	if filepath.Dir(zipPath) != cacheDirectory {
		return ""
	}

	return filepath.Join("data", "raw", "index-zips", filepath.Base(zipPath))
}

func extractIndex(zipPath, indexPath string) error {
	return extractIndexContext(context.Background(), zipPath, indexPath)
}

func extractIndexContext(ctx context.Context, zipPath, indexPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	output, err := os.CreateTemp(filepath.Dir(indexPath), ".quarter-*.part")
	if err != nil {
		return fmt.Errorf("create index: %w", err)
	}
	defer func() { _ = os.Remove(output.Name()) }()
	defer func() { _ = output.Close() }()

	_, err = ReadQuarterIndex(ctx, zipPath, func(_ EdgarIndex, line string) error {
		if _, err := fmt.Fprintln(output, line); err != nil {
			return fmt.Errorf("write index: %w", err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := output.Close(); err != nil {
		return fmt.Errorf("close index: %w", err)
	}

	return os.Rename(output.Name(), indexPath)
}

// ReadQuarterIndex streams the retained master.idx and returns the SEC's
// last data date. Headers without a recognised date return a zero time.
func ReadQuarterIndex(ctx context.Context, zipPath string, visit func(EdgarIndex, string) error) (time.Time, error) {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = reader.Close() }()

	var master *zip.File

	for _, file := range reader.File {
		if file.Name == "master.idx" {
			master = file

			break
		}
	}

	if master == nil {
		return time.Time{}, errors.New("archive does not contain master.idx")
	}

	source, err := master.Open()
	if err != nil {
		return time.Time{}, fmt.Errorf("open master.idx: %w", err)
	}
	defer func() { _ = source.Close() }()

	var through time.Time

	scanner := bufio.NewScanner(newContextReader(ctx, source))
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for range headerLines {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return time.Time{}, fmt.Errorf("read master.idx header: %w", err)
			}

			return time.Time{}, errors.New("master.idx has fewer than 11 header lines")
		}

		if date, ok := strings.CutPrefix(scanner.Text(), "Last Data Received:"); ok {
			through, _ = time.Parse("January 2, 2006", strings.TrimSpace(date))
		}
	}

	rows := 0

	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			continue
		}

		record, err := parseIndexLine(line)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid master.idx row: %w", err)
		}

		if err := visit(record, line); err != nil {
			return time.Time{}, err
		}

		rows++
	}

	if err := scanner.Err(); err != nil {
		return time.Time{}, fmt.Errorf("read master.idx: %w", err)
	}

	if rows == 0 {
		return time.Time{}, errors.New("master.idx contains no filings")
	}

	return through, nil
}
