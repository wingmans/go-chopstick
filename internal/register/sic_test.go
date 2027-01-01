package register

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestSubmissionsZIPKeepsSECCamelCaseFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "submissions.zip")
	writeSubmissionsZIP(t, path, `{
 "cik":"1", "name":"Example", "entityType":"operating",
 "sicDescription":"Software", "investorWebsite":"https://ir.example.org",
 "fiscalYearEnd":"0630", "formerNames":[{"name":"Original"}],
 "addresses":{"business":{"stateOrCountry":"CA","stateOrCountryDescription":"California",
 "zipCode":"90210","countryCode":"US"}}
 }`)

	count, _, err := walkSubmissions(t.Context(), path, func(_ string, profile submissionFiler) error {
		address := profile.Addresses.Business
		if profile.EntityType != "operating" || profile.SICDescription != "Software" || profile.IRWebsite != "https://ir.example.org" ||
			profile.FiscalYearEnd != "0630" || len(profile.FormerNames) != 1 || profile.FormerNames[0].Name != "Original" ||
			address.RegionCode != "CA" || address.Region != "California" || address.PostalCode != "90210" || address.CountryCode != "US" {
			t.Errorf("lost SEC fields: %+v", profile)
		}

		return nil
	})
	if err != nil || count != 1 {
		t.Fatalf("read %d profiles: %v", count, err)
	}
}

// Tests for handling failed SEC submissions and SIC imports.
func TestFailedSubmissionsReplayPreservesSnapshot(t *testing.T) {
	ctx := t.Context()

	store := At(t.TempDir())
	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	const date = "2026-12-09"

	cache := t.TempDir()
	path := filepath.Join(cache, "submissions-"+date+".zip")
	writeSubmissionsZIP(t, path, `{"cik":"1","name":"Original Filer"}`)

	if _, err := store.Reprocess(ctx, cache, "", submissionsSource, false, io.Discard); err != nil {
		t.Fatal(err)
	}

	before, err := store.SourceStatus(ctx, submissionsSource)
	if err != nil || len(before) != 1 || !before[0].ImportedAt.Valid || before[0].RowCount != 1 {
		t.Fatalf("completed snapshot = %+v, %v", before, err)
	}

	writeSubmissionsZIP(t, path, `{"cik":"1","name":"Changed Filer"}`, `{"cik":"2","name":"New Filer"}`, `{`)

	if _, err := store.Reprocess(ctx, cache, "", submissionsSource, false, io.Discard); err == nil ||
		!strings.Contains(err.Error(), "CIK0000000003.json") {
		t.Fatalf("failed replay error = %v", err)
	}

	var names []string

	for _, cik := range []string{"1", "2"} {
		if err := store.Search(ctx, SearchFilter{CIK: cik, AsOf: date}, func(result SearchResult) error {
			if result.Filer != nil {
				names = append(names, result.Filer.Name)
			}

			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}

	if len(names) != 1 || names[0] != "Original Filer" {
		t.Fatalf("visible filers after failed replay = %v", names)
	}

	after, err := store.SourceStatus(ctx, submissionsSource)
	if err != nil || len(after) != 1 || after[0].ImportedAt != before[0].ImportedAt ||
		after[0].RowCount != before[0].RowCount || !after[0].LastError.Valid ||
		!strings.Contains(after[0].LastError.String, "CIK0000000003.json") {
		t.Fatalf("snapshot after failed replay = %+v, %v", after, err)
	}
}

func TestFailedSICCompletionPreservesCodes(t *testing.T) {
	ctx := t.Context()

	store := At(t.TempDir())
	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.OpenExisting(ctx, store.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, `
INSERT INTO codes VALUES ('0100', 'Original title');
CREATE TRIGGER fail_completion BEFORE INSERT ON imports
WHEN NEW.imported_at IS NOT NULL
BEGIN
    SELECT RAISE(ABORT, 'completion rejected');
END;`)
	if err != nil {
		t.Fatal(err)
	}

	cache := t.TempDir()
	path := filepath.Join(cache, "sic-codes-2026-12-09.html")

	const html = `<table><tr><th>SIC Code</th><th>Office</th><th>Industry Title</th></tr>
<tr><td>0200</td><td>Office</td><td>Replacement title</td></tr></table>`
	if err := os.WriteFile(path, []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Reprocess(ctx, cache, "", sicSource, false, io.Discard); err == nil ||
		!strings.Contains(err.Error(), "completion rejected") {
		t.Fatalf("failed import error = %v", err)
	}

	options, err := store.SICOptions(ctx, "")
	if err != nil || len(options) != 1 || options[0].Code != "01xx" {
		t.Fatalf("visible SIC groups after failed import = %+v, %v", options, err)
	}

	imports, err := store.SourceStatus(ctx, sicSource)
	if err != nil || len(imports) != 1 || imports[0].ImportedAt.Valid || imports[0].RowCount != 0 ||
		!imports[0].LastError.Valid || !strings.Contains(imports[0].LastError.String, "completion rejected") {
		t.Fatalf("failed SIC snapshot = %+v, %v", imports, err)
	}
}

func writeSubmissionsZIP(t *testing.T, path string, profiles ...string) {
	t.Helper()

	var data bytes.Buffer

	archive := zip.NewWriter(&data)
	for index, profile := range profiles {
		entry, err := archive.Create(fmt.Sprintf("CIK%010d.json", index+1))
		if err != nil {
			t.Fatal(err)
		}

		if _, err := io.WriteString(entry, profile); err != nil {
			t.Fatal(err)
		}
	}

	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}
