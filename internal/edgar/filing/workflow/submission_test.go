package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/filing/dividend"
	"wingmans/chopstick/internal/edgar/filing/report"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

func processingConfig(t *testing.T) ProcessingConfig {
	t.Helper()

	root := t.TempDir()
	initializeAnalysis(t, root)

	return ProcessingConfig{
		Directory: filepath.Join(root, "parsed"), FilingsDirectory: "",
		FormType: "", Reprocess: false, Noop: false,
	}
}

func initializeAnalysis(t *testing.T, root string) {
	t.Helper()

	db, err := filingstore.Initialize(t.Context(), filepath.Join(root, "analysis.db"))
	if err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessingSummaryBoundsBatchFailure(t *testing.T) {
	var summary ProcessingSummary

	for index := range 100 {
		summary.record(t.Context(), fmt.Sprintf("filing-%03d.txt", index),
			ProcessingResult{}, errors.New("database constraint failed"))
	}

	err := summary.failure()
	if err == nil {
		t.Fatal("expected summary failure")
	}

	message := err.Error()
	if !strings.Contains(message, "100 filing(s) failed processing") {
		t.Fatalf("unexpected summary: %s", message)
	}

	if !strings.Contains(message, "100 x database constraint failed") {
		t.Fatalf("missing grouped failure: %s", message)
	}

	if !strings.Contains(message, "filing-000.txt") ||
		!strings.Contains(message, "filing-004.txt") {
		t.Fatalf("missing failure examples: %s", message)
	}

	if strings.Contains(message, "filing-005.txt") {
		t.Fatalf("summary should be bounded: %s", message)
	}
}

func TestProcessingReuseAndForce(t *testing.T) {
	path := writeSubmission(t, submissionText(testInstance, testInstanceFilename))
	cfg := processingConfig(t)

	first, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || first.Action != ActionProcessed {
		t.Fatalf("first result=%+v error=%v", first, err)
	}

	stamp := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(first.Path, stamp, stamp); err != nil {
		t.Fatal(err)
	}

	second, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || second.Action != ActionReused {
		t.Fatalf("second action=%s error=%v", second.Action, err)
	}

	info, err := os.Stat(first.Path)
	if err != nil || !info.ModTime().Equal(stamp) {
		t.Fatal("reuse rewrote parsed result")
	}

	cfg.Reprocess = true

	third, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || third.Action != ActionProcessed {
		t.Fatalf("forced action=%s error=%v", third.Action, err)
	}

	if third.Filing.SourceBase != "absolute" || third.Filing.SourcePath != path {
		t.Fatal("external source reference is not absolute")
	}
}

func TestAlternatingSourcesCannotReuseAnotherProjection(t *testing.T) {
	cfg := processingConfig(t)

	db, closeDB, err := getAnalysisStore(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	a := writeSubmission(t, submissionText(testInstance, testInstanceFilename))

	b := writeSubmission(t, submissionText(strings.Replace(testInstance, ">42<", ">99<", 1), testInstanceFilename))
	for _, step := range []struct{ path, value, action string }{
		{a, "42", ActionProcessed}, {b, "99", ActionProcessed}, {a, "42", ActionProcessed}, {a, "42", ActionReused},
	} {
		got, err := ProcessSubmission(t.Context(), step.path, cfg)
		if err != nil || got.Action != step.action {
			t.Errorf("%s: %s %v", step.path, got.Action, err)
		}

		view, err := db.LoadFilingView(t.Context(), "123", "0000000123-24-000001")
		if err != nil || view.SourcePath != step.path {
			t.Errorf("source %s instead of %s: %v", view.SourcePath, step.path, err)
		}

		requireRevenue(t, view, step.value)
	}
}

func TestProcessingRetriesCompatibilityViewWrite(t *testing.T) {
	path := writeSubmission(t, submissionText(testInstance, testInstanceFilename))
	cfg := processingConfig(t)

	blocked := filepath.Join(cfg.Directory, "0000000123", "dividend-view.json")
	if err := os.MkdirAll(blocked, 0o750); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		result, err := ProcessSubmission(t.Context(), path, cfg)
		if err == nil || !strings.Contains(err.Error(), "write dividend compatibility view") || result.Action != "" {
			t.Fatalf("failed write action = %q, error = %v", result.Action, err)
		}
	}

	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}

	result, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || result.Action != ActionProcessed {
		t.Fatalf("retry action = %q, error = %v", result.Action, err)
	}

	if info, err := os.Stat(blocked); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("retry did not write dividend view: %v", err)
	}
}

func TestFailedReplacementCannotReusePriorProjection(t *testing.T) {
	ctx := t.Context()
	cfg := processingConfig(t)
	source := submissionText(strings.ReplaceAll(testInstance, "Revenues", "DividendsCommonStockCash"), testInstanceFilename)
	path := writeSubmission(t, source)

	first, err := ProcessSubmission(ctx, path, cfg)
	if err != nil {
		t.Fatal(err)
	}

	db, closeDB, err := getAnalysisStore(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	const cik = "0000000123"

	blocked := filepath.Join(cfg.Directory, cik, "dividend-view.json")

	replacement := strings.ReplaceAll(source, "20250131", "20250201") + "\n"
	if err := os.WriteFile(path, []byte(replacement), 0o600); err != nil {
		t.Fatal(err)
	}

	// A forced replacement of the same bytes also has a matching old marker.
	priorDate := "20250131"

	for _, force := range []bool{false, true} {
		if err := os.Remove(blocked); err != nil {
			t.Fatal(err)
		}

		if err := os.Mkdir(blocked, 0o700); err != nil {
			t.Fatal(err)
		}

		cfg.Reprocess = force
		if _, err := ProcessSubmission(ctx, path, cfg); err == nil || !strings.Contains(err.Error(), "write dividend") {
			t.Fatalf("replacement error = %v", err)
		}

		prior, err := db.LoadFilingView(ctx, cik, "0000000123-24-000001")
		if err != nil || prior.Metadata.FilingDate != priorDate {
			t.Fatalf("after failed replacement, stored filing date = %q, want %q, error %v", prior.Metadata.FilingDate, priorDate, err)
		}

		if err := os.Remove(blocked); err != nil {
			t.Fatal(err)
		}

		cfg.Reprocess = false

		result, err := ProcessSubmission(ctx, path, cfg)
		if err != nil || result.Action != ActionProcessed {
			t.Errorf("retry after force=%t: %s, %v", force, result.Action, err)
		}

		view, err := db.LoadFilingView(ctx, cik, "0000000123-24-000001")
		if err != nil || view.Metadata.FilingDate != "20250201" {
			t.Errorf("stored filing date %q: %v", view.Metadata.FilingDate, err)
		}

		file, err := filingview.Load(filepath.Join(filepath.Dir(first.Path), "filing-view.json"))
		if err != nil || file.Metadata.FilingDate != "20250201" {
			t.Errorf("JSON filing date %q: %v", file.Metadata.FilingDate, err)
		}

		stored, err := db.LoadDividendView(ctx, cik)
		if err != nil || len(stored.Observations) != 1 || stored.Observations[0].FilingDate != "20250201" {
			t.Errorf("stored dividends %+v: %v", stored.Observations, err)
		}

		saved, err := dividend.Load(blocked)
		if err != nil || len(saved.Observations) != 1 || saved.Observations[0].FilingDate != "20250201" {
			t.Fatalf("dividend file %+v: %v", saved.Observations, err)
		}

		priorDate = "20250201"
	}
}

func TestProcessingInvalidatesStaleResults(t *testing.T) {
	for _, reason := range []string{"source", "marker", "parser", "schema", "corrupt", "identity", "status", "location"} {
		t.Run(reason, func(t *testing.T) {
			text := submissionText(testInstance, testInstanceFilename)
			path := writeSubmission(t, text)
			cfg := processingConfig(t)

			first, err := ProcessSubmission(t.Context(), path, cfg)
			if err != nil {
				t.Fatal(err)
			}

			switch reason {
			case "source":
				if err := os.WriteFile(path, []byte(text+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "marker":
				if err := os.Remove(path + ".fingerprint.json"); err != nil {
					t.Fatal(err)
				}
			case "parser":
				first.Filing.ParserVersion = "old"
			case "schema":
				first.Filing.SchemaVersion--
			case "identity":
				first.Filing.Metadata.Accession = "0000000123-24-000099"
			case "status":
				first.Filing.Status = "unknown"
			case "location":
				first.Filing.SourcePath = "stale-path"
			}

			data, err := json.Marshal(first.Filing)
			if err != nil {
				t.Fatal(err)
			}

			if reason == "corrupt" {
				data = append(data, '{')
			}

			if err := os.WriteFile(first.Path, data, 0o600); err != nil {
				t.Fatal(err)
			}

			// A complete SQLite projection deliberately bypasses the JSON loader.
			if reason != "source" && reason != "marker" {
				root := t.TempDir()
				initializeAnalysis(t, root)
				cfg.AnalysisDBPath = filepath.Join(root, "analysis.db")
			}

			result, err := ProcessSubmission(t.Context(), path, cfg)
			if err != nil || result.Action != ActionProcessed {
				t.Fatalf("action=%s error=%v", result.Action, err)
			}
		})
	}
}

func TestProcessingUsesCanonicalFilerAndRelativeSource(t *testing.T) {
	source := submissionText(testInstance, testInstanceFilename)
	header := "FILER:\n\tCENTRAL INDEX KEY: 456\nFILER:\n\tCENTRAL INDEX KEY: 123\n"
	source = strings.ReplaceAll(source, "</SEC-HEADER>", header+"</SEC-HEADER>")
	path := writeSubmission(t, source)
	cfg := processingConfig(t)
	cfg.FilingsDirectory = filepath.Dir(path)

	first, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil {
		t.Fatal(err)
	}

	expected := filepath.Join(cfg.Directory, "0000000456", "0000000123-24-000001", "filing.json")
	if first.Path != expected {
		t.Fatalf("path=%s want=%s", first.Path, expected)
	}

	if first.Filing.SourceBase != "filings" || first.Filing.SourcePath != "submission.txt" {
		t.Fatal("incorrect relative source reference")
	}

	second, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || second.Action != ActionReused {
		t.Fatalf("multi-filer lookup diverged: %s %v", second.Action, err)
	}

	db, closeDB, err := getAnalysisStore(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	taxonomy, err := filingview.LoadTaxonomy("")
	if err != nil {
		t.Fatal(err)
	}

	root := filepath.Dir(cfg.Directory)
	master := filepath.Join(root, "master.tsv")

	for _, cik := range []string{"456", "123"} {
		const accession = "0000000123-24-000001"

		line := cik + "|Joint|10-K|2025-01-31|edgar/data/123/" + accession + ".txt|index.html\n"
		if err := os.WriteFile(master, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := report.Build(t.Context(), report.Config{
			MasterPath: master, AnalysisDB: filepath.Join(root, "analysis.db"),
			ParsedDir: cfg.Directory, Taxonomy: taxonomy,
		})
		if err != nil || got.Summary.Parsed != 1 || len(got.Filings) != 1 {
			t.Fatalf("selected %s: %+v %v", cik, got.Summary, err)
		}

		f := got.Filings[0]
		if strings.TrimLeft(f.CIK, "0") != cik ||
			f.Accession != accession ||
			filepath.Dir(f.ParsedPath) != filepath.Dir(expected) ||
			f.Metrics["revenue"] != "present" {
			t.Fatalf("selected %s: %+v", cik, f)
		}

		if (cik == "123" && f.FiledUnderCIK != "0000000456") || (cik == "456" && f.FiledUnderCIK != "") {
			t.Fatalf("selected %s filed under %s", cik, f.FiledUnderCIK)
		}

		view, err := db.LoadIndexedFilingView(t.Context(), f.CIK, f.Accession)
		if err != nil {
			t.Fatal(err)
		}

		requireRevenue(t, view, "42")
	}

	if _, err := db.LoadIndexedFilingView(t.Context(), "123", "0000000123-24-000002"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("wrong accession: %v", err)
	}

	if _, err := db.LoadFilingView(t.Context(), "123", "0000000123-24-000001"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("exact lookup: %v", err)
	}

	views, err := db.ListFilingSummaries(t.Context(), filingstore.FilingFilter{})
	if err != nil || len(views) != 1 {
		t.Fatalf("stored: %+v %v", views, err)
	}
}

func TestProcessingNoop(t *testing.T) {
	path := writeSubmission(t, submissionText(testInstance, testInstanceFilename))
	cfg := processingConfig(t)
	cfg.Noop = true

	result, err := ProcessSubmission(t.Context(), path, cfg)
	if err != nil || result.Action != ActionPlanned || result.Filing != nil {
		t.Fatalf("dry run=%+v error=%v", result, err)
	}

	if _, err := os.Stat(cfg.Directory); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("noop created parsed directory")
	}

	cfg.Noop = false
	if _, err := ProcessSubmission(t.Context(), path, cfg); err != nil {
		t.Fatal(err)
	}

	cfg.Noop = true

	result, err = ProcessSubmission(t.Context(), path, cfg)
	if err != nil || result.Action != ActionReused {
		t.Fatalf("dry reuse=%s error=%v", result.Action, err)
	}

	cfg.Reprocess = true

	result, err = ProcessSubmission(t.Context(), path, cfg)
	if err != nil || result.Action != ActionPlanned {
		t.Fatalf("dry force=%s error=%v", result.Action, err)
	}
}

func TestProcessingRetainsDiagnosticResults(t *testing.T) {
	const htmlFilename = "report.htm"
	for _, test := range []struct {
		name, payload, filename string
		failure                 bool
	}{
		{name: "no xbrl", payload: "plain text", filename: htmlFilename, failure: false},
		{name: "inline", payload: `<html xmlns:ix="http://www.xbrl.org/2013/inlineXBRL"/>`, filename: htmlFilename, failure: false},
		{name: "malformed", payload: strings.TrimSuffix(testInstance, "</xbrl>"), filename: testInstanceFilename, failure: true},
		{
			name: "unresolved", payload: strings.ReplaceAll(testInstance, `contextRef="c"`, `contextRef="missing"`),
			filename: testInstanceFilename, failure: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := writeSubmission(t, submissionText(test.payload, test.filename))
			cfg := processingConfig(t)

			first, err := ProcessSubmission(t.Context(), path, cfg)
			if (err != nil) != test.failure || first.Action != ActionProcessed {
				t.Fatalf("processed=%s error=%v", first.Action, err)
			}

			second, err := ProcessSubmission(t.Context(), path, cfg)
			if (err != nil) != test.failure || second.Action != ActionReused {
				t.Fatalf("reused=%s error=%v", second.Action, err)
			}
		})
	}
}

func TestE2ECoverageRequiresTheSelectedAccession(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("EDGAR E2E requires jq")
	}

	cfg := processingConfig(t)
	root := filepath.Dir(cfg.Directory)
	master := filepath.Join(root, "master.tsv")
	output := filepath.Join(root, "coverage.json")

	taxonomy, err := filingview.LoadTaxonomy("")
	if err != nil {
		t.Fatal(err)
	}

	const accession = "0000000123-24-000001"

	const row = "123|Example|10-K|2025-01-31|edgar/data/123/" + accession + ".txt\n"

	source := submissionText(testInstance, testInstanceFilename)

	other := strings.ReplaceAll(source, accession, "0000000123-24-000002")
	if _, err := ProcessSubmission(t.Context(), writeSubmission(t, other), cfg); err != nil {
		t.Fatal(err)
	}

	check := func(records, want string) {
		t.Helper()

		if err := os.WriteFile(master, []byte(records), 0o600); err != nil {
			t.Fatal(err)
		}

		got, err := report.Build(t.Context(), report.Config{MasterPath: master, AnalysisDB: filepath.Join(root, "analysis.db"), Taxonomy: taxonomy})
		if err != nil {
			t.Fatal(err)
		}

		if err := report.WriteJSON(output, got); err != nil {
			t.Fatal(err)
		}

		msg, err := exec.CommandContext(t.Context(), "jq", "-e", "-f", "../../../../scripts/edgar-e2e.jq", output).CombinedOutput()
		if (err != nil) != (want != "") || !strings.Contains(string(msg), want) {
			t.Fatalf("validation: %s %v, want %q", msg, err, want)
		}
	}
	check("", "empty selection")
	check(row, accession)

	if _, err := ProcessSubmission(t.Context(), writeSubmission(t, source), cfg); err != nil {
		t.Fatal(err)
	}

	db, closeDB, err := getAnalysisStore(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	checkRevenue(t, db)
	check(row, "")
}

func TestLocalProcessingContinuesAfterFailure(t *testing.T) {
	bad := writeSubmission(t, "not a submission")
	good := writeSubmission(t, submissionText(testInstance, testInstanceFilename))

	cfg := processingConfig(t)

	db, closeDB, err := getAnalysisStore(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	summary, err := ProcessLocalSubmissions(t.Context(), []string{bad, good}, cfg)
	if err == nil || summary.Selected != 2 || summary.Failed != 1 || summary.Processed != 1 {
		t.Fatalf("summary=%+v error=%v", summary, err)
	}

	checkRevenue(t, db)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := ProcessLocalSubmissions(ctx, []string{good}, processingConfig(t)); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
