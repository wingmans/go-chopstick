package ishares

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	iwbPreamble  = "iShares Russell 1000 ETF\nFund Holdings as of,\"Dec 6, 2026\"\nInception Date,2000\n"
	iwbHeader    = "Ticker,Name,Type,Sector,Asset Class,Market Value,Exchange,Notional Weight,Market Weight\n"
	iwbRow       = "BRK B,\"Berkshire, Inc.\",EQUITY,Finance,Equity,\"-3,276.012345678901230\",NYSE,6.10,0.00\n"
	smmdPreamble = "iShares Russell 2500 ETF\nFund Holdings as of,\"Dec 6, 2026\"\n"
	smmdDirect   = smmdPreamble + "Ticker,Name,Sector,Asset Class,Market Value,Weight (%),Quantity,Exchange\n" +
		"IWM,Fund,Financials,Equity,100,99,50,NYSE\nX,Direct,Health,Equity,5,1,1,NYSE\n"
	smmdExpanded = smmdPreamble + "Ticker,Name,Sector,Asset Class,Market Value,Weight (%),Shares,Exchange\n" +
		"X,Direct,Health,Equity,5,1.00,1,NYSE\nY,Underlying,Energy,Equity,495,99.00,8,NASDAQ\n"
)

func TestIWBEquities(t *testing.T) {
	fund, err := Lookup("russell1000")
	if err != nil {
		t.Fatal(err)
	}

	fund.minRows = 1
	input := "\xef\xbb\xbf" + iwbPreamble + iwbHeader + iwbRow + iwbHeader +
		"USD,Cash,CASH,Cash,Cash,3,-,0,0\nFUT,Future,INDEX,Other,Futures,0,-,0,0\n" +
		"\u00a0\n\"The content contained herein is owned or licensed by BlackRock and/or its information providers.\nSecond line, with commas.\"\n"

	date, rows, err := fund.parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	if date != "2026-12-06" || len(rows) != 1 {
		t.Fatalf("date=%s rows=%+v", date, rows)
	}

	h := rows[0]
	if h.Ticker != "BRK-B" || h.SourceTicker != "BRK B" || h.Name != "Berkshire, Inc." ||
		h.WeightPct != "0" || h.MarketValue != "-3276.01234567890123" || h.ISIN != "" || h.CUSIP != "" {
		t.Fatalf("unexpected equity %+v", h)
	}
}

func TestIWBMissingWeight(t *testing.T) {
	fund, err := Lookup("russell1000")
	if err != nil {
		t.Fatal(err)
	}

	fund.minRows = 2
	input := iwbPreamble + iwbHeader + iwbRow +
		"SLGN,SILGAN HOLDINGS,EQUITY,Materials,Equity,\"2,321,494.50\",NYSE,-,-\n"

	_, rows, err := fund.parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 2 || rows[1].MarketValue != "2321494.5" {
		t.Fatalf("missing holding or value: %+v", rows)
	}

	data, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(string(data), `"weight_pct"`) != 1 || !strings.Contains(string(data), `"weight_pct":"0"`) {
		t.Fatalf("expected only the reported zero weight in %s", data)
	}
}

func TestIWBSharedListing(t *testing.T) {
	fund, err := Lookup("russell1000")
	if err != nil {
		t.Fatal(err)
	}

	const (
		weighted = "SYY,SYSCO HOLDINGS CORP,EQUITY,Consumer Staples,Equity,26726471.04,NYSE,0.06,0.06\n"
		other    = "SYY,SYSCO HOLDINGS,EQUITY,Consumer Staples,Equity,174343.68,NYSE,-,-\n"
	)

	fund.minRows = 2
	for _, rows := range []string{weighted + other, other + weighted} {
		_, holdings, err := fund.parse([]byte(iwbPreamble + iwbHeader + rows))
		if err != nil || len(holdings) != 2 {
			t.Fatalf("holdings=%+v err=%v", holdings, err)
		}
	}

	for _, rows := range []string{
		weighted + weighted,
		other + other,
		weighted + other + other,
		weighted + strings.Replace(other, "HOLDINGS", "HOLDINGS CORP", 1),
		weighted + strings.Replace(other, "NYSE", "NASDAQ", 1),
		weighted + strings.Replace(other, "-,-", "0,0", 1),
	} {
		if _, _, err := fund.parse([]byte(iwbPreamble + iwbHeader + rows)); err == nil {
			t.Errorf("accepted duplicate listing %q", rows)
		}
	}
}

func TestSMMDUnlistedRights(t *testing.T) {
	fund, err := Lookup("russell2500")
	if err != nil {
		t.Fatal(err)
	}

	fund.minRows = 4

	const (
		position = "ADRO,CHINOOK THERAPEUTICS INC,Health Care,Equity,5088.96,0.00,29935,NO MARKET (E.G. UNLISTED)\n"
		right    = "ADRO,CHINOOK THERAPEUTICS INC CVR,Health Care,Equity,3119.04,0.00,6238,NO MARKET (E.G. UNLISTED)\n"
	)

	input := smmdDirect + smmdExpanded + position + right

	_, rows, err := fund.parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	if len(rows) != 4 || rows[2].Ticker != "ADRO" || rows[3].Ticker != "ADRO" || rows[2].Name == rows[3].Name {
		t.Fatalf("expected two distinct unlisted positions: %+v", rows)
	}

	for _, duplicate := range []string{
		input + right,
		strings.ReplaceAll(input, "NO MARKET (E.G. UNLISTED)", "NASDAQ"),
	} {
		if _, _, err := fund.parse([]byte(duplicate)); err == nil {
			t.Error("expected duplicate rejection")
		}
	}
}

func TestEquityIdentifiers(t *testing.T) {
	fund, err := Lookup("russell1000")
	if err != nil {
		t.Fatal(err)
	}

	fund.minRows = 3
	input := iwbPreamble + "Ticker,Name,Sector,Asset Class,Market Value,Exchange,Market Weight,ISIN,CUSIP\n" +
		"BF/A,Issuer,Goods,Equity,100,NYSE,1.00,US1234567890,123456789\n" +
		"-,Right One,Goods,Equity,0,-,0,-,-\n-,Right Two,Goods,Equity,0,-,0,-,-\n"

	_, rows, err := fund.parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	if rows[0].Ticker != "BF-A" || rows[0].CUSIP != "123456789" || rows[0].ISIN != "US1234567890" ||
		rows[1].ISIN != "" || rows[2].CUSIP != "" {
		t.Fatalf("unexpected identifiers %+v", rows)
	}

	for _, ids := range []string{"US1234567890,-", "-,123456789"} {
		duplicate := input + "OTHER,Duplicate,Goods,Equity,100,NYSE,1.00," + ids + "\n"
		if _, _, err := fund.parse([]byte(duplicate)); err == nil {
			t.Errorf("accepted duplicate identifiers %s", ids)
		}
	}
}

func TestSMMDExpandedOnly(t *testing.T) {
	fund, err := Lookup("russell2500")
	if err != nil {
		t.Fatal(err)
	}

	fund.minRows = 2

	_, rows, err := fund.parse([]byte(smmdDirect + smmdExpanded))
	if err != nil || len(rows) != 2 || rows[0].Ticker != "X" || rows[1].Ticker != "Y" || rows[1].WeightPct != "99" {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}

	for name, input := range map[string]string{
		"missing":       smmdDirect,
		"duplicate":     smmdDirect + smmdExpanded + smmdExpanded,
		"wrong date":    smmdDirect + strings.Replace(smmdExpanded, "Dec 6", "Dec 7", 1),
		"wrong fund":    smmdDirect + strings.Replace(smmdExpanded, "2500", "1000", 1),
		"fund position": smmdDirect + smmdExpanded + "IWM,Fund,Financials,Equity,100,99,50,NYSE\n",
		"both headers":  strings.Replace(smmdExpanded, "Shares", "Shares,Quantity", 1),
	} {
		if _, _, err := fund.parse([]byte(input)); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestRejectInvalidHoldings(t *testing.T) {
	fund, err := Lookup("russell1000")
	if err != nil {
		t.Fatal(err)
	}

	valid := iwbPreamble + iwbHeader + iwbRow
	if _, _, err := fund.parse([]byte(valid)); err == nil {
		t.Error("accepted implausible equity count")
	}

	fund.minRows = 1
	for name, input := range map[string]string{
		"HTML":            "<html>Access denied</html>",
		"wrong date":      strings.Replace(valid, "Dec 6", "Feb 31", 1),
		"missing header":  iwbPreamble + iwbRow,
		"missing weight":  strings.Replace(valid, "Market Weight", "Unknown", 1),
		"duplicate":       valid + strings.Replace(iwbRow, "BRK B", "BRK.B", 1),
		"missing column":  valid + "C,Company\n",
		"truncated quote": valid + "A,\"Company",
		"bad decimal":     strings.Replace(valid, "3,276", "3,27", 1),
		"bad weight":      strings.Replace(valid, "0.00", "N/A", 1),
		"empty weight":    strings.Replace(valid, "0.00", "", 1),
		"missing value":   strings.Replace(valid, "\"-3,276.012345678901230\"", "-", 1),
	} {
		if _, _, err := fund.parse([]byte(input)); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestFetchRejectsInvalidResponse(t *testing.T) {
	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{http.StatusForbidden, "denied", "403"},
		{http.StatusOK, "<html>challenge</html>", "HTML"},
		{http.StatusOK, strings.Repeat("x", 8<<20+1), "8 MiB"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		t.Cleanup(server.Close)

		fund := Fund{URL: server.URL}
		if _, _, err := fund.Fetch(t.Context(), server.Client(), "test"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("want %q, got %v", tc.want, err)
		}
	}
}
