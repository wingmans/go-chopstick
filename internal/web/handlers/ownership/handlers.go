package ownership

import (
	"log/slog"
	"net/http"
	"strings"

	"wingman.com/chopstick/internal/constituents"
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/web/response"
	"wingman.com/chopstick/internal/web/templates/base"

	"wingman.com/chopstick/internal/edgar/ownership"
	ownershippages "wingman.com/chopstick/internal/web/templates/pages/ownership"
)

type handler struct {
	store  *ownershipstore.Store
	set    constituents.Set
	logger *slog.Logger
}

// Register mounts the directory and company pages for the selected set.
func Register(mux *http.ServeMux, store *ownershipstore.Store, set constituents.Set, logger *slog.Logger) {
	page := handler{store: store, set: set, logger: logger}
	mux.HandleFunc("GET "+base.OwnershipPath, page.directory)
	mux.HandleFunc("GET "+base.OwnershipPath+"/companies/{cik}", page.company)
}

func (s handler) directory(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	data := ownershippages.DirectoryView{
		SetName:   s.set.Name,
		SetAsOf:   s.set.AsOf,
		Query:     strings.TrimSpace(r.URL.Query().Get("q")),
		Available: s.store != nil,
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
