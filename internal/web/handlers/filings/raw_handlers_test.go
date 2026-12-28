package filings_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/web/handlers/filings"
)

const rawKey = "0000000100/0000000100-26-000001"

const rawSource = `<SEC-DOCUMENT>0000000100-26-000001.txt
<SEC-HEADER>header
ACCESSION NUMBER: 0000000100-26-000001
CONFORMED SUBMISSION TYPE: SCHEDULE 13G
CENTRAL INDEX KEY: 0000000100
FILED AS OF DATE: 20260115
</SEC-HEADER>
<DOCUMENT>
<TYPE>SCHEDULE 13G
<SEQUENCE>1
<FILENAME>report.htm
<TEXT>
ORIGINAL
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`

func rawFixture(t *testing.T, logger *slog.Logger) (*http.ServeMux, string) {
	t.Helper()

	root := t.TempDir()
	parsed := filepath.Join(root, "parsed")

	source := filepath.Join(root, filepath.Base(rawKey)+".txt")
	if err := os.WriteFile(source, []byte(rawSource), 0o600); err != nil {
		t.Fatal(err)
	}

	filing, err := parser.ParseSubmission(t.Context(), source)
	if err != nil {
		t.Fatal(err)
	}

	filing.SourceBase, filing.SourcePath = "filings", filepath.Base(source)
	if _, err := parser.SaveParsedFiling(parsed, filing); err != nil {
		t.Fatal(err)
	}

	if err := parser.WriteSourceFingerprint(source); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	filings.RegisterRaw(mux, parsed, root, nil, logger)

	return mux, source
}

func TestRawSourceReplacement(t *testing.T) {
	mux, source := rawFixture(t, nil)

	const document = "/debug/raw/filings/" + rawKey + "/documents/0"

	const asset = "/viewer/" + rawKey + "/files/report.htm"

	requireResponse(t, requestServer(t, mux, asset), "ORIGINAL")

	updated := strings.Replace(rawSource, "<TEXT>\nORIGINAL", "<DESCRIPTION>shifted\n<TEXT>\nCURRENT", 1)
	if err := os.WriteFile(source, []byte(updated), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{document, asset} {
		record := requestServer(t, mux, path)
		if record.Code != http.StatusOK || strings.TrimSpace(record.Body.String()) != "CURRENT" {
			t.Errorf("%s status=%d body=%q", path, record.Code, record.Body.String())
		}
	}

	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}

	requireResponse(t, requestServer(t, mux, "/debug/raw/filings/"+rawKey), "report.htm")

	for _, path := range []string{document, asset} {
		if record := requestServer(t, mux, path); record.Code != http.StatusNotFound {
			t.Errorf("%s without source returned %d", path, record.Code)
		}
	}
}

func TestViewerFallbackDiagnostic(t *testing.T) {
	var logs bytes.Buffer

	mux, source := rawFixture(t, slog.New(slog.NewTextHandler(&logs, nil)))

	const viewer = "/viewer/" + rawKey + "/"

	requireResponse(t, requestServer(t, mux, viewer), "report.htm")

	manifest := filepath.Join(filepath.Dir(source), "tmp", "artifacts", rawKey, "manifest.json")
	if err := os.WriteFile(manifest, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	record := requestServer(t, mux, viewer)
	if record.Code != http.StatusOK || record.Body.String() != rawSource ||
		!strings.HasPrefix(record.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("fallback status=%d body=%q", record.Code, record.Body.String())
	}

	if strings.Count(logs.String(), "decode artifact manifest") != 1 ||
		!strings.Contains(logs.String(), filepath.Base(rawKey)) {
		t.Errorf("fallback diagnostic = %q", logs.String())
	}

	if asset := requestServer(t, mux, viewer+"files/report.htm"); asset.Code != http.StatusInternalServerError {
		t.Errorf("asset status=%d", asset.Code)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	cancelled := httptest.NewRecorder()
	mux.ServeHTTP(cancelled, httptest.NewRequestWithContext(ctx, http.MethodGet, viewer, nil))

	if cancelled.Body.String() == rawSource {
		t.Error("served fallback after cancellation")
	}
}
