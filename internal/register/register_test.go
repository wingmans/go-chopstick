package register

import (
	"errors"
	"reflect"
	"testing"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestNormalizeCIK(t *testing.T) {
	for _, test := range []struct {
		input string
		want  string
		err   error
	}{
		{input: ""},
		{input: " 1652044\t", want: "0001652044"},
		{input: "0001652044", want: "0001652044"},
		{input: " ", err: ErrInput},
		{input: "0000000000", err: ErrInput},
		{input: "00001652044", err: ErrInput},
		{input: "+1652044", err: ErrInput},
	} {
		got, err := normalizeCIK(test.input)
		if got != test.want || !errors.Is(err, test.err) {
			t.Errorf("normalizeCIK(%q) = %q, %v; want %q, %v", test.input, got, err, test.want, test.err)
		}
	}
}

func TestSearchFilerAsOf(t *testing.T) {
	store := At(t.TempDir())

	ctx := t.Context()
	if err := store.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.OpenExisting(ctx, store.Database)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, `
INSERT INTO imports (source, observed_on, source_url, imported_at) VALUES
    ('submissions', '2026-12-08', 'https://example.org/submissions.zip', 'complete'),
    ('submissions', '2026-12-09', 'https://example.org/submissions.zip', 'complete'),
    ('submissions', '2026-12-10', 'https://example.org/submissions.zip', NULL),
    ('sic-codes', '2026-12-09', 'https://example.org/sic', 'complete');
INSERT INTO filers (cik, observed_on, name, search_name, phone, sic_code, sic_label,
                    business_street1, business_city, mailing_street1)
VALUES
    ('0001652044', '2026-12-08', 'Old Name', 'old name', '123', '0100', 'Filed title', 'Old street', 'Old city', 'Mail street');
INSERT INTO filers (cik, observed_on, name, search_name, business_city) VALUES
    ('0001652044', '2026-12-09', 'Néw Name', 'new name', 'New city');
INSERT INTO filers (cik, observed_on, name, search_name, phone) VALUES
    ('0001652044', '2026-12-10', 'Incomplete', 'incomplete', '456');
INSERT INTO filers (cik, observed_on, name, search_name, sic_code) VALUES
    ('0000000100', '2026-12-08', 'Second Company', 'second company', '7370'),
    ('0000000100', '2026-12-09', 'Second Company', 'second company', '8999');
INSERT INTO names VALUES ('0001652044', '2026-12-08', 'Résumé Company', '', '');
INSERT INTO codes VALUES ('0100', 'Dictionary title');`)
	if err != nil {
		t.Fatal(err)
	}

	find := func(filter SearchFilter) []SearchResult {
		t.Helper()

		var matches []SearchResult

		if err := store.Search(ctx, filter, func(result SearchResult) error {
			matches = append(matches, result)

			return nil
		}); err != nil {
			t.Fatal(err)
		}

		return matches
	}

	date := "2026-12-10"
	for _, filter := range []SearchFilter{
		{CIK: "1652044", AsOf: date},
		{CIK: "0001652044", AsOf: date},
	} {
		matches := find(filter)
		if len(matches) != 1 || matches[0].Filer == nil {
			t.Fatalf("%+v matched %+v", filter, matches)
		}

		filer := matches[0].Filer
		if filer.Name != "Néw Name" || filer.ObservedOn != "2026-12-09" ||
			filer.Phone != (FilerValue{Value: "123", ObservedOn: "2026-12-08"}) ||
			filer.Business.City != "New city" || filer.Business.Street1 != "" || filer.Business.ObservedOn != "2026-12-09" ||
			filer.Mailing.Street1 != "Mail street" || filer.Mailing.ObservedOn != "2026-12-08" ||
			filer.SIC.Title != "Dictionary title" || filer.SIC.DictionarySource != sicURL ||
			filer.SIC.ObservedOn != "2026-12-08" || filer.ID != "edgar-0001652044" || len(filer.Securities) != 0 {
			t.Fatalf("%+v returned %+v", filter, filer)
		}
	}

	for _, filter := range []SearchFilter{
		{Query: "NEw N", AsOf: date},
		{SIC: "100", AsOf: date},
		{Query: "New", SIC: "0100", AsOf: date},
		{SIC: "01xx", AsOf: date},
		{Query: "New", SIC: "010X", AsOf: date},
	} {
		matches := find(filter)
		if len(matches) != 1 || matches[0].Filer == nil || matches[0].Filer.CIK != "0001652044" {
			t.Fatalf("%+v matched %+v", filter, matches)
		}
	}

	for _, filter := range []SearchFilter{
		{Query: "ew Name", AsOf: date},
		{Query: "Old", AsOf: date},
		{Query: "Resume", AsOf: date},
		{Query: "New*", AsOf: date},
		{SIC: "7370", AsOf: date},
		{SIC: "73xx", AsOf: date},
		{Query: "New", SIC: "8999", AsOf: date},
	} {
		if matches := find(filter); len(matches) != 0 {
			t.Fatalf("%+v unexpectedly matched %+v", filter, matches)
		}
	}

	if matches := find(SearchFilter{SIC: "737x", AsOf: "2026-12-08"}); len(matches) != 1 ||
		matches[0].Filer.CIK != "0000000100" {
		t.Fatalf("historical group lookup: %+v", matches)
	}

	if first := find(SearchFilter{CIK: "1652044", AsOf: "2026-12-08"}); len(first) != 1 ||
		first[0].Filer == nil || first[0].Filer.Name != "Old Name" || first[0].Filer.SIC.Title != "Dictionary title" {
		t.Fatalf("first observation: %+v", first)
	}

	if matches := find(SearchFilter{CIK: "1652044", AsOf: "2026-12-07"}); len(matches) != 0 {
		t.Fatalf("unexpected filer before first observation: %+v", matches)
	}

	_, err = db.ExecContext(ctx, `
INSERT INTO entities VALUES ('company', 'New Name', 'company-lei', 'source');
INSERT INTO securities (id, isin, cusip, figi, kind, share_class, first_seen_on, source,
    underlying_security_id, underlying_units, depositary_units, underlying_source)
VALUES ('a', 'US02079K3059', '02079K305', '', 'common stock', 'A', '2026-12-09', 'source', NULL, 0, 0, ''),
       ('c', 'US02079K1079', '', '', 'common stock', 'C', '2026-12-09', 'source', NULL, 0, 0, '');
INSERT INTO listings (id, security_id, ticker, mic, figi, valid_from, valid_to, source)
VALUES ('a-listing', 'a', 'GOOGL', 'XNAS', '', '2026-12-09', '', 'source');
INSERT INTO associations (id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
VALUES ('a-issuer', 'a', 'company', '0001652044', 'issuer', 'confirmed', '2026-12-09', '', '2026-12-09', 'source'),
       ('c-issuer', 'c', 'company', '0001652044', 'issuer', 'confirmed', '2026-12-09', '', '2026-12-09', 'source');`)
	if err != nil {
		t.Fatal(err)
	}

	if matches := find(SearchFilter{CIK: "1652044", AsOf: date}); len(matches) != 1 ||
		matches[0].Filer == nil || matches[0].Filer.ID != "company" || len(matches[0].Filer.Securities) != 2 {
		t.Fatalf("linked filer: %+v", matches)
	}

	for _, sic := range []string{"100", "01xx"} {
		if matches := find(SearchFilter{Query: "GOOGL", SIC: sic, AsOf: date}); len(matches) != 1 ||
			matches[0].Security == nil || matches[0].Security.ISIN != "US02079K3059" ||
			!reflect.DeepEqual(matches[0].SICCodes, []string{"0100"}) {
			t.Fatalf("security lookup for SIC %s: %+v", sic, matches)
		}
	}

	if a, b := find(SearchFilter{CIK: "1652044", AsOf: date}), find(SearchFilter{CIK: "0001652044", AsOf: date}); !reflect.DeepEqual(a, b) {
		t.Fatalf("padded and unpadded CIKs differ: %+v, %+v", a, b)
	}

	if _, err := db.ExecContext(ctx, `UPDATE filers SET sic_code = '0101' WHERE cik = '0000000100'`); err != nil {
		t.Fatal(err)
	}

	var names []string

	err = store.Search(ctx, SearchFilter{SIC: "01xx", AsOf: date}, func(result SearchResult) error {
		names = append(names, result.Filer.Name)
		if len(names) == 1 {
			_, err := db.ExecContext(ctx, `UPDATE filers SET name = 'Changed' WHERE cik = '0000000100'`)

			return err
		}

		return nil
	})
	if err != nil || !reflect.DeepEqual(names, []string{"Néw Name", "Second Company"}) {
		t.Fatalf("search across a writer commit = %v, %v", names, err)
	}
}
