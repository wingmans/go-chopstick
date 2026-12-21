package register

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// OpenFIGI pairs results with requests by array position, including misses.
type figiRequest struct {
	IDType, IDValue, ExchCode, MarketSecDes string
}

type figiSecurity struct {
	ShareClassFIGI, CompositeFIGI, Ticker, Name, SecurityType, MarketSector, ExchCode string
}

type figiResult struct {
	Data           []figiSecurity
	Error, Warning string
}

type figiLookup struct {
	Data   []figiSecurity
	Source string
}

type mappingCache struct {
	Date, SECDate        string
	Identifiers, Tickers map[string]figiLookup
	Listings             map[string][]secListing
}

type secListing struct {
	CIK, Name, Exchange string
}

func readMappingCache(ctx context.Context, root string) (mappingCache, error) {
	c := mappingCache{
		Identifiers: make(map[string]figiLookup), Tickers: make(map[string]figiLookup),
		Listings: make(map[string][]secListing),
	}

	dir := filepath.Join(root, "openfigi")

	entries, err := os.ReadDir(dir)
	if err != nil {
		return c, err
	}

	for _, entry := range entries {
		if entry.IsDir() && validDate(entry.Name()) {
			c.Date = entry.Name()
		}
	}

	if c.Date == "" {
		return c, errors.New("no dated OpenFIGI cache")
	}

	for _, kind := range []string{"ID_CUSIP", "ID_CINS", "TICKER"} {
		if err := c.readBatches(filepath.Join(dir, c.Date, kind), kind); err != nil {
			return c, err
		}
	}

	if len(c.Identifiers) == 0 || len(c.Tickers) == 0 {
		return c, errors.New("expected cached OpenFIGI identifier and ticker lookups")
	}

	sec := filepath.Join(root, "register", "sec")

	entries, err = os.ReadDir(sec)
	if err != nil {
		return c, err
	}

	for _, entry := range entries {
		date, ok := strings.CutPrefix(entry.Name(), submissionsSource+"-")

		date, zipped := strings.CutSuffix(date, ".zip")
		if ok && zipped && validDate(date) && date <= c.Date {
			c.SECDate = date
		}
	}

	if c.SECDate == "" {
		return c, fmt.Errorf("no cached SEC submissions ZIP on or before %s", c.Date)
	}

	path := filepath.Join(sec, submissionsSource+"-"+c.SECDate+".zip")
	_, _, err = walkSubmissions(ctx, path, func(cik string, filer submissionFiler) error {
		for i, ticker := range filer.Tickers {
			listing := secListing{CIK: cik, Name: filer.Name}
			if len(filer.Tickers) == len(filer.Exchanges) {
				listing.Exchange = filer.Exchanges[i]
			}

			c.Listings[ticker] = append(c.Listings[ticker], listing)
		}

		return nil
	})

	return c, err
}

func (c mappingCache) readBatches(dir, kind string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	for _, entry := range entries {
		base, ok := strings.CutSuffix(entry.Name(), ".request.json")
		if !ok {
			continue
		}

		path := filepath.Join(dir, base)

		var (
			requests []figiRequest
			results  []figiResult
		)

		if err := readMappingJSON(path+".request.json", &requests); err != nil {
			return err
		}

		if err := readMappingJSON(path+".json", &results); err != nil {
			return err
		}

		if len(requests) == 0 || len(requests) != len(results) {
			return fmt.Errorf("unpaired OpenFIGI rows in %s", path)
		}

		for i, request := range requests {
			source := fmt.Sprintf("openfigi/%s/%s/%s.json#%d", c.Date, kind, base, i+1)
			if request.IDType != kind || request.IDValue == "" || request.ExchCode != "US" || request.MarketSecDes != "Equity" {
				return fmt.Errorf("unexpected request in %s", source)
			}

			result := results[i]
			if result.Error != "" || len(result.Data) == 0 && result.Warning != "No identifier found." {
				return fmt.Errorf("invalid OpenFIGI result in %s: %s %s", source, result.Error, result.Warning)
			}

			target := c.Identifiers
			if kind == "TICKER" {
				target = c.Tickers
			}
			// Keep both CUSIP and CINS hits so a disagreement cannot be hidden.
			lookup := target[request.IDValue]
			previous := len(lookup.Data)

			for _, item := range result.Data {
				if item.MarketSector != "Equity" || item.ExchCode != "US" || item.Name == "" || item.Ticker == "" || item.SecurityType == "" {
					return fmt.Errorf("unexpected security in %s", source)
				}

				if !slices.Contains(lookup.Data, item) {
					lookup.Data = append(lookup.Data, item)
				}
			}

			if len(lookup.Data) > previous {
				if previous > 0 {
					source = lookup.Source + " + " + source
				}

				lookup.Source = source
			}

			target[request.IDValue] = lookup
		}
	}

	return nil
}

func readMappingJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	return nil
}
