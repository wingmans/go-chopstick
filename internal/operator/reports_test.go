package operator

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/parser"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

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

	if out.String() != "No ownership completion runs recorded.\n" {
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
