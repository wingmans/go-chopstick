package filings

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/edgar/parser"
	"wingman.com/chopstick/internal/web/http/response"
	"wingman.com/chopstick/internal/web/site/artifactviewer"
	"wingman.com/chopstick/internal/web/ui"
)

type rawHandler struct {
	files        rawFiles
	ownership    *ownershipstore.Store
	artifactsDir string
	artifactMu   sync.Mutex
	logger       *slog.Logger
}

// RegisterRaw mounts the source inspector and artifact viewer.
func RegisterRaw(mux *http.ServeMux, parsedDir string, ownership *ownershipstore.Store, logger *slog.Logger) {
	page := &rawHandler{
		files: newRawFiles(parsedDir), ownership: ownership, logger: logger,
		artifactsDir: filepath.Join(filepath.Dir(parsedDir), "tmp", "artifacts"),
	}
	mux.HandleFunc("GET /debug/raw/api/filings/{cik}/{accession}", page.rawAPIFiling)
	mux.HandleFunc("GET /debug/raw/filings/{cik}/{accession}", page.rawInspector)
	mux.HandleFunc("GET /debug/raw/filings/{cik}/{accession}/documents/{document}", page.rawDocument)
	mux.HandleFunc("GET "+artifactviewer.Route, page.artifactViewer)
}

func (s *rawHandler) rawAPIFiling(w http.ResponseWriter, r *http.Request) {
	filing, err := s.loadRawFiling(r, r.PathValue("cik"), r.PathValue("accession"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	response.JSON(w, r, s.logger, filing)
}

func (s *rawHandler) rawInspector(w http.ResponseWriter, r *http.Request) {
	filing, err := s.loadRawFiling(r, r.PathValue("cik"), r.PathValue("accession"))
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	data := RawInspectorView{
		Page: ui.Page{
			Title: "Raw Filing Inspector", BodyClass: "raw-page",
			ActivePath: ui.FilingsPath,
		},
		Filing: filing,
	}

	response.HTML(w, r, s.logger, http.StatusOK, RawInspectorPage(r.Context(), data))
}

// rawDocument serves one source document from the optional raw inspector.
func (s *rawHandler) rawDocument(w http.ResponseWriter, r *http.Request) {
	filing, err := s.loadRawFiling(r, r.PathValue("cik"), r.PathValue("accession"))
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	index, err := strconv.Atoi(r.PathValue("document"))
	if err != nil || index < 0 || index >= len(filing.Documents) {
		http.NotFound(w, r)

		return
	}

	document := filing.Documents[index]

	source, err := s.files.sourcePath(r.Context(), filing)
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	file, err := os.Open(source) // #nosec G703 -- SourcePath validates the
	// resolved path is inside the configured filings directory.
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	defer func() { _ = file.Close() }()

	if document.ContentLength <= 0 {
		http.NotFound(w, r)

		return
	}

	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(document.Filename)))
	http.ServeContent(w, r, filepath.Base(document.Filename), time.Time{},
		io.NewSectionReader(file, document.ContentOffset, document.ContentLength))
}

func (s *rawHandler) loadRawFiling(r *http.Request, cik, accession string) (
	*parser.ParsedFiling, error,
) {
	cik, accession, err := normalizeFilingKey(cik, accession)
	if err != nil {
		return nil, err
	}

	filing, err := s.files.loadFiling(r.Context(), cik, accession)
	if err == nil || !errors.Is(err, os.ErrNotExist) || s.ownership == nil {
		return filing, err
	}

	sourcePath, err := s.ownership.FilingSourcePath(r.Context(), accession)
	if err != nil {
		return nil, err
	}

	absolutePath, err := filepath.Abs(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("resolve ownership filing source: %w", err)
	}

	filing, err = parser.ParseSubmission(r.Context(), absolutePath)
	if err != nil {
		return nil, err
	}

	filing.SourceBase = "absolute"
	filing.SourcePath = absolutePath

	return filing, nil
}

func (s *rawHandler) writeRawUnavailable(w http.ResponseWriter, r *http.Request) {
	if s.logger != nil {
		s.logger.Debug("raw filing unavailable", "path", r.URL.Path)
	}

	http.Error(w, "raw filing unavailable", http.StatusNotFound)
}
