package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

type FilingCheck struct {
	dbgen.ListFilingChecksRow

	Issues            []string
	State, ResolvedBy string
	Evidence          []PriceEvidence
}

type PriceEvidence struct {
	CUSIP, Issuer, Comparison, Sources string
	Shares, ValueUSD                   int64
	Price, Median                      float64
	Peers                              []PriceSource
}

type PriceSource struct {
	CIK, Accession string
	Price          float64
}

func (s *Store) FilingChecks(ctx context.Context, cik, period string, evidence bool) ([]FilingCheck, error) {
	if period != "" {
		end, err := time.Parse(time.DateOnly, period)
		if err != nil || end.Year() == 0 || end.Month()%3 != 0 || end.AddDate(0, 0, 1).Day() != 1 {
			return nil, ErrQuarterEnd
		}
	}

	if cik != "" {
		normalized, err := constituents.NormalizeCIK(cik)
		if err != nil {
			return nil, fmt.Errorf("manager CIK: %w", err)
		}

		cik = normalized
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}

	defer func() { _ = tx.Rollback() }()

	q := s.queries.WithTx(tx)

	rows, err := q.ListFilingChecks(ctx, dbgen.ListFilingChecksParams{Manager: cik, Period: period})
	if err != nil {
		return nil, err
	}

	checks := make([]FilingCheck, 0, len(rows))
	// The current baseline identifies a superseding restatement even
	// when it arrived before the original during replay.
	baselines := make(map[string]dbgen.ListFilingChecksRow)

	for _, r := range rows {
		if r.Accession == r.BaselineAccession {
			baselines[r.Accession] = r
		}
	}

	for _, r := range rows {
		c := classifyFiling(r, baselines[r.BaselineAccession])
		if evidence && cik != "" && r.Baseline == "holdings" && r.Accession == r.BaselineAccession {
			c.Evidence, err = priceEvidence(ctx, q, "cik:"+cik, r.ReportDate)
			if err != nil {
				return nil, err
			}
		}

		checks = append(checks, c)
	}

	return checks, tx.Commit()
}

func classifyFiling(r dbgen.ListFilingChecksRow, baseline dbgen.ListFilingChecksRow) FilingCheck {
	c := FilingCheck{ListFilingChecksRow: r, State: "superseded"}
	if r.Status != "processed" || r.CIK == "" || r.ReportDate == "" {
		c.State = "local"
		c.Issues = []string{"gap"}

		return c
	}

	if r.Accession == r.BaselineAccession || r.Selected == 1 {
		c.State = "current"
	}

	if r.Accession == r.BaselineAccession {
		if r.Baseline == "missing" || r.Baseline == "notice" && r.ReportingAccession == "" {
			c.Issues = append(c.Issues, "gap")
		}

		if r.OrderConflict == 1 {
			c.Issues = append(c.Issues, "order")
		}

		if r.ScaleDirection != "" {
			c.Issues = append(c.Issues, "scale")
		}
	}

	if r.Confidential == 1 || r.ReportKind == "13F COMBINATION REPORT" || r.Baseline == "notice" && r.Accession == r.BaselineAccession {
		c.Issues = append(c.Issues, "disclosure")
	}

	if r.MissingSummary == 1 {
		c.Issues = append(c.Issues, "gap")

		return c
	}

	if r.Diagnostic != "" || r.Placeholder == 1 {
		c.Issues = append(c.Issues, "placeholder")
	}

	if r.CountMismatch == 1 {
		c.Issues = append(c.Issues, "count")
	}

	if r.ValueMismatch == 1 {
		c.Issues = append(c.Issues, "value")
	}

	if c.State == "superseded" && baseline.AmendmentType == "RESTATEMENT" && (r.CountMismatch == 1 || r.ValueMismatch == 1) &&
		(r.CountMismatch == 0 || baseline.CountMismatch == 0) && (r.ValueMismatch == 0 || baseline.ValueMismatch == 0) {
		c.ResolvedBy = baseline.Accession
	}

	return c
}

// Expand the supporting quotes only for an explicit manager review.
// The stored decision is authoritative, including when prices disagree.
func priceEvidence(ctx context.Context, q *dbgen.Queries, id, period string) ([]PriceEvidence, error) {
	rows, err := q.ListPriceEvidence(ctx, dbgen.ListPriceEvidenceParams{ManagerPartyID: id, ReportPeriod: period})
	if err != nil {
		return nil, err
	}

	result := make([]PriceEvidence, 0, len(rows))
	for _, r := range rows {
		peers, err := q.ListUnitPeers(ctx, dbgen.ListUnitPeersParams{Period: period, CUSIP: r.CUSIP})
		if err != nil {
			return nil, err
		}

		item := PriceEvidence{
			Shares: r.Shares, ValueUSD: r.ValueUsd, Sources: r.Sources,
			CUSIP: r.CUSIP, Issuer: r.IssuerName, Price: r.UnitPrice, Comparison: r.Comparison, Median: peerMedian(peers, id),
		}
		for _, peer := range peers {
			if peer.ManagerPartyID == id || peer.ValueMismatch == 1 || peer.QuantitiesComplete == 0 {
				continue
			}

			item.Peers = append(item.Peers, PriceSource{
				CIK:       strings.TrimPrefix(peer.ManagerPartyID, "cik:"),
				Accession: peer.Accession, Price: peer.UnitPrice,
			})
		}

		result = append(result, item)
	}

	return result, nil
}

func (c FilingCheck) Difference() string {
	total, err := strconv.ParseInt(c.TotalValue, 10, 64)
	if err != nil || total < 0 {
		return ""
	}

	return strconv.FormatInt(c.ActualValue-total, 10)
}
