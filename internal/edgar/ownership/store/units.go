package store

import (
	"context"
	"database/sql"
	"math"
	"slices"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

const dollarFilingDate = "2023-01-03"

// Only conventional filed prices can vote. The candidate limit comes
// before excluding the subject and rejecting unreconciled submissions.
func peerMedian(rows []dbgen.ListUnitPeersRow, subject string) float64 {
	var buffer [16]float64

	prices := buffer[:0]

	for _, r := range rows {
		if r.ManagerPartyID != subject && r.ValueMismatch == 0 && r.QuantitiesComplete == 1 {
			prices = append(prices, r.UnitPrice)
		}
	}

	if len(prices) < 3 {
		return 0
	}

	slices.Sort(prices)
	median := (prices[(len(prices)-1)/2] + prices[len(prices)/2]) / 2
	agree := 0

	for _, price := range prices {
		if math.Abs(price/median-1) <= 0.1 {
			agree++
		}
	}

	if agree < 3 || agree*3 < len(prices)*2 {
		return 0
	}

	return median
}

func comparison(price, median float64) string {
	if median == 0 || price == 0 {
		return ""
	}

	switch {
	case median/price >= 900 && median/price <= 1100:
		return "low"
	case price/median >= 900 && price/median <= 1100:
		return "high"
	default:
		return "other"
	}
}

// A removed security or a lost baseline can change the reference just
// as an addition can. Update only the affected comparisons, then decide
// each dirty portfolio once using all its current comparison results.
func refreshComparisons(ctx context.Context, q *dbgen.Queries, k portfolioKey, prices map[string]*sharePrice, holdings bool) error {
	dirty := make(map[string]bool)
	if holdings {
		dirty[k.id] = true
	}

	for _, prev := range k.previous {
		if _, ok := prices[prev]; !ok {
			prices[prev] = nil
		}
	}

	for cusip, price := range prices {
		peers, err := q.ListUnitPeers(ctx, dbgen.ListUnitPeersParams{Period: k.period, CUSIP: cusip})
		if err != nil {
			return err
		}
		// A manager beyond the candidate window cannot displace a peer.
		if len(peers) == 16 && peers[len(peers)-1].ManagerPartyID < k.id {
			if price != nil && price.source.UnitPrice > 0 {
				src := price.source

				match := comparison(src.UnitPrice, peerMedian(peers, k.id))
				if match != "" {
					if err := q.SetComparison(ctx, dbgen.SetComparisonParams{Accession: src.Accession, RowNumber: src.RowNumber, Comparison: match}); err != nil {
						return err
					}
				}
			}

			continue
		}

		rows, err := q.ListComparisons(ctx, dbgen.ListComparisonsParams{Period: k.period, CUSIP: cusip})
		if err != nil {
			return err
		}

		for _, row := range rows {
			match := comparison(row.UnitPrice, peerMedian(peers, row.ManagerPartyID))
			if match == row.Comparison {
				continue
			}

			if err := q.SetComparison(ctx, dbgen.SetComparisonParams{Accession: row.Accession, RowNumber: row.RowNumber, Comparison: match}); err != nil {
				return err
			}

			dirty[row.ManagerPartyID] = true
		}
	}

	for id := range dirty {
		if err := decideValuation(ctx, q, id, k.period); err != nil {
			return err
		}
	}

	return nil
}

func decideValuation(ctx context.Context, q *dbgen.Queries, id, period string) error {
	b, err := q.GetPortfolio(ctx, dbgen.GetPortfolioParams{ManagerPartyID: id, ReportPeriod: period})
	if err != nil {
		return err
	}

	counts, err := q.CountComparisons(ctx, dbgen.CountComparisonsParams{ManagerPartyID: id, ReportPeriod: period})
	if err != nil {
		return err
	}

	v := dbgen.SetValuationParams{
		ManagerPartyID: id, ReportPeriod: period, Comparisons: counts.Comparisons,
		LowMatches: counts.LowMatches, HighMatches: counts.HighMatches, UsdTreatment: "withheld",
	}
	switch {
	case v.LowMatches >= 5 && v.LowMatches*5 >= v.Comparisons*4:
		v.ScaleDirection = "low"
	case v.HighMatches >= 5 && v.HighMatches*5 >= v.Comparisons*4:
		v.ScaleDirection = "high"
	}

	switch {
	case b.ValueMismatch == 1:
	case v.ScaleDirection == "":
		v.UsdTreatment = "filed"
		v.DisplayUsd = sql.NullInt64{Int64: b.TotalUsd, Valid: true}
	case v.ScaleDirection == "low" && v.LowMatches == v.Comparisons && b.CanEstimate == 1:
		v.UsdTreatment = "estimated"
		v.DisplayUsd = sql.NullInt64{Int64: b.TotalUsd * 1000, Valid: true}
	}

	return q.SetValuation(ctx, v)
}
