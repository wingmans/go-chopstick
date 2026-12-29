package filings

import (
	"sort"
	"time"
	"wingmans/chopstick/internal/edgar/parser"

	filingview "wingmans/chopstick/internal/edgar/filing"
	dividendview "wingmans/chopstick/internal/edgar/filing/dividend"
)

type FilingSummary struct {
	NeedsReview bool   `json:"-"`
	CIK         string `json:"cik"`
	Ticker      string `json:"ticker"`
	Company     string `json:"company"`
	Accession   string `json:"accession"`
	FormType    string `json:"form_type"`
	FilingDate  string `json:"filing_date"`
	ReportDate  string `json:"report_date"`
	Status      string `json:"status"`
	Facts       int    `json:"facts"`
	SourceURL   string `json:"source_url,omitempty"`
}

type DashboardView struct {
	ReviewOnly       bool            `json:"-"`
	FilingCount      int             `json:"filing_count"`
	Company          string          `json:"company"`
	CIK              string          `json:"cik"`
	Query            string          `json:"query"`
	FormType         string          `json:"-"`
	Year             string          `json:"-"`
	SetName          string          `json:"set_name"`
	SetAsOf          string          `json:"set_as_of"`
	HasFilters       bool            `json:"-"`
	Cleared          bool            `json:"-"`
	CatalogAvailable bool            `json:"-"`
	CatalogResults   bool            `json:"-"`
	ReturnTo         string          `json:"-"`
	Filings          []FilingSummary `json:"filings"`
}

type CompanyView struct {
	Title         string
	History       filingview.CompanyHistory
	Ticker        string
	Dividends     dividendview.View
	DividendTable DividendTable
	HasDividends  bool
}

type DividendTable struct {
	Years []string
	Rows  []DividendRow
}

type DividendRow struct {
	Label  string
	Values map[string][]string
}

type DetailView struct {
	ReviewKey     string
	Filing        *parser.ParsedFiling
	BackURL       string
	Summary       []filingview.SummaryGroup
	Statements    []filingview.StatementView
	Ratios        []filingview.RatioSeries
	Facts         int
	DocumentCount int
	InstanceCount int
	ContextCount  int
	Diagnostics   int
	Dividends     dividendview.View
	HasDividends  bool
}

type RawInspectorView struct {
	Filing *parser.ParsedFiling
}

func BuildDividendTable(view dividendview.View, years []string) DividendTable {
	rows := map[string]map[string][]string{}
	add := func(label, year, value string) {
		if year == "" || value == "" {
			return
		}

		if rows[label] == nil {
			rows[label] = map[string][]string{}
		}

		rows[label][year] = append(rows[label][year], value)
	}

	for _, event := range view.Events {
		year := dividendYear(event.DeclarationDate)
		value := formatFactValue(filingview.FactValue{Value: event.AmountPerShare},
			event.Currency+"/share") + "/share"

		if event.PayableDate != "" {
			value += " · payable " + event.PayableDate
		}

		add("Declared cash dividends", year, value)
	}

	for _, observation := range view.Observations {
		label := "Dividend observation"

		switch observation.Kind {
		case "cash_paid":
			label = "Common-stock cash dividends paid"
		case "per_share_declared":
			label = "Declared dividends per share"
		}

		unit := "USD"
		if observation.Kind == "per_share_declared" {
			unit = "USD/share"
		}

		add(label, dividendYear(observation.Period), formatFactValue(
			filingview.FactValue{Value: observation.Value}, unit))
	}

	labels := make([]string, 0, len(rows))
	for label := range rows {
		labels = append(labels, label)
	}

	sort.Strings(labels)

	result := DividendTable{Years: append([]string(nil), years...)}

	for _, label := range labels {
		result.Rows = append(result.Rows, DividendRow{
			Label: label, Values: rows[label],
		})
	}

	return result
}

func dividendYear(value string) string {
	if len(value) >= 4 && value[0] >= '0' && value[0] <= '9' &&
		value[1] >= '0' && value[1] <= '9' &&
		value[2] >= '0' && value[2] <= '9' &&
		value[3] >= '0' && value[3] <= '9' {
		return value[:4]
	}

	date, err := time.Parse("January 2, 2006", value)
	if err != nil {
		return ""
	}

	return date.Format("2006")
}
