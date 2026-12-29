package ishares

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"wingmans/chopstick/internal/constituents"
)

type Holding struct {
	Ticker       string `json:"ticker"`
	SourceTicker string `json:"source_ticker"`
	CIK          string `json:"cik,omitempty"`
	Name         string `json:"name"`
	Sector       string `json:"sector"`
	AssetClass   string `json:"asset_class"`
	MarketValue  string `json:"market_value"`
	WeightPct    string `json:"weight_pct,omitempty"`
	CUSIP        string `json:"cusip,omitempty"`
	ISIN         string `json:"isin,omitempty"`
	Exchange     string `json:"exchange"`
}

// Unlisted identifies positions with no symbol or an explicit no-market marker.
func (h *Holding) Unlisted() bool {
	return h.Ticker == "-" || h.Exchange == "NO MARKET (E.G. UNLISTED)"
}

func (part table) equities(symbol string) ([]Holding, error) {
	weight := "Market Weight"
	if symbol == "SMMD" {
		weight = "Weight (%)"

		if slices.Contains(part.header, "Quantity") {
			return nil, errors.New("ambiguous SMMD holdings header")
		}
	}

	columns := make(map[string]int)
	for i, label := range part.header {
		if _, exists := columns[label]; exists {
			return nil, fmt.Errorf("duplicate column %q", label)
		}

		columns[label] = i
	}

	for _, label := range []string{"Ticker", "Name", "Sector", "Asset Class", "Market Value", weight, "Exchange"} {
		if _, ok := columns[label]; !ok {
			return nil, fmt.Errorf("missing column %q", label)
		}
	}

	return part.readRows(columns, weight, symbol)
}

func (part table) readRows(columns map[string]int, weight, symbol string) ([]Holding, error) {
	seen := make(map[string]*Holding)
	holdings := make([]Holding, 0, len(part.rows))

	for i, row := range part.rows {
		if slices.Equal(row, part.header) || (len(row) == 1 && row[0] == "") {
			continue
		}

		if len(row) == 1 && strings.HasPrefix(row[0], "The content contained herein") {
			// The fund's legal disclosure is a single quoted, multi-line field.
			continue
		}

		if len(row) != len(part.header) {
			return nil, fmt.Errorf("holdings row %d has %d fields, expected %d", i+1, len(row), len(part.header))
		}

		class := row[columns["Asset Class"]]
		if class == "" {
			return nil, fmt.Errorf("missing asset class on row %d", i+1)
		}

		if class != "Equity" {
			continue
		}

		h, err := parseHolding(row, columns, weight)
		if err != nil {
			return nil, fmt.Errorf("holdings row %d: %w", i+1, err)
		}

		if symbol == "SMMD" && h.Ticker == "IWM" {
			return nil, errors.New("SMMD expanded holdings still include IWM")
		}

		if err := h.checkDuplicate(seen, symbol); err != nil {
			return nil, err
		}

		holdings = append(holdings, h)
	}

	return holdings, nil
}

// IWB can report two names for a listing, with a weight on just one row.
func (h *Holding) sharesListing(first *Holding) bool {
	return first != nil && !h.Unlisted() && h.Exchange != "" && h.Exchange != "-" &&
		first.SourceTicker == h.SourceTicker && first.Exchange == h.Exchange &&
		first.Name != h.Name && (first.WeightPct == "") != (h.WeightPct == "") &&
		first.ISIN == "" && h.ISIN == "" && first.CUSIP == "" && h.CUSIP == ""
}

func (h *Holding) checkDuplicate(seen map[string]*Holding, symbol string) error {
	// An unlisted position and its contingent value right can share a ticker.
	identity := "ticker:" + h.Ticker
	if h.Unlisted() {
		identity = "unlisted:" + h.Ticker + ":" + h.Name + ":" + h.ISIN + ":" + h.CUSIP
	}

	keys := []string{identity}
	if h.ISIN != "" {
		keys = append(keys, "isin:"+h.ISIN)
	}

	if h.CUSIP != "" {
		keys = append(keys, "cusip:"+h.CUSIP)
	}

	for _, key := range keys {
		if first, exists := seen[key]; exists {
			if symbol == "IWB" && key == identity && h.sharesListing(first) {
				seen[key] = nil // Both positions accounted for.

				continue
			}

			return fmt.Errorf("duplicate equity %q", key)
		}

		seen[key] = h
	}

	return nil
}

func parseHolding(row []string, columns map[string]int, weight string) (Holding, error) {
	get := func(key string) string {
		if i, ok := columns[key]; ok {
			return row[i]
		}

		return ""
	}
	source := get("Ticker")
	ticker := strings.ReplaceAll(strings.Join(strings.Fields(source), "-"), "/", "-")

	h := Holding{
		Ticker: constituents.NormalizeTicker(ticker), SourceTicker: source, Name: get("Name"),
		Sector: get("Sector"), AssetClass: get("Asset Class"), Exchange: get("Exchange"),
		ISIN: get("ISIN"), CUSIP: get("CUSIP"),
	}
	if h.ISIN == "-" {
		h.ISIN = ""
	}

	if h.CUSIP == "-" {
		h.CUSIP = ""
	}

	if h.Ticker == "" || h.Name == "" {
		return Holding{}, errors.New("equity requires ticker and name")
	}

	value, err := decimal(get("Market Value"))
	if err != nil {
		return Holding{}, fmt.Errorf("market value: %w", err)
	}

	h.MarketValue = value

	// A dash is an undisclosed weight, distinct from a reported 0.00.
	if raw := get(weight); raw != "-" {
		h.WeightPct, err = decimal(raw)
		if err != nil {
			return Holding{}, fmt.Errorf("weight: %w", err)
		}
	}

	return h, nil
}

var number = regexp.MustCompile(`^[+-]?([0-9]+|[0-9]{1,3}(,[0-9]{3})+)(\.[0-9]+)?$`)

// Preserve every significant digit without a binary floating-point round trip.
func decimal(value string) (string, error) {
	if !number.MatchString(value) {
		return "", fmt.Errorf("invalid decimal %q", value)
	}

	whole, fraction, _ := strings.Cut(strings.ReplaceAll(value, ",", ""), ".")

	whole = strings.TrimLeft(whole, "+-0")
	if whole == "" {
		whole = "0"
	}

	if fraction = strings.TrimRight(fraction, "0"); fraction != "" {
		whole += "." + fraction
	}

	if value[0] == '-' && whole != "0" {
		whole = "-" + whole
	}

	return whole, nil
}
