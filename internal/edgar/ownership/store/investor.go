package store

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

type Investor struct {
	CIK, Name, LatestPeriod string
}

type InvestorReport struct {
	Manager                     Investor
	ActionWarning               string
	Notice                      *InvestorFiling
	Current, Previous           InvestorQuarter
	Positions, NoLongerReported []InvestorPosition
}

type InvestorQuarter struct {
	Date               string
	Filings            []InvestorFiling
	TotalUSD           int64
	QuantitiesComplete bool
	ValueMismatch      bool
	PossibleRounding   bool
	ScaleSuspect       bool
	ScaleHigh          bool
	OrderConflict      bool
	ScaleMatches       int
	ScaleComparisons   int
	EstimatedUSD       bool
}

func (q InvestorQuarter) ValuesWithheld() bool {
	return q.ValueMismatch || q.ScaleSuspect && !q.EstimatedUSD
}

type InvestorFiling struct {
	CIK, Name, FormType, Accession, FilingDate, AmendmentType string
}

type InvestorSecurity struct {
	CUSIP, Class, AmountType, PutCall string
}

type InvestorPosition struct {
	InvestorSecurity

	Issuer           string
	Amount, ValueUSD int64
	Prior            *int64
	AdjustedPrior    *int64
	ActionNote       string
	issuerCIK        string
	splitEligible    bool
	PriorClass       string
	Movement         string
	Accessions       []string
}

func (store *Store) ListInvestors(ctx context.Context, search string) ([]Investor, error) {
	rows, err := store.queries.ListInvestors(ctx, strings.TrimSpace(search))
	if err != nil {
		return nil, fmt.Errorf("list 13F managers: %w", err)
	}

	result := make([]Investor, len(rows))
	for i, row := range rows {
		result[i] = Investor(row)
	}

	return result, nil
}

// LoadInvestorReport reads the latest disclosure and the immediately preceding
// calendar quarter for the same reporting manager in one database snapshot.
func (store *Store) LoadInvestorReport(ctx context.Context, cik string) (InvestorReport, error) {
	normalized, err := constituents.NormalizeCIK(cik)
	if err != nil {
		return InvestorReport{}, fmt.Errorf("normalize manager CIK: %w", err)
	}

	tx, err := store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return InvestorReport{}, fmt.Errorf("begin investor report: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	report, err := investorReport(ctx, store.queries.WithTx(tx), normalized)
	if err != nil {
		return InvestorReport{}, fmt.Errorf("read investor report: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return InvestorReport{}, fmt.Errorf("finish investor report: %w", err)
	}

	return report, nil
}

func investorReport(ctx context.Context, queries *dbgen.Queries, cik string) (InvestorReport, error) {
	var report InvestorReport

	filings, err := queries.ListInvestorFilings(ctx, "cik:"+cik)
	if err != nil {
		return report, err
	}

	if len(filings) == 0 {
		return report, os.ErrNotExist
	}

	latest := filings[0]
	date := latest.ReportDate
	report.Manager = Investor{CIK: cik, Name: latest.Name, LatestPeriod: date}

	if strings.HasPrefix(latest.FormType, "13F-NT") {
		notice := investorSource(latest)
		report.Notice = &notice

		noticePortfolio, err := queries.GetPortfolio(ctx, dbgen.GetPortfolioParams{ManagerPartyID: "cik:" + cik, ReportPeriod: date})
		if err != nil || noticePortfolio.ReportingCIK == "" {
			return report, err
		}

		filings, err = queries.ListInvestorFilings(ctx, "cik:"+noticePortfolio.ReportingCIK)
		if err != nil {
			return report, err
		}
	}

	current := selectedFilings(filings, date)
	if len(current) == 0 {
		return report, nil
	}

	report.Manager = Investor{CIK: current[0].CIK, Name: current[0].Name, LatestPeriod: date}

	var positions, prior portfolio

	report.Current, positions, err = readQuarter(ctx, queries, current)
	if err != nil {
		return report, err
	}

	period, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return report, err
	}

	previous := selectedFilings(filings, previousQuarter(period))

	report.Previous, prior, err = readQuarter(ctx, queries, previous)
	if err != nil {
		return report, err
	}

	report.compare(positions, prior)

	if report.Current.QuantitiesComplete && report.Previous.QuantitiesComplete {
		links, err := queries.ListInvestorIssuers(ctx, date)
		if err != nil {
			return report, err
		}

		report.checkIdentities(links)
	}

	return report, nil
}

func investorSource(f dbgen.ListInvestorFilingsRow) InvestorFiling {
	return InvestorFiling{
		CIK: f.CIK, Name: f.Name, FormType: f.FormType, Accession: f.Accession,
		FilingDate: f.FilingDate, AmendmentType: f.AmendmentType,
	}
}

type portfolio map[InvestorSecurity]*InvestorPosition

func selectedFilings(filings []dbgen.ListInvestorFilingsRow, period string) []dbgen.ListInvestorFilingsRow {
	var selected []dbgen.ListInvestorFilingsRow

	for _, f := range filings {
		if f.ReportDate == period && f.Selected == 1 {
			selected = append(selected, f)
		}
	}

	slices.Reverse(selected)

	return selected
}

func readQuarter(ctx context.Context, q *dbgen.Queries, filings []dbgen.ListInvestorFilingsRow) (InvestorQuarter, portfolio, error) {
	var quarter InvestorQuarter

	positions := make(portfolio)
	if len(filings) == 0 {
		return quarter, positions, nil
	}

	first := filings[0]

	b, err := q.GetPortfolio(ctx, dbgen.GetPortfolioParams{ManagerPartyID: "cik:" + first.CIK, ReportPeriod: first.ReportDate})
	if err != nil {
		return quarter, nil, err
	}

	quarter = InvestorQuarter{
		Date: b.ReportPeriod, TotalUSD: b.TotalUsd, QuantitiesComplete: b.QuantitiesComplete == 1,
		ValueMismatch: b.ValueMismatch == 1, PossibleRounding: b.RoundingCandidate == 1 && b.ScaleDirection == "",
		EstimatedUSD: b.UsdTreatment == "estimated", ScaleSuspect: b.ScaleDirection != "", ScaleHigh: b.ScaleDirection == "high",
		ScaleMatches: int(max(b.LowMatches, b.HighMatches)), ScaleComparisons: int(b.Comparisons), OrderConflict: b.OrderConflict == 1,
	}
	if b.DisplayUsd.Valid {
		quarter.TotalUSD = b.DisplayUsd.Int64
	}

	for _, f := range filings {
		quarter.Filings = append(quarter.Filings, investorSource(f))

		rows, err := q.ListEffectiveRows(ctx, f.Accession)
		if err != nil {
			return quarter, nil, err
		}

		for _, row := range rows {
			key := InvestorSecurity{row.CUSIP, row.SecurityClass, row.AmountType, row.PutCall}

			position := positions[key]
			if position == nil {
				position = &InvestorPosition{InvestorSecurity: key, Issuer: row.IssuerName}
				positions[key] = position
			}

			amount, err := strconv.ParseInt(row.Amount, 10, 64)
			if err != nil {
				return quarter, nil, err
			}

			position.Amount += amount

			position.ValueUSD += row.Usd
			if !slices.Contains(position.Accessions, f.Accession) {
				position.Accessions = append(position.Accessions, f.Accession)
			}
		}
	}

	return quarter, positions, nil
}

// A class description can change while the CUSIP stays the same. Only
// reconcile a one-to-one match, keeping options and principal separate.
func (positions portfolio) uniqueByInstrument() map[InvestorSecurity]*InvestorPosition {
	unique := make(map[InvestorSecurity]*InvestorPosition)

	for key, position := range positions {
		if len(key.CUSIP) != 9 || key.CUSIP == "000000000" {
			continue
		}

		key.Class = ""
		if _, seen := unique[key]; seen {
			unique[key] = nil
		} else {
			unique[key] = position
		}
	}

	return unique
}

func (report *InvestorReport) compare(current, prior portfolio) {
	canCompare := report.Current.QuantitiesComplete && report.Previous.QuantitiesComplete
	if canCompare {
		previous := prior.uniqueByInstrument()
		for key, position := range current.uniqueByInstrument() {
			old := previous[key]
			if position != nil && old != nil && old.Class != position.Class {
				position.PriorClass = old.Class
				delete(prior, old.InvestorSecurity)
				prior[position.InvestorSecurity] = old
			}
		}
	}

	for key, position := range current {
		previous := prior[key]
		switch {
		case !canCompare:
			position.Movement = "Unavailable"
		case previous == nil:
			position.Movement = "New"
		default:
			position.Prior = &previous.Amount
			position.compareAmount(previous.Amount)
		}

		report.Positions = append(report.Positions, *position)
	}

	if canCompare {
		for key, position := range prior {
			if current[key] == nil {
				report.NoLongerReported = append(report.NoLongerReported, *position)
			}
		}
	}

	slices.SortFunc(report.Positions, report.Current.comparePositions)
	slices.SortFunc(report.NoLongerReported, report.Previous.comparePositions)
}

func (p *InvestorPosition) compareAmount(prior int64) {
	switch {
	case p.Amount > prior:
		p.Movement = "Increased"
	case p.Amount < prior:
		p.Movement = "Reduced"
	default:
		p.Movement = "Unchanged"
	}
}

func (q InvestorQuarter) comparePositions(a, b InvestorPosition) int {
	if !q.ValuesWithheld() && a.ValueUSD != b.ValueUSD {
		return cmp.Compare(b.ValueUSD, a.ValueUSD)
	}

	return cmp.Or(cmp.Compare(a.Issuer, b.Issuer),
		cmp.Compare(a.CUSIP, b.CUSIP), cmp.Compare(a.Class, b.Class),
		cmp.Compare(a.AmountType, b.AmountType), cmp.Compare(a.PutCall, b.PutCall))
}
