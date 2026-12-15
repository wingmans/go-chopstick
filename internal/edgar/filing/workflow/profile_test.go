package workflow

import (
	"fmt"
	"path/filepath"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register"
)

func TestProcessSubmissionPublishesRegisterProfile(t *testing.T) {
	const cik = "0000000123"

	ctx := t.Context()
	cfg := processingConfig(t)
	cfg.Register = register.At(filepath.Dir(cfg.Directory))

	submission := func(accession, form, date, yearEnd, body string) string {
		return writeSubmission(t, fmt.Sprintf(`<SEC-DOCUMENT>%s.txt
<SEC-HEADER>
ACCESSION NUMBER: %s
CONFORMED SUBMISSION TYPE: %s
FILED AS OF DATE: %s
CONFORMED PERIOD OF REPORT: 20241231
FILER:
	COMPANY DATA:
		CENTRAL INDEX KEY: %s
		FISCAL YEAR END: %s
</SEC-HEADER>
<DOCUMENT>
<TYPE>%s
<SEQUENCE>1
<FILENAME>report.htm
<TEXT>
<html><body>%s</body></html>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`, accession, accession, form, date, cik, yearEnd, form, body))
	}

	annual := submission("0000000123-25-000001", "10-K", "20250131", "1231",
		"<p>Our Internet address is www.example.com. Our Investor Relations website is ir.example.com.</p>")
	old := submission("0000000123-25-000002", "8-K", "20250301", "1231", "<p>Older report.</p>")
	newer := submission("0000000123-25-000003", "8-K", "20250401", "0630", "<p>Newer report.</p>")

	// The annual filing was already parsed before Register was provisioned.
	if result, err := ProcessSubmission(ctx, annual, cfg); err != nil || result.Action != ActionProcessed {
		t.Fatalf("parse annual filing: action=%q, err=%v", result.Action, err)
	}

	if err := cfg.Register.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.OpenExisting(ctx, cfg.Register.Database)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.ExecContext(ctx, `
INSERT INTO imports (source, observed_on, source_url, imported_at) VALUES ('submissions', '2025-01-01', 'fixture', 'complete');
INSERT INTO filers (cik, observed_on, name, search_name) VALUES ('0000000123', '2025-01-01', 'Example', 'example');`); err != nil {
		t.Fatal(err)
	}

	if result, err := ProcessSubmission(ctx, annual, cfg); err != nil || result.Action != ActionReused {
		t.Fatalf("reuse annual filing: action=%q, err=%v", result.Action, err)
	}

	for _, path := range []string{newer, old} {
		if _, err := ProcessSubmission(ctx, path, cfg); err != nil {
			t.Fatal(err)
		}
	}

	for _, want := range []struct{ date, fiscalYearEnd string }{
		{"2025-03-31", "12-31"}, {"2025-04-01", "06-30"},
	} {
		rows, err := cfg.Register.SearchPage(ctx, register.SearchFilter{AsOf: want.date}, 0, 25)
		if err != nil || len(rows) != 1 {
			t.Fatalf("search as of %s: rows=%v, err=%v", want.date, rows, err)
		}

		filer := rows[0].Filer
		if filer.Website.Value != "https://www.example.com" || filer.IRWebsite.Value != "https://ir.example.com" ||
			filer.FiscalYearEnd.Value != want.fiscalYearEnd {
			t.Fatalf("unexpected profile as of %s: %+v", want.date, filer)
		}
	}
}
