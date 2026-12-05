package filings

import (
	"context"
	"embed"
	"net/http"
	"os"
	"strings"

	filingview "wingman.com/chopstick/internal/edgar/filing"
	"wingman.com/chopstick/internal/web/ui"
)

const dashboardScriptPath = "/assets/dashboard.js"

//go:embed dashboard.js
var dashboardAssets embed.FS

// dashboardData prepares the data needed to render the dashboard page based on the current request.
func (s handler) dashboardData(r *http.Request) (DashboardView, error) {
	page := ui.Page{
		Title:      "EDGAR local filings",
		BodyClass:  "dashboard-page",
		ActivePath: ui.FilingsPath,
		UseHTMX:    true,
	}

	cik := strings.TrimSpace(r.URL.Query().Get("cik"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	formType := strings.TrimSpace(r.URL.Query().Get("form_type"))

	year := strings.TrimSpace(r.URL.Query().Get("year"))

	hasFilters := cik != "" || query != "" || formType != "" || year != ""
	if cik == "" && query == "" && formType == "" && year == "" {
		return DashboardView{
			Page: page, FilingCount: 0, Company: "", CIK: "", Query: "",
			FormType: "", Year: "", HasFilters: false, ReturnTo: "/",
			SetName: s.set.Name, SetAsOf: s.set.AsOf,
			Filings: []FilingSummary{},
		}, nil
	}

	stored, err := s.store.ListFilingViews(r.Context())
	if err != nil {
		return DashboardView{}, err
	}

	filings := s.summaryViewData(stored)

	queryCIKs := s.resolveQuery(query)
	filtered := make([]FilingSummary, 0, len(filings))
	company := ""

	selectedCIK := canonicalCIK(cik)
	if selectedCIK == "" && len(queryCIKs) == 1 {
		for match := range queryCIKs {
			selectedCIK = match
		}
	}

	for _, filing := range filings {
		if cik != "" && canonicalCIK(filing.CIK) != canonicalCIK(cik) {
			continue
		}

		if query != "" && len(queryCIKs) == 0 {
			continue
		}

		if len(queryCIKs) > 0 && !queryCIKs[canonicalCIK(filing.CIK)] {
			continue
		}

		if formType != "" && !strings.EqualFold(filing.FormType, formType) {
			continue
		}

		if year != "" && !strings.HasPrefix(filing.FilingDate, year) {
			continue
		}

		if company == "" {
			company = filing.Company
		}

		filtered = append(filtered, filing)
	}

	return DashboardView{
		Page: page, FilingCount: len(filtered), Company: company, CIK: selectedCIK,
		Query: query, FormType: formType, Year: year, SetName: s.set.Name,
		SetAsOf: s.set.AsOf, HasFilters: hasFilters, ReturnTo: r.URL.RequestURI(),
		Filings: filtered,
	}, nil
}

func (s handler) resolveQuery(query string) map[string]bool {
	if query == "" {
		return nil
	}

	if cik := canonicalCIK(query); cik != "" {
		return map[string]bool{cik: true}
	}

	matches := map[string]bool{}

	lowerQuery := strings.ToLower(query)
	for _, member := range s.set.Members {
		if strings.Contains(strings.ToLower(member.Ticker), lowerQuery) || strings.Contains(strings.ToLower(member.Name), lowerQuery) {
			matches[member.CIK] = true
		}
	}

	return matches
}

func (s handler) summaryViewData(stored []filingview.View) []FilingSummary {
	filings := make([]FilingSummary, 0, len(stored))
	for _, summary := range stored {
		meta := summary.Metadata
		cik := canonicalCIK(meta.CIK)

		filings = append(filings, FilingSummary{
			CIK:        meta.CIK,
			Ticker:     s.memberByCIK[cik].Ticker,
			Company:    meta.Company,
			Accession:  meta.Accession,
			FormType:   meta.FormType,
			FilingDate: meta.FilingDate,
			ReportDate: meta.ReportDate,
			Status:     summary.Counts.Status,
			Facts:      summary.Counts.Facts,
		})
	}

	return filings
}

func (s handler) companyHistory(ctx context.Context, cik string) (filingview.CompanyHistory, error) {
	views, err := s.store.ListFilingViews(ctx)
	if err != nil {
		return filingview.CompanyHistory{}, err
	}

	var companyViews []filingview.View

	for _, view := range views {
		if canonicalCIK(view.Metadata.CIK) == cik {
			companyViews = append(companyViews, view)
		}
	}

	if len(companyViews) == 0 {
		return filingview.CompanyHistory{}, os.ErrNotExist
	}

	return filingview.BuildCompanyHistory(companyViews, cik)
}
