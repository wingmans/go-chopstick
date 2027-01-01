// Package testhelper provides fixtures shared by workflow tests.
package testhelper

import (
	"fmt"
	"strings"
)

const (
	IWBPath        = "/us/products/239707/ishares-russell-1000-etf/latest-holdings.csv"
	SMMDPath       = "/us/products/288024/ishares-russell-2500-etf/latest-holdings.csv"
	RussellTickers = `{"1":{"ticker":"BF-A","cik_str":42},"2":{"ticker":"BF.B","cik_str":42},
		"3":{"ticker":"DUP","cik_str":555},"4":{"ticker":"DUP","cik_str":333}}`
)

// RussellCSV builds a full holding list for a synthetic fund.
func RussellCSV(smmd bool) string {
	var b strings.Builder

	count := 1000
	if smmd {
		count = 2500

		fmt.Fprintln(&b, "iShares Russell 2500 ETF\nFund Holdings as of,\"Dec 16, 2026\"")
		fmt.Fprintln(&b, "Ticker,Name,Sector,Asset Class,Market Value,Exchange,Shares,Weight (%)")
	} else {
		fmt.Fprintln(&b, "iShares Russell 1000 ETF\nFund Holdings as of,\"Dec 16, 2026\"")
		fmt.Fprintln(&b, "Ticker,Name,Sector,Asset Class,Market Value,Exchange,Quantity,Market Weight")
	}

	for _, ticker := range []string{"BF B", "BF A", "DUP"} {
		fmt.Fprintf(&b, "%s,Issuer,Goods,Equity,100,NYSE,20,1.00\n", ticker)
	}

	for i := 3; i < count; i++ {
		fmt.Fprintf(&b, "T%d,Issuer,Goods,Equity,100,NYSE,20,0.00\n", i)
	}

	return b.String()
}
