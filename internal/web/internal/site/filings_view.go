package site

import (
	"net/http"
	"strings"

	filingstore "wingman.com/chopstick/internal/web/internal/site/store"
	"wingman.com/chopstick/internal/web/internal/site/templates/base"
	filingpages "wingman.com/chopstick/internal/web/internal/site/templates/pages/filings"
)

// dashboardData prepares the data needed to render the dashboard page based on the current request.
func (s *Server) dashboardData(r *http.Request) (filingpages.DashboardView, error) {
	page := base.Page{
		Title:         "EDGAR local filings",
		BodyClass:     "dashboard-page",
		ActiveSection: "filings",
		UseHTMX:       true,
	}

	cik := strings.TrimSpace(r.URL.Query().Get("cik"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	formType := strings.TrimSpace(r.URL.Query().Get("form_type"))

	year := strings.TrimSpace(r.URL.Query().Get("year"))

	hasFilters := cik != "" || query != "" || formType != "" || year != ""
	if cik == "" && query == "" && formType == "" && year == "" {
		return filingpages.DashboardView{
			Page: page, FilingCount: 0, Company: "", CIK: "", Query: "",
			FormType: "", Year: "", HasFilters: false, ReturnTo: "/",
			SetName: s.setName, SetAsOf: s.setAsOf,
			Filings: []filingpages.FilingSummary{},
		}, nil
	}

	stored, err := s.store.ListSummaries(r.Context())
	if err != nil {
		return filingpages.DashboardView{}, err
	}

	filings := s.summaryViewData(stored)

	queryCIKs := s.resolveQuery(query)
	filtered := make([]filingpages.FilingSummary, 0, len(filings))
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

	return filingpages.DashboardView{
		Page: page, FilingCount: len(filtered), Company: company, CIK: selectedCIK,
		Query: query, FormType: formType, Year: year, SetName: s.setName,
		SetAsOf: s.setAsOf, HasFilters: hasFilters, ReturnTo: r.URL.RequestURI(),
		Filings: filtered,
	}, nil
}

func (s *Server) resolveQuery(query string) map[string]bool {
	if query == "" {
		return nil
	}

	if cik := canonicalCIK(query); cik != "" {
		return map[string]bool{cik: true}
	}

	matches := map[string]bool{}

	lowerQuery := strings.ToLower(query)
	for key, ciks := range s.memberByKey {
		if key == lowerQuery || strings.Contains(key, lowerQuery) {
			for _, cik := range ciks {
				matches[cik] = true
			}
		}
	}

	return matches
}

func (s *Server) summaryViewData(stored []filingstore.Summary) []filingpages.FilingSummary {
	filings := make([]filingpages.FilingSummary, 0, len(stored))
	for _, summary := range stored {
		cik := canonicalCIK(summary.CIK)
		filings = append(filings, filingpages.FilingSummary{
			CIK:        summary.CIK,
			Ticker:     s.memberByCIK[cik].Ticker,
			Company:    summary.Company,
			Accession:  summary.Accession,
			FormType:   summary.FormType,
			FilingDate: summary.FilingDate,
			ReportDate: summary.ReportDate,
			Status:     summary.Status,
			Facts:      summary.Facts,
		})
	}

	return filings
}
