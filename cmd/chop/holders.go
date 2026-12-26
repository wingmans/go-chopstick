package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/components/artifactviewer"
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

	period := c.Quarter
	if period == "" {
		now := time.Now().UTC()
		period = time.Date(now.Year(), (now.Month()-1)/3*3+1, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}

	report, err := db.LoadInstitutionalHolders(ctx, c.CIK, period)
	if err != nil {
		return err
	}

	splits, err := runtime.localRegister().CalendarReport(ctx, register.CalendarFilter{
		Company: report.CIK, Kind: calendar.StockSplit, From: report.Previous,
	}, 0, math.MaxInt)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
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

	withhold := !splits.HasData
	if withhold {
		fmt.Fprintln(w, "No local split history. Share changes withheld.")
	}

	for _, e := range splits.Entries {
		if e.CIK == r.CIK && e.Date > r.Previous && e.Date <= r.Period && e.Status != "cancelled" && e.Status != "postponed" {
			fmt.Fprintf(w, "Split requires review (%s). Share changes withheld.\n", e.Accession)

			withhold = true

			break
		}
	}

	fmt.Fprintln(w, "Reported shares may overlap across managers or amendments.")
	fmt.Fprintf(w, "Changes compare reported shares with %s. Stale rows are excluded from totals.\n", r.Previous)

	for _, s := range r.Securities {
		fmt.Fprintf(w, "\nCUSIP %s   %d managers   %d reported shares   %d stale rows\n",
			s.Evidence.CUSIP, s.Managers, s.Shares, len(s.Holders)-s.Managers)
		fmt.Fprintf(w, "Issuer evidence %s (%s)\n", s.Evidence.Accession, s.Evidence.FilingDate)

		if s.ClassConflict {
			fmt.Fprintln(w, "Conflicting class descriptions. Review the source filings.")
		}

		fmt.Fprintln(w, "MANAGER\tCIK\tSHARES\tCHANGE\tREPORTED USD\tPERIOD\tFILED\tFLAGS")

		for _, h := range s.Holders {
			value, change := "-", "-"
			if h.ValueUSD != nil {
				value = strconv.FormatInt(*h.ValueUSD, 10)
			}

			if h.Change != nil && !withhold {
				change = fmt.Sprintf("%+d", *h.Change)
			}

			latest := h.Filings[len(h.Filings)-1]
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\n", h.Name, h.CIK, h.Shares, change, value, h.Period, latest.FilingDate, holderFlags(h))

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

func holderFlags(h store.InstitutionalHolder) string {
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

	if h.ValueUSD == nil {
		flags = append(flags, "value mismatch")
	}

	return strings.Join(flags, ", ")
}
