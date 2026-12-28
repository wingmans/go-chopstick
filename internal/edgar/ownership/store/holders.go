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
	"strconv"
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
	ScaleHigh, OrderConflict        bool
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
		if row.FormFamily == ownership.FamilyInstitutional && row.CoverageStatus == "complete" &&
			row.FromDate != "" && row.FromDate <= period && row.ThroughDate >= through &&
			row.ExpectedCount > 0 && row.ProcessedCount == row.ExpectedCount {
			report.Partial = false
		}
	}

	if err := report.load(ctx, q); err != nil {
		return HolderReport{}, fmt.Errorf("read institutional holders: %w", err)
	}

	return report, tx.Commit()
}

func previousQuarter(end time.Time) string {
	return time.Date(end.Year(), end.Month()-2, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

func (r *HolderReport) load(ctx context.Context, q *dbgen.Queries) error {
	evidence, err := q.ListHolderEvidence(ctx, dbgen.ListHolderEvidenceParams{IssuerID: "cik:" + r.CIK, Period: r.Period})
	if err != nil {
		return err
	}

	securities := make(map[string]*HolderSecurity)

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

		if err := security.addRows(lines, r.Period); err != nil {
			return err
		}

		securities[cusip] = security
	}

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

	if h.OrderConflict {
		flags = append(flags, "filing order conflict")
	}

	switch {
	case h.ScaleHigh:
		flags = append(flags, "suspected 1,000× overstatement")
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

// Each query returns selected rows for one CUSIP, ordered by manager,
// quarter and contributing filing. The current header also accompanies
// prior-only positions so an incomplete book cannot imply an exit.
func (s *HolderSecurity) addRows(rows []dbgen.ListHolderRowsRow, period string) error {
	for len(rows) > 0 {
		first := rows[0]

		var current, prior *InstitutionalHolder

		for len(rows) > 0 && rows[0].ManagerPartyID == first.ManagerPartyID {
			row := rows[0]
			rows = rows[1:]

			slot := &current
			if row.ReportPeriod != period {
				slot = &prior
			}

			if *slot == nil {
				*slot = &InstitutionalHolder{
					CIK: row.CIK, Name: row.Name, Period: row.ReportPeriod,
					Partial: row.QuantitiesComplete == 0, EstimatedUSD: row.UsdTreatment == "estimated",
					ScaleSuspect: row.ScaleDirection != "", ScaleHigh: row.ScaleDirection == "high",
					PossibleRounding: row.RoundingCandidate == 1 && row.ScaleDirection == "", OrderConflict: row.OrderConflict == 1,
				}
				if row.UsdTreatment != "withheld" {
					(*slot).ValueUSD = new(int64)
				}
			}

			h := *slot

			amount, err := strconv.ParseInt(row.Amount, 10, 64)
			if err != nil {
				return err
			}

			if amount > math.MaxInt64-h.Shares {
				return fmt.Errorf("13F total overflow in %s", row.Accession)
			}

			h.Shares += amount
			if h.ValueUSD != nil {
				*h.ValueUSD += row.Usd
			}

			if !slices.Contains(h.Classes, row.SecurityClass) {
				h.Classes = append(h.Classes, row.SecurityClass)
			}

			h.ClassConflict = conflictingClasses(h.Classes)
			if len(h.Filings) == 0 || h.Filings[len(h.Filings)-1].Accession != row.Accession {
				h.Filings = append(h.Filings, InvestorFiling{
					CIK: row.CIK, Name: row.Name, Accession: row.Accession,
					FormType: row.FormType, FilingDate: row.FilingDate, AmendmentType: row.AmendmentType,
				})
			}

			if row.OtherManagers != "" && row.OtherManagers != "0" || row.InvestmentDiscretion != "" && row.InvestmentDiscretion != "SOLE" {
				h.Shared = true
			}

			if row.AmendmentOverlap == 1 {
				h.AmendmentOverlap = true
			}
		}

		if err := s.add(current, prior, first.CurrentComplete == 1); err != nil {
			return err
		}
	}

	return nil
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
