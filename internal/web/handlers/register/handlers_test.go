package register

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register"
)

func TestSecuritiesRegisterRoute(t *testing.T) {
	root := t.TempDir()
	server := http.NewServeMux()
	Register(server, root, nil)

	store := register.At(root)

	requireResponse(t, requestServer(t, server, "/register"), `name="q"`)

	missing := requestServer(t, server, "/register?q=alphabet")
	if missing.Code != http.StatusServiceUnavailable ||
		!strings.Contains(missing.Body.String(), "chop setup --register") {
		t.Fatalf("missing register response: %d %s", missing.Code, missing.Body)
	}

	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	seedRegister(t, store)

	browse := requestServer(t, server, "/register?as_of=2026-12-04")
	requireResponse(t, browse, `for="register-query"`, `name="q"`, `name="sic"`, `aria-label="Clear filters"`,
		`for="register-sic">SIC</label>`, `hx-target="#register-sic-options"`, `hx-trigger="focus, input changed delay:200ms"`)
	if strings.Contains(browse.Body.String(), "Company results") {
		t.Fatal("opening the form returned unfiltered results")
	}

	byCompany := requestServer(t, server, "/register?q=ALPH&sic=7370&as_of=2026-12-04")
	requireResponse(t, byCompany, `aria-label="Company results"`, "1–1", "Alphabet Inc.", "cik=0001652044", "<td>7370</td>")

	if strings.Contains(byCompany.Body.String(), "Nestlé S.A.") {
		t.Fatal("company search returned an unrelated security")
	}

	byTicker := requestServer(t, server, "/register?q=GOOGL&as_of=2026-12-04")
	requireResponse(t, byTicker, `aria-label="Securities results"`, "GOOGL", "US02079K3059", "cik=0001652044", "<td>7370</td>")
	if strings.Contains(byTicker.Body.String(), "US02079K1079") {
		t.Fatal("ticker search returned a different share class")
	}

	byNameWithoutAccent := requestServer(t, server, "/register?q=nestle&as_of=2026-12-04")
	requireResponse(t, byNameWithoutAccent, "1–1", "Nestlé S.A.", "0000000041")

	insideName := requestServer(t, server, "/register?q=lphabet&as_of=2026-12-04")
	requireResponse(t, insideName, "No matching companies or stocks.")

	beforeFiler := requestServer(t, server, "/register?cik=1652044&as_of=2026-12-03")
	requireResponse(t, beforeFiler, "No matching company for this date.")

	response := requestServer(t, server, "/register?cik=1652044&as_of=2026-12-04")
	requireResponse(t, response, `aria-label="Company profile"`, "US02079K3059",
		"US02079K1079", "5493006MHB84DD0ZWV18", "GOOGL", "XNAS", "OLD", "Prior Name", "Business address",
		"Mailing address", "<dt>Street</dt><dd>Amphitheatre Parkway", "<dt>Address line 2</dt><dd>Suite 5",
		"<dt>City</dt><dd>Mountain View", "<dt>City</dt><dd>Palo Alto",
		"<dt>State or region</dt><dd>California", "<dt>Region code</dt><dd>CA",
		"<dt>Postal code</dt><dd>94043", "<dt>Country</dt><dd>US", "<dt>SIC</dt>")
	for _, absent := range []string{
		"FUTURE", "https://example.org/submissions.zip", "SIC dictionary", "Security evidence",
		"https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/goog-20251231.htm",
	} {
		if strings.Contains(response.Body.String(), absent) {
			t.Errorf("company profile unexpectedly contains %q", absent)
		}
	}

	withoutSecurities := requestServer(t, server, "/register?cik=41&as_of=2026-12-04")
	requireResponse(t, withoutSecurities, "Nestlé S.A.", "No linked securities.")

	bySIC := requestServer(t, server, "/register?sic=7370&as_of=2026-12-04")
	requireResponse(t, bySIC, "Alphabet Inc.")

	byGroup := requestServer(t, server, "/register?q=alph&sic=73xx&as_of=2026-12-04")
	requireResponse(t, byGroup, "Alphabet Inc.", "sic=73xx", "<td>7370</td>")

	for _, input := range []string{"Programming", "7xxx", "73x0"} {
		invalidSIC := requestServer(t, server, "/register?sic="+input+"&as_of=2026-12-04")
		if invalidSIC.Code != http.StatusBadRequest {
			t.Fatalf("invalid SIC %q status = %d", input, invalidSIC.Code)
		}
	}

	groups := requestServer(t, server, "/register/sic-options")
	requireResponse(t, groups, `data-sic="01xx"`, `data-sic="73xx"`)
	if strings.Contains(groups.Body.String(), "<html") || strings.Contains(groups.Body.String(), "Programming") {
		t.Fatal("initial picker should return group options only")
	}
	prefix := requestServer(t, server, "/register/sic-options?sic=737")
	requireResponse(t, prefix, `data-sic="737x"`, `data-sic="7370"`, "Programming")
	if strings.Contains(prefix.Body.String(), `data-sic="0100"`) {
		t.Fatal("picker prefix returned an unrelated code")
	}
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/register/sic-options?sic=73xx", nil)
	request.Header.Set("HX-Request", "true")
	fragment := httptest.NewRecorder()
	server.ServeHTTP(fragment, request)
	requireResponse(t, fragment, `data-sic="73xx"`, `data-sic="7370"`, "Programming")
	if strings.Contains(fragment.Body.String(), "<html") || strings.Contains(fragment.Body.String(), `data-sic="0100"`) {
		t.Fatal("wildcard should return a fragment with matching options only")
	}
	requireResponse(t, requestServer(t, server, "/register/sic-options?sic=gram"), "No matching SIC codes.")

	firstPage := requestServer(t, server, "/register?q=Batch&sic=100&as_of=2026-12-04")
	requireResponse(t, firstPage, "1–25", "Batch 100", "Batch 124", `as_of=2026-12-04&amp;page=2&amp;q=Batch&amp;sic=100`)
	if strings.Contains(firstPage.Body.String(), "Batch 125") {
		t.Fatal("first page contained a 26th row")
	}
	secondPage := requestServer(t, server, "/register?q=Batch&sic=100&as_of=2026-12-04&page=2")
	requireResponse(t, secondPage, "26–26", "Batch 125", `as_of=2026-12-04&amp;q=Batch&amp;sic=100`)

	byISIN := requestServer(t, server, "/register?isin=US02079K3059&as_of=2026-12-04")
	requireResponse(t, byISIN, "US02079K3059", "GOOGL", "cik=0001652044",
		`href="https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/goog-20251231.htm"`)

	bad := requestServer(t, server, "/register?isin=bad")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid register lookup status = %d", bad.Code)
	}

	post := httptest.NewRecorder()
	request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/register", nil)
	server.ServeHTTP(post, request)

	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("register POST status = %d", post.Code)
	}

	db, err := sqlite.OpenExisting(t.Context(), store.Database, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	const indexName = "idx_filers_search_name_observed_on_cik"
	if _, err := db.ExecContext(t.Context(), "DROP INDEX "+indexName); err != nil {
		t.Fatal(err)
	}
	failed := requestServer(t, server, "/register?q=Alph&as_of=2026-12-04")
	if failed.Code != http.StatusServiceUnavailable || !strings.Contains(failed.Body.String(), "no such index: "+indexName) {
		t.Fatalf("register database error: %d %s", failed.Code, failed.Body)
	}
}

func seedRegister(t *testing.T, store register.Register) {
	t.Helper()

	db, err := sqlite.OpenExisting(t.Context(), store.Database, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), `
INSERT INTO entities VALUES
    ('alphabet', 'Alphabet Inc.', '5493006MHB84DD0ZWV18', 'source'),
    ('nestle', 'Nestlé S.A.', '', 'source');
INSERT INTO securities (id, isin, cusip, figi, kind, share_class, first_seen_on, source,
    underlying_security_id, underlying_units, depositary_units, underlying_source)
VALUES ('a', 'US02079K3059', '', '', 'common stock', 'A', '2026-12-04', 'source', NULL, 0, 0, ''),
       ('c', 'US02079K1079', '', '', 'common stock', 'C', '2026-12-04', 'source', NULL, 0, 0, ''),
       ('n', 'CH0038863350', '', '', 'common stock', '', '1994-01-01', 'source', NULL, 0, 0, '');
INSERT INTO listings (id, security_id, ticker, mic, figi, valid_from, valid_to, source)
VALUES ('a', 'a', 'GOOGL', 'XNAS', '', '2026-12-04', '', 'source'),
       ('c', 'c', 'GOOG', 'XNAS', '', '2026-12-04', '', 'source'),
       ('old', 'a', 'OLD', 'XNYS', '', '2025-01-01', '2026-12-04', 'source'),
       ('future', 'a', 'FUTURE', 'XNYS', '', '2026-12-05', '', 'source');
INSERT INTO associations (id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
VALUES ('a', 'a', 'alphabet', '0001652044', 'issuer', 'confirmed', '2026-12-04', '', '2026-12-04',
        'https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/goog-20251231.htm'),
       ('c', 'c', 'alphabet', '0001652044', 'issuer', 'confirmed', '2026-12-04', '', '2026-12-04', 'source'),
       ('n', 'n', 'nestle', '', 'issuer', 'candidate', '1994-01-01', '', '1994-01-01', 'source');
INSERT INTO imports (source, observed_on, source_url, imported_at) VALUES
    ('submissions', '2026-12-04', 'https://example.org/submissions.zip', 'complete'),
    ('sic-codes', '2026-12-04', 'https://example.org/sic', 'complete');
INSERT INTO codes VALUES
    ('7370', 'Programming'), ('0100', 'Crops');
INSERT INTO filers (cik, observed_on, name, search_name, sic_code, business_street1, business_street2,
    business_city, business_region, business_region_code, business_postal_code, business_country, mailing_city) VALUES
    ('0001652044', '2026-12-04', 'Alphabet Inc.', 'alphabet inc.', '7370', 'Amphitheatre Parkway', 'Suite 5',
     'Mountain View', 'California', 'CA', '94043', 'US', 'Palo Alto'),
    ('0000000041', '2026-12-04', 'Nestlé S.A.', 'nestle s.a.', '0100', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO names VALUES ('0001652044', '2026-12-04', 'Prior Name', '2015-01-01', '2016-01-01');
WITH RECURSIVE batch(cik) AS (VALUES(100) UNION ALL SELECT cik + 1 FROM batch WHERE cik < 125)
INSERT INTO filers (cik, observed_on, name, search_name, sic_code)
SELECT printf('%010d', cik), '2026-12-04', printf('Batch %d', cik), printf('batch %d', cik), '0100' FROM batch;`)
	if err != nil {
		t.Fatal(err)
	}
}

func requestServer(t *testing.T, server http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	record := httptest.NewRecorder()
	server.ServeHTTP(record, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

	return record
}

func requireResponse(t *testing.T, record *httptest.ResponseRecorder, markers ...string) {
	t.Helper()

	if record.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", record.Code, record.Body)
	}

	for _, marker := range markers {
		if !strings.Contains(record.Body.String(), marker) {
			t.Errorf("body missing %q: %s", marker, record.Body)
		}
	}
}
