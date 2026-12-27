package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/components/artifactviewer"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

type ownershipHoldersCLI struct {
	CIK      string `help:"Issuer CIK."                                                       required:""`
	Quarter  string `help:"Quarter end (YYYY-MM-DD). Defaults to the last completed quarter."`
	Database string `default:"${ownership_db}"                                                help:"Ownership SQLite database." placeholder:"path"`
}

func (c *ownershipHoldersCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	db, err := store.OpenReadOnly(ctx, c.Database)
	if err != nil {
		return store.SetupError(c.Database, err)
	}
	defer func() { _ = db.Close() }()

	report, err := db.LoadInstitutionalHolders(ctx, c.CIK, c.Quarter)
	if err != nil {
		return err
	}

	splits, err := runtime.localRegister().HolderSplits(ctx, report)
	if err != nil {
		return err
	}

	if len(report.Securities) > 0 {
		analysis, err := filingstore.OpenReadOnly(ctx, runtime.DataDir.Path("analysis.db"))
		if err == nil {
			defer func() { _ = analysis.Close() }()
		}

		db.AddOutstanding(ctx, &report, analysis, runtime.DataDir.Path("parsed"), splits.HolderSplitDates(report.CIK))
	}

	return printHolders(os.Stdout, report, splits, runtime.Verbose)
}

func printHolders(out io.Writer, r store.HolderReport, splits register.CalendarReport, verbose bool) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "13F institutional holders for %s, quarter ended %s\n", strings.TrimSpace(r.Name+" CIK "+r.CIK), r.Period)

	if r.Partial {
		fmt.Fprintln(w, "Partial coverage. Counts and sums include only locally reported positions.")
	}

	if len(r.Ambiguous) > 0 {
		fmt.Fprintln(w, "Conflicting issuer evidence. Withheld CUSIPs", strings.Join(r.Ambiguous, ", "))
	}

	if len(r.Securities) == 0 {
		fmt.Fprintln(w, "No eligible holdings with dated issuer evidence in these two quarters.")

		return w.Flush()
	}

	warning := splits.HolderChangeWarning(r)
	if warning != "" {
		fmt.Fprintln(w, warning)
	}

	fmt.Fprintln(w, "Reported shares may overlap across managers or amendments.")
	fmt.Fprintln(w, "Reported USD assumes the filer used the required units.")
	fmt.Fprintf(w, "Changes compare reported shares with %s. Stale rows are excluded from totals.\n", r.Previous)

	for _, s := range r.Securities {
		fmt.Fprintf(w, "\nCUSIP %s   %d managers   %d reported shares   %d stale rows\n",
			s.Evidence.CUSIP, s.Managers, s.Shares, len(s.Holders)-s.Managers)
		fmt.Fprintf(w, "Issuer evidence %s (%s)\n", s.Evidence.Accession, s.Evidence.FilingDate)

		if s.ClassConflict {
			fmt.Fprintln(w, "Conflicting class descriptions. Review the source filings.")
		}

		for _, c := range s.Outstanding {
			if c.Reason != "" {
				fmt.Fprintf(w, "%s %% Out withheld. %s.\n", c.Period, c.Reason)

				continue
			}

			label := ""
			if c.Estimated() {
				label = " (estimate)"
			}

			fmt.Fprintf(w, "%s%s   %d shares outstanding as of %s   %s\n", c.Period, label, c.Shares, c.Date, c.Accession)
		}

		fmt.Fprintln(w, "MANAGER\tCIK\tSHARES\t% OUT\tCHANGE\tVALUE USD\tPERIOD\tFILED\tFLAGS")

		for _, h := range s.Holders {
			value, change := "-", "-"
			if h.ValueUSD != nil {
				value = strconv.FormatInt(*h.ValueUSD, 10)
				if h.EstimatedUSD {
					value += " est."
				}
			}

			if h.Change != nil && warning == "" {
				change = fmt.Sprintf("%+d", *h.Change)
			}

			latest := h.Filings[len(h.Filings)-1]
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
				h.Name, h.CIK, h.Shares, s.PercentOut(h), change, value, h.Period, latest.FilingDate, s.Flags(h))

			if verbose {
				fmt.Fprintf(w, "  /ownership/investors/%s   %s\n", h.CIK, strings.Join(h.Classes, ", "))

				for _, f := range h.Filings {
					fmt.Fprintf(w, "  %s %s %s %s\n", f.FilingDate, f.FormType, artifactviewer.URL(f.CIK, f.Accession), f.AmendmentType)
				}
			}
		}
	}

	return w.Flush()
}
