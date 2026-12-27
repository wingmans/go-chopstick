package store

import (
	"fmt"
	"math/big"
	"strings"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

// InvestorAction is either a dated market split or a reason to review a
// comparison. Review evidence always takes precedence over arithmetic.
type InvestorAction struct {
	Date, Symbol, Review   string
	Numerator, Denominator float64
}

func (p *InvestorPosition) unresolved(reason string) {
	p.Movement = "Unresolved"
	p.ActionNote = reason
	p.AdjustedPrior = nil
}

// Never join different identifiers by issuer or by name. Coincident additions
// and disappearances at one issuer are a reason to review both sides.
func (r *InvestorReport) checkIdentities(links []dbgen.ListInvestorIssuersRow) {
	issuers := make(map[string]dbgen.ListInvestorIssuersRow)
	for _, link := range links {
		if _, exists := issuers[link.CUSIP]; exists {
			link.CIK = ""
		}

		issuers[link.CUSIP] = link
	}

	seen := make(map[string]*InvestorPosition)
	missing := make(map[string][]*InvestorPosition)

	for side, rows := range [][]InvestorPosition{r.NoLongerReported, r.Positions} {
		for i := range rows {
			p := &rows[i]
			if p.AmountType != "SH" || p.PutCall != "" {
				continue
			}

			link, found := issuers[p.CUSIP]
			p.issuerCIK = link.CIK
			p.splitEligible = found && link.FirstFiled <= r.Previous.Date && link.Identifiers == 1

			switch {
			case len(p.CUSIP) != 9 || p.CUSIP == "000000000" || strings.Trim(p.CUSIP, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "":
				p.unresolved("Missing or invalid CUSIP")

				continue
			case found && link.CIK == "":
				p.unresolved("Conflicting issuer evidence")
			case conflictingClasses([]string{p.Class, p.PriorClass}):
				p.unresolved("Conflicting share classes")
			}

			if other := seen[p.CUSIP]; other != nil {
				other.unresolved("Multiple classes for one CUSIP")
				p.unresolved("Multiple classes for one CUSIP")
			}

			seen[p.CUSIP] = p

			if p.Prior != nil {
				continue
			}

			// A common CUSIP issuer prefix can veto a trade inference, but
			// cannot establish that the two share classes are equivalent.
			keys := []string{p.CUSIP[:6]}
			if p.issuerCIK != "" {
				keys = append(keys, p.issuerCIK)
			}

			for _, key := range keys {
				if side == 0 {
					missing[key] = append(missing[key], p)

					continue
				}

				for _, old := range missing[key] {
					old.unresolved("Possible identifier or class change")
					p.unresolved("Possible identifier or class change")
				}
			}
		}
	}
}

// ApplyActions changes only the comparison. Prior and Amount remain as filed.
func (r *InvestorReport) ApplyActions(byCIK map[string][]InvestorAction) {
	if !r.Current.QuantitiesComplete || !r.Previous.QuantitiesComplete {
		return
	}

	for _, rows := range [][]InvestorPosition{r.Positions, r.NoLongerReported} {
		for i := range rows {
			p := &rows[i]
			if p.issuerCIK == "" || p.Movement == "Unresolved" {
				continue
			}

			p.applyActions(byCIK[p.issuerCIK], r.Previous.Date, r.Current.Date)
		}
	}
}

func (p *InvestorPosition) applyActions(actions []InvestorAction, previous, period string) {
	var (
		notes    []string
		adjusted big.Rat
	)

	dates := make(map[string]bool)

	for _, a := range actions {
		if a.Date <= previous || a.Date > period {
			continue
		}

		if a.Review != "" {
			p.unresolved(a.Review + " · " + a.Date)

			return
		}

		if !p.splitEligible || p.Prior == nil || dates[a.Date] {
			p.unresolved("Split requires review · " + a.Date)

			return
		}

		dates[a.Date] = true

		n, d := int64(a.Numerator), int64(a.Denominator)
		if n <= 0 || d <= 0 || float64(n) != a.Numerator || float64(d) != a.Denominator {
			p.unresolved("Invalid split ratio · " + a.Date)

			return
		}

		if len(notes) == 0 {
			adjusted.SetInt64(*p.Prior)
		}

		adjusted.Mul(&adjusted, big.NewRat(n, d))
		notes = append(notes, fmt.Sprintf("%s %d-for-%d split · %s", a.Symbol, n, d, a.Date))
	}

	if len(notes) == 0 {
		return
	}

	if !adjusted.IsInt() || !adjusted.Num().IsInt64() {
		p.unresolved("No exact whole-share baseline · " + strings.Join(notes, ", "))

		return
	}

	baseline := adjusted.Num().Int64()
	p.AdjustedPrior = &baseline
	p.ActionNote = strings.Join(notes, ", ")
	p.compareAmount(baseline)
}

// Change returns nil when there is no reliable comparison baseline.
func (p *InvestorPosition) Change() *int64 {
	if p.Prior == nil || p.Movement == "Unresolved" {
		return nil
	}

	prior := p.Prior
	if p.AdjustedPrior != nil {
		prior = p.AdjustedPrior
	}

	return new(p.Amount - *prior)
}
