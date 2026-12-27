package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

func emptyLine(s *ownership.InstitutionalSummary, row ownership.InstitutionalPosition) bool {
	return s != nil && s.EntryCount == "0" && s.TotalValue == "0" && row.Amount == "0" && row.Value == "0"
}

// Check a submission before selecting it. A later correction must not
// erase the original discrepancy or allow additions to cancel it.
func reconcileFiling(ctx context.Context, q *dbgen.Queries, f ownership.Filing) error {
	s := f.InstitutionalSummary
	if s == nil {
		s = &ownership.InstitutionalSummary{}
	}

	r := dbgen.CreateInstitutionalSummaryParams{
		Accession: f.Accession, EntryCount: s.EntryCount, TotalValue: s.TotalValue, IncludedManagerCount: s.IncludedManagerCount,
		HasConfidentialOmissions: boolInt(s.ConfidentialOmitted), MissingSummary: boolInt(f.InstitutionalSummary == nil),
		ActualCount: int64(len(f.InstitutionalPositions)), UsdMultiplier: 1,
	}
	if f.FilingDate < dollarFilingDate {
		r.UsdMultiplier = 1000
	}

	for _, row := range f.InstitutionalPositions {
		amount, err := strconv.ParseInt(row.Amount, 10, 64)

		value, valueErr := strconv.ParseInt(row.Value, 10, 64)
		if err != nil || valueErr != nil || amount < 0 || value < 0 {
			return fmt.Errorf("invalid 13F quantity or value at row %d", row.Row)
		}

		if value > math.MaxInt64/r.UsdMultiplier-r.ActualValue {
			return fmt.Errorf("13F value overflow at row %d", row.Row)
		}

		r.ActualValue += value
	}

	r.CountMismatch = boolInt(s.EntryCount != strconv.FormatInt(r.ActualCount, 10))
	r.ValueMismatch = boolInt(s.TotalValue != strconv.FormatInt(r.ActualValue, 10))

	return q.CreateInstitutionalSummary(ctx, r)
}

type portfolioKey struct {
	id, period string
	previous   []string
}

// Capture the old peer inputs before an accession is replaced or fails.
func detachPortfolio(ctx context.Context, q *dbgen.Queries, accession string) (portfolioKey, error) {
	row, err := q.FilingPortfolio(ctx, accession)
	if errors.Is(err, sql.ErrNoRows) {
		return portfolioKey{}, nil
	}

	if err != nil {
		return portfolioKey{}, err
	}

	if err := q.SelectSummary(ctx, dbgen.SelectSummaryParams{Accession: accession}); err != nil {
		return portfolioKey{}, err
	}

	return clearPortfolio(ctx, q, row.PartyID, row.ReportDate)
}

func clearPortfolio(ctx context.Context, q *dbgen.Queries, id, period string) (portfolioKey, error) {
	k := portfolioKey{id: id, period: period}

	rows, err := q.ListShareCUSIPs(ctx, dbgen.ListShareCUSIPsParams{ManagerPartyID: id, ReportPeriod: period})
	if err != nil {
		return k, err
	}

	k.previous = rows
	if err := q.ClearPositionChecks(ctx, dbgen.ClearPositionChecksParams{ManagerPartyID: id, ReportPeriod: period}); err != nil {
		return k, err
	}

	return k, q.DeletePortfolio(ctx, dbgen.DeletePortfolioParams{ManagerPartyID: id, ReportPeriod: period})
}

func refreshPortfolios(ctx context.Context, q *dbgen.Queries, old portfolioKey, f ownership.Filing) error {
	var id string

	if f.Family == ownership.FamilyInstitutional {
		row, err := q.FilingPortfolio(ctx, f.Accession)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		id = row.PartyID
	}

	if old.id != "" {
		if err := rebuildPortfolio(ctx, q, old); err != nil {
			return err
		}
	}

	if id == "" || (old.id == id && old.period == f.ReportDate) {
		return nil
	}

	next, err := clearPortfolio(ctx, q, id, f.ReportDate)
	if err != nil {
		return err
	}

	return rebuildPortfolio(ctx, q, next)
}

// Filings arrive newest first. Stop at the latest baseline or restatement.
// An additive amendment alone cannot establish a portfolio.
func quarterFilings(filings []dbgen.ListInvestorFilingsRow, date string) []dbgen.ListInvestorFilingsRow {
	var selected []dbgen.ListInvestorFilingsRow

	for _, f := range filings {
		if f.ReportDate != date {
			continue
		}

		if !strings.HasPrefix(f.FormType, "13F-HR") {
			return nil
		}

		selected = append(selected, f)
		if f.AmendmentType != "NEW HOLDINGS" {
			slices.Reverse(selected)

			return selected
		}
	}

	return nil
}

func rebuildPortfolio(ctx context.Context, q *dbgen.Queries, k portfolioKey) error {
	all, err := q.ListInvestorFilings(ctx, k.id)
	if err != nil {
		return err
	}

	var filings []dbgen.ListInvestorFilingsRow

	for _, f := range all {
		if f.ReportDate == k.period {
			filings = append(filings, f)
		}
	}

	selected := quarterFilings(filings, k.period)
	for i, f := range filings {
		active := i < len(selected)
		if boolInt(active) != f.Selected {
			if err := q.SelectSummary(ctx, dbgen.SelectSummaryParams{Accession: f.Accession, Selected: boolInt(active)}); err != nil {
				return err
			}
		}
	}

	prices := make(map[string]*sharePrice)

	if len(filings) > 0 {
		b := dbgen.CreatePortfolioParams{ManagerPartyID: k.id, ReportPeriod: k.period, Accession: filings[0].Accession, Baseline: "missing"}
		for i, f := range filings {
			if i > 0 && f.FilingDate == filings[i-1].FilingDate && f.AcceptedAt > filings[i-1].AcceptedAt && filings[i-1].AcceptedAt != "" {
				b.OrderConflict = 1
			}
		}

		switch {
		case strings.HasPrefix(filings[0].FormType, "13F-NT"):
			b.Baseline = "notice"

			managers, err := q.ListReportingManagers(ctx, b.Accession)
			if err != nil {
				return err
			}

			if len(managers) == 1 && managers[0] != filings[0].CIK {
				b.ReportingCIK = managers[0]
			}
		case len(selected) > 0:
			b.Baseline = "holdings"

			b.Accession = selected[0].Accession
			if err := consolidate(ctx, q, &b, selected, prices); err != nil {
				return err
			}
		}

		if err := q.CreatePortfolio(ctx, b); err != nil {
			return err
		}
	}

	return refreshComparisons(ctx, q, k, prices, len(selected) > 0)
}

type sharePrice struct {
	source      dbgen.SetSharePriceParams
	shares, usd int64
}

func consolidate(ctx context.Context, q *dbgen.Queries, b *dbgen.CreatePortfolioParams,
	filings []dbgen.ListInvestorFilingsRow, prices map[string]*sharePrice,
) error {
	type line struct {
		cusip         string
		amount, value int64
	}

	seen := make(map[line]string)
	quantities := make(map[InvestorSecurity]int64)
	b.QuantitiesComplete = 1
	b.RoundingCandidate = 1
	ordinary := true

	for _, f := range filings {
		if err := addSummary(b, f); err != nil {
			return err
		}

		rows, err := q.ListInvestorRows(ctx, f.Accession)
		if err != nil {
			return err
		}

		for _, row := range rows {
			amount, err := strconv.ParseInt(row.Amount, 10, 64)
			if err != nil {
				return err
			}

			key := InvestorSecurity{row.CUSIP, row.SecurityClass, row.AmountType, row.PutCall}
			if amount > math.MaxInt64-quantities[key] {
				return fmt.Errorf("13F quantity overflow in %s", f.Accession)
			}

			quantities[key] += amount

			if row.AmountType != "SH" || row.PutCall != "" {
				ordinary = false

				continue
			}

			value, err := strconv.ParseInt(row.ReportedValue, 10, 64)
			if err != nil {
				return err
			}

			value *= f.UsdMultiplier
			if len(filings) > 1 {
				l := line{row.CUSIP, amount, value}
				if prev := seen[l]; prev != "" && prev != f.Accession {
					if err := q.SetOverlap(ctx, dbgen.SetOverlapParams{Accession: f.Accession, RowNumber: row.RowNumber}); err != nil {
						return err
					}
				} else {
					seen[l] = f.Accession
				}
			}

			if len(row.CUSIP) != 9 || row.CUSIP == "000000000" || amount == 0 {
				continue
			}

			p := prices[row.CUSIP]
			if p == nil {
				p = &sharePrice{source: dbgen.SetSharePriceParams{Accession: f.Accession, RowNumber: row.RowNumber}}
				prices[row.CUSIP] = p
			}

			if amount > math.MaxInt64-p.shares {
				return fmt.Errorf("13F share overflow in %s", f.Accession)
			}

			p.shares += amount
			p.usd += value
		}
	}

	setEligibility(b, filings, ordinary)

	for _, p := range prices {
		if p.usd == 0 || !strings.HasPrefix(b.ManagerPartyID, "cik:") {
			continue
		}

		p.source.UnitPrice = float64(p.usd) / float64(p.shares)
		if err := q.SetSharePrice(ctx, p.source); err != nil {
			return err
		}
	}

	return nil
}

func addSummary(b *dbgen.CreatePortfolioParams, f dbgen.ListInvestorFilingsRow) error {
	if f.CountMismatch != 0 || f.Confidential != 0 || f.ReportKind == "13F COMBINATION REPORT" || f.Diagnostic != "" {
		b.QuantitiesComplete = 0
	}

	if f.ValueMismatch != 0 {
		b.ValueMismatch = 1

		total, err := strconv.ParseInt(f.TotalValue, 10, 64)
		if err != nil || total < 0 || f.ActualValue-total > f.ActualCount/2 || total-f.ActualValue > f.ActualCount/2 {
			b.RoundingCandidate = 0
		}
	}

	usd := f.ActualValue * f.UsdMultiplier
	if usd > math.MaxInt64-b.TotalUsd {
		return fmt.Errorf("13F total overflow in %s", f.Accession)
	}

	b.TotalUsd += usd

	return nil
}

// Apply the CIK window before count and value reconciliation, just as
// the original peer screen did. Estimates require all checks to pass.
func setEligibility(b *dbgen.CreatePortfolioParams, filings []dbgen.ListInvestorFilingsRow, ordinary bool) {
	b.RoundingCandidate = boolInt(b.RoundingCandidate == 1 && b.ValueMismatch == 1 && b.QuantitiesComplete == 1)
	b.PeerCandidate = boolInt(len(filings) == 1 && filings[0].Confidential == 0 &&
		filings[0].ReportKind != "13F COMBINATION REPORT" && strings.HasPrefix(b.ManagerPartyID, "cik:"))
	b.CanEstimate = boolInt(ordinary && b.QuantitiesComplete == 1 && b.PeerCandidate == 1 &&
		filings[0].UsdMultiplier == 1 && b.TotalUsd <= math.MaxInt64/1000)
}
