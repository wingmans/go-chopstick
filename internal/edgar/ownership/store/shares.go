package store

import (
	"context"
	"math/big"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/parser"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

type shareFact struct {
	accession, instant, member, decimals string
	shares                               int64
}

func shareFacts(f *parser.ParsedFiling) []shareFact {
	shares := parser.QName{Namespace: "http://www.xbrl.org/2003/instance", Local: "shares"}

	var counts, components []shareFact

	issued := make(map[string][]shareFact)
	treasury := make(map[string][]shareFact)

	for _, x := range f.Instances {
		for _, fact := range x.Facts {
			q := fact.Concept

			gaap := strings.HasPrefix(q.Namespace, "http://fasb.org/us-gaap/")
			common := gaap && q.Local == "CommonStockSharesOutstanding"
			balance := gaap && (q.Local == "CommonStockSharesIssued" || q.Local == "TreasuryStockCommonShares")
			cover := q.Local == "EntityCommonStockSharesOutstanding" && strings.HasPrefix(q.Namespace, "http://xbrl.sec.gov/dei/")

			if fact.Nil || (!common && !cover && !balance) {
				continue
			}

			c, ok := x.Context(fact.ContextRef)
			if !ok || c.Entity != f.Metadata.CIK || c.Instant == "" {
				continue
			}

			if _, err := time.Parse(time.DateOnly, c.Instant); err != nil {
				continue
			}

			member, ok := shareMember(c.Dimensions, common)
			if !ok || (balance && member != "") {
				continue
			}

			unit, ok := x.Unit(fact.UnitRef)
			if !ok || len(unit.Measures) != 1 || unit.Measures[0] != shares {
				continue
			}

			value, ok := new(big.Rat).SetString(fact.Value)
			if !ok || !value.IsInt() || value.Sign() <= 0 || !value.Num().IsInt64() {
				continue
			}

			count := shareFact{f.Metadata.Accession, c.Instant, member, fact.Decimals, value.Num().Int64()}

			switch {
			case q.Local == "CommonStockSharesIssued":
				issued[c.Instant] = append(issued[c.Instant], count)
			case q.Local == "TreasuryStockCommonShares":
				treasury[c.Instant] = append(treasury[c.Instant], count)
			case len(c.Dimensions) == 1 && c.Dimensions[0].Axis.Local == equityComponent:
				components = append(components, count)
			default:
				counts = append(counts, count)
			}
		}
	}

	return append(counts, verifiedComponents(components, counts, issued, treasury)...)
}

// Some equity tables tag issued shares as outstanding. When treasury shares
// are reported, use the balance only to check an independently reported fact.
func verifiedComponents(components, counts []shareFact, issued, treasury map[string][]shareFact) []shareFact {
	if len(treasury) > 0 {
		return slices.DeleteFunc(components, func(c shareFact) bool {
			total, issuedOK := consistentCount(issued[c.instant])
			held, treasuryOK := consistentCount(treasury[c.instant])

			if !issuedOK || !treasuryOK || total.shares <= held.shares {
				return true
			}

			net := shareFact{shares: total.shares - held.shares}
			_, agrees := consistentCount([]shareFact{net, c})

			return !agrees
		})
	}

	// Keep disagreements for the normal conflict check, but do not extend
	// a discrepant series to dates where it is the only source.
	direct := make(map[string][]shareFact)

	for _, f := range counts {
		if f.member == "" {
			direct[f.instant] = append(direct[f.instant], f)
		}
	}

	for _, c := range components {
		if _, ok := consistentCount(append(direct[c.instant], c)); !ok {
			return slices.DeleteFunc(components, func(f shareFact) bool { return len(direct[f.instant]) == 0 })
		}
	}

	return components
}

const equityComponent = "StatementEquityComponentsAxis"

func shareMember(dimensions []parser.FactDimension, common bool) (string, bool) {
	const gaap = "http://fasb.org/us-gaap/"

	var (
		member string
		equity bool
	)

	for _, d := range dimensions {
		if !strings.HasPrefix(d.Axis.Namespace, gaap) || d.Member == nil {
			return "", false
		}

		switch d.Axis.Local {
		case equityComponent:
			if equity || !common || d.Member.Local != "CommonStockMember" || !strings.HasPrefix(d.Member.Namespace, gaap) {
				return "", false
			}

			equity = true
		case "StatementClassOfStockAxis":
			if member != "" || d.Member.Local == "" {
				return "", false
			}

			member = d.Member.Local
			if !strings.HasPrefix(d.Member.Namespace, gaap) {
				member = d.Member.Namespace + "#" + member
			}
		default:
			return "", false
		}
	}

	if !equity {
		return member, true
	}

	if member != "" {
		// A class breakdown beside the total rules out a generic count.
		// Keep it as evidence only, never as a single-axis class match.
		return "StatementEquityComponentsAxis#" + member, true
	}

	return "CommonStockMember", true
}

// ShareCount describes the denominator for one security and position period.
// A reason replaces the count when the evidence does not support a percentage.
type ShareCount struct {
	Period, Date, Accession, Decimals, Reason string
	Shares                                    int64
}

func (c ShareCount) Estimated() bool {
	return c.Date != "" && c.Date != c.Period
}

// PercentOut uses the position's own quarter, including for stale managers.
func (s *HolderSecurity) PercentOut(h InstitutionalHolder) string {
	for _, c := range s.Outstanding {
		if c.Period != h.Period || c.Shares <= 0 || c.Reason != "" || h.AmendmentOverlap || h.ClassConflict || h.Shares > c.Shares {
			continue
		}

		ratio := big.NewRat(h.Shares, c.Shares)
		value := ratio.Mul(ratio, big.NewRat(100, 1)).FloatString(4)

		if value == "0.0000" && h.Shares > 0 {
			value = "<0.0001"
		}

		if c.Estimated() {
			return value + "% est."
		}

		return value + "%"
	}

	return "—"
}

// AddOutstanding reads the issuer's financial filings once for both periods.
// A nil split calendar means an earlier observation cannot be verified.
func (s *Store) AddOutstanding(ctx context.Context, r *HolderReport, analysis *filingstore.Store, parsedDir string, splits []string) {
	if len(r.Securities) == 0 {
		return
	}

	facts, warning := issuerShareFacts(ctx, analysis, parsedDir, r.CIK, r.Previous)

	for i := range r.Securities {
		security := &r.Securities[i]
		security.Outstanding = nil

		for _, period := range []string{r.Period, r.Previous} {
			if !slices.ContainsFunc(security.Holders, func(h InstitutionalHolder) bool { return h.Period == period }) {
				continue
			}

			evidence, identifiers := security.Evidence, r.cusips
			if period == r.Previous {
				evidence, identifiers = security.PriorEvidence, r.priorCUSIPs
			}

			title := s.scheduleClass(ctx, evidence)

			count := ShareCount{Period: period, Reason: warning}
			if warning == "" {
				count = selectShareCount(facts, period, title, identifiers, splits)
			}

			security.flagClassConflicts(count, title)
			security.Outstanding = append(security.Outstanding, count)
		}
	}
}

func issuerShareFacts(ctx context.Context, analysis *filingstore.Store, parsedDir, cik, previous string) ([]shareFact, string) {
	if analysis == nil || parsedDir == "" {
		return nil, "Financial data unavailable"
	}

	views, err := analysis.ListFilingSummaries(ctx, filingstore.FilingFilter{CIKs: []string{cik}})
	if err != nil {
		return nil, "Financial filing index unavailable"
	}

	start, _ := time.Parse(time.DateOnly, previous)
	from := start.AddDate(0, 0, -90).Format("20060102")

	var facts []shareFact

	for _, view := range views {
		m := view.Metadata
		if m.FilingDate < from || view.Status != parser.ParseComplete ||
			!slices.Contains([]string{"10-K", "10-K/A", "10-Q", "10-Q/A"}, m.FormType) {
			continue
		}

		if ctx.Err() != nil {
			return nil, "Financial lookup cancelled"
		}

		f, err := parser.LoadParsedFiling(filepath.Join(parsedDir, cik, m.Accession, "filing.json"))
		if err != nil || f.Status != parser.ParseComplete || f.Metadata.CIK != cik || f.Metadata.Accession != m.Accession {
			return nil, "Cannot verify financial filing " + m.Accession
		}

		facts = append(facts, shareFacts(f)...)
	}

	if len(facts) == 0 {
		return nil, "No outstanding-share facts"
	}

	return facts, ""
}

// The shared security record can reflect later 13F labels. Read the original
// dated Schedule instead of inferring a class from those labels or a ticker.
func (s *Store) scheduleClass(ctx context.Context, evidence MappingEvidence) string {
	path, err := s.FilingSourcePath(ctx, evidence.Accession)
	if err != nil {
		return ""
	}

	f, err := ownership.Parse(ctx, path)
	if err != nil || f.Family != ownership.FamilyBeneficial || f.Accession != evidence.Accession ||
		f.FilingDate != evidence.FilingDate || len(f.Securities) != 1 {
		return ""
	}

	if !slices.ContainsFunc(f.Parties, func(p ownership.Party) bool {
		return p.Role == "issuer" && strings.TrimLeft(p.CIK, "0") == strings.TrimLeft(evidence.CIK, "0")
	}) {
		return ""
	}

	security := f.Securities[0]
	if security.CUSIP != evidence.CUSIP || len(security.AlternateCUSIPs) != 0 {
		return ""
	}

	return scheduleTitle(security.Title)
}

const parAmount = `\$(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?: [0-9]+/[0-9]+)?`

var parValue = regexp.MustCompile(`^(?:PAR VALUE ` + parAmount + `|` + parAmount + ` PAR VALUE)(?: PER SHARE)?$`)

func scheduleTitle(raw string) string {
	title, suffix, _ := strings.Cut(strings.ToUpper(raw), ",")
	if strings.Contains(suffix, "CLASS") {
		return ""
	}

	title = strings.Join(strings.Fields(title), " ")
	for _, end := range []string{" STOCK", " SHARES"} {
		base, tail, found := strings.Cut(title, end+" ")
		if !found {
			continue
		}

		tail = strings.TrimPrefix(tail, "- ")
		if strings.HasPrefix(tail, "(") && strings.HasSuffix(tail, ")") {
			tail = tail[1 : len(tail)-1]
		}

		if parValue.MatchString(tail) {
			return base + end
		}
	}

	return title
}

func selectShareCount(facts []shareFact, period, title string, identifiers int, splits []string) ShareCount {
	out := ShareCount{Period: period}
	end, _ := time.Parse(time.DateOnly, period)
	from := end.AddDate(0, 0, -90).Format(time.DateOnly)

	var candidates []shareFact

	for _, f := range facts {
		if f.instant < from || f.instant > period {
			continue
		}

		if title == "COMMON STOCK" || title == "ORDINARY SHARES" {
			if identifiers != 1 || (f.member != "" && f.member != "CommonStockMember") {
				out.Reason = "Ambiguous share class"

				return out
			}
		} else if !matchesStockClass(title, f.member) {
			continue
		}

		if f.instant > out.Date {
			candidates = nil
			out.Date = f.instant
		}

		if f.instant == out.Date {
			candidates = append(candidates, f)
		}
	}

	switch {
	case title == "":
		out.Reason = "Unverified Schedule class"
	case len(candidates) == 0:
		out.Reason = "No matching share count within 90 days"
	case out.Estimated() && splits == nil:
		out.Reason = "No split history for estimate"
	case slices.ContainsFunc(splits, func(date string) bool { return date > out.Date && date <= period }):
		out.Reason = "Split since share count"
	default:
		best, ok := consistentCount(candidates)
		if !ok {
			out.Reason = "Conflicting outstanding-share counts"

			return out
		}

		out.Shares, out.Accession, out.Decimals = best.shares, best.accession, best.decimals
	}

	return out
}

// A 13F label can disqualify that manager, never establish a class
// for other managers. With a generic Schedule and competing letters,
// neither letter wins. The usual single-CUSIP and XBRL checks still apply.
func (s *HolderSecurity) flagClassConflicts(count ShareCount, title string) {
	expected := stockClass(title)
	if expected == "" && (count.Shares == 0 || !s.competingClasses(count.Period)) {
		return
	}

	for i := range s.Holders {
		h := &s.Holders[i]
		if h.Period != count.Period {
			continue
		}

		for _, label := range h.Classes {
			class := stockClass(label)
			if class != "" && class != expected {
				s.ClassConflict = true
				h.ClassConflict = true
				h.Change = nil

				break
			}
		}
	}
}

func matchesStockClass(title, member string) bool {
	words := strings.Fields(title)
	if len(words) != 4 || words[0] != "CLASS" || len(words[1]) != 1 || words[3] != "STOCK" ||
		(words[2] != "COMMON" && words[2] != "CAPITAL") {
		return false
	}

	return member == "CommonClass"+words[1]+"Member" || member == "CapitalClass"+words[1]+"Member"
}

// XBRL values are already in shares. Negative decimals describe rounding.
func (f shareFact) roundingUnit() int64 {
	decimals, err := strconv.Atoi(f.decimals)
	if err != nil || decimals >= 0 || decimals < -18 {
		return 1
	}

	unit := int64(1)
	for range -decimals {
		unit *= 10
	}

	return unit
}

func consistentCount(facts []shareFact) (shareFact, bool) {
	if len(facts) == 0 {
		return shareFact{}, false
	}

	best := facts[0]
	for _, f := range facts[1:] {
		if f.roundingUnit() < best.roundingUnit() {
			best = f
		}
	}

	for _, f := range facts {
		difference := max(f.shares, best.shares) - min(f.shares, best.shares)
		if difference > f.roundingUnit()/2 || (difference != 0 && f.roundingUnit() == best.roundingUnit()) {
			return shareFact{}, false
		}
	}

	return best, true
}
