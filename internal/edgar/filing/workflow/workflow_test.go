package workflow

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/ctxlog"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	. "wingmans/chopstick/internal/edgar/sec"
)

func workflowConfig(t *testing.T) (FilingDownloadConfig, ProcessingConfig) {
	t.Helper()
	root := t.TempDir()
	initializeAnalysis(t, root)

	return FilingDownloadConfig{
			Directory: filepath.Join(root, "filings"),
			UserAgent: "Test test@example.com", BaseURL: "https://example.test", Noop: false,
		},
		ProcessingConfig{
			Directory: filepath.Join(root, "parsed"), FilingsDirectory: filepath.Join(root, "filings"),
			FormType: "", Reprocess: false, Noop: false,
		}
}

func checkRevenue(t *testing.T, db *filingstore.Store) {
	t.Helper()

	const accession = "0000000123-24-000001"

	view, err := db.LoadFilingView(t.Context(), "0000000123", accession)
	if err != nil || view.Metadata.Accession != accession || view.Metadata.CIK != "0000000123" {
		t.Fatalf("projected identity %+v: %v", view.Metadata, err)
	}

	requireRevenue(t, view, "42")
}

func requireRevenue(t *testing.T, view filingview.View, value string) {
	t.Helper()

	for _, group := range view.Statements.Income.Groups {
		for _, row := range group.Rows {
			if row.Key == "revenue" && row.Unit == "USD" && row.Values["FY2024"].Value == value {
				return
			}
		}
	}

	t.Fatalf("missing FY2024 revenue %s USD: %+v", value, view.Statements.Income)
}

func TestFilingWorkflowDownloadsFiltersAndReuses(t *testing.T) {
	const annualForm = "10-K"

	download, processing := workflowConfig(t)
	master := writeSubmission(t, "123|Example|10-K|2024-01-01|edgar/data/123/0000000123-24-000001.txt\n"+
		"123|Example|8-K|2024-01-01|0000000123-24-000002.txt\n"+
		"123|Example|10-K|2023-01-01|0000000123-24-000003.txt\n"+
		"456|Other|10-K|2024-01-01|0000000123-24-000004.txt\n")
	filter := IndexFilter{
		CIK: "123", CIKs: nil, FormTypes: []string{annualForm},
		Year: 2024, FromYear: 0, ToYear: 0,
	}
	requests := 0

	db, closeDB, err := getAnalysisStore(t.Context(), processing)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	var client http.Client

	client.Transport = roundTripper(func(request *http.Request) (*http.Response, error) {
		requests++

		if request.URL.Path != "/edgar/data/123/0000000123-24-000001.txt" {
			t.Fatal("downloaded a filtered record")
		}

		payload := submissionText(testInstance, testInstanceFilename)

		var response http.Response

		response.StatusCode = http.StatusOK
		response.Body = io.NopCloser(strings.NewReader(payload))
		response.Header = make(http.Header)

		return &response, nil
	})

	first, err := ProcessFilings(t.Context(), &client, master, download, processing, filter)
	if err != nil || first.Processed != 1 || first.Selected != 1 || requests != 1 {
		t.Fatalf("first=%+v requests=%d error=%v", first, requests, err)
	}

	checkRevenue(t, db)

	second, err := ProcessFilings(t.Context(), &client, master, download, processing, filter)
	if err != nil || second.Reused != 1 || requests != 1 {
		t.Fatalf("second=%+v requests=%d error=%v", second, requests, err)
	}

	checkRevenue(t, db)

	processing.Reprocess = true

	third, err := ProcessFilings(t.Context(), &client, master, download, processing, filter)
	if err != nil || third.Processed != 1 || requests != 1 {
		t.Fatalf("forced=%+v requests=%d error=%v", third, requests, err)
	}

	checkRevenue(t, db)
}

func TestIndexedFilingRejectsWrongCachedAccession(t *testing.T) {
	const (
		selected = "0000000123-24-000001"
		other    = "0000000123-24-000002"
	)

	ctx := t.Context()
	download, processing := workflowConfig(t)
	master := writeSubmission(t, "123|Example|10-K|2025-01-31|edgar/data/123/"+selected+".txt\n")
	body := submissionText(testInstance, testInstanceFilename)
	path := filepath.Join(download.Directory, selected+".txt")

	if err := os.MkdirAll(download.Directory, 0o700); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(strings.ReplaceAll(body, selected, other)), 0o600); err != nil {
		t.Fatal(err)
	}

	db, closeDB, err := getAnalysisStore(ctx, processing)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	var filter IndexFilter

	if result, err := ProcessFilings(ctx, nil, master, download, processing, filter); err == nil || result.Failed != 1 {
		t.Errorf("download accepted wrong accession: %+v, %v", result, err)
	}

	if result, err := ProcessLocalFilings(ctx, master, download.Directory, processing, filter); err == nil || result.Failed != 1 {
		t.Errorf("local parse accepted wrong accession: %+v, %v", result, err)
	}

	if _, err := db.LoadFilingView(ctx, "123", other); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("wrong projection: %v", err)
	}

	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	if result, err := ProcessFilings(ctx, nil, master, download, processing, filter); err != nil || result.Processed != 1 {
		t.Fatalf("corrected cache: %+v, %v", result, err)
	}

	checkRevenue(t, db)
}

func TestFilingWorkflowAccessionList(t *testing.T) {
	const (
		first  = "0000000123-24-000001"
		second = "0000000456-24-000002"
		row    = "123|Example|10-K|2024-01-01|edgar/data/123/" + first + ".txt\n"
	)

	cofiler := "999|Co-filer|10-K|2024-01-01|edgar/data/999/" + first + ".txt\n"
	master := writeSubmission(t, cofiler+row+row+
		"123|Example|10-K|2024-01-01|edgar/data/123/0000000123-24-000011.txt\n"+
		"123|Example|10-Q|2024-04-01|edgar/data/123/"+second+".txt\n")
	download, processing := workflowConfig(t)
	filter := IndexFilter{Accessions: map[string]struct{}{first: {}, second: {}}, CIKs: []string{"0000000123"}, Year: 2024}
	requests := 0
	client := &http.Client{Transport: roundTripper(func(request *http.Request) (*http.Response, error) {
		requests++

		if request.URL.Path != "/edgar/data/123/"+first+".txt" {
			t.Fatalf("unexpected download: %s", request.URL)
		}

		return &http.Response{
			StatusCode: http.StatusOK, Header: make(http.Header),
			Body: io.NopCloser(strings.NewReader(submissionText(testInstance, testInstanceFilename))),
		}, nil
	})}

	filter.FormTypes = []string{"10-K"}

	summary, err := ProcessFilings(t.Context(), client, master, download, processing, filter)
	if err == nil || !strings.Contains(err.Error(), second) || summary.Selected != 0 || requests != 0 {
		t.Fatalf("partial list: summary=%+v requests=%d err=%v", summary, requests, err)
	}

	download.Noop, filter.FormTypes = true, nil

	summary, err = ProcessFilings(t.Context(), client, master, download, processing, filter)
	if err != nil || summary.Planned != 2 || summary.Selected != 2 || requests != 0 {
		t.Fatalf("preview: summary=%+v requests=%d err=%v", summary, requests, err)
	}

	delete(filter.Accessions, second)

	download.Noop = false

	summary, err = ProcessFilings(t.Context(), client, master, download, processing, filter)
	if err != nil || summary.Processed != 1 || requests != 1 {
		t.Fatalf("first pass: summary=%+v requests=%d err=%v", summary, requests, err)
	}

	summary, err = ProcessFilings(t.Context(), client, master, download, processing, filter)
	if err != nil || summary.Reused != 1 || requests != 1 {
		t.Fatalf("repeat: summary=%+v requests=%d err=%v", summary, requests, err)
	}
}

func TestFilingWorkflowNoopLeavesMissingAndCompressedSourcesUntouched(t *testing.T) {
	download, processing := workflowConfig(t)
	download.Noop = true

	master := writeSubmission(t, "123|Example|10-K|2024-01-01|0000000123-24-000002.txt\n"+
		"123|Example|10-K|2024-01-01|0000000123-24-000001.txt\n")
	if err := os.MkdirAll(download.Directory, 0o750); err != nil {
		t.Fatal(err)
	}

	var buffer bytes.Buffer

	writer := gzip.NewWriter(&buffer)
	if _, err := writer.Write([]byte(submissionText(testInstance, testInstanceFilename))); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	compressed := filepath.Join(download.Directory, "0000000123-24-000001.txt")
	if err := os.WriteFile(compressed, buffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	var client http.Client

	client.Transport = roundTripper(func(*http.Request) (*http.Response, error) {
		t.Fatal("network in noop")

		return nil, errors.New("unexpected network")
	})

	var filter IndexFilter

	summary, err := ProcessFilings(t.Context(), &client, master, download, processing, filter)
	if err != nil || summary.Planned != 2 {
		t.Fatalf("summary=%+v error=%v", summary, err)
	}

	data, err := os.ReadFile(compressed)
	if err != nil || !bytes.Equal(data, buffer.Bytes()) {
		t.Fatal("noop normalized cached source")
	}

	for _, path := range []string{filepath.Join(download.Directory, "0000000123-24-000002.txt"), processing.Directory} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("noop created %s", path)
		}
	}
}

func TestFilingWorkflowContinuesAfterDownloadFailure(t *testing.T) {
	download, processing := workflowConfig(t)

	db, closeDB, err := getAnalysisStore(t.Context(), processing)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	master := writeSubmission(t, "123|Example|10-K|2024-01-01|0000000123-24-000002.txt\n"+
		"123|Example|10-K|2024-01-01|0000000123-24-000001.txt\n")

	var client http.Client

	client.Transport = roundTripper(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path == "/0000000123-24-000002.txt" {
			return nil, errors.New("download failed")
		}

		var response http.Response

		response.StatusCode = http.StatusOK
		response.Header = make(http.Header)
		response.Body = io.NopCloser(strings.NewReader(submissionText(testInstance, testInstanceFilename)))

		return &response, nil
	})

	var filter IndexFilter

	summary, err := ProcessFilings(t.Context(), &client, master, download, processing, filter)
	if err == nil || summary.Selected != 2 || summary.Failed != 1 || summary.Processed != 1 {
		t.Fatalf("summary=%+v error=%v", summary, err)
	}

	checkRevenue(t, db)
}

func TestProcessLocalFilingsProcessesAvailableUnprocessedRecords(t *testing.T) {
	root := t.TempDir()
	initializeAnalysis(t, root)
	filings := filepath.Join(root, "filings")
	parsed := filepath.Join(root, "parsed")

	localPath, err := LocalFilingPath(filings, "edgar/data/123/0000000123-24-000001.txt")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(localPath), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(localPath, []byte(submissionText(testInstance, testInstanceFilename)), 0o600); err != nil {
		t.Fatal(err)
	}

	master := writeSubmission(t, "123|Example|10-K|2024-01-01|edgar/data/123/0000000123-24-000001.txt\n"+
		"123|Example|10-Q|2024-01-01|0000000123-24-000002.txt\n")
	processing := ProcessingConfig{Directory: parsed, FilingsDirectory: filings, FormType: "", Reprocess: false, Noop: false}
	filter := IndexFilter{
		CIK: "123", CIKs: nil, FormTypes: nil,
		Year: 2024, FromYear: 0, ToYear: 0,
	}

	db, closeDB, err := getAnalysisStore(t.Context(), processing)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	other := strings.ReplaceAll(submissionText(testInstance, testInstanceFilename), "0000000123-24-000001", "0000000123-24-000003")
	if _, err := ProcessSubmission(t.Context(), writeSubmission(t, other), processing); err != nil {
		t.Fatal(err)
	}

	var warnings bytes.Buffer

	ctx := ctxlog.WithLogger(t.Context(), slog.New(slog.NewTextHandler(&warnings, nil)))

	first, err := ProcessLocalFilings(ctx, master, filings, processing, filter)
	if err != nil || first.Selected != 1 || first.Processed != 1 {
		t.Fatalf("first=%+v error=%v", first, err)
	}

	checkRevenue(t, db)

	second, err := ProcessLocalFilings(t.Context(), master, filings, processing, filter)
	if err != nil || second.Selected != 1 || second.Reused != 1 {
		t.Fatalf("second=%+v error=%v", second, err)
	}

	checkRevenue(t, db)

	if !strings.Contains(warnings.String(), "0000000123-24-000002") || !strings.Contains(warnings.String(), "extraction blocked") {
		t.Errorf("missing raw warning: %s", &warnings)
	}

	if err := os.Remove(localPath); err != nil {
		t.Fatal(err)
	}

	warnings.Reset()

	if _, err := ProcessLocalFilings(ctx, master, filings, processing, filter); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(warnings.String(), "0000000123-24-000001") {
		t.Errorf("missing existing view warning: %s", &warnings)
	}

	checkRevenue(t, db)
}
