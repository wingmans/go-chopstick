package filings

import (
	"context"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"wingmans/chopstick/internal/web/templates/base"

	filingview "wingmans/chopstick/internal/edgar/filing"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
	filingpages "wingmans/chopstick/internal/web/templates/pages/filings"
)

// dashboardData prepares the data needed to render the dashboard page based on the current request.
func (s handler) dashboardData(r *http.Request) (filingpages.DashboardView, error) {
	filters := r.URL.Query()

	cleared := filters.Get("clear") == "1"
	if cleared {
		filters = nil
	}

	cik := strings.TrimSpace(filters.Get("cik"))
	query := strings.TrimSpace(filters.Get("q"))
	formType := strings.TrimSpace(filters.Get("form_type"))
	year := strings.TrimSpace(filters.Get("year"))

	data := filingpages.DashboardView{
		Query: query, FormType: formType, Year: year,
		SetName: s.set.Name, SetAsOf: s.set.AsOf, ReturnTo: base.FilingsPath,
		ReviewOnly: filters.Get("review") == "1", Cleared: cleared,
		CatalogAvailable: s.catalog != nil, Filings: []filingpages.FilingSummary{},
	}
	if !data.ReviewOnly && cik == "" && query == "" && formType == "" && year == "" {
		return data, nil
	}

	data.HasFilters = true
	data.ReturnTo = r.URL.RequestURI()

	switch strings.ToUpper(formType) {
	case "S-1", "S-1/A":
		data.FormType = strings.ToUpper(formType)

		if !data.ReviewOnly {
			return s.catalogDashboardData(r.Context(), data, cik)
		}
	}

	queryCIKs := s.matchingCIKs(query)
	explicitCIK := canonicalCIK(cik)

	data.CIK = explicitCIK
	if data.CIK == "" && len(queryCIKs) == 1 {
		for match := range queryCIKs {
			data.CIK = match
		}
	}

	filter := filingstore.FilingFilter{ReviewOnly: data.ReviewOnly, FormType: strings.ToLower(formType), DatePrefix: year}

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

	members := s.set.MembersByCIK(query)

	for _, summary := range summaries {
		meta := summary.Metadata
		if data.Company == "" {
			data.Company = meta.Company
		}

		data.Filings = append(data.Filings, filingpages.FilingSummary{
			CIK: meta.CIK, Ticker: members[meta.CIK].Ticker,
			Company: meta.Company, Accession: meta.Accession,
			FormType: meta.FormType, FilingDate: meta.FilingDate,
			ReportDate: meta.ReportDate, NeedsReview: summary.NeedsReview, Status: summary.Status, Facts: summary.Facts,
		})
	}

	data.FilingCount = len(data.Filings)

	return data, nil
}

func (s handler) catalogFilter(cik, query string) (pollingstore.FilingFilter, bool) {
	filter := pollingstore.FilingFilter{CIK: canonicalCIK(cik), Query: query}
	if cik != "" && filter.CIK == "" {
		return filter, false
	}

	resolved := canonicalCIK(query)
	for _, member := range s.set.Members {
		if query != "" && strings.EqualFold(member.Ticker, query) {
			resolved = member.CIK

			break
		}
	}

	if resolved == "" {
		return filter, true
	}

	if filter.CIK != "" && filter.CIK != resolved {
		return filter, false
	}

	filter.CIK, filter.Query = resolved, ""

	return filter, true
}

func (s handler) catalogDashboardData(ctx context.Context, data filingpages.DashboardView, cik string) (filingpages.DashboardView, error) {
	data.CatalogResults = true
	if s.catalog == nil {
		return data, nil
	}

	filter, ok := s.catalogFilter(cik, data.Query)
	if !ok {
		return data, nil
	}

	filter.FormType = data.FormType

	if data.Year != "" {
		if len(data.Year) > 4 || strings.Trim(data.Year, "0123456789") != "" {
			return data, nil
		}

		digits := 4 - len(data.Year)
		filter.From = data.Year + strings.Repeat("0", digits) + "-01-01"
		filter.To = data.Year + strings.Repeat("9", digits) + "-12-31"
	}

	filings, err := s.catalog.ListFilings(ctx, filter)
	if err != nil {
		return filingpages.DashboardView{}, err
	}

	members := s.set.MembersByCIK(data.Query)

	data.CIK, data.FilingCount = canonicalCIK(filter.CIK), len(filings)
	for _, filing := range filings {
		data.Filings = append(data.Filings, filingpages.FilingSummary{
			CIK: filing.CIK, Ticker: members[filing.CIK].Ticker, Company: filing.CompanyName,
			Accession: filing.AccessionNumber, FormType: filing.FormType, FilingDate: filing.FilingDate,
			Status: "Catalog", SourceURL: filing.FilingURL,
		})
	}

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

	var originals []string

	if s.catalog != nil {
		records, err := s.catalog.ListFilings(ctx, pollingstore.FilingFilter{CIK: cik, FormType: "10-K"})
		if err != nil {
			return filingview.CompanyHistory{}, err
		}

		for _, record := range records {
			originals = append(originals, record.AccessionNumber)
		}
	}

	return filingview.BuildCompanyHistory(views, cik, originals...)
}
