package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

// HolderReport compares reported quantities, never inferred transactions.
// Each CUSIP has its own totals. Coverage refers to local filing acquisition.
type HolderReport struct {
	CIK, Name, Period, Previous, Next string
	Partial                           bool
	Ambiguous                         []string
	Securities                        []HolderSecurity
	cusips, priorCUSIPs               int
}

type HolderSecurity struct {
	Evidence      MappingEvidence
	PriorEvidence MappingEvidence
	Managers      int
	Shares        int64
	ClassConflict bool
	Holders       []InstitutionalHolder
	Outstanding   []ShareCount
}

type InstitutionalHolder struct {
	CIK, Name, Period               string
	Shares                          int64
	ValueUSD, Change                *int64
	Stale, Partial, Shared          bool
	AmendmentOverlap, ClassConflict bool
	ScaleSuspect, EstimatedUSD      bool
	PossibleRounding                bool
	Classes                         []string
	Filings                         []InvestorFiling
}

var ErrQuarterEnd = errors.New("expected a calendar quarter end in YYYY-MM-DD format")

func lastCompletedQuarter() string {
	now := time.Now().UTC()

	return time.Date(now.Year(), (now.Month()-1)/3*3+1, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

// LoadInstitutionalHolders ranks the most recent observation per reporting
// manager in the selected and preceding quarters, including late amendments.
func (store *Store) LoadInstitutionalHolders(ctx context.Context, cik, period string) (HolderReport, error) {
	issuer, err := constituents.NormalizeCIK(cik)
	if err != nil {
		return HolderReport{}, err
	}

	latest := lastCompletedQuarter()
	if period == "" {
		period = latest
	}

	end, err := time.Parse(time.DateOnly, period)
	if err != nil || end.Year() == 0 || end.Month()%3 != 0 || end.AddDate(0, 0, 1).Day() != 1 {
		return HolderReport{}, fmt.Errorf("%w, got %q", ErrQuarterEnd, period)
	}

	tx, err := store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return HolderReport{}, err
	}
	defer func() { _ = tx.Rollback() }()

	q := store.queries.WithTx(tx)
	report := HolderReport{CIK: issuer, Period: period, Previous: previousQuarter(end), Partial: true}

	through := time.Date(end.Year(), end.Month()+4, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	if through <= latest {
		report.Next = through
	}

	coverage, err := q.ListLatestCoverageByFamily(ctx, ownership.ParserVersion)
	if err != nil {
		return HolderReport{}, err
	}

	// Require a complete local filing interval through the following
	// quarter. Later amendments and shared reporting can still change sums.
	for _, row := range coverage {
		if row.FormFamily == ownership.FamilyInstitutional && row.CoverageStatus == "complete" && row.FromDate <= period &&
			row.ThroughDate >= through && row.ExpectedCount > 0 && row.ProcessedCount == row.ExpectedCount {
			report.Partial = false
		}
	}

	if err := report.load(ctx, q, store); err != nil {
		return HolderReport{}, fmt.Errorf("read institutional holders: %w", err)
	}

	return report, tx.Commit()
}

func previousQuarter(end time.Time) string {
	return time.Date(end.Year(), end.Month()-2, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

func (r *HolderReport) load(ctx context.Context, q *dbgen.Queries, store *Store) error {
	evidence, err := q.ListHolderEvidence(ctx, dbgen.ListHolderEvidenceParams{IssuerID: "cik:" + r.CIK, Period: r.Period})
	if err != nil {
		return err
	}

	securities := make(map[string]*HolderSecurity)
	managers := make(map[string]bool)
	rows := make(map[string][]dbgen.ListHolderRowsRow)

	for len(evidence) > 0 {
		cusip := evidence[0].CUSIP
		security := &HolderSecurity{}
		conflict := false

		for len(evidence) > 0 && evidence[0].CUSIP == cusip {
			row := evidence[0]
			evidence = evidence[1:]

			if row.CIK != r.CIK {
				conflict = true

				continue
			}

			r.Name = row.Name

			link := MappingEvidence{CUSIP: row.CUSIP, CIK: row.CIK, Accession: row.Accession, FilingDate: row.FilingDate}
			if security.Evidence.Accession == "" {
				security.Evidence = link
			}

			if row.FilingDate <= r.Previous && security.PriorEvidence.Accession == "" {
				security.PriorEvidence = link
			}
		}

		if security.Evidence.Accession == "" {
			continue
		}

		// Even a second identifier without local 13F rows makes an
		// unclassified issuer-wide share count unsafe to attribute.
		r.cusips++
		if security.PriorEvidence.Accession != "" {
			r.priorCUSIPs++
		}

		if conflict {
			r.Ambiguous = append(r.Ambiguous, cusip)

			continue
		}

		lines, err := q.ListHolderRows(ctx, dbgen.ListHolderRowsParams{CUSIP: cusip, Period: r.Period, Previous: r.Previous})
		if err != nil {
			return err
		}

		for _, line := range lines {
			if strings.HasPrefix(line.ManagerPartyID, "cik:") {
				managers[line.ManagerPartyID] = true
				rows[line.Accession] = append(rows[line.Accession], line)
			}
		}

		securities[cusip] = security
	}

	if len(managers) == 0 {
		return nil
	}

	revisions, err := q.ListQuarterRevisions(ctx, dbgen.ListQuarterRevisionsParams{Period: r.Period, Previous: r.Previous})
	if err != nil {
		return err
	}

	checks := &holderChecks{revisions: revisions, validated: make(map[string]InvestorQuarter)}
	if prev := store.checks.Load(); prev != nil && slices.Equal(revisions, prev.revisions) {
		checks.validated = maps.Clone(prev.validated)
		checks.peers.quotes = maps.Clone(prev.peers.quotes)
		checks.peers.valid = maps.Clone(prev.peers.valid)
	}

	for id := range managers {
		if err := checks.addManager(ctx, q, id, r, rows, securities); err != nil {
			return err
		}
	}

	store.checks.Store(checks)

	for _, cusip := range slices.Sorted(maps.Keys(securities)) {
		s := securities[cusip]
		if len(s.Holders) == 0 {
			continue
		}

		s.ClassConflict = s.competingClasses(r.Period) || s.competingClasses(r.Previous)
		slices.SortFunc(s.Holders, func(a, b InstitutionalHolder) int {
			return cmp.Or(cmp.Compare(b.Shares, a.Shares), cmp.Compare(a.Name, b.Name), cmp.Compare(a.CIK, b.CIK))
		})
		r.Securities = append(r.Securities, *s)
	}

	return nil
}

func (s *HolderSecurity) Flags(h InstitutionalHolder) string {
	var flags []string
	if h.Stale {
		flags = append(flags, "stale")
	}

	if h.Partial {
		flags = append(flags, "partial portfolio")
	}

	if h.Shared {
		flags = append(flags, "shared")
	}

	if h.AmendmentOverlap {
		flags = append(flags, "possible amendment overlap")
	}

	if h.ClassConflict {
		flags = append(flags, "class conflict")
	}

	switch {
	case h.EstimatedUSD:
		flags = append(flags, "estimated USD (×1,000)")
	case h.ScaleSuspect:
		flags = append(flags, "suspected 1,000× unit error")
	case h.PossibleRounding:
		flags = append(flags, "value mismatch (possible rounding)")
	case h.ValueUSD == nil:
		flags = append(flags, "value mismatch")
	}

	for _, c := range s.Outstanding {
		if c.Period == h.Period && c.Shares > 0 && h.Shares > c.Shares {
			flags = append(flags, "exceeds shares outstanding")
		}
	}

	return strings.Join(flags, ", ")
}

// Missing or incomplete portfolios cannot establish an exit. A complete
// filing that omits the security supersedes the older observation.
func (s *HolderSecurity) add(h, prior *InstitutionalHolder, complete bool) error {
	if s.PriorEvidence.Accession == "" {
		prior = nil
	}

	if h == nil {
		if complete || prior == nil || prior.Shares == 0 {
			return nil
		}

		h = prior
		h.Stale = true
	} else {
		if h.Shares == 0 {
			return nil
		}

		if h.Shares > math.MaxInt64-s.Shares {
			return fmt.Errorf("share total overflow for %s", s.Evidence.CUSIP)
		}

		s.Shares += h.Shares
		s.Managers++

		if prior != nil {
			h.ClassConflict = conflictingClasses(slices.Concat(h.Classes, prior.Classes))
			if complete && !prior.Partial && !h.AmendmentOverlap && !prior.AmendmentOverlap && !h.ClassConflict {
				change := h.Shares - prior.Shares
				h.Change = &change
			}
		}
	}

	s.Holders = append(s.Holders, *h)

	return nil
}

// Keep only checks for one reporting window. Publish an immutable
// snapshot so concurrent readers never share a mutable map. A new or
// reprocessed filing can change any manager's peer comparison.
type holderChecks struct {
	revisions []dbgen.ListQuarterRevisionsRow
	validated map[string]InvestorQuarter
	peers     unitPeers
}

func (c *holderChecks) addManager(ctx context.Context, q *dbgen.Queries, id string, r *HolderReport,
	rows map[string][]dbgen.ListHolderRowsRow, securities map[string]*HolderSecurity,
) error {
	filings, err := q.ListInvestorFilings(ctx, id)
	if err != nil {
		return err
	}

	current, positions, err := c.holderQuarter(ctx, q, quarterFilings(filings, r.Period), rows, true)
	if err != nil {
		return err
	}

	// A complete current portfolio supersedes prior values. Only a
	// stale holding can display the previous quarter's dollar value.
	var stalePossible bool

	if !current.QuantitiesComplete {
		for cusip, s := range securities {
			if positions[cusip] == nil && s.PriorEvidence.Accession != "" {
				stalePossible = true

				break
			}
		}
	}

	_, previous, err := c.holderQuarter(ctx, q, quarterFilings(filings, r.Previous), rows, stalePossible)
	if err != nil {
		return err
	}

	for cusip, security := range securities {
		if err := security.add(positions[cusip], previous[cusip], current.QuantitiesComplete); err != nil {
			return err
		}
	}

	return nil
}

func (c *holderChecks) check(ctx context.Context, q *dbgen.Queries, filings []dbgen.ListInvestorFilingsRow, values bool) (InvestorQuarter, error) {
	if len(filings) == 0 {
		return InvestorQuarter{}, nil
	}

	latest := filings[len(filings)-1].Accession
	if checked, ok := c.validated[latest]; ok {
		return checked, nil
	}

	// For a comparison, the covering index can verify row counts
	// without loading unrelated positions or pricing a superseded book.
	if !values {
		for _, f := range filings {
			count, err := q.CountInvestorRows(ctx, f.Accession)
			if err != nil || !quantitiesComplete(f, count) {
				return InvestorQuarter{}, err
			}
		}

		return InvestorQuarter{QuantitiesComplete: true}, nil
	}

	quarter, err := scanQuarter(ctx, q, filings, &c.peers, nil)
	if err == nil {
		quarter.Filings = nil
		c.validated[latest] = quarter
	}

	return quarter, err
}

func (c *holderChecks) holderQuarter(ctx context.Context, q *dbgen.Queries, filings []dbgen.ListInvestorFilingsRow,
	rows map[string][]dbgen.ListHolderRowsRow, values bool,
) (InvestorQuarter, map[string]*InstitutionalHolder, error) {
	positions := make(map[string]*InstitutionalHolder)

	type line struct {
		cusip         string
		amount, value int64
	}

	seen := make(map[line]string)

	for _, f := range filings {
		source := investorSource(f)
		for _, row := range rows[f.Accession] {
			amount, _, value, err := positionAmounts(f, row.CUSIP, row.Amount, row.ReportedValue)
			if err != nil {
				return InvestorQuarter{}, nil, err
			}

			h := positions[row.CUSIP]
			if h == nil {
				h = &InstitutionalHolder{CIK: source.CIK, Name: source.Name, Period: filings[0].ReportDate, ValueUSD: new(int64)}
				positions[row.CUSIP] = h
			}

			if amount > math.MaxInt64-h.Shares || value > math.MaxInt64-*h.ValueUSD {
				return InvestorQuarter{}, nil, fmt.Errorf("13F total overflow in %s", source.Accession)
			}

			h.Shares += amount

			*h.ValueUSD += value
			if !slices.Contains(h.Classes, row.SecurityClass) {
				h.Classes = append(h.Classes, row.SecurityClass)
			}

			if !slices.Contains(h.Filings, source) {
				h.Filings = append(h.Filings, source)
			}

			if row.OtherManagers != "" && row.OtherManagers != "0" || row.InvestmentDiscretion != "" && row.InvestmentDiscretion != "SOLE" {
				h.Shared = true
			}

			key := line{row.CUSIP, amount, value}
			if prev := seen[key]; prev != "" && prev != source.Accession {
				h.AmendmentOverlap = true
			}

			seen[key] = source.Accession
		}
	}

	quarter, err := c.check(ctx, q, filings, values && len(positions) > 0)
	if err != nil {
		return quarter, nil, err
	}

	for _, h := range positions {
		h.Partial = !quarter.QuantitiesComplete

		h.ClassConflict = conflictingClasses(h.Classes)
		h.EstimatedUSD = quarter.EstimatedUSD
		h.ScaleSuspect = quarter.ScaleSuspect

		h.PossibleRounding = quarter.PossibleRounding
		if quarter.ValuesWithheld() {
			h.ValueUSD = nil
		} else if quarter.EstimatedUSD {
			*h.ValueUSD *= 1000
		}
	}

	return quarter, positions, nil
}

func (s *HolderSecurity) competingClasses(period string) bool {
	var labels []string

	for _, h := range s.Holders {
		if h.Period == period {
			labels = append(labels, h.Classes...)
		}
	}

	return conflictingClasses(labels)
}

// Keep explicit class letters even when the filer adds a suffix such
// as "CL B NEW" or "CLASS A COMMON STOCK".
func stockClass(label string) string {
	words := strings.Fields(strings.ToUpper(label))
	for i := 1; i < len(words); i++ {
		if len(words[i]) == 1 && (words[i-1] == "CL" || words[i-1] == "CLASS" || words[i-1] == "STK") {
			return words[i]
		}
	}

	return ""
}

func conflictingClasses(classes []string) bool {
	var class string

	for _, label := range classes {
		next := stockClass(label)
		if next == "" {
			continue
		}

		if class != "" && class != next {
			return true
		}

		class = next
	}

	return false
}
