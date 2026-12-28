package operator

import (
	"bytes"
	"strings"
	"testing"
	"wingmans/chopstick/internal/edgar/ownership/store"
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
			Evidence: store.HolderEvidence{CUSIP: "123456789", Accession: "issuer-evidence"},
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

	if err := PrintHolders(&out, report, true); err != nil {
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

	out.Reset()

	report.ChangeWarning = "No local split history. Share changes withheld."
	report.Securities[0].Holders[0].Change = nil

	if err := PrintHolders(&out, report, false); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), report.ChangeWarning) || strings.Contains(out.String(), "/viewer/") {
		t.Fatalf("non-verbose report: %s", out.String())
	}

	out.Reset()

	estimate := int64(1_250_000)
	holder := &report.Securities[0].Holders[0]
	holder.ValueUSD, holder.EstimatedUSD, holder.ScaleSuspect = &estimate, true, true

	if err := PrintHolders(&out, report, false); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "1250000 est.") || !strings.Contains(out.String(), "estimated USD (×1,000)") {
		t.Fatalf("missing USD estimate labels: %s", out.String())
	}
}
