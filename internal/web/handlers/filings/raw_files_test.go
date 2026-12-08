package filings

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"wingmans/chopstick/internal/edgar/parser"
)

func TestRawFilesLoadsFilingAndSourcePath(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	parsedDir := filepath.Join(root, "parsed")

	filingsDir := filepath.Join(root, "cache", "filings")
	if err := os.MkdirAll(filingsDir, 0o750); err != nil {
		t.Fatal(err)
	}

	sourcePath := filepath.Join(filingsDir, "sample.txt")
	if err := os.WriteFile(sourcePath, []byte("sample"), 0o600); err != nil {
		t.Fatal(err)
	}

	store := newRawFiles(parsedDir, filepath.Join(root, "cache", "filings"))
	filing := parsedFiling("0001193125-26-000001", "10-K")
	filing.SourceBase = "filings"
	filing.SourcePath = "sample.txt"

	if _, err := parser.SaveParsedFiling(parsedDir, filing); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.loadParsedFiling(t.Context(), "0000789019", filing.Metadata.Accession)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Metadata.CIK != "789019" {
		t.Fatalf("loaded CIK=%q, want 789019", loaded.Metadata.CIK)
	}

	source, err := store.resolveSourcePath(t.Context(), loaded)
	if err != nil {
		t.Fatal(err)
	}

	expectedSource, err := filepath.EvalSymlinks(sourcePath)
	if err != nil {
		t.Fatal(err)
	}

	if source != expectedSource {
		t.Fatalf("source=%q, want %q", source, expectedSource)
	}
}

func TestRawFilesRejectsSymlinkedSourceOutsideRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	parsedDir := filepath.Join(root, "parsed")

	filingsDir := filepath.Join(root, "cache", "filings")
	if err := os.MkdirAll(filingsDir, 0o750); err != nil {
		t.Fatal(err)
	}

	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(filingsDir, "linked.txt")

	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	filing := parsedFiling("0001193125-26-000001", "10-Q")
	filing.SourceBase = "filings"
	filing.SourcePath = "linked.txt"

	_, err := newRawFiles(parsedDir, filepath.Join(root, "cache", "filings")).resolveSourcePath(t.Context(), filing)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("SourcePath error = %v, want os.ErrNotExist", err)
	}
}

func parsedFiling(accession, formType string) *parser.ParsedFiling {
	return &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion,
		ParserVersion: parser.ParserVersion,
		SourcePath:    "",
		SourceBase:    "",
		SourceSHA256:  "",
		Metadata: parser.FilingMetadata{
			Accession:  accession,
			CIK:        "789019",
			FormType:   formType,
			FilingDate: "20260914",
			Filers: []parser.SubmissionFiler{{
				CIK: "789019", Name: "Alpha Corp.", Header: []string{},
			}},
			Items: []string{},
		},
		Documents:   []parser.SubmissionDocument{},
		Instances:   []parser.XBRLInstance{},
		Status:      parser.ParseComplete,
		Diagnostics: []parser.ParseDiagnostic{},
	}
}
