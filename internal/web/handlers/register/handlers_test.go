package register

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

	initial := requestServer(t, server, "/register")
	requireResponse(t, initial, `name="q"`, `aria-label="Company results"`,
		`name="ticker"`, ">Fiscal year-end</th>", ">Website</th>", ">Investor website</th>", "<tbody></tbody>")

	missing := requestServer(t, server, "/register?q=")
	if missing.Code != http.StatusServiceUnavailable ||
		!strings.Contains(missing.Body.String(), "chop setup --register") || !strings.Contains(missing.Body.String(), `name="q"`) {
		t.Fatalf("missing register response: %d %s", missing.Code, missing.Body)
	}

	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	seedRegister(t, store)

	const logo = `<svg xmlns="http://www.w3.org/2000/svg"/>`

	logosDir := filepath.Join(root, "logos")
	if err := os.Mkdir(logosDir, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(logosDir, "0001652044.svg"), []byte(logo), 0o600); err != nil {
		t.Fatal(err)
	}

	browse := requestServer(t, server, "/register?as_of=2026-12-04&q=")
	requireResponse(t, browse, `for="register-query"`, `name="q"`, `name="sic"`, `aria-label="Clear filters"`,
		`for="register-sic">SIC</label>`, `hx-target="#register-sic-options"`, `hx-trigger="focus, input changed delay:200ms"`,
		`href="/register?clear=1" aria-label="Clear filters"`, "All companies", "1–25", "Alphabet Inc.", "Batch 100", "Batch 123",
		`as_of=2026-12-04&amp;page=2&amp;q=`, `href="https://earlier.example.com"`)

	for _, absent := range []string{"Batch 124", "Nestlé S.A.", "Earlier Batch 100", "Unfinished Import"} {
		if strings.Contains(browse.Body.String(), absent) {
			t.Errorf("first page of all companies unexpectedly contains %q", absent)
		}
	}

	browseNext := requestServer(t, server, "/register?as_of=2026-12-04&page=2&q=")
	requireResponse(t, browseNext, "All companies", "26–28", "Batch 124", "Batch 125", "Nestlé S.A.",
		`href="/register?as_of=2026-12-04&amp;q=">Previous</a>`)

	browseEarlier := requestServer(t, server, "/register?as_of=2026-12-03&q=")
	requireResponse(t, browseEarlier, "1–1", "Earlier Batch 100")

	cleared := requestServer(t, server, "/register?clear=1&q=ALPH&as_of=2026-12-04")
	requireResponse(t, cleared, `name="q" type="search" value=""`, `name="as_of" type="date" value=""`)

	if strings.Contains(cleared.Body.String(), `aria-label="Company results"`) {
		t.Fatal("cleared register still has a results grid")
	}

	sicPage := requestServer(t, server, "/register?sic=0100&as_of=2026-12-04&page=2")
	requireResponse(t, sicPage, "26–27", "Batch 125", "Nestlé S.A.")

	byCompany := requestServer(t, server, "/register?q=ALPH&sic=7370&as_of=2026-12-04")
	requireResponse(t, byCompany, `aria-label="Company results"`, "1–1", "Alphabet Inc.", "cik=0001652044", "<td>7370</td>", "<td>12-31</td>",
		`href="https://www.abc.xyz"`, `href="http://www.abc.xyz/investor"`)

	if strings.Contains(byCompany.Body.String(), "Nestlé S.A.") {
		t.Fatal("company search returned an unrelated security")
	}

	byTicker := requestServer(t, server, "/register?q=googl&as_of=2026-12-04")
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
		"<dt>Tickers</dt><dd>GOOG, GOOGL ",
		`src="/register/logos/0001652044.svg" width="36" height="36" alt=""`,
		"US02079K1079", "5493006MHB84DD0ZWV18", "GOOGL", "XNAS", "OLD", "Prior Name", "Business address",
		"Mailing address", "<dt>Street</dt><dd>Amphitheatre Parkway", "<dt>Address line 2</dt><dd>Suite 5",
		"<dt>City</dt><dd>Mountain View", "<dt>City</dt><dd>Palo Alto",
		"<dt>State or region</dt><dd>California", "<dt>Region code</dt><dd>CA", "<dt>Fiscal year-end</dt><dd>12-31",
		`href="https://www.abc.xyz">https://www.abc.xyz</a></dd><dd class="register-investor-website">`,
		`<dt>Investor website</dt><dd><a href="http://www.abc.xyz/investor"`,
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

	if strings.Contains(withoutSecurities.Body.String(), "/register/logos/") {
		t.Fatal("company without a logo has a logo image")
	}

	logoResponse := requestServer(t, server, "/register/logos/0001652044.svg")
	requireResponse(t, logoResponse, logo)

	if got := logoResponse.Header().Get("Content-Type"); got != "image/svg+xml" {
		t.Fatalf("logo content type = %q", got)
	}

	for _, name := range []string{"0000000041.svg", "1652044.svg", "invalid.svg"} {
		missingLogo := requestServer(t, server, "/register/logos/"+name)
		if missingLogo.Code != http.StatusNotFound {
			t.Errorf("logo %s status = %d", name, missingLogo.Code)
		}
	}

	bySIC := requestServer(t, server, "/register?sic=7370&as_of=2026-12-04")
	requireResponse(t, bySIC, "Alphabet Inc.", `href="https://www.abc.xyz"`, `href="http://www.abc.xyz/investor"`)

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
	request.Header.Set("Hx-Request", "true")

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

	db, err := sqlite.OpenExisting(t.Context(), store.Database)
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

func TestRegisterTickerSearch(t *testing.T) {
	root := t.TempDir()
	server := http.NewServeMux()
	Register(server, root, nil)

	store := register.At(root)
	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	seedRegister(t, store)

	db, err := sqlite.OpenExisting(t.Context(), store.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), `
INSERT INTO listings (id, security_id, ticker, mic, figi, valid_from, valid_to, source) VALUES
    ('n', 'n', 'NESN', 'XSWX', '', '2026-12-04', '', 'source');
INSERT INTO filers (cik, observed_on, name, search_name, sic_code) VALUES
    ('0001067983', '2026-12-04', 'Berkshire Hathaway Inc.', 'berkshire hathaway inc.', '6331'),
    ('0000019617', '2026-12-04', 'JPMorgan Chase & Co.', 'jpmorgan chase & co.', '6021'),
    ('0000000200', '2026-12-04', 'Example JP Company', 'example jp company', '6021');
INSERT INTO indexes (id, name, provider) VALUES ('sp500', 'S&P 500', 'S&P Dow Jones Indices');
INSERT INTO index_snapshots (id, index_id, observed_on, source_url) VALUES
    (1, 'sp500', '2026-12-04', 'https://example.com/sp500'),
    (2, 'sp500', '2026-12-05', 'https://example.com/sp500');
INSERT INTO index_members (snapshot_id, ticker, cik, name) VALUES
    (1, 'BRK-B', '0001067983', 'Berkshire Hathaway Inc.'), (2, 'GOOG', '0001652044', 'Alphabet Inc.'),
    (1, 'JPM', '0000019617', 'JPMorgan Chase & Co.'), (1, 'JPX', '0000000200', 'Example JP Company');`)
	if err != nil {
		t.Fatal(err)
	}

	byListing := requestServer(t, server, "/register?ticker=goo&as_of=2026-12-04")
	requireResponse(t, byListing, `aria-label="Company results"`, "Alphabet Inc.", `value="goo"`, "1–1")

	unlinked := requestServer(t, server, "/register?ticker=nes&as_of=2026-12-04")
	requireResponse(t, unlinked, `aria-label="Securities results"`, "NESN", "CH0038863350")

	byPrefix := requestServer(t, server, "/register?ticker=jp&as_of=2026-12-04")
	requireResponse(t, byPrefix, "JPMorgan Chase &amp; Co.", "Example JP Company", "1–2")

	byIndex := requestServer(t, server, "/register?q=Berk&sic=63xx&ticker=brk.b&as_of=2026-12-04")
	requireResponse(t, byIndex, "Berkshire Hathaway Inc.", `cik=0001067983`, `ticker=brk.b`)

	profile := requestServer(t, server, "/register?cik=0001067983&as_of=2026-12-04")
	requireResponse(t, profile, "<dt>Ticker</dt><dd>BRK-B", "From index snapshots")

	removed := requestServer(t, server, "/register?cik=0001067983&as_of=2026-12-05")
	requireResponse(t, removed, "Berkshire Hathaway Inc.")

	const warning = "Index ticker results may be incomplete."

	if strings.Contains(removed.Body.String(), "BRK-B") || strings.Contains(removed.Body.String(), warning) {
		t.Fatal("healthy empty lookup showed a superseded ticker or warning")
	}

	for _, path := range []string{
		"/register?ticker=brk.b&as_of=2026-12-05",
		"/register?q=Alphabet&ticker=brk.b&as_of=2026-12-04",
		"/register?sic=7370&ticker=brk.b&as_of=2026-12-04",
		"/register?ticker=Alphabet&as_of=2026-12-04",
		"/register?ticker=PM&as_of=2026-12-04",
		"/register?ticker=JP*&as_of=2026-12-04",
	} {
		requireResponse(t, requestServer(t, server, path), "No matching companies or stocks.")
	}

	// Break one ETF snapshot while the S&P 500 snapshot stays available.
	dir := filepath.Join(root, "raw", "constituents", "russell1000")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "2026-12-04_bad.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	partial := requestServer(t, server, "/register?cik=0001067983&as_of=2026-12-04")
	requireResponse(t, partial, "BRK-B", "From index snapshots", warning)

	confirmed := requestServer(t, server, "/register?cik=0001652044&as_of=2026-12-04")
	requireResponse(t, confirmed, "GOOGL")

	if strings.Contains(confirmed.Body.String(), warning) {
		t.Fatal("confirmed listings should bypass index fallback")
	}

	if _, err := db.ExecContext(t.Context(), "ALTER TABLE index_snapshots RENAME TO unavailable_snapshots"); err != nil {
		t.Fatal(err)
	}

	unavailable := requestServer(t, server, "/register?cik=0001067983&as_of=2026-12-04")
	requireResponse(t, unavailable, "Berkshire Hathaway Inc.", warning)
}

func seedRegister(t *testing.T, store register.Register) {
	t.Helper()

	db, err := sqlite.OpenExisting(t.Context(), store.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), `
INSERT INTO entities VALUES
    ('alphabet', 'Alphabet Inc.', '5493006MHB84DD0ZWV18', 'source'),
    ('nestle', 'Nestlé S.A.', '', 'source');
INSERT INTO securities (id, isin, cusip, kind, share_class, first_seen_on, figi, source,
    underlying_units, underlying_source, depositary_units)
VALUES ('a', 'US02079K3059', '', 'common stock', 'A', '2026-12-04', '', 'source', 0, '', 0),
       ('c', 'US02079K1079', '', 'common stock', 'C', '2026-12-04', '', 'source', 0, '', 0),
       ('n', 'CH0038863350', '', 'common stock', '', '1994-01-01', '', 'source', 0, '', 0);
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
    ('submissions', '2026-12-03', 'https://example.org/submissions.zip', 'complete'),
    ('submissions', '2026-12-02', 'https://example.org/submissions.zip', NULL),
    ('sic-codes', '2026-12-04', 'https://example.org/sic', 'complete');
INSERT INTO codes VALUES
    ('7370', 'Programming'), ('0100', 'Crops');
INSERT INTO filers (cik, observed_on, name, search_name, sic_code, business_street1, business_street2,
    business_city, business_region, business_region_code, business_postal_code, business_country, mailing_city) VALUES
    ('0001652044', '2026-12-04', 'Alphabet Inc.', 'alphabet inc.', '7370', 'Amphitheatre Parkway', 'Suite 5',
     'Mountain View', 'California', 'CA', '94043', 'US', 'Palo Alto');
INSERT INTO filers (cik, observed_on, name, search_name, sic_code) VALUES
    ('0000000041', '2026-12-04', 'Nestlé S.A.', 'nestle s.a.', '0100');
INSERT INTO names VALUES ('0001652044', '2026-12-04', 'Prior Name', '2015-01-01', '2016-01-01');
WITH RECURSIVE batch(cik) AS (VALUES(100) UNION ALL SELECT cik + 1 FROM batch WHERE cik < 125)
INSERT INTO filers (cik, observed_on, name, search_name, sic_code)
SELECT printf('%010d', cik), '2026-12-04', printf('Batch %d', 225 - cik), printf('batch %d', 225 - cik),
    CASE WHEN cik = 125 THEN NULL ELSE '0100' END FROM batch;
INSERT INTO filers (cik, observed_on, name, search_name, sic_code) VALUES
    ('0000000125', '2026-12-03', 'Earlier Batch 100', 'earlier batch 100', '0100'),
    ('0000000001', '2026-12-02', 'Unfinished Import', 'unfinished import', '0100');
UPDATE filers SET website = 'https://www.abc.xyz', ir_website = 'http://www.abc.xyz/investor',
    fiscal_year_end = '12-31' WHERE cik = '0001652044';
UPDATE filers SET website = 'https://earlier.example.com' WHERE cik = '0000000125' AND observed_on = '2026-12-03';`)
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
