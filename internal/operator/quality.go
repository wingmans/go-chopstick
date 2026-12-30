package operator

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"wingmans/chopstick/internal/edgar/ownership/store"
)

type QualityOptions struct {
	CIK, Quarter, Issue string
	CSV, Verbose        bool
}

const (
	instructions = "https://www.sec.gov/files/form13f.pdf"
	guidance     = "https://www.sec.gov/rules-regulations/staff-guidance/frequently-asked-questions-about-form-13f"
	limitations  = "Local observations only. Price ratios are screening evidence. Check amendments and coverage before escalation."
)

func OwnershipQuality(ctx context.Context, db *store.Store, out io.Writer, opt QualityOptions) error {
	checks, err := db.FilingChecks(ctx, opt.CIK, opt.Quarter, opt.Verbose)
	if err != nil {
		return fmt.Errorf("review 13F filings: %w", err)
	}

	date := time.Now().UTC().Format(time.DateOnly)

	if opt.Issue != "" && opt.Issue != "all" {
		checks = slices.DeleteFunc(checks, func(c store.FilingCheck) bool { return !slices.Contains(c.Issues, opt.Issue) })
	}

	if opt.CSV {
		return qualityCSV(out, date, checks)
	}

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "13F disclosure review", date)
	fmt.Fprintln(w, limitations)

	if len(checks) == 0 {
		fmt.Fprintln(w, "0 matching filings.")

		return w.Flush()
	}

	if opt.CIK == "" && (opt.Issue == "" || opt.Issue == "all") {
		qualitySummary(w, checks)

		if !opt.Verbose {
			fmt.Fprintf(w, "%d filings reviewed\n", len(checks))

			return w.Flush()
		}
	}

	fmt.Fprintln(w, "\nPERIOD\tCIK\tMANAGER\tACCESSION\tSTATUS\tISSUES\tUSD")

	for _, c := range checks {
		if opt.CIK == "" && len(c.Issues) == 0 {
			continue
		}

		treatment := "-"
		if c.Selected == 1 {
			treatment = c.UsdTreatment
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c.ReportDate, c.CIK, c.Name, c.Accession, c.State, strings.Join(c.Issues, ", "), treatment)
	}

	if opt.CIK != "" {
		fmt.Fprintln(w, "\nForm 13F instructions", instructions)
		fmt.Fprintln(w, "SEC FAQs 36 and 58", guidance)

		for _, c := range checks {
			printFilingCheck(w, c)
		}
	}

	fmt.Fprintf(w, "%d filings reviewed\n", len(checks))

	return w.Flush()
}

// Counts describe current manager quarters. Multiple issues on the
// baseline and its additions still count once per category.
func qualitySummary(w io.Writer, checks []store.FilingCheck) {
	type counts struct {
		portfolios, local, withheld, estimated int
		issues                                 map[string]map[string]bool
	}

	periods := make(map[string]*counts)

	for _, c := range checks {
		if c.State == "superseded" {
			continue
		}

		period := c.ReportDate
		if period == "" {
			period = "unknown"
		}

		row := periods[period]
		if row == nil {
			row = &counts{issues: make(map[string]map[string]bool)}
			periods[period] = row
		}

		if c.State == "local" {
			row.local++

			continue
		}

		if c.Accession == c.BaselineAccession && c.Baseline == "holdings" {
			row.portfolios++

			switch c.UsdTreatment {
			case "estimated":
				row.estimated++
			case "withheld":
				row.withheld++
			}
		}

		for _, issue := range c.Issues {
			if row.issues[issue] == nil {
				row.issues[issue] = make(map[string]bool)
			}

			row.issues[issue][c.CIK] = true
		}
	}

	fmt.Fprintln(w, "\nPERIOD\tPORTFOLIOS\tEST.\tWITHHELD\tCOUNT\tVALUE\tSCALE\tORDER\tPLACEHOLDER\tDISCLOSURE\tGAP\tLOCAL FAILURES")

	for _, period := range slices.Sorted(maps.Keys(periods)) {
		row := periods[period]
		fmt.Fprintf(w, "%s\t%d\t%d\t%d", period, row.portfolios, row.estimated, row.withheld)

		for _, issue := range []string{"count", "value", "scale", "order", "placeholder", "disclosure", "gap"} {
			fmt.Fprintf(w, "\t%d", len(row.issues[issue]))
		}

		fmt.Fprintf(w, "\t%d\n", row.local)
	}

	fmt.Fprintln(w, "Issues can overlap. Check missing inputs with ownership status --verbose.")
}

func filingIndex(cik, accession string) string {
	if cik == "" || accession == "" {
		return ""
	}

	return "https://www.sec.gov/Archives/edgar/data/" + strings.TrimLeft(cik, "0") + "/" +
		strings.ReplaceAll(accession, "-", "") + "/" + accession + "-index.htm"
}

func printFilingCheck(w io.Writer, c store.FilingCheck) {
	fmt.Fprintf(w, "\n%s %s %s %s  filed %s  accepted %s\n", c.Accession, c.FormType, c.AmendmentType, c.ReportKind, c.FilingDate, c.AcceptedAt)
	fmt.Fprintln(w, filingIndex(c.CIK, c.Accession))

	if c.Diagnostic != "" {
		fmt.Fprintln(w, c.Diagnostic)
	}

	if c.Confidential == 1 {
		fmt.Fprintln(w, "Confidential omissions disclosed.")
	}

	if c.ReportingCIK != "" && c.Accession == c.BaselineAccession {
		fmt.Fprintln(w, "Reporting manager", c.ReportingCIK)

		if c.ReportingAccession == "" {
			fmt.Fprintln(w, "No holdings found locally for this reporting manager and quarter.")
		} else {
			fmt.Fprintln(w, filingIndex(c.ReportingCIK, c.ReportingAccession))
		}
	}

	if c.MissingSummary == 1 {
		fmt.Fprintln(w, "Missing filing summary.")
	}

	if c.UsdMultiplier != 0 && c.MissingSummary == 0 {
		fmt.Fprintf(w, "Entries %s filed, %d parsed. Value %s filed, %d summed, difference %s (filed units, USD factor %d).\n",
			c.EntryCount, c.ActualCount, c.TotalValue, c.ActualValue, c.Difference(), c.UsdMultiplier)
	}

	if c.ResolvedBy != "" {
		fmt.Fprintln(w, "Arithmetic discrepancy resolved by", c.ResolvedBy)
	}

	if c.Accession == c.BaselineAccession && c.Baseline == "holdings" {
		fmt.Fprintf(w, "Comparable CUSIPs %d, roughly 1,000x low %d, high %d.\n", c.Comparisons, c.LowMatches, c.HighMatches)
	}

	for _, e := range c.Evidence {
		fmt.Fprintf(w, "  %s %s  %d shares  %d USD  implied USD %.8g", e.CUSIP, e.Issuer, e.Shares, e.ValueUSD, e.Price)

		if e.Median > 0 {
			fmt.Fprintf(w, "  median %.8g  peer/subject %.8g  %s\n", e.Median, e.Median/e.Price, e.Comparison)
		} else {
			fmt.Fprintln(w, "  no reliable median")
		}

		for _, peer := range e.Peers {
			fmt.Fprintf(w, "    %s  %.8g  %s\n", peer.CIK, peer.Price, filingIndex(peer.CIK, peer.Accession))
		}
	}
}

func number(i int64) string { return strconv.FormatInt(i, 10) }

func qualityCSV(out io.Writer, date string, checks []store.FilingCheck) error {
	w := csv.NewWriter(out)

	header := []string{
		"review_date", "quarter", "cik", "manager", "accession", "form", "amendment", "filed", "accepted", "state", "issues",
		"resolved_by", "report_kind", "confidential_omissions", "baseline_accession", "reporting_cik", "reporting_accession",
		"filed_count", "parsed_count", "filed_value", "row_sum", "difference", "usd_multiplier", "portfolio_usd_treatment",
		"low_matches", "high_matches", "comparisons", "diagnostic", "filing_index", "instructions", "guidance", "limitations", "cusip", "issuer",
		"sources", "shares", "conventional_usd", "implied_usd", "median_usd", "peer_to_subject", "comparison",
		"peer_cik", "peer_accession", "peer_usd", "peer_index",
	}
	if err := w.Write(header); err != nil {
		return err
	}

	for _, c := range checks {
		var count, sum, multiplier, treatment, low, high, compared string
		if c.UsdMultiplier != 0 {
			count, sum, multiplier = number(c.ActualCount), number(c.ActualValue), number(c.UsdMultiplier)
		}

		if c.Selected == 1 {
			treatment, low, high, compared = c.UsdTreatment, number(c.LowMatches), number(c.HighMatches), number(c.Comparisons)
		}

		row := []string{
			date, c.ReportDate, c.CIK, c.Name, c.Accession, c.FormType, c.AmendmentType, c.FilingDate, c.AcceptedAt, c.State,
			strings.Join(c.Issues, " "), c.ResolvedBy, c.ReportKind, number(c.Confidential), c.BaselineAccession, c.ReportingCIK, c.ReportingAccession,
			c.EntryCount, count, c.TotalValue, sum, c.Difference(), multiplier, treatment, low, high, compared,
			c.Diagnostic, filingIndex(c.CIK, c.Accession), instructions, guidance, limitations,
		}

		if len(c.Evidence) == 0 {
			if err := w.Write(append(row, make([]string, len(header)-len(row))...)); err != nil {
				return err
			}
		}

		for _, e := range c.Evidence {
			f := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

			var median, ratio string
			if e.Median > 0 {
				median, ratio = f(e.Median), f(e.Median/e.Price)
			}

			line := append(slices.Clone(row), e.CUSIP, e.Issuer, e.Sources, number(e.Shares), number(e.ValueUSD),
				f(e.Price), median, ratio, e.Comparison)

			if len(e.Peers) == 0 {
				if err := w.Write(append(line, "", "", "", "")); err != nil {
					return err
				}
			}

			for _, peer := range e.Peers {
				if err := w.Write(append(line, peer.CIK, peer.Accession, f(peer.Price), filingIndex(peer.CIK, peer.Accession))); err != nil {
					return err
				}
			}
		}
	}

	w.Flush()

	return w.Error()
}
