package store

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"math"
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

		managers, err := queries.ListReportingManagers(ctx, latest.Accession)
		if err != nil || len(managers) != 1 || managers[0] == "" || managers[0] == cik {
			return report, err
		}

		filings, err = queries.ListInvestorFilings(ctx, "cik:"+managers[0])
		if err != nil {
			return report, err
		}
	}

	current := quarterFilings(filings, date)
	if len(current) == 0 {
		return report, nil
	}

	report.Manager = Investor{CIK: current[0].CIK, Name: current[0].Name, LatestPeriod: date}

	var (
		positions, prior portfolio
		peers            unitPeers
	)

	report.Current, positions, err = readQuarter(ctx, queries, current, &peers)
	if err != nil {
		return report, err
	}

	period, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return report, err
	}

	previous := quarterFilings(filings, previousQuarter(period))

	report.Previous, prior, err = readQuarter(ctx, queries, previous, &peers)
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

func investorSource(f dbgen.ListInvestorFilingsRow) InvestorFiling {
	return InvestorFiling{
		CIK: f.CIK, Name: f.Name, FormType: f.FormType, Accession: f.Accession,
		FilingDate: f.FilingDate, AmendmentType: f.AmendmentType,
	}
}

type portfolio map[InvestorSecurity]*InvestorPosition

func readQuarter(ctx context.Context, queries *dbgen.Queries, filings []dbgen.ListInvestorFilingsRow,
	peers *unitPeers,
) (InvestorQuarter, portfolio, error) {
	positions := make(portfolio)

	quarter, err := scanQuarter(ctx, queries, filings, peers, func(source InvestorFiling, row dbgen.ListInvestorRowsRow, amount, value int64) error {
		key := InvestorSecurity{CUSIP: row.CUSIP, Class: row.SecurityClass, AmountType: row.AmountType, PutCall: row.PutCall}

		position := positions[key]
		if position == nil {
			position = &InvestorPosition{InvestorSecurity: key, Issuer: row.IssuerName}
			positions[key] = position
		}

		if amount > math.MaxInt64-position.Amount {
			return fmt.Errorf("13F total overflow in %s", source.Accession)
		}

		position.Amount += amount
		position.ValueUSD += value

		if !slices.Contains(position.Accessions, source.Accession) {
			position.Accessions = append(position.Accessions, source.Accession)
		}

		return nil
	})
	if err != nil {
		return quarter, nil, err
	}

	if quarter.EstimatedUSD {
		for _, position := range positions {
			position.ValueUSD *= 1000
		}
	}

	return quarter, positions, nil
}

func quantitiesComplete(f dbgen.ListInvestorFilingsRow, rows int64) bool {
	// A discarded placeholder leaves zero rows matching a zero summary.
	if rows == 0 && f.Diagnostic != "" {
		return false
	}

	return f.Confidential == 0 && f.ReportKind != "13F COMBINATION REPORT" && f.EntryCount == strconv.FormatInt(rows, 10)
}

// The SEC switched from thousands to whole dollars by filing date.
// Keep the original units for the filing's summary check.
func positionAmounts(f dbgen.ListInvestorFilingsRow, cusip, shares, reported string) (int64, int64, int64, error) {
	amount, amountErr := strconv.ParseInt(shares, 10, 64)

	raw, valueErr := strconv.ParseInt(reported, 10, 64)
	if amountErr != nil || valueErr != nil || amount < 0 || raw < 0 {
		return 0, 0, 0, fmt.Errorf("invalid 13F quantity or value in %s for %s", f.Accession, cusip)
	}

	usd := raw
	if f.FilingDate < dollarFilingDate {
		if raw > math.MaxInt64/1000 {
			return 0, 0, 0, fmt.Errorf("13F value overflow in %s", f.Accession)
		}

		usd *= 1000
	}

	return amount, raw, usd, nil
}

// A company report already has the requested share rows. For validation
// it only needs amounts and values for the rest of each manager's book.
func valuationRows(ctx context.Context, queries *dbgen.Queries, accession string, details bool) (
	[]dbgen.ListValuationRowsRow, []dbgen.ListInvestorRowsRow, error,
) {
	if !details {
		values, err := queries.ListValuationRows(ctx, accession)

		return values, nil, err
	}

	rows, err := queries.ListInvestorRows(ctx, accession)
	if err != nil {
		return nil, nil, err
	}

	values := make([]dbgen.ListValuationRowsRow, len(rows))
	for i, row := range rows {
		values[i] = dbgen.ListValuationRowsRow{Amount: row.Amount, ReportedValue: row.ReportedValue}
		if row.AmountType == "SH" && row.PutCall == "" {
			values[i].CUSIP = row.CUSIP
		}
	}

	return values, rows, nil
}

// Both report directions must validate the full submission, including rows
// that do not contribute to the displayed security.
func scanQuarter(ctx context.Context, queries *dbgen.Queries, filings []dbgen.ListInvestorFilingsRow, peers *unitPeers,
	visit func(InvestorFiling, dbgen.ListInvestorRowsRow, int64, int64) error,
) (InvestorQuarter, error) {
	quarter := InvestorQuarter{QuantitiesComplete: len(filings) > 0}
	prices := make(sharePrices)
	rounding := true

	for _, f := range filings {
		quarter.Date = f.ReportDate
		source := investorSource(f)
		quarter.Filings = append(quarter.Filings, source)

		// Read every source row from the selected accessions. Separate lines
		// for investment discretion can share all security identifiers.
		rows, details, err := valuationRows(ctx, queries, f.Accession, visit != nil)
		if err != nil {
			return quarter, err
		}

		var total int64

		for i, row := range rows {
			// Some confidential filings use an N/A line for an empty table.
			if f.EntryCount == "0" && row.CUSIP == "000000000" && row.Amount == "0" && row.ReportedValue == "0" {
				quarter.QuantitiesComplete = false

				continue
			}

			amount, raw, value, err := positionAmounts(f, row.CUSIP, row.Amount, row.ReportedValue)
			if err != nil {
				return quarter, err
			}

			if value > math.MaxInt64-quarter.TotalUSD {
				return quarter, fmt.Errorf("13F total overflow in %s", f.Accession)
			}

			total += raw
			quarter.TotalUSD += value
			prices.add(row.CUSIP, amount, value)

			if visit != nil {
				if err := visit(source, details[i], amount, value); err != nil {
					return quarter, err
				}
			}
		}

		if !quantitiesComplete(f, int64(len(rows))) {
			quarter.QuantitiesComplete = false
		}

		// Compare each filing in its original units. Even a one-unit
		// difference can accompany a scale error, and amendments can offset it.
		if f.TotalValue != strconv.FormatInt(total, 10) {
			quarter.ValueMismatch = true

			summary, err := strconv.ParseInt(f.TotalValue, 10, 64)
			if err != nil || summary < 0 || summary-total > int64(len(rows)/2) || total-summary > int64(len(rows)/2) {
				rounding = false
			}
		}
	}

	if err := peers.check(ctx, queries, &quarter, prices); err != nil {
		return quarter, err
	}

	quarter.PossibleRounding = quarter.ValueMismatch && quarter.QuantitiesComplete && rounding && !quarter.ScaleSuspect

	return quarter, nil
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
