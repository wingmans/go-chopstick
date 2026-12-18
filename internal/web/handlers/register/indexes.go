package register

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/response"

	pages "wingmans/chopstick/internal/web/templates/pages/register"
)

func (p registerPage) indexes(w http.ResponseWriter, r *http.Request) {
	view := pages.IndexView{Indexes: register.Indexes(), Query: strings.TrimSpace(r.URL.Query().Get("q"))}
	status := http.StatusOK

	if id := r.PathValue("index"); id != "" {
		var err error

		view.History, err = p.store.IndexHistory(r.Context(), id, r.URL.Query().Get("date"))
		switch {
		case err == nil:
			view.Companies = indexCompanies(view.History.Snapshot.Members, view.Query)
			for i, company := range view.Companies {
				view.Companies[i].LogoURL = p.logoURL(company.CIK)
			}
		case errors.Is(err, register.ErrIndexNotFound):
			status, view.Notice = http.StatusNotFound, err.Error()
		case errors.Is(err, register.ErrInput):
			status, view.Notice = http.StatusBadRequest, err.Error()
		default:
			status, view.Notice = http.StatusServiceUnavailable, err.Error()
			if p.logger != nil {
				p.logger.ErrorContext(r.Context(), "load index constituents", "error", err)
			}
		}
	}

	response.HTML(w, r, p.logger, status, pages.IndexPage(view))
}

func indexCompanies(members []constituents.Member, query string) []pages.IndexCompany {
	var companies []pages.IndexCompany

	byCIK := make(map[string]int)

	for _, member := range members {
		if member.CIK == "" {
			companies = append(companies, pages.IndexCompany{Name: member.Name, Tickers: []string{member.Ticker}})

			continue
		}

		i, found := byCIK[member.CIK]
		if !found {
			i = len(companies)
			byCIK[member.CIK] = i
			companies = append(companies, pages.IndexCompany{CIK: member.CIK, Name: member.Name})
		}

		companies[i].Tickers = append(companies[i].Tickers, member.Ticker)
	}

	nameQuery := strings.ToLower(query)
	tickerQuery := constituents.NormalizeTicker(query)
	companies = slices.DeleteFunc(companies, func(company pages.IndexCompany) bool {
		return query != "" && !strings.Contains(strings.ToLower(company.Name), nameQuery) &&
			!slices.ContainsFunc(company.Tickers, func(ticker string) bool { return strings.Contains(ticker, tickerQuery) })
	})
	slices.SortStableFunc(companies, func(a, b pages.IndexCompany) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return companies
}
