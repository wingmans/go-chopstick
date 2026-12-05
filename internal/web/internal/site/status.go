package site

import (
	"net/http"

	"wingman.com/chopstick/internal/web/internal/site/templates/base"
	statuspages "wingman.com/chopstick/internal/web/internal/site/templates/pages/status"
)

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	page := base.Page{
		Title:         "EDGAR status",
		ActiveSection: "status", UseHTMX: true,
	}

	ctx := r.Context()

	component := statuspages.Page(ctx, page, s.news != nil)
	if isWorkspaceRequest(r) {
		component = statuspages.Workspace(ctx, s.news != nil)
	}

	if err := component.Render(ctx, w); err != nil {
		s.writeError(w, err)
	}
}
