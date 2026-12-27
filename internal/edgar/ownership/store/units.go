package store

import (
	"context"
	"math"
	"slices"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

const dollarFilingDate = "2023-01-03"

// Only ordinary share rows establish implied prices. Sum distinct lines
// before dividing so each manager contributes once per security.
type sharePrices map[string]struct{ shares, value float64 }

func (p sharePrices) add(row dbgen.ListInvestorRowsRow, amount, value int64) {
	if row.AmountType != "SH" || row.PutCall != "" || len(row.CUSIP) != 9 || row.CUSIP == "000000000" || amount == 0 {
		return
	}

	entry := p[row.CUSIP]
	entry.shares += float64(amount)
	entry.value += float64(value)
	p[row.CUSIP] = entry
}

// Reuse peer filings only within this report's read transaction. Never feed
// an estimated value back into a comparison.
type unitPeers struct {
	quotes map[dbgen.ListUnitPeersParams][]dbgen.ListUnitPeersRow
	valid  map[string]bool
}

// Avoid checking whole peer filings when the indexed share rows already
// rule out a 1,000-fold gap. Any qualifying peer median needs three
// observations within 10% of a ratio between 900 and 1,100.
func (p *unitPeers) candidates(ctx context.Context, q *dbgen.Queries, period, subject string, prices sharePrices) (int, error) {
	candidates := 0

	for cusip, h := range prices {
		if h.value == 0 {
			continue
		}

		key := dbgen.ListUnitPeersParams{Period: period, CUSIP: cusip}

		rows, found := p.quotes[key]
		if !found {
			var err error

			rows, err = q.ListUnitPeers(ctx, key)
			if err != nil {
				return 0, err
			}

			for i := range rows {
				if rows[i].FilingDate < dollarFilingDate {
					rows[i].Price *= 1000
				}
			}

			p.quotes[key] = rows
		}

		possible := 0

		for _, row := range rows {
			ratio := row.Price * h.shares / h.value
			if row.ManagerPartyID != subject && ratio >= 810 && ratio <= 1210 {
				possible++
			}
		}

		if possible >= 3 {
			candidates++
		}
	}

	return candidates, nil
}

func (p *unitPeers) price(ctx context.Context, q *dbgen.Queries, period, cusip, subject string) (float64, error) {
	rows := p.quotes[dbgen.ListUnitPeersParams{Period: period, CUSIP: cusip}]

	var prices []float64

	for _, row := range rows {
		if row.ManagerPartyID == subject {
			continue
		}

		valid, checked := p.valid[row.Accession]
		if !checked {
			match, err := q.UnitPeerReconciles(ctx, row.Accession)
			if err != nil {
				return 0, err
			}

			valid = match == 1
			p.valid[row.Accession] = valid
		}

		if valid {
			prices = append(prices, row.Price)
		}
	}

	if len(prices) < 3 {
		return 0, nil
	}

	slices.Sort(prices)
	middle := (prices[(len(prices)-1)/2] + prices[len(prices)/2]) / 2

	// A split peer group is not a reference price.
	agree := 0

	for _, price := range prices {
		if math.Abs(price/middle-1) <= 0.1 {
			agree++
		}
	}

	if agree < 3 || agree*3 < len(prices)*2 {
		return 0, nil
	}

	return middle, nil
}

// A small summary difference alone cannot establish rounding or a unit
// error. Require a consistent scale across distinct same-quarter CUSIPs.
func (p *unitPeers) check(ctx context.Context, q *dbgen.Queries, quarter *InvestorQuarter, prices sharePrices) error {
	if len(prices) < 5 || len(quarter.Filings) == 0 {
		return nil
	}

	if p.quotes == nil {
		p.quotes = make(map[dbgen.ListUnitPeersParams][]dbgen.ListUnitPeersRow)
		p.valid = make(map[string]bool)
	}

	subject := "cik:" + quarter.Filings[0].CIK

	candidates, err := p.candidates(ctx, q, quarter.Date, subject, prices)
	if err != nil || candidates < 5 {
		return err
	}

	var compared, scaled int

	for cusip, h := range prices {
		if h.value == 0 {
			continue
		}

		price, err := p.price(ctx, q, quarter.Date, cusip, subject)
		if err != nil {
			return err
		}

		if price == 0 {
			continue
		}

		compared++

		ratio := price * h.shares / h.value
		if ratio >= 900 && ratio <= 1100 {
			scaled++
		}
	}

	if scaled < 5 || scaled*5 < compared*4 {
		return nil
	}

	quarter.ScaleSuspect = true
	quarter.ScaleMatches = scaled
	quarter.ScaleComparisons = compared
	// Do not multiply a mixture of filings or extrapolate through a
	// conflicting comparison. A later restatement is checked afresh.
	if scaled == compared && len(quarter.Filings) == 1 && quarter.Filings[0].FilingDate >= dollarFilingDate &&
		quarter.QuantitiesComplete && !quarter.ValueMismatch && quarter.TotalUSD <= math.MaxInt64/1000 {
		quarter.EstimatedUSD = true
		quarter.TotalUSD *= 1000
	}

	return nil
}
