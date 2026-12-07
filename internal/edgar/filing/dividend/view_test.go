package dividend

import (
	"os"
	"path/filepath"
	"testing"

	"wingman.com/chopstick/internal/edgar/parser"
)

func TestRebuildExtractsAnnouncementAndEvidence(t *testing.T) {
	root := t.TempDir()
	source := []byte("Microsoft declared a quarterly dividend of $0.83 per share. " +
		"The ex-dividend date is April 10, 2026. The record date is April 11, " +
		"2026. The dividend is payable on April 30, 2026.")

	sourcePath := filepath.Join(root, "announcement.txt")
	if err := os.WriteFile(sourcePath, source, 0o600); err != nil {
		t.Fatal(err)
	}

	filing := &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion,
		ParserVersion: parser.ParserVersion,
		SourceBase:    "absolute",
		SourcePath:    sourcePath,
		Metadata: parser.FilingMetadata{
			Accession:  "0000789019-26-000001",
			CIK:        "789019",
			FormType:   "8-K",
			FilingDate: "20260401",
			Filers:     []parser.SubmissionFiler{{Name: "MICROSOFT CORP"}},
		},
		Documents: []parser.SubmissionDocument{{
			Filename: "release.htm", ContentOffset: 0,
			ContentLength: int64(len(source)),
		}},
	}
	if _, err := parser.SaveParsedFiling(root, filing); err != nil {
		t.Fatal(err)
	}

	events, observations, err := Extract(t.Context(), root, "", filing)
	if err != nil {
		t.Fatal(err)
	}

	viewData := View{
		SchemaVersion: SchemaVersion, CIK: filing.Metadata.CIK,
		Company: filing.Metadata.Filers[0].Name,
		Events:  events, Observations: observations,
	}

	path, err := Save(root, viewData)
	if err != nil {
		t.Fatal(err)
	}

	view, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(view.Events) != 1 {
		t.Fatalf("events=%d, want 1", len(view.Events))
	}

	event := view.Events[0]
	if event.AmountPerShare != "0.83" || event.DeclarationDate != "20260401" ||
		event.ExDate != "April 10, 2026" || event.RecordDate != "April 11, 2026" ||
		event.PayableDate != "April 30, 2026" {
		t.Fatalf("unexpected event: %+v", event)
	}

	if len(event.Sources) != 1 || event.Sources[0].Evidence == "" {
		t.Fatalf("event source evidence missing: %+v", event.Sources)
	}
}

func TestRebuildExtractsGolden10QReconciliation(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "golden", "formtypes",
		"sample_10-Q.txt")

	filing, err := parser.ParseSubmission(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()

	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}

	filing.SourceBase, filing.SourcePath = "absolute", absolute
	if _, err := parser.SaveParsedFiling(root, filing); err != nil {
		t.Fatal(err)
	}

	events, observations, err := Extract(t.Context(), root, "", filing)
	if err != nil {
		t.Fatal(err)
	}

	viewPath, err := Save(root, View{
		SchemaVersion: SchemaVersion, CIK: filing.Metadata.CIK,
		Events: events, Observations: observations,
	})
	if err != nil {
		t.Fatal(err)
	}

	view, err := Load(viewPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(view.Observations) == 0 {
		t.Fatal("golden 10-Q produced no dividend observations")
	}

	for _, observation := range view.Observations {
		if observation.FormType != "10-Q" || observation.Accession != filing.Metadata.Accession {
			t.Fatalf("unexpected observation provenance: %+v", observation)
		}
	}
}

func TestRebuildSkipsUnavailableAnnouncementSource(t *testing.T) {
	root := t.TempDir()

	filing := &parser.ParsedFiling{
		SchemaVersion: parser.ParsedSchemaVersion,
		ParserVersion: parser.ParserVersion,
		SourceBase:    "absolute",
		SourcePath:    filepath.Join(root, "missing.txt"),
		Metadata: parser.FilingMetadata{
			Accession:  "0000789019-26-000002",
			CIK:        "789019",
			FormType:   "8-K",
			FilingDate: "20260402",
		},
	}
	if _, err := parser.SaveParsedFiling(root, filing); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Extract(t.Context(), root, "", filing); err != nil {
		t.Fatalf("rebuild returned error for unavailable source: %v", err)
	}
}

func TestReplaceFilingContribution(t *testing.T) {
	root := t.TempDir()
	source := []byte("Declared a dividend of $0.83 per share.")

	sourcePath := filepath.Join(root, "announcement.txt")
	if err := os.WriteFile(sourcePath, source, 0o600); err != nil {
		t.Fatal(err)
	}

	filing := &parser.ParsedFiling{
		Metadata: parser.FilingMetadata{
			CIK: "789019", Accession: "0000789019-26-000003",
			FilingDate: "20260403",
		},
		SourceBase: "absolute", SourcePath: sourcePath,
		Documents: []parser.SubmissionDocument{{
			ContentOffset: 0, ContentLength: int64(len(source)),
		}},
	}

	first, err := ReplaceFilingContribution(t.Context(), View{}, root, "", filing)
	if err != nil {
		t.Fatal(err)
	}

	second, err := ReplaceFilingContribution(t.Context(), first, root, "", filing)
	if err != nil {
		t.Fatal(err)
	}

	if len(first.Events) != 1 || len(second.Events) != 1 {
		t.Fatalf("events after merge: first=%d second=%d", len(first.Events), len(second.Events))
	}
}
