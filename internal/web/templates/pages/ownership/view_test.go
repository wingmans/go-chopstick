package ownership

import (
	"strings"
	"testing"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

func TestCompanyPageHolderPercentages(t *testing.T) {
	t.Parallel()

	data := CompanyView{Available: true, Holders: ownershipstore.HolderReport{
		CIK: "0000000100", Period: "2026-09-30", Previous: "2026-06-30",
		Securities: []ownershipstore.HolderSecurity{{
			Managers: 1, Shares: 100,
			Outstanding: []ownershipstore.ShareCount{
				{Period: "2026-09-30", Date: "2026-09-30", Shares: 10000, Accession: "0000000100-26-000003"},
				{Period: "2026-06-30", Date: "2026-06-27", Shares: 20000, Accession: "0000000100-26-000002"},
			},
			Holders: []ownershipstore.InstitutionalHolder{
				{Period: "2026-09-30", Shares: 100},
				{Period: "2026-06-30", Shares: 100, Stale: true},
			},
		}},
	}}

	var page strings.Builder
	if err := CompanyPage(t.Context(), data).Render(t.Context(), &page); err != nil {
		t.Fatal(err)
	}

	for _, label := range []string{
		"% Out", "1.0000%", "0.5000% est.", "20,000 outstanding", "2026-06-27",
		"/viewer/0000000100/0000000100-26-000003/", "/viewer/0000000100/0000000100-26-000002/",
	} {
		if !strings.Contains(page.String(), label) {
			t.Errorf("missing %q", label)
		}
	}
}

func TestCompanyPageFormatsInsiderHoldings(t *testing.T) {
	t.Parallel()

	data := CompanyView{
		Available: true,
		Data: ownershipstore.CompanyOwnership{
			InsiderHoldings: []ownershipstore.CompanyInsiderHolding{
				{Amount: "50836.4151"},
				{Amount: "548091.427"},
				{Amount: "482058.5340"},
				{Amount: "51450"},
				{Amount: "-1234.5"},
				{Amount: "-0.49"},
				{Amount: "999.5"},
				{Amount: "Not reported"},
			},
		},
	}

	var page strings.Builder
	if err := CompanyPage(t.Context(), data).Render(t.Context(), &page); err != nil {
		t.Fatal(err)
	}

	for _, amount := range []string{"50,836", "548,091", "482,059", "51,450", "-1,235", "0", "1,000", "Not reported"} {
		if !strings.Contains(page.String(), `<td class="num">`+amount+`</td>`) {
			t.Errorf("insider holdings missing formatted amount %q", amount)
		}
	}
}
