package ownership

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/web/response"
	"wingmans/chopstick/internal/web/templates/base"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"

	ownershippages "wingmans/chopstick/internal/web/templates/pages/ownership"
)

type handler struct {
	store  *ownershipstore.Store
	set    constituents.Set
	logger *slog.Logger
}

// Register mounts company pages for the selected set and all local 13F managers.
func Register(mux *http.ServeMux, store *ownershipstore.Store, set constituents.Set, logger *slog.Logger) {
	page := handler{store: store, set: set, logger: logger}
	mux.HandleFunc("GET "+base.OwnershipPath, page.directory)
	mux.HandleFunc("GET "+base.OwnershipPath+"/companies/{cik}", page.company)
	mux.HandleFunc("GET "+base.OwnershipPath+"/investors/{cik}", page.investor)
}

func (s handler) directory(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	data := ownershippages.DirectoryView{
		SetName:   s.set.Name,
		SetAsOf:   s.set.AsOf,
		Query:     strings.TrimSpace(r.URL.Query().Get("q")),
		Available: s.store != nil,
	}

	if s.store != nil {
		investors, err := s.store.ListInvestors(r.Context(), query)
		if err != nil {
			response.Error(w, r, s.logger, http.StatusInternalServerError, "internal server error", err)

			return
		}

		data.Investors = investors
	}

	for _, member := range s.set.Members {
		if query != "" && !strings.Contains(strings.ToLower(member.CIK), query) &&
			!strings.Contains(strings.ToLower(member.Ticker), query) &&
			!strings.Contains(strings.ToLower(member.Name), query) {
			continue
		}

		data.Members = append(data.Members, ownershippages.Member{
			CIK: member.CIK, Ticker: member.Ticker, Name: member.Name,
		})
	}

	response.HTML(w, r, s.logger, http.StatusOK, ownershippages.DirectoryPage(r.Context(), data))
}

func (s handler) investor(w http.ResponseWriter, r *http.Request) {
	cik, err := constituents.NormalizeCIK(r.PathValue("cik"))
	if err != nil || s.store == nil {
		http.NotFound(w, r)

		return
	}

	report, err := s.store.LoadInvestorReport(r.Context(), cik)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		response.Error(w, r, s.logger, http.StatusInternalServerError, "internal server error", err)

		return
	}

	response.HTML(w, r, s.logger, http.StatusOK, ownershippages.InvestorPage(r.Context(), report))
}

func (s handler) company(w http.ResponseWriter, r *http.Request) {
	cik, err := constituents.NormalizeCIK(r.PathValue("cik"))
	if err != nil {
		http.NotFound(w, r)

		return
	}

	var member constituents.Member

	for _, candidate := range s.set.Members {
		if candidate.CIK == cik {
			member = candidate
		}
	}

	if member.CIK == "" {
		http.NotFound(w, r)

		return
	}

	data := ownershippages.CompanyView{
		Member: ownershippages.Member{
			CIK: member.CIK, Ticker: member.Ticker, Name: member.Name,
		},
		Available: s.store != nil,
	}

	if s.store != nil {
		data.Data, err = s.store.LoadCompanyOwnership(r.Context(), cik)
		if err != nil {
			response.Error(w, r, s.logger, http.StatusInternalServerError, "internal server error", err)

			return
		}

		data.Coverage, err = s.store.LatestCoverage(
			r.Context(), ownership.ParserVersion)
		if err != nil {
			response.Error(w, r, s.logger, http.StatusInternalServerError, "internal server error", err)

			return
		}
	}

	response.HTML(w, r, s.logger, http.StatusOK, ownershippages.CompanyPage(r.Context(), data))
}
