package membership

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/membership/internal/ishares"
	"wingmans/chopstick/internal/platform/appdata"
)

// RussellFunds lists the iShares holdings sources available for sync.
func RussellFunds() []ishares.Fund {
	return ishares.Funds()
}

// SyncRussell archives enriched ETF holdings separately from Register membership.
func SyncRussell(ctx context.Context, client *http.Client, dir appdata.Dir, indexes []string, tickerURL, userAgent string, out io.Writer) error {
	funds, err := russellSelection(indexes)
	if err != nil {
		return err
	}

	issuers, err := russellIssuers(ctx, client, tickerURL, userAgent)
	if err != nil {
		for _, fund := range funds {
			fmt.Fprintf(out, "index=%s fund=%s outcome=failed error=%q\n", fund.Index, fund.Symbol, err)
		}

		return err
	}

	var failures []error

	for _, fund := range funds {
		snapshot, err := fetchRussell(ctx, client, fund, userAgent, issuers)

		var (
			path    string
			written bool
		)
		if err == nil {
			path, written, err = snapshot.publish(dir)
		}

		outcome := "unchanged"

		switch {
		case err != nil:
			outcome = "failed"

			failures = append(failures, fmt.Errorf("%s: %w", fund.Index, err))
		case written:
			outcome = "written"
		}

		fmt.Fprintf(out, "index=%s fund=%s outcome=%s observed_as_of=%s equities=%d "+
			"resolved=%d unresolved=%d unmatched=%d ambiguous=%d sha256=%.12s path=%q\n",
			fund.Index, fund.Symbol, outcome, snapshot.AsOf, snapshot.RowCount,
			snapshot.Resolved, snapshot.Unresolved, snapshot.Unmatched, snapshot.Ambiguous, snapshot.SHA256, path)
	}

	return errors.Join(failures...)
}

// An absent key is unmatched. An empty value means multiple distinct CIKs.
func russellIssuers(ctx context.Context, client *http.Client, tickerURL, userAgent string) (map[string]string, error) {
	companies, err := sec.FetchCompaniesByCIK(ctx, client, tickerURL, userAgent)
	if err != nil {
		return nil, err
	}

	issuers := make(map[string]string, len(companies))
	for cik, list := range companies {
		for _, company := range list {
			ticker := constituents.NormalizeTicker(company.Ticker)
			if ticker == "" || ticker == "-" {
				continue
			}

			if previous, found := issuers[ticker]; found && previous != cik {
				issuers[ticker] = ""
			} else {
				issuers[ticker] = cik
			}
		}
	}

	if len(issuers) == 0 {
		return nil, errors.New("empty SEC ticker directory")
	}

	return issuers, nil
}

// Only the versioned content participates in the digest.
type russellContent struct {
	FormatVersion int               `json:"format_version"`
	Index         string            `json:"index"`
	Fund          string            `json:"fund"`
	Holdings      []ishares.Holding `json:"holdings"`
}

type russellSnapshot struct {
	russellContent

	SourceURL  string    `json:"source_url"`
	AsOf       string    `json:"as_of"`
	FetchedAt  time.Time `json:"fetched_at"`
	RowCount   int       `json:"row_count"`
	Resolved   int       `json:"resolved"`
	Unresolved int       `json:"unresolved"`
	Unmatched  int       `json:"unmatched"`
	Ambiguous  int       `json:"ambiguous"`
	SHA256     string    `json:"sha256"`
}

func fetchRussell(ctx context.Context, client *http.Client, fund ishares.Fund, userAgent string, issuers map[string]string) (russellSnapshot, error) {
	asOf, rows, err := fund.Fetch(ctx, client, userAgent)
	if err != nil {
		return russellSnapshot{}, err
	}

	s := russellSnapshot{
		FormatVersion: 1, Index: fund.Index, Fund: fund.Symbol, Holdings: rows,
		AsOf: asOf, SourceURL: fund.URL, FetchedAt: time.Now().UTC(), RowCount: len(rows),
	}
	for i, row := range rows {
		cik, ok := issuers[row.Ticker]
		switch {
		case !ok:
			s.Unmatched++
		case cik == "":
			s.Ambiguous++
		default:
			rows[i].CIK = cik
			s.Resolved++
		}
	}

	s.Unresolved = s.Unmatched + s.Ambiguous

	slices.SortFunc(rows, func(a, b ishares.Holding) int {
		// Unlisted positions can share a ticker with other holdings.
		return cmp.Or(strings.Compare(a.Ticker, b.Ticker), strings.Compare(a.ISIN, b.ISIN),
			strings.Compare(a.CUSIP, b.CUSIP), strings.Compare(a.Name, b.Name),
			strings.Compare(a.Exchange, b.Exchange))
	})

	s.SHA256, err = s.digest()

	return s, err
}

func (content russellContent) digest() (string, error) {
	encoded, err := json.Marshal(content)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}

func russellSelection(indexes []string) ([]ishares.Fund, error) {
	funds := make([]ishares.Fund, 0, len(indexes))
	for i, index := range indexes {
		fund, err := ishares.Lookup(index)
		if err != nil {
			return nil, err
		}

		if slices.Contains(indexes[:i], index) {
			return nil, fmt.Errorf("repeated index %q", index)
		}

		funds = append(funds, fund)
	}

	return funds, nil
}
