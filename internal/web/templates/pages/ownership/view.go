package ownership

import (
	"math/big"
	"strings"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

type DirectoryView struct {
	SetName   string
	SetAsOf   string
	Query     string
	Members   []Member
	Available bool
}

type Member struct {
	CIK    string
	Ticker string
	Name   string
}

type CompanyView struct {
	Member    Member
	Data      ownershipstore.CompanyOwnership
	Coverage  []ownershipstore.Coverage
	Available bool
}

func formatHoldingAmount(amount string) string {
	if strings.Trim(amount, "+-0123456789.") != "" {
		return amount
	}

	number, ok := new(big.Rat).SetString(amount)
	if !ok {
		return amount
	}

	rounded := number.FloatString(0)
	if rounded == "-0" {
		return "0"
	}

	digits := strings.TrimPrefix(rounded, "-")
	if len(digits) <= 3 {
		return rounded
	}

	var formatted strings.Builder

	formatted.WriteString(rounded[:len(rounded)-len(digits)])

	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			formatted.WriteByte(',')
		}

		formatted.WriteByte(digits[i])
	}

	return formatted.String()
}
