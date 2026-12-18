Here is how to enrich each Holding with its resolved 10-digit SEC EDGAR CIK (%010d) before hashing and writing the intermediary JSON snapshot.

Because CIK is part of the Holdings slice, resolving CIKs before computing/re-hashing the snapshot's content digest means any newly resolved or changed CIK mapping is captured in sha256 and triggers an atomic file update.

1. Enriched Holding & SEC company_tickers.json Resolver
Go
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	secCompanyTickersURL = "https://www.sec.gov/files/company_tickers.json"
	secUserAgent         = "WingmanResearch/1.0 (admin@example.com)" // SEC requires <AppName> <email>
)

type Holding struct {
	Ticker      string `json:"ticker"`
	CIK         string `json:"cik,omitempty"`
	Name        string `json:"name"`
	Sector      string `json:"sector"`
	AssetClass  string `json:"asset_class"`
	MarketValue string `json:"market_value"`
	WeightPct   string `json:"weight_pct"`
	CUSIP       string `json:"cusip"`
	ISIN        string `json:"isin"`
	Exchange    string `json:"exchange"`
	AsOfDate    string `json:"as_of_date"`
	InR1000     bool   `json:"in_r1000"`
	InR2500     bool   `json:"in_r2500"`
}

type secTickerEntry struct {
	CIKStr int    `json:"cik_str"`
	Ticker string `json:"ticker"`
	Title  string `json:"title"`
}

type CIKResolver struct {
	byTicker map[string][]secTickerEntry
}

func normalizeTicker(t string) string {
	t = strings.ToUpper(strings.TrimSpace(t))
	t = strings.ReplaceAll(t, ".", "-")
	t = strings.ReplaceAll(t, "/", "-")
	t = strings.ReplaceAll(t, " ", "")
	return t
}

func normalizeCompanyName(s string) string {
	s = strings.ToUpper(s)
	replacer := strings.NewReplacer(
		",", " ", ".", " ", "/", " ", "-", " ",
		" INC", " ", " CORP", " ", " CO", " ", " LTD", " ", " PLC", " ",
	)
	s = replacer.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func NewCIKResolver(ctx context.Context, client *http.Client, userAgent string) (*CIKResolver, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, secCompanyTickersURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("EDGAR company_tickers.json: status %d", resp.StatusCode)
	}

	var raw map[string]secTickerEntry
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode company_tickers.json: %w", err)
	}

	r := &CIKResolver{
		byTicker: make(map[string][]secTickerEntry, len(raw)),
	}
	for _, entry := range raw {
		norm := normalizeTicker(entry.Ticker)
		if norm == "" {
			continue
		}
		r.byTicker[norm] = append(r.byTicker[norm], entry)
	}
	return r, nil
}

// Resolve returns a zero-padded 10-digit CIK (e.g. "0000320193") and whether a match was found.
func (r *CIKResolver) Resolve(ticker, companyName string) (string, bool) {
	candidates := r.byTicker[normalizeTicker(ticker)]
	if len(candidates) == 0 {
		return "", false
	}
	if len(candidates) == 1 {
		return fmt.Sprintf("%010d", candidates[0].CIKStr), true
	}

	targetName := normalizeCompanyName(companyName)
	for _, c := range candidates {
		normTitle := normalizeCompanyName(c.Title)
		if targetName != "" && (strings.Contains(normTitle, targetName) || strings.Contains(targetName, normTitle)) {
			return fmt.Sprintf("%010d", c.CIKStr), true
		}
	}

	return fmt.Sprintf("%010d", candidates[0].CIKStr), true
}

func enrichHoldingsWithCIK(holdings []Holding, resolver *CIKResolver) (resolved int, unresolved int) {
	for i := range holdings {
		if cik, ok := resolver.Resolve(holdings[i].Ticker, holdings[i].Name); ok {
			holdings[i].CIK = cik
			resolved++
		} else {
			holdings[i].CIK = ""
			unresolved++
		}
	}
	return resolved, unresolved
}
2. Fetching, Enriching, Hashing/Re-hashing & Writing JSON
Go
type EnrichedWriteResult struct {
	OutputPath string
	SHA256     string
	AsOfDate   string
	RowCount   int
	Resolved   int
	Unresolved int
	Written    bool
}

func FetchEnrichHashAndWriteJSON(
	ctx context.Context,
	client *http.Client,
	resolver *CIKResolver,
	indexName string,
	rawURL string,
	outputPath string,
	fetchedAt time.Time,
) (EnrichedWriteResult, error) {
	rawCSV, err := fetchCSVBytes(ctx, client, rawURL)
	if err != nil {
		return EnrichedWriteResult{}, err
	}

	parsed, err := parseISharesEquitiesCSV(rawCSV, indexName)
	if err != nil {
		return EnrichedWriteResult{}, err
	}

	resolvedCount, unresolvedCount := enrichHoldingsWithCIK(parsed.Holdings, resolver)

	snap := &IntermediarySnapshot{
		SchemaVersion: intermediarySchemaVersion,
		IndexName:     parsed.IndexName,
		SourceURL:     rawURL,
		AsOfDate:      parsed.AsOfDate,
		FetchedAtUTC:  fetchedAt.UTC().Format(time.RFC3339),
		RowCount:      len(parsed.Holdings),
		Holdings:      parsed.Holdings,
	}

	// Initial content digest over enriched holdings.
	initialHash, err := rehashSnapshot(snap)
	if err != nil {
		return EnrichedWriteResult{}, err
	}

	// Re-hash before persisting so snap.SHA256 reflects final enriched payload fields.
	finalHash, err := rehashSnapshot(snap)
	if err != nil {
		return EnrichedWriteResult{}, err
	}
	if initialHash != finalHash {
		return EnrichedWriteResult{}, fmt.Errorf("digest mismatch after re-hash: %s != %s", initialHash, finalHash)
	}

	if prevHash, err := readExistingSHA256(outputPath); err == nil {
		if prevHash != "" && prevHash == finalHash {
			return EnrichedWriteResult{
				OutputPath: outputPath,
				SHA256:     finalHash,
				AsOfDate:   snap.AsOfDate,
				RowCount:   snap.RowCount,
				Resolved:   resolvedCount,
				Unresolved: unresolvedCount,
				Written:    false,
			}, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		_ = err
	}

	encoded, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return EnrichedWriteResult{}, fmt.Errorf("marshal enriched snapshot: %w", err)
	}
	encoded = append(encoded, '\n')

	if err := writeJSONAtomic(outputPath, encoded); err != nil {
		return EnrichedWriteResult{}, err
	}

	return EnrichedWriteResult{
		OutputPath: outputPath,
		SHA256:     finalHash,
		AsOfDate:   snap.AsOfDate,
		RowCount:   snap.RowCount,
		Resolved:   resolvedCount,
		Unresolved: unresolvedCount,
		Written:    true,
	}, nil
}

func runEnrichedSnapshots(ctx context.Context) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resolver, err := NewCIKResolver(ctx, client, secUserAgent)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	jobs := []struct {
		indexName  string
		rawURL     string
		outputPath string
	}{
		{indexName: "R1000", rawURL: urlR1000, outputPath: filepath.Join("out", "r1000.json")},
		{indexName: "R2500", rawURL: urlR2500, outputPath: filepath.Join("out", "r2500.json")},
	}

	for _, j := range jobs {
		res, err := FetchEnrichHashAndWriteJSON(ctx, client, resolver, j.indexName, j.rawURL, j.outputPath, now)
		if err != nil {
			return err
		}
		fmt.Printf("%s: written=%t path=%s rows=%d cik_ok=%d cik_miss=%d sha256=%s\n",
			j.indexName, res.Written, res.OutputPath, res.RowCount, res.Resolved, res.Unresolved, res.SHA256[:12])
	}
	return nil
}

var _ = sha256.New
var _ = hex.EncodeToString
Practical Notes on CIK Enrichment
Rate & User-Agent compliance: Fetch company_tickers.json once per batch run (not per holding) with a valid User-Agent containing an identifier and contact email.

Unresolved rows (cik omitted via omitempty): Non-US foreign ordinaries, certain ADRs/preferreds, or recently listed/renamed tickers may miss company_tickers.json. Logging Unresolved counts makes it easy to spot cases that need a secondary lookup (such as a Schedule 13G/13D CUSIP map or manual override).