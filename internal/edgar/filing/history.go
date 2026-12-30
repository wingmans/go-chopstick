package filing

import (
	"errors"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

const companyHistoryYears = 10

// CompanyHistory is a derived annual history for one CIK.
type CompanyHistory struct {
	MissingOriginals []string           `json:"missing_originals,omitempty"`
	CIK              string             `json:"cik"`
	Company          string             `json:"company"`
	Years            []string           `json:"years"`
	Statements       []HistoryStatement `json:"statements"`
}

type HistoryStatement struct {
	Title string       `json:"title"`
	Rows  []HistoryRow `json:"rows"`
}

type HistoryRow struct {
	Comparative map[string]bool      `json:"comparative,omitempty"`
	Warnings    map[string]string    `json:"warnings,omitempty"`
	Key         string               `json:"key"`
	Label       string               `json:"label"`
	Unit        string               `json:"unit"`
	Values      map[string]FactValue `json:"values"`
	Sources     map[string]string    `json:"sources"`
}

// RevenueGrowth compares consecutive fiscal years in this unit. A warning
// can leave an older figure visible while its replacement is under review.
func (row HistoryRow) RevenueGrowth(year string) string {
	if row.Key != "revenue" {
		return ""
	}

	fiscalYear, err := strconv.Atoi(year)
	if err != nil {
		return ""
	}

	prior := strconv.Itoa(fiscalYear - 1)
	if row.Warnings[year] != "" || row.Warnings[prior] != "" {
		return ""
	}

	current, ok := new(big.Rat).SetString(row.Values[year].Value)
	if !ok {
		return ""
	}

	base, ok := new(big.Rat).SetString(row.Values[prior].Value)
	if !ok || base.Sign() == 0 {
		return ""
	}

	change := new(big.Rat).Sub(current, base)
	change.Quo(change, base)
	change.Mul(change, big.NewRat(100, 1))

	return change.FloatString(2) + "%"
}

type historyCandidate struct {
	ReportDate string
	Derived    bool
	Problem    string
	Value      FactValue
	Accession  string
	FilingDate string
	Concept    string
}

type historyRows map[string]map[string][]*historyCandidate

// ResolvedUnit distinguishes available measures from missing unit references.
func ResolvedUnit(unit string) bool {
	return strings.TrimSpace(unit) != "" && !strings.HasPrefix(unit, "unknown:")
}

func historyProblem(view View, row FactSeries, value FactValue) string {
	if value.Nil || value.ContextRef == "" {
		return "missing fact or context"
	}

	if !ResolvedUnit(row.Unit) || (view.Counts.Status == "partial" && value.UnitRef == "") {
		return "missing unit evidence"
	}

	if _, ok := new(big.Rat).SetString(value.Value); !ok {
		return "invalid numeric value"
	}

	return ""
}

// BuildCompanyHistory combines annual values from local filing views.
// Choose the newest supported value for each year and retain newer conflicts.
func BuildCompanyHistory(views []View, cik string, catalog ...string) (CompanyHistory, error) {
	if strings.TrimSpace(cik) == "" {
		return CompanyHistory{}, errors.New("company history CIK is empty")
	}

	taxonomy, err := LoadTaxonomy("")
	if err != nil {
		return CompanyHistory{}, err
	}

	cik = historyCIK(cik)
	rowsByStatement := map[string]historyRows{}
	company := ""
	local := map[string]bool{}

	for _, view := range views {
		if historyCIK(view.Metadata.CIK) != cik ||
			(view.Metadata.FormType != "10-K" && view.Metadata.FormType != "10-K/A") {
			continue
		}

		local[view.Metadata.Accession] = true
		if company == "" {
			company = view.Metadata.Company
		}

		for _, statement := range []StatementView{
			view.Statements.Income, view.Statements.Balance, view.Statements.CashFlow,
		} {
			for _, group := range statement.Groups {
				if !historyGroupAllowed(group.Title) {
					continue
				}

				if rowsByStatement[statement.Title] == nil {
					rowsByStatement[statement.Title] = historyRows{}
				}

				for _, row := range group.Rows {
					rowKey := row.Key + "\x00" + row.Unit
					if rowsByStatement[statement.Title][rowKey] == nil {
						rowsByStatement[statement.Title][rowKey] = map[string][]*historyCandidate{}
					}

					for period, value := range row.Values {
						year := historyYear(period)
						if year == "" {
							continue
						}

						candidate := &historyCandidate{
							Value: value, Accession: view.Metadata.Accession,
							ReportDate: view.Metadata.ReportDate, Derived: row.Namespace == "derived",
							Problem:    historyProblem(view, row, value),
							FilingDate: view.Metadata.FilingDate, Concept: row.Concept,
						}

						values := rowsByStatement[statement.Title][rowKey]
						values[year] = append(values[year], candidate)
					}
				}
			}
		}
	}

	years := historyYears(rowsByStatement)
	if len(years) > companyHistoryYears {
		years = years[:companyHistoryYears]
	}

	result := CompanyHistory{
		CIK: cik, Company: company, Years: years, Statements: []HistoryStatement{},
	}

	for _, accession := range catalog {
		if !local[accession] {
			result.MissingOriginals = append(result.MissingOriginals, accession)
		}
	}

	for _, title := range []string{"Income statement", "Balance sheet", "Cash flow"} {
		statement := rowsByStatement[title]

		rows := make([]HistoryRow, 0, len(statement))
		for key, values := range statement {
			parts := strings.SplitN(key, "\x00", 2)

			row := HistoryRow{
				Key: parts[0], Label: historyMetricLabel(taxonomy, parts[0]), Unit: "",
				Values: map[string]FactValue{}, Sources: map[string]string{}, Warnings: map[string]string{}, Comparative: map[string]bool{},
			}
			if len(parts) == 2 {
				row.Unit = parts[1]
			}

			for _, year := range years {
				candidates := values[year]
				sort.Slice(candidates, func(i, j int) bool { return newerHistoryCandidate(candidates[i], candidates[j]) })

				for _, candidate := range candidates {
					if candidate.Problem != "" {
						if row.Warnings[year] == "" {
							row.Warnings[year] = "Unverified " + candidate.Accession + " · " + candidate.Problem
						}

						continue
					}

					if candidate.Derived && disputedOperand(statement, row.Key, row.Unit, year, candidate) {
						row.Warnings[year] = "Calculation withheld pending review"

						continue
					}

					row.Values[year] = candidate.Value
					row.Sources[year] = candidate.Accession
					row.Comparative[year] = len(candidate.ReportDate) >= 4 && candidate.ReportDate[:4] > year

					break
				}
			}

			rows = append(rows, row)
		}

		sort.Slice(rows, func(i, j int) bool { return rows[i].Label < rows[j].Label })
		result.Statements = append(result.Statements,
			HistoryStatement{Title: title, Rows: rows})
	}

	return result, nil
}

func disputedOperand(statement historyRows, key, unit, year string, derived *historyCandidate) bool {
	keys := []string{"equity_including_noncontrolling_interest"}
	if key == "liabilities" {
		keys = append(keys, "liabilities_and_equity", "equity")
	}

	for _, operand := range keys {
		for _, candidate := range statement[operand+"\x00"+unit][year] {
			if candidate.Problem != "" && (candidate.Accession == derived.Accession || newerHistoryCandidate(candidate, derived)) {
				return true
			}
		}
	}

	return false
}

// historyCIK normalizes a CIK value by trimming leading zeros and whitespace.
func historyCIK(value string) string {
	value = strings.TrimLeft(strings.TrimSpace(value), "0")
	if value == "" {
		return "0"
	}

	return value
}

// historyMetricLabel returns the human-readable label for a given metric key.
func historyMetricLabel(taxonomy Taxonomy, key string) string {
	for _, metric := range taxonomy.Metrics {
		if metric.Key == key {
			return metric.Label
		}
	}

	return key
}

// historyGroupAllowed checks if a group title is allowed in the history.
func historyGroupAllowed(title string) bool {
	return title == "Fiscal year" || title == "Instant"
}

// historyYear extracts the year from a period string, handling both fiscal year and instant periods.
func historyYear(period string) string {
	if !strings.HasPrefix(period, "FY") || len(period) != 6 {
		if len(period) >= 4 && period[0] >= '0' && period[0] <= '9' {
			return period[:4]
		}

		return ""
	}

	return period[2:]
}

// historyYears collects all unique years from the given rows and returns them sorted in descending order.
func historyYears(rows map[string]historyRows) []string {
	seen := map[string]struct{}{}

	for _, statement := range rows {
		for _, row := range statement {
			for year := range row {
				seen[year] = struct{}{}
			}
		}
	}

	years := make([]string, 0, len(seen))
	for year := range seen {
		years = append(years, year)
	}

	sort.Sort(sort.Reverse(sort.StringSlice(years)))

	return years
}

// newerHistoryCandidate determines if the candidate is newer than the current history candidate.
func newerHistoryCandidate(candidate, current *historyCandidate) bool {
	if candidate.FilingDate != current.FilingDate {
		return candidate.FilingDate > current.FilingDate
	}

	if candidate.Accession != current.Accession {
		return candidate.Accession > current.Accession
	}

	return candidate.Concept < current.Concept
}
