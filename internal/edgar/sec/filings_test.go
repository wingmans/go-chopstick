package sec

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var errUnexpectedNetworkRequest = errors.New("unexpected network request")

func TestUniqueFormTypes(t *testing.T) {
	directory := t.TempDir()
	masterPath := filepath.Join(directory, "master.tsv")

	contents := strings.Join([]string{
		"1|One|10-Q|2024-01-01|edgar/data/1/q.txt",
		"2|Two|10-K|2024-01-02|edgar/data/2/k.txt",
		"3|Three|10-Q|2024-01-03|edgar/data/3/q.txt",
	}, "\n")
	if err := os.WriteFile(masterPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	formTypes, err := UniqueFormTypes(masterPath)
	if err != nil {
		t.Fatalf("UniqueFormTypes returned error: %v", err)
	}

	if got, want := strings.Join(formTypes, ","), "10-K,10-Q"; got != want {
		t.Fatalf("unexpected form types %q, want %q", got, want)
	}
}

func TestDownloadFilingSkipsExistingFiles(t *testing.T) {
	directory := t.TempDir()
	record := EdgarIndex{
		CIK:         "1",
		CompanyName: "",
		FormType:    "10-K",
		DateFiled:   time.Time{},
		FilingPath:  "edgar/data/1/filing.txt",
		IndexPath:   "edgar/data/1/filing-index.html",
	}

	filingPath, err := localFilingPath(directory, record.FilingPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(filingPath), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filingPath, []byte("already downloaded"), 0o600); err != nil {
		t.Fatal(err)
	}

	indexPath := filepath.Join(directory, filepath.FromSlash(record.IndexPath))
	if err := os.MkdirAll(filepath.Dir(indexPath), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(indexPath, []byte("already downloaded"), 0o600); err != nil {
		t.Fatal(err)
	}

	client := &http.Client{
		Transport: roundTripper(func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected network request for existing file")

			return nil, errUnexpectedNetworkRequest
		}),
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       0,
	}

	if err := DownloadFiling(context.Background(), client, FilingDownloadConfig{
		Directory: directory,
		UserAgent: "Example contact@example.test",
		BaseURL:   "",
		Noop:      false,
	}, record); err != nil {
		t.Fatalf("DownloadFiling returned error: %v", err)
	}

	if _, err := os.Stat(indexPath); err != nil {
		t.Fatalf("expected existing index file, stat error: %v", err)
	}
}

func TestDownloadFilingNormalizesExistingGzipFile(t *testing.T) {
	directory := t.TempDir()
	record := EdgarIndex{
		CIK:         "1",
		CompanyName: "",
		FormType:    "10-K",
		DateFiled:   time.Time{},
		FilingPath:  "edgar/data/1/filing.txt",
		IndexPath:   "",
	}

	filingPath, err := localFilingPath(directory, record.FilingPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(filingPath), 0o750); err != nil {
		t.Fatal(err)
	}

	file, err := os.Create(filingPath)
	if err != nil {
		t.Fatal(err)
	}

	writer := gzip.NewWriter(file)
	if _, err := writer.Write([]byte("readable filing")); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	client := &http.Client{
		Transport: roundTripper(func(*http.Request) (*http.Response, error) {
			t.Fatal("unexpected network request for existing compressed file")

			return nil, errUnexpectedNetworkRequest
		}),
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       0,
	}

	if err := DownloadFiling(context.Background(), client, FilingDownloadConfig{
		Directory: directory,
		UserAgent: "Example contact@example.test",
		BaseURL:   "",
		Noop:      false,
	}, record); err != nil {
		t.Fatalf("DownloadFiling returned error: %v", err)
	}

	data, err := os.ReadFile(filingPath)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "readable filing" {
		t.Fatalf("unexpected normalized content %q", data)
	}
}

func TestDownloadFilingIgnoresLegacySynthesizedIndexPath(t *testing.T) {
	directory := t.TempDir()
	record := EdgarIndex{
		CIK:         "1",
		CompanyName: "",
		FormType:    "10-K",
		DateFiled:   time.Time{},
		FilingPath:  "edgar/data/1/filing.txt",
		IndexPath:   "edgar/data/1/filing-index.html",
	}

	requests := 0
	client := &http.Client{
		Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
			requests++

			return &http.Response{
				Status:           "200 OK",
				StatusCode:       http.StatusOK,
				Proto:            "HTTP/1.1",
				ProtoMajor:       1,
				ProtoMinor:       1,
				Header:           make(http.Header),
				Body:             io.NopCloser(strings.NewReader(req.URL.Path)),
				ContentLength:    -1,
				TransferEncoding: nil,
				Close:            false,
				Uncompressed:     false,
				Trailer:          nil,
				Request:          req,
				TLS:              nil,
			}, nil
		}),
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       0,
	}

	cfg := FilingDownloadConfig{
		Directory: directory,
		UserAgent: "Example contact@example.test",
		BaseURL:   "https://example.test/Archives",
		Noop:      false,
	}

	downloader, err := NewFilingDownloader(client, cfg)
	if err != nil {
		t.Fatal(err)
	}

	if err := downloader.Download(t.Context(), record); err != nil {
		t.Fatalf("DownloadFiling returned error: %v", err)
	}

	other := record
	other.CIK = "2"

	other.FilingPath = "edgar/data/2/filing.txt"
	if err := downloader.Download(t.Context(), other); err != nil {
		t.Fatalf("reuse through another SEC path: %v", err)
	}

	if requests != 1 {
		t.Fatalf("expected 1 request, got %d", requests)
	}

	path := filepath.Join(directory, "filing.txt")

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "/Archives/"+record.FilingPath {
		t.Fatalf("unexpected content for %s: %q", record.FilingPath, data)
	}

	indexPath := filepath.Join(directory, filepath.FromSlash(record.IndexPath))
	if _, err := os.Stat(indexPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy synthesized index was downloaded: %v", err)
	}
}

func TestDownloadRecoversEmptyFiling(t *testing.T) {
	dir := t.TempDir()
	cfg := FilingDownloadConfig{Directory: dir, UserAgent: "Example contact@example.test"}
	record := EdgarIndex{FilingPath: "edgar/data/1/filing.txt"}

	path := filepath.Join(dir, "filing.txt")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	requests := 0
	client := &http.Client{Transport: roundTripper(func(*http.Request) (*http.Response, error) {
		requests++

		body := ""
		if requests > 1 {
			body = "recovered"
		}

		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}

	if err := DownloadFiling(t.Context(), client, cfg, record); err == nil {
		t.Fatal("accepted an empty filing")
	}

	for range 2 {
		if err := DownloadFiling(t.Context(), client, cfg, record); err != nil {
			t.Fatal(err)
		}
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != "recovered" || requests != 2 {
		t.Fatalf("filing=%q err=%v requests=%d", got, err, requests)
	}

	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(path+".original", path); err != nil {
		t.Fatal(err)
	}

	if err := DownloadFiling(t.Context(), client, cfg, record); err == nil || requests != 2 {
		t.Fatalf("symlink err=%v requests=%d", err, requests)
	}

	if _, err := RawFilingSize(path+".original", "filing.txt"); err == nil {
		t.Fatal("ignored cache inspection failure")
	}
}
