package filings

import (
	"context"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	"wingmans/chopstick/internal/web/templates/base"
	filingpages "wingmans/chopstick/internal/web/templates/pages/filings"
)

// dashboardData prepares the data needed to render the dashboard page based on the current request.
func (s handler) dashboardData(r *http.Request) (filingpages.DashboardView, error) {
	cik := strings.TrimSpace(r.URL.Query().Get("cik"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	formType := strings.TrimSpace(r.URL.Query().Get("form_type"))

	year := strings.TrimSpace(r.URL.Query().Get("year"))

	data := filingpages.DashboardView{
		Query: query, FormType: formType, Year: year,
		SetName: s.set.Name, SetAsOf: s.set.AsOf, ReturnTo: base.FilingsPath,
		Filings: []filingpages.FilingSummary{},
	}
	if cik == "" && query == "" && formType == "" && year == "" {
		return data, nil
	}

	data.HasFilters = true
	data.ReturnTo = r.URL.RequestURI()

	queryCIKs := s.matchingCIKs(query)
	explicitCIK := canonicalCIK(cik)

	data.CIK = explicitCIK
	if data.CIK == "" && len(queryCIKs) == 1 {
		for match := range queryCIKs {
			data.CIK = match
		}
	}

	filter := filingstore.FilingFilter{FormType: strings.ToLower(formType), DatePrefix: year}

	switch {
	case cik != "":
		if explicitCIK == "" || (query != "" && !queryCIKs[explicitCIK]) {
			return data, nil
		}

		filter.CIKs = []string{explicitCIK}
	case query != "":
		if len(queryCIKs) == 0 {
			return data, nil
		}

		filter.CIKs = slices.Collect(maps.Keys(queryCIKs))
	}

	summaries, err := s.store.ListFilingSummaries(r.Context(), filter)
	if err != nil {
		return filingpages.DashboardView{}, err
	}

	for _, summary := range summaries {
		meta := summary.Metadata
		if data.Company == "" {
			data.Company = meta.Company
		}

		data.Filings = append(data.Filings, filingpages.FilingSummary{
			CIK: meta.CIK, Ticker: s.memberByCIK[meta.CIK].Ticker,
			Company: meta.Company, Accession: meta.Accession,
			FormType: meta.FormType, FilingDate: meta.FilingDate,
			ReportDate: meta.ReportDate, Status: summary.Status, Facts: summary.Facts,
		})
	}

	data.FilingCount = len(data.Filings)

	return data, nil
}

func (s handler) matchingCIKs(query string) map[string]bool {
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

func (s handler) companyHistory(ctx context.Context, cik string) (filingview.CompanyHistory, error) {
	views, err := s.store.ListAnnualFilingViews(ctx, cik)
	if err != nil {
		return filingview.CompanyHistory{}, err
	}

	if len(views) == 0 {
		return filingview.CompanyHistory{}, os.ErrNotExist
	}

	return filingview.BuildCompanyHistory(views, cik)
}
