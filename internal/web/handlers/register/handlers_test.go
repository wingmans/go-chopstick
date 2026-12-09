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

	missing := requestServer(t, server, "/register")
	if missing.Code != http.StatusServiceUnavailable ||
		!strings.Contains(missing.Body.String(), "chop setup --register") {
		t.Fatalf("missing register response: %d %s", missing.Code, missing.Body)
	}

	if err := store.Setup(t.Context()); err != nil {
		t.Fatal(err)
	}

	seedSecurities(t, store)

	browse := requestServer(t, server, "/register?as_of=2026-12-04")
	requireResponse(t, browse, `aria-label="Securities results"`, `for="register-query"`,
		`name="q"`, "1–3 of 3", "Nestlé S.A.")

	byCompany := requestServer(t, server, "/register?q=alphabet&as_of=2026-12-04")
	requireResponse(t, byCompany, "1–2 of 2", "US02079K3059", "US02079K1079")

	if strings.Contains(byCompany.Body.String(), "Nestlé S.A.") {
		t.Fatal("company search returned an unrelated security")
	}

	byTicker := requestServer(t, server, "/register?q=GOOGL&as_of=2026-12-04")
	requireResponse(t, byTicker, "1–1 of 1", "US02079K3059")

	byNameWithoutAccent := requestServer(t, server, "/register?q=nestle&as_of=2026-12-04")
	requireResponse(t, byNameWithoutAccent, "1–1 of 1", "CH0038863350", "unresolved")

	byIdentifier := requestServer(t, server, "/register?q=1652044&as_of=2026-12-04")
	requireResponse(t, byIdentifier, "1–2 of 2", "US02079K3059", "US02079K1079")

	beforeListing := requestServer(t, server, "/register?q=MICC&as_of=2025-12-07")
	requireResponse(t, beforeListing, "No securities match MICC")

	response := requestServer(t, server, "/register?cik=1652044&as_of=2026-12-04")
	requireResponse(t, response, "Register", "US02079K3059",
		"US02079K1079", "5493006MHB84DD0ZWV18", "GOOGL", "XNAS",
		`href="https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/goog-20251231.htm"`)

	bad := requestServer(t, server, "/register?isin=bad")
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("invalid register lookup status = %d", bad.Code)
	}

	post := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/register", nil)
	server.ServeHTTP(post, request)

	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("register POST status = %d", post.Code)
	}
}

func seedSecurities(t *testing.T, store register.Register) {
	t.Helper()

	db, err := sqlite.OpenExisting(t.Context(), store.Database, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(t.Context(), `
INSERT INTO register_entities VALUES
    ('alphabet', 'Alphabet Inc.', '5493006MHB84DD0ZWV18', 'source'),
    ('nestle', 'Nestlé S.A.', '', 'source');
INSERT INTO register_securities (id, isin, cusip, figi, kind, share_class, first_seen, source,
    underlying_id, underlying_units, depositary_units, underlying_source)
VALUES ('a', 'US02079K3059', '', '', 'common stock', 'A', '2026-12-04', 'source', NULL, 0, 0, ''),
       ('c', 'US02079K1079', '', '', 'common stock', 'C', '2026-12-04', 'source', NULL, 0, 0, ''),
       ('n', 'CH0038863350', '', '', 'common stock', '', '1994-01-01', 'source', NULL, 0, 0, '');
INSERT INTO register_listings (id, security_id, ticker, mic, figi, valid_from, valid_to, source)
VALUES ('a', 'a', 'GOOGL', 'XNAS', '', '2026-12-04', '', 'source'),
       ('c', 'c', 'GOOG', 'XNAS', '', '2026-12-04', '', 'source');
INSERT INTO register_associations (id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
VALUES ('a', 'a', 'alphabet', '0001652044', 'issuer', 'confirmed', '2026-12-04', '', '2026-12-04',
        'https://www.sec.gov/Archives/edgar/data/1652044/000165204426000018/goog-20251231.htm'),
       ('c', 'c', 'alphabet', '0001652044', 'issuer', 'confirmed', '2026-12-04', '', '2026-12-04', 'source'),
       ('n', 'n', 'nestle', '', 'issuer', 'candidate', '1994-01-01', '', '1994-01-01', 'source');`)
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
