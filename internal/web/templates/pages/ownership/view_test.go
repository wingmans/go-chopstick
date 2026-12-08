package ownership

import (
	"strings"
	"testing"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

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
