package sec

import (
	"compress/gzip"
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

const maxNormalizedFilingSize = 1 << 30

// FilingDownloadConfig contains the settings for downloading filing files.
// Directory holds complete submissions named by accession.
type FilingDownloadConfig struct {
	Directory   string
	UserAgent   string
	BaseURL     string
	Noop        bool
	RequestGate *RequestGate
}

// FilingDownloader downloads filings with one request budget across its
// complete lifetime. Reuse one downloader for a batch.
type FilingDownloader struct {
	client edgarClient
	cfg    FilingDownloadConfig
}

// NewFilingDownloader creates a paced filing downloader.
func NewFilingDownloader(client *http.Client, cfg FilingDownloadConfig) (*FilingDownloader, error) {
	if err := validateFilingDownloadConfig(cfg); err != nil {
		return nil, err
	}

	gate := cfg.RequestGate
	if gate == nil {
		gate = NewRequestGate()
	}

	return &FilingDownloader{
		client: newEDGARClientWithGate(client, cfg.UserAgent, gate), cfg: cfg,
	}, nil
}

// Download downloads one authoritative raw filing submission.
func (d *FilingDownloader) Download(ctx context.Context, record EdgarIndex) error {
	return downloadReferencedFiles(ctx, d.client, d.cfg, record)
}

// UniqueFormTypes reads an EDGAR master TSV and returns its distinct form
// types in sorted order.
func UniqueFormTypes(masterPath string) ([]string, error) {
	file, err := os.Open(masterPath)
	if err != nil {
		return nil, fmt.Errorf("open master index %s: %w", masterPath, err)
	}
	defer func() { _ = file.Close() }()

	reader := NewIndexReader(file, IndexFilter{
		CIK:       "",
		CIKs:      nil,
		FormTypes: nil,
		Year:      0,
		FromYear:  0,
		ToYear:    0,
	})
	types := make(map[string]struct{})

	for {
		record, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("read master index %s: %w", masterPath, err)
		}

		types[record.FormType] = struct{}{}
	}

	result := make([]string, 0, len(types))
	for formType := range types {
		result = append(result, formType)
	}

	sort.Strings(result)

	return result, nil
}

// DownloadFiling downloads the raw submission referenced by one EdgarIndex.
// Nonempty regular files are reused.
func DownloadFiling(ctx context.Context, client *http.Client, cfg FilingDownloadConfig, record EdgarIndex) error {
	downloader, err := NewFilingDownloader(client, cfg)
	if err != nil {
		return err
	}

	return downloader.Download(ctx, record)
}

func validateFilingDownloadConfig(cfg FilingDownloadConfig) error {
	if strings.TrimSpace(cfg.UserAgent) == "" {
		return errors.New("user agent is required")
	}

	if strings.TrimSpace(cfg.Directory) == "" {
		return errors.New("filing directory is required")
	}

	return nil
}

func downloadReferencedFiles(ctx context.Context, client edgarClient, cfg FilingDownloadConfig, record EdgarIndex) error {
	return downloadReferencedFile(ctx, client, cfg, record.FilingPath)
}

func downloadReferencedFile(ctx context.Context, client edgarClient, cfg FilingDownloadConfig, relativePath string) error {
	started := time.Now()

	destination, err := localFilingPath(cfg.Directory, relativePath)
	if err != nil {
		return err
	}

	requestURL := archiveURL(cfg.BaseURL, relativePath)

	size, err := rawFilingSize(destination)
	if err != nil {
		return err
	}

	if size > 0 {
		if !cfg.Noop {
			if err := normalizeExistingFile(destination); err != nil {
				return err
			}
		}

		ctxlog.FromContext(ctx).Debug("fetched EDGAR filing",
			"source", "cache",
			"path", relativePath,
			"filename", filepath.Base(relativePath),
			"duration_ms", time.Since(started).Milliseconds(),
		)

		return nil
	}

	if cfg.Noop {
		ctxlog.FromContext(ctx).Info("would fetch EDGAR filing",
			"source", "network",
			"url", requestURL,
			"filename", filepath.Base(relativePath),
			"duration_ms", time.Since(started).Milliseconds(),
		)

		return nil
	}

	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return fmt.Errorf("create download directory: %w", err)
	}

	resp, err := client.get(ctx, requestURL)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	temporary, err := os.CreateTemp(filepath.Dir(destination), ".edgar-*.part")
	if err != nil {
		return fmt.Errorf("create temporary file for %s: %w", destination, err)
	}

	temporaryName := temporary.Name()
	defer func() { _ = os.Remove(temporaryName) }()

	body := resp.Body

	var compressedBody io.ReadCloser
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		compressedBody, err = gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("decompress %s: %w", requestURL, err)
		}

		body = compressedBody
		defer func() { _ = compressedBody.Close() }()
	}

	written, err := io.Copy(temporary, body)
	if err != nil {
		_ = temporary.Close()

		return fmt.Errorf("save %s: %w", destination, err)
	}

	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary file %s: %w", destination, err)
	}

	if written == 0 {
		return fmt.Errorf("empty filing from %s", requestURL)
	}

	if err := os.Rename(temporaryName, destination); err != nil {
		return fmt.Errorf("store downloaded file %s: %w", destination, err)
	}

	ctxlog.FromContext(ctx).Debug("fetched EDGAR filing",
		"source", "network",
		"url", requestURL,
		"filename", filepath.Base(relativePath),
		"duration_ms", time.Since(started).Milliseconds(),
	)

	return nil
}

func normalizeExistingFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open existing filing %s: %w", path, err)
	}

	header := make([]byte, 2)

	_, readErr := io.ReadFull(file, header)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		_ = file.Close()

		return fmt.Errorf("read existing filing %s: %w", path, readErr)
	}

	if len(header) < 2 || header[0] != 0x1f || header[1] != 0x8b {
		if err := file.Close(); err != nil {
			return fmt.Errorf("close existing filing %s: %w", path, err)
		}

		return nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = file.Close()

		return fmt.Errorf("rewind existing filing %s: %w", path, err)
	}

	reader, err := gzip.NewReader(file)
	if err != nil {
		_ = file.Close()

		return fmt.Errorf("open compressed filing %s: %w", path, err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(path), ".edgar-normalize-*.part")
	if err != nil {
		_ = reader.Close()
		_ = file.Close()

		return fmt.Errorf("create normalized filing %s: %w", path, err)
	}

	temporaryName := temporary.Name()
	cleanup := func() {
		_ = temporary.Close()
		_ = reader.Close()
		_ = file.Close()
		_ = os.Remove(temporaryName)
	}

	written, err := io.Copy(temporary, io.LimitReader(reader, maxNormalizedFilingSize+1))
	if err != nil {
		cleanup()

		return fmt.Errorf("decompress existing filing %s: %w", path, err)
	}

	if written == 0 {
		cleanup()

		return fmt.Errorf("empty decompressed filing %s", path)
	}

	if written > maxNormalizedFilingSize {
		cleanup()

		return fmt.Errorf("decompressed filing %s exceeds %d bytes", path, maxNormalizedFilingSize)
	}

	if err := reader.Close(); err != nil {
		cleanup()

		return fmt.Errorf("close compressed filing %s: %w", path, err)
	}

	if err := file.Close(); err != nil {
		_ = temporary.Close()
		_ = os.Remove(temporaryName)

		return fmt.Errorf("close existing filing %s: %w", path, err)
	}

	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryName)

		return fmt.Errorf("close normalized filing %s: %w", path, err)
	}

	if err := os.Rename(temporaryName, path); err != nil {
		_ = os.Remove(temporaryName)

		return fmt.Errorf("store normalized filing %s: %w", path, err)
	}

	return nil
}

func localFilingPath(directory, relativePath string) (string, error) {
	relativePath = strings.TrimSpace(relativePath)
	if relativePath == "" {
		return "", errors.New("filing path is empty")
	}

	cleanPath := filepath.Clean(filepath.FromSlash(strings.TrimPrefix(relativePath, "/")))
	if cleanPath == "." || cleanPath == ".." || strings.HasPrefix(cleanPath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid archive path %q", relativePath)
	}

	name := filepath.Base(cleanPath)
	if filepath.Ext(name) != ".txt" || name == ".txt" {
		return "", fmt.Errorf("invalid submission filename %q", name)
	}

	return filepath.Join(directory, name), nil
}

// LocalFilingPath returns the on-disk path for an SEC-relative archive path.
// It is exported for workflow packages that coordinate downloaded sources.
func LocalFilingPath(directory, relativePath string) (string, error) {
	return localFilingPath(directory, relativePath)
}

// NormalizeLocalFiling expands a cached gzip filing without performing network I/O.
func NormalizeLocalFiling(path string) error { return normalizeExistingFile(path) }

func archiveURL(baseURL, relativePath string) string {
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	return baseURL + "/" + strings.TrimLeft(relativePath, "/")
}

// RawFilingSize returns zero for absent or empty submissions.
func RawFilingSize(directory, filingPath string) (int64, error) {
	path, err := LocalFilingPath(directory, filingPath)
	if err != nil {
		return 0, err
	}

	return rawFilingSize(path)
}

func rawFilingSize(path string) (int64, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("inspect raw filing: %w", err)
	}

	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("raw filing %s is not a regular file", path)
	}

	return info.Size(), nil
}
