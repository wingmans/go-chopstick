package main

import (
	"bytes"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/register"
)

func TestPrintHolders(t *testing.T) {
	change := int64(25)

	const (
		cik       = "0000000100"
		manager   = "0000000200"
		accession = "0000000200-26-000001"
	)

	report := store.HolderReport{
		CIK: cik, Period: "2026-09-30", Previous: "2026-06-30", Partial: true,
		Securities: []store.HolderSecurity{{
			Evidence: store.MappingEvidence{CUSIP: "123456789", Accession: "issuer-evidence"},
			Managers: 1, Shares: 125,
			Outstanding: []store.ShareCount{{
				Period: "2026-09-30", Date: "2026-09-26", Shares: 50000, Accession: "count-source",
			}},
			Holders: []store.InstitutionalHolder{{
				CIK: manager, Name: "Manager", Period: "2026-09-30", Shares: 125, Change: &change, Shared: true,
				Filings: []store.InvestorFiling{{CIK: manager, Accession: accession, FilingDate: "2026-11-10", FormType: "13F-HR"}},
			}},
		}},
	}

	var out bytes.Buffer

	calendar := register.CalendarReport{HasData: true}
	if err := printHolders(&out, report, calendar, true); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		"Partial coverage", "125 reported shares", "+25", "shared", "value mismatch", "2026-11-10",
		"Reported USD assumes the filer used the required units.",
		"% OUT", "0.2500% est.", "50000 shares outstanding as of 2026-09-26", "count-source",
		"/ownership/investors/" + manager, "/viewer/" + manager + "/" + accession + "/",
	} {
		if !strings.Contains(out.String(), expected) {
			t.Errorf("missing %q in %s", expected, out.String())
		}
	}

	calendar.Entries = []register.CalendarEntry{{CIK: cik, Date: "2026-08-01", Status: "occurred"}}
	for _, input := range []register.CalendarReport{calendar, {}} {
		out.Reset()

		if err := printHolders(&out, report, input, false); err != nil {
			t.Fatal(err)
		}

		if strings.Contains(out.String(), "+25") || !strings.Contains(out.String(), "changes withheld") {
			t.Fatalf("unverified change: %s", out.String())
		}
	}

	out.Reset()

	estimate := int64(1_250_000)
	holder := &report.Securities[0].Holders[0]
	holder.ValueUSD, holder.EstimatedUSD, holder.ScaleSuspect = &estimate, true, true

	if err := printHolders(&out, report, calendar, false); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "1250000 est.") || !strings.Contains(out.String(), "estimated USD (×1,000)") {
		t.Fatalf("missing USD estimate labels: %s", out.String())
	}
}
