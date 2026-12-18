// Package ishares reads equity holdings from iShares fund downloads.
package ishares

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Fund struct {
	Index            string
	IndexName        string
	Symbol           string
	URL              string
	Title            string
	minRows, maxRows int
}

// Funds lists the supported proxies. The row limits allow headroom around
// December 2026 counts while rejecting the smaller, unexpanded SMMD portfolio.
func Funds() []Fund {
	const base = "https://www.ishares.com/us/products/"

	return []Fund{
		{
			"russell1000", "Russell 1000", "IWB", base + "239707/ishares-russell-1000-etf/latest-holdings.csv",
			"iShares Russell 1000 ETF", 900, 1150,
		},
		{
			"russell2500", "Russell 2500", "SMMD", base + "288024/ishares-russell-2500-etf/latest-holdings.csv",
			"iShares Russell 2500 ETF", 2250, 2750,
		},
	}
}

func Lookup(index string) (Fund, error) {
	for _, fund := range Funds() {
		if fund.Index == index {
			return fund, nil
		}
	}

	return Fund{}, fmt.Errorf("unknown Russell index %q", index)
}

func (fund Fund) Fetch(ctx context.Context, client *http.Client, userAgent string) (string, []Holding, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fund.URL, nil)
	if err != nil {
		return "", nil, err
	}

	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("fetch %s: HTTP %s", fund.URL, resp.Status)
	}

	const limit = 8 << 20

	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", nil, err
	}

	if len(data) > limit {
		return "", nil, errors.New("iShares download exceeds 8 MiB")
	}

	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "html") {
		return "", nil, errors.New("iShares returned HTML")
	}

	return fund.parse(data)
}

type table struct {
	date   string
	header []string
	rows   [][]string
}

func (fund Fund) parse(data []byte) (string, []Holding, error) {
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(data) == 0 || data[0] == '<' || !utf8.Valid(data) {
		return "", nil, errors.New("expected a UTF-8 iShares CSV")
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		return "", nil, fmt.Errorf("read iShares CSV: %w", err)
	}

	for _, row := range records {
		for i, value := range row {
			row[i] = strings.TrimSpace(value)
		}
	}

	section, err := fund.selectTable(records)
	if err != nil {
		return "", nil, err
	}

	holdings, err := section.equities(fund.Symbol)
	if err != nil {
		return "", nil, err
	}

	if len(holdings) < fund.minRows || len(holdings) > fund.maxRows {
		return "", nil, fmt.Errorf("unexpected equity count %d for %s (expected %d–%d)", len(holdings), fund.Symbol, fund.minRows, fund.maxRows)
	}

	return section.date, holdings, nil
}

// SMMD repeats the preamble for its look-through table. Keep the two
// portfolios separate even when their direct equity positions overlap.
func (fund Fund) selectTable(records [][]string) (table, error) {
	var (
		selected table
		date     string
	)

	for len(records) > 0 {
		if records[0][0] != fund.Title {
			return table{}, fmt.Errorf("expected fund %q, got %q", fund.Title, records[0][0])
		}

		end := 1
		for end < len(records) && !strings.HasPrefix(records[end][0], "iShares Russell ") {
			end++
		}

		part, err := readTable(records[1:end])
		if err != nil {
			return table{}, err
		}

		records = records[end:]

		if date != "" && date != part.date {
			return table{}, errors.New("inconsistent iShares holdings dates")
		}

		date = part.date

		if fund.Symbol == "SMMD" && !slices.Contains(part.header, "Shares") {
			if !slices.Contains(part.header, "Quantity") {
				return table{}, errors.New("unrecognized SMMD holdings table")
			}

			continue
		}

		if selected.header != nil {
			return table{}, errors.New("multiple matching iShares holdings tables")
		}

		selected = part
	}

	if selected.header == nil {
		return table{}, errors.New("missing requested iShares holdings table")
	}

	return selected, nil
}

func readTable(records [][]string) (table, error) {
	var part table

	for i, row := range records {
		switch row[0] {
		case "Fund Holdings as of":
			if len(row) < 2 || part.date != "" {
				return table{}, errors.New("missing or repeated holdings date")
			}

			date, err := time.Parse("Jan 2, 2006", row[1])
			if err != nil {
				return table{}, fmt.Errorf("invalid holdings date: %w", err)
			}

			part.date = date.Format(time.DateOnly)
		case "Ticker":
			if part.date == "" {
				return table{}, errors.New("missing holdings date")
			}

			part.header = row
			part.rows = records[i+1:]

			return part, nil
		}
	}

	return table{}, errors.New("missing iShares holdings header")
}
