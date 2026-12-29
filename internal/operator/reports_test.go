package operator

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/register"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

func TestRegisterStatusFailsOnBrokenOutput(t *testing.T) {
	store := register.At(t.TempDir())
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := RegisterStatus(t.Context(), failedWriter{}, store, ""); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("register status: %v", err)
	}
}

func TestIndexPreviewUsesCallerLoggerAndReportsWriteFailure(t *testing.T) {
	var diagnostics bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&diagnostics, nil))

	err := DownloadIndex(t.Context(), nil, failedWriter{}, logger, sec.Config{Directory: t.TempDir(), UserAgent: "test", Noop: true, SinceYear: 2025})
	if !errors.Is(err, io.ErrClosedPipe) || !strings.Contains(diagnostics.String(), "starting SEC index refresh") {
		t.Fatalf("preview: %v, diagnostics %s", err, &diagnostics)
	}
}

func TestArtifactListWriter(t *testing.T) {
	t.Parallel()

	cfg := ArtifactsConfig{Operation: "list", ParsedDir: t.TempDir(), CIK: "1", Accession: "0000000001-26-000001"}

	_, err := parser.SaveParsedFiling(cfg.ParsedDir, &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion, ParserVersion: parser.ParserVersion,
		Metadata:  parser.FilingMetadata{CIK: cfg.CIK, Accession: cfg.Accession},
		Documents: []parser.SubmissionDocument{{Sequence: "1", Type: "8-K", Filename: "report.htm", ContentLength: 15}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Artifacts(t.Context(), &out, cfg); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "1\t8-K\t15\treport.htm\t\n") {
		t.Fatalf("artifact report = %q", out.String())
	}
}

func TestOwnershipBackfillRejectsInvalidCIK(t *testing.T) {
	t.Parallel()

	for _, cik := range []string{"", "  ", "15X6411", "00001536411"} {
		err := Ownership(t.Context(), nil, io.Discard, OwnershipConfig{
			Operation: "backfill", CIK: &cik, FromYear: 2024, Noop: true,
			MasterPath: "master.tsv", DatabasePath: "ownership.db", CacheDir: "cache",
		})
		if err == nil || !strings.Contains(err.Error(), "--cik") {
			t.Errorf("CIK %q: expected --cik error, got %v", cik, err)
		}
	}
}

func TestOwnershipPreviewWriter(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	cfg := OwnershipConfig{Operation: "backfill", Noop: true, FromYear: 2024, MasterPath: filepath.Join(root, "master.tsv")}

	const row = "100|Demo|13F-HR|2024-02-14|edgar/data/100/0000000100-24-000001.txt\n"
	if err := os.WriteFile(cfg.MasterPath, []byte(row+row), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Ownership(t.Context(), nil, &out, cfg); err != nil {
		t.Fatal(err)
	}

	if got := out.String(); got != "Ownership preview  selected 2  planned 1\n" {
		t.Fatalf("preview output: %q", got)
	}
}

func TestOwnershipStatusWriter(t *testing.T) {
	t.Parallel()

	cfg := OwnershipConfig{Operation: "status", DatabasePath: filepath.Join(t.TempDir(), "ownership.db")}

	db, err := ownershipstore.Initialize(t.Context(), cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Ownership(t.Context(), nil, &out, cfg); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "No stored ownership filings") {
		t.Fatalf("ownership report = %q", out.String())
	}
}

func TestTaxonomyReportDestination(t *testing.T) {
	t.Parallel()

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()

			cfg := TaxonomyConfig{Operation: "lint", Format: format, ParsedDir: t.TempDir()}
			check := func(data []byte) {
				t.Helper()

				if format == "json" {
					var batch taxonomyBatchReport
					if err := json.Unmarshal(data, &batch); err != nil || batch.Operation != "lint" {
						t.Fatalf("JSON report = %s, error = %v", data, err)
					}
				} else if string(data) != "taxonomy lint summary selected=0 findings=0 failed=0\n" {
					t.Fatalf("text report = %q", data)
				}
			}

			var out bytes.Buffer
			if err := Taxonomy(t.Context(), &out, cfg); err != nil {
				t.Fatal(err)
			}

			check(out.Bytes())

			if err := Taxonomy(t.Context(), failedWriter{}, cfg); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("write error = %v", err)
			}

			cfg.OutputPath = filepath.Join(t.TempDir(), "reports", "lint."+format)
			if err := Taxonomy(t.Context(), failedWriter{}, cfg); err != nil {
				t.Fatal(err)
			}

			data, err := os.ReadFile(cfg.OutputPath)
			if err != nil {
				t.Fatal(err)
			}

			check(data)
		})
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestOwnershipStatusDates(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	cfg := OwnershipConfig{
		Operation: "status", DatabasePath: filepath.Join(root, "ownership.db"),
		CacheDir: root, MasterPath: filepath.Join(root, "master.tsv"),
	}

	ctx := t.Context()

	db, err := ownershipstore.Initialize(ctx, cfg.DatabasePath)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	for accession, date := range map[string]string{
		"0000000001-23-000001": "2023-05-08",
		"0000000001-24-000002": "2024-05-12",
	} {
		if err := db.RecordOutcome(ctx, ownershipstore.Outcome{
			Accession: accession, FilingDate: date, FormType: "4", Family: "insider", Status: "failed",
		}); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	if err := Ownership(ctx, nil, &out, cfg); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "From       2023-05-08") || !strings.Contains(out.String(), "Through    2024-05-12") ||
		!strings.Contains(strings.Join(strings.Fields(out.String()), " "), "Forms 3/4/5 failed 2") {
		t.Fatalf("all stored filings: %s", out.String())
	}

	const master = "1|Owner|4|2023-05-08|edgar/data/1/0000000001-23-000001.txt\n" +
		"1|Owner|4|2024-05-12|edgar/data/1/0000000001-24-000002.txt\n" +
		"1|Owner|4|2024-05-13|edgar/data/1/0000000001-24-000003.txt\n"
	if err := os.WriteFile(cfg.MasterPath, []byte(master), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg.FromDate = time.Date(2024, 5, 12, 0, 0, 0, 0, time.UTC)
	cfg.Verbose = true

	out.Reset()

	if err := Ownership(ctx, nil, &out, cfg); err != nil {
		t.Fatal(err)
	}

	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"From 2024-05-12 Through 2024-05-13", "Forms 3/4/5 2 0 0 1 partial",
		"Forms 3/4/5 2024-05-13 2 1 0", "Forms 3/4/5 failed 1",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
}
