package ownership

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
)

type DirectoryView struct {
	SetName   string
	SetAsOf   string
	Query     string
	Members   []Member
	Investors []ownershipstore.Investor
	Available bool
}

func formatInteger(value int64) string {
	return groupDigits(strconv.FormatInt(value, 10))
}

func quantityLabel(positions []ownershipstore.InvestorPosition) string {
	for _, position := range positions {
		if position.AmountType != "SH" {
			return "quantity"
		}
	}

	return "shares"
}

func formatWeight(value, total int64) string {
	if total == 0 {
		return "—"
	}

	return fmt.Sprintf("%.2f%%", 100*float64(value)/float64(total))
}

func formatChange(position ownershipstore.InvestorPosition) string {
	if position.Prior == nil {
		return "—"
	}

	return formatDelta(position.Amount - *position.Prior)
}

func formatDelta(change int64) string {
	if change > 0 {
		return "+" + formatInteger(change)
	}

	return formatInteger(change)
}

type Member struct {
	CIK    string
	Ticker string
	Name   string
}

type CompanyView struct {
	Member        Member
	Holders       ownershipstore.HolderReport
	ChangeWarning string
	Data          ownershipstore.CompanyOwnership
	Coverage      []ownershipstore.Coverage
	Available     bool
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

	return groupDigits(rounded)
}

func groupDigits(rounded string) string {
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
