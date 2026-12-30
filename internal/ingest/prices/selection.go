package prices

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/ingest/membership"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/platform/xerr"

	pricestore "wingmans/chopstick/internal/ingest/prices/internal/store"
)

// SetManifestPath resolves a published constituent set shared with EDGAR.
func SetManifestPath(root appdata.Dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !filepath.IsLocal(name) || filepath.Base(name) != name || filepath.Ext(name) != "" {
		return "", xerr.New(xerr.InvalidInput, "INVALID_PRICE_SET", "--set requires a constituent set name such as sp500")
	}

	path := root.Path("sets", name+".json")
	if _, err := os.Stat(path); err != nil {
		return "", &xerr.PreflightError{Title: "Price set is unavailable", Problems: []string{err.Error()}}
	}

	return path, nil
}

func loadSecurities(cfg Config, out, diagnostics io.Writer) ([]pricestore.Security, []string, error) {
	var all []member

	source := cfg.ManifestPath

	tickers := slices.Clone(cfg.Tickers)
	if len(cfg.Sets) == 0 {
		manifest, err := readManifest(cfg.DataDir, source)
		if err != nil {
			return nil, nil, err
		}

		all = manifest.Members
	} else {
		names := make([]string, 0, len(cfg.Sets))
		for _, value := range cfg.Sets {
			name := strings.TrimSpace(value)
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}

		var err error

		all, err = combineSets(cfg, names, out, diagnostics)
		if err != nil {
			return nil, nil, err
		}

		source = strings.Join(names, ", ")

		for i, ticker := range tickers {
			tickers[i] = constituents.NormalizeTicker(ticker)
		}
	}

	selected, err := selectMembers(all, tickers)
	if err != nil {
		return nil, nil, err
	}

	var skipped []string

	if cfg.Command == "sync" {
		selected = slices.DeleteFunc(selected, func(m member) bool {
			if m.Name != "" {
				return false
			}

			skipped = append(skipped, m.Ticker)

			return true
		})

		if len(skipped) > 0 {
			fmt.Fprintf(diagnostics, "Warning: skipped %d due to CIK conflicts across sets: %s\n", len(skipped), strings.Join(skipped, ", "))
		}
	}

	fmt.Fprintf(out, "Yahoo prices %s selected %d symbols from %s\n", cfg.Command, len(selected), source)

	return marketSecurities(selected), skipped, nil
}

// Preserve set and member order. The first set supplies the display name
// when later sets identify the same security.
func combineSets(cfg Config, names []string, out, diagnostics io.Writer) ([]member, error) {
	type origin struct {
		set, cik string
		index    int
	}

	seen := make(map[string]origin)

	var (
		combined            []member
		overlap, benchmarks int
	)

	for _, name := range names {
		members, err := setMembers(cfg.DataDir, name, out)
		if err != nil {
			return nil, err
		}

		for _, item := range members {
			item.Ticker = constituents.NormalizeTicker(item.Ticker)
			if first, ok := seen[item.Ticker]; ok {
				if first.cik != item.CIK {
					conflict := fmt.Errorf("conflicting CIKs for %s in %s (%q) and %s (%q)",
						item.Ticker, first.set, first.cik, name, item.CIK)
					if (cfg.Command != "status" && cfg.Command != "sync") || first.cik == "" || item.CIK == "" {
						return nil, conflict
					}

					// Keep the ticker selectable for status and explicit sync filters.
					combined[first.index] = member{Ticker: item.Ticker}

					if cfg.Command == "sync" {
						continue
					}

					fmt.Fprintf(diagnostics, "Warning: %v. Checking Yahoo coverage by symbol only.\n", conflict)
				}

				if item.CIK != "" {
					overlap++
				}

				continue
			}

			seen[item.Ticker] = origin{set: name, cik: item.CIK, index: len(combined)}
			if item.CIK == "" {
				benchmarks++
			}

			combined = append(combined, item)
		}
	}

	fmt.Fprintf(out, "Price sets: unique stocks=%d, overlapping entries=%d, benchmarks=%d\n", len(combined)-benchmarks, overlap, benchmarks)

	return combined, nil
}

func setMembers(root appdata.Dir, name string, out io.Writer) ([]member, error) {
	for _, fund := range membership.RussellFunds() {
		if name != fund.Index {
			continue
		}

		set, total, err := membership.RussellMembers(root, name)
		if err == nil {
			set.Members = slices.DeleteFunc(set.Members, func(m member) bool {
				return !tickerPattern.MatchString(m.Ticker) || !cikPattern.MatchString(m.CIK) ||
					m.CIK == "0000000000" || strings.TrimSpace(m.Name) == ""
			})
			err = validateManifest(&set)
		}

		if err != nil {
			return nil, fmt.Errorf("%s holdings: %w. Check the snapshot and run chop constituents sync --index %s", name, err, name)
		}

		fmt.Fprintf(out, "%s (%s) as of %s: %d eligible, %d excluded\n",
			name, fund.Symbol, set.AsOf, len(set.Members), total-len(set.Members))

		return append(set.Members, member{Ticker: set.Benchmark, Name: fund.Title}), nil
	}

	path, err := SetManifestPath(root, name)
	if err != nil {
		return nil, err
	}

	manifest, err := readManifest(root, path)

	return manifest.Members, err
}
