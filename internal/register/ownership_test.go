package register

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/platform/sqlite"
)

func TestOfflineOwnershipMapping(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()

	r := At(root)
	if err := r.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(root, "cache")

	sec := filepath.Join(cache, "register", "sec")
	if err := os.MkdirAll(sec, 0o750); err != nil {
		t.Fatal(err)
	}

	writeSubmissionsZIP(t, filepath.Join(sec, "submissions-2026-12-11.zip"),
		`{"cik":"1","name":"Example Inc.","tickers":["EX","EXC"],"exchanges":["Nasdaq","Nasdaq"]}`)
	// Never use a ticker reassigned after the OpenFIGI lookup.
	writeSubmissionsZIP(t, filepath.Join(sec, "submissions-2026-12-22.zip"),
		`{"cik":"1","name":"Another Issuer","tickers":["OTHER"],"exchanges":["NYSE"]}`)

	write := func(kind, file, body string) {
		t.Helper()

		dir := filepath.Join(cache, "openfigi", "2026-12-20", kind)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	const hit = `{"data":[{"name":"EXAMPLE INC - A","ticker":"EX","securityType":"Common Stock",
		"shareClassFIGI":"BBG000000001","compositeFIGI":"BBG000000002","marketSector":"Equity","exchCode":"US"}]}`

	write("ID_CUSIP", "a.request.json", `[{"idType":"ID_CUSIP","idValue":"111111111","exchCode":"US","marketSecDes":"Equity"},
		{"idType":"ID_CUSIP","idValue":"G00000001","exchCode":"US","marketSecDes":"Equity"}]`)
	write("ID_CUSIP", "a.json", `[{"warning":"No identifier found."},{"warning":"No identifier found."}]`)
	write("ID_CINS", "b.request.json", `[{"idType":"ID_CINS","idValue":"G00000001","exchCode":"US","marketSecDes":"Equity"}]`)
	write("ID_CINS", "b.json", "["+hit+"]")
	write("TICKER", "c.request.json", `[{"idType":"TICKER","idValue":"EX","exchCode":"US","marketSecDes":"Equity"}]`)
	write("TICKER", "c.json", "["+hit+"]")

	path := filepath.Join(root, "ownership.db")
	seedMappingEvidence(t, path)

	run := func(apply bool, want string) {
		t.Helper()

		var out bytes.Buffer
		if err := r.MapOwnership(ctx, cache, path, apply, true, &out); err != nil {
			t.Fatal(err)
		}

		for _, part := range []string{want, "1  uncached", "1  unresolved - no US equity result", "G00000001\tEX\t0000000001"} {
			if !strings.Contains(out.String(), part) {
				t.Fatalf("missing %s in %s", part, out.String())
			}
		}
	}

	run(false, "1  confirmed")

	before, err := r.LoadSecurities(ctx, "2026-12-20")
	if err != nil || before.Coverage().Total != 0 {
		t.Fatalf("preview: %v, %v", before, err)
	}

	run(true, "1  inserted")
	run(true, "1  unchanged")

	earlier, err := r.LoadSecurities(ctx, "2026-12-19")
	if err != nil || earlier.Coverage().Total != 0 {
		t.Fatalf("backdated identity: %v, %v", earlier, err)
	}

	current, err := r.LoadSecurities(ctx, "2026-12-20")
	if err != nil || current.Coverage() != (Coverage{Total: 1, Confirmed: 1}) {
		t.Fatalf("register: %v, %v", current, err)
	}

	refs, err := current.Lookup("", "1")
	if err != nil || len(refs) != 1 {
		t.Fatalf("issuer: %v, %v", refs, err)
	}

	ref := refs[0]
	if ref.ISIN != "" || ref.FIGI != "BBG000000001" || !strings.Contains(ref.Source, "ID_CINS/b.json#1") ||
		len(ref.Listings) != 1 || ref.Listings[0].MIC != "XNAS" || ref.Listings[0].FIGI != "BBG000000002" ||
		!strings.Contains(ref.Listings[0].Source, "submissions-2026-12-11.zip") ||
		!strings.Contains(ref.Listings[0].Source, "TICKER/c.json#1") ||
		len(ref.Associations) != 1 || !strings.Contains(ref.Associations[0].Source, "disclosure-1") {
		t.Fatalf("incomplete mapping: %+v", ref)
	}

	write("ID_CUSIP", "a.json", "["+hit+"]")

	if err := r.MapOwnership(ctx, cache, path, true, false, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "unpaired") {
		t.Fatalf("incomplete batch: %v", err)
	}
}

func seedMappingEvidence(t *testing.T, path string) {
	t.Helper()
	ctx := t.Context()

	db, err := store.Initialize(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	filing := ownership.Filing{
		Accession: "portfolio", FormType: "13F-HR", Family: ownership.FamilyInstitutional,
		FilingDate: "2026-11-10", ReportDate: "2026-09-30", ParserVersion: ownership.ParserVersion,
		Parties: []ownership.Party{{Key: "manager", CIK: "300", Role: "manager"}},
	}
	for i, cusip := range []string{"G00000001", "111111111", "222222222", "G00000001"} {
		filing.InstitutionalPositions = append(filing.InstitutionalPositions, ownership.InstitutionalPosition{
			Row: i + 1, ManagerKey: "manager", ReportPeriod: "2026-09-30", CUSIP: cusip, Amount: "1", AmountType: "SH", Value: "100",
		})
		if i < 3 {
			filing.Securities = append(filing.Securities, ownership.Security{Key: "cusip:" + cusip, CUSIP: cusip})
		}
	}

	if err := db.Save(ctx, filing); err != nil {
		t.Fatal(err)
	}

	for cik, date := range map[string]string{"1": "2026-09-30", "2": "2026-12-21"} {
		err := db.Save(ctx, ownership.Filing{
			Accession: "disclosure-" + cik, FormType: "SCHEDULE 13G", Family: ownership.FamilyBeneficial,
			FilingDate: date, ParserVersion: ownership.ParserVersion,
			Parties:    []ownership.Party{{Key: "issuer", Role: "issuer", CIK: cik}, {Key: "owner", Role: "owner", CIK: "400"}},
			Securities: []ownership.Security{{Key: "security", IssuerKey: "issuer", CUSIP: "G00000001"}},
			BeneficialReports: []ownership.BeneficialReport{{
				Row: 1, IssuerKey: "issuer", OwnerKey: "owner", SecurityKey: "security", CUSIP: "G00000001",
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestOwnershipMappingGuards(t *testing.T) {
	const cusip = "123456789"

	item := figiSecurity{Ticker: "EX", Name: "Example Inc", SecurityType: "ETP", ShareClassFIGI: "BBG000000001", CompositeFIGI: "BBG000000002"}
	other := item
	other.ShareClassFIGI = "BBG000000003"
	lookup := figiLookup{Data: []figiSecurity{item}}
	issuer := secListing{CIK: "0000000001", Name: "Example Inc", Exchange: "NYSE"}
	evidence := store.MappingEvidence{CUSIP: cusip, CIK: issuer.CIK}

	wrong := store.MappingEvidence{CUSIP: cusip, CIK: "0000000002"}
	for _, tc := range []struct {
		name, want  string
		ids, ticker figiLookup
		listings    []secListing
		reports     []store.MappingEvidence
	}{
		{"no issuer evidence", Candidate, lookup, lookup, []secListing{issuer}, []store.MappingEvidence{{CUSIP: cusip}}},
		{"issuer conflict", "conflict", lookup, lookup, []secListing{issuer}, []store.MappingEvidence{evidence, wrong}},
		{"two classes", "conflict", figiLookup{Data: []figiSecurity{item, other}}, lookup, []secListing{issuer}, []store.MappingEvidence{evidence}},
		{"reused ticker", "conflict", lookup, lookup, []secListing{issuer, issuer}, []store.MappingEvidence{evidence}},
		{"ticker mismatch", "conflict", lookup, figiLookup{Data: []figiSecurity{other}}, []secListing{issuer}, []store.MappingEvidence{evidence}},
		{"placeholder", Unresolved, lookup, lookup, []secListing{issuer}, []store.MappingEvidence{{CUSIP: "000000000"}}},
		{"ETP", Confirmed, lookup, lookup, []secListing{issuer}, []store.MappingEvidence{evidence}},
	} {
		c := mappingCache{
			Identifiers: map[string]figiLookup{cusip: tc.ids}, Tickers: map[string]figiLookup{"EX": tc.ticker},
			Listings: map[string][]secListing{"EX": tc.listings},
		}

		got := c.matchOwnership(tc.reports)[0]
		if got.Status != tc.want || got.Status == Confirmed && got.Security.SecurityType != "ETP" {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
}

func TestMappedShareClasses(t *testing.T) {
	ctx := t.Context()

	r := At(t.TempDir())
	if err := r.Setup(ctx); err != nil {
		t.Fatal(err)
	}

	c := mappingCache{Date: "2026-12-20"}
	a := ownershipMapping{
		Status: Confirmed, CUSIP: "123456789", Listing: secListing{CIK: "0000000001", Name: "Company"},
		Security: figiSecurity{Ticker: "EX", ShareClassFIGI: "BBG000000001", CompositeFIGI: "BBG000000002"}, MIC: "XNAS",
	}
	b := a
	b.CUSIP, b.Security.Ticker, b.Security.ShareClassFIGI, b.Security.CompositeFIGI = "123456780", "EXC", "BBG000000003", "BBG000000004"

	if err := r.checkMappings(ctx, c, []ownershipMapping{a, a}, true); err == nil {
		t.Fatal("expected duplicate ID error")
	}

	empty, err := r.LoadSecurities(ctx, c.Date)
	if err != nil || empty.Coverage().Total != 0 {
		t.Fatalf("partial write: %v %v", empty, err)
	}

	if err := r.checkMappings(ctx, c, []ownershipMapping{a, b}, true); err != nil {
		t.Fatal(err)
	}

	current, err := r.LoadSecurities(ctx, c.Date)
	if err != nil || current.Coverage().Confirmed != 2 {
		t.Fatalf("classes: %v %v", current, err)
	}

	b.Security.Ticker = "EX"
	if status, _ := current.mappingStatus(b); status != "conflict" {
		t.Fatal("accepted a conflicting ticker")
	}

	db, err := sqlite.OpenExisting(ctx, r.Database)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if _, err := db.ExecContext(ctx, "UPDATE securities SET isin='US02079K3059'"); err == nil {
		t.Fatal("accepted duplicate ISIN")
	}
}

func TestSharedClassIdentifiers(t *testing.T) {
	item := figiSecurity{
		Ticker: "EX", Name: "Example Inc", SecurityType: "Common Stock",
		ShareClassFIGI: "BBG000000001", CompositeFIGI: "BBG000000002",
	}
	alias := item
	alias.Ticker, alias.CompositeFIGI = "ALT", "BBG000000003"
	c := mappingCache{
		Identifiers: map[string]figiLookup{
			"123456789": {Data: []figiSecurity{alias, item}},
			"987654321": {Data: []figiSecurity{item}},
		},
		Tickers:  map[string]figiLookup{"EX": {Data: []figiSecurity{item}}},
		Listings: map[string][]secListing{"EX": {{CIK: "0000000001", Name: "Example Inc", Exchange: "NYSE"}}},
	}

	evidence := []store.MappingEvidence{{CUSIP: "123456789", CIK: "0000000001"}, {CUSIP: "987654321", CIK: "0000000001"}}
	if got := c.matchOwnership(evidence[:1])[0]; got.Status != Confirmed || got.Security.Ticker != "EX" {
		t.Fatalf("unique SEC listing for class: %+v", got)
	}

	for _, row := range c.matchOwnership(evidence) {
		if row.Status != "conflict" {
			t.Fatalf("accepted competing CUSIP: %+v", row)
		}
	}

	c.Listings["EX"][0].Name = "Unrelated Company"
	if got := c.matchOwnership(evidence[:1])[0]; got.Status != Candidate {
		t.Fatalf("unreviewed name change: %+v", got)
	}
}

func TestHolderSplitDates(t *testing.T) {
	var report CalendarReport
	if report.HolderSplitDates("100") != nil {
		t.Fatal("unavailable calendar treated as verified")
	}

	report.HasData = true

	report.Entries = []CalendarEntry{
		{CIK: "100", Date: "2026-06-29", Status: "cancelled"},
		{CIK: "100", Date: "2026-06-29", Status: "postponed"},
		{CIK: "200", Date: "2026-06-29", Status: "occurred"},
	}
	if dates := report.HolderSplitDates("100"); dates == nil || len(dates) != 0 {
		t.Fatalf("expected verified empty calendar, got %#v", dates)
	}

	report.Entries = append(report.Entries, CalendarEntry{CIK: "100", Date: "2026-06-28", Status: "review"})
	if dates := report.HolderSplitDates("100"); len(dates) != 1 || dates[0] != "2026-06-28" {
		t.Fatalf("missing unresolved split: %v", dates)
	}
}
