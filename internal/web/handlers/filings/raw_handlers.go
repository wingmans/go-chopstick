package filings

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"wingmans/chopstick/internal/edgar/parser"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/web/components/artifactviewer"
	"wingmans/chopstick/internal/web/response"

	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	filingpages "wingmans/chopstick/internal/web/templates/pages/filings"
)

type rawHandler struct {
	files        rawFiles
	ownership    *ownershipstore.Store
	artifactsDir string
	artifactMu   sync.Mutex
	logger       *slog.Logger
}

// RegisterRaw mounts the source inspector and artifact viewer.
func RegisterRaw(mux *http.ServeMux, parsedDir, filingsDir string, ownership *ownershipstore.Store, logger *slog.Logger) {
	page := &rawHandler{
		files: newRawFiles(parsedDir, filingsDir), ownership: ownership, logger: logger,
		artifactsDir: filepath.Join(filepath.Dir(parsedDir), "tmp", "artifacts"),
	}
	mux.HandleFunc("GET /debug/raw/api/filings/{cik}/{accession}", page.rawAPIFiling)
	mux.HandleFunc("GET /debug/raw/filings/{cik}/{accession}", page.rawInspector)
	mux.HandleFunc("GET /debug/raw/filings/{cik}/{accession}/documents/{document}", page.rawDocument)
	mux.HandleFunc("GET "+artifactviewer.Route, page.artifactViewer)
}

func (s *rawHandler) rawAPIFiling(w http.ResponseWriter, r *http.Request) {
	filing, err := s.loadOrParseFiling(r, r.PathValue("cik"), r.PathValue("accession"))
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
	filing, err := s.loadOrParseFiling(r, r.PathValue("cik"), r.PathValue("accession"))
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	data := filingpages.RawInspectorView{
		Filing: filing,
	}

	response.HTML(w, r, s.logger, http.StatusOK, filingpages.RawInspectorPage(r.Context(), data))
}

// rawDocument serves one source document from the optional raw inspector.
func (s *rawHandler) rawDocument(w http.ResponseWriter, r *http.Request) {
	filing, err := s.loadOrParseFiling(r, r.PathValue("cik"), r.PathValue("accession"))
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

	source, err := s.files.resolveSourcePath(r.Context(), filing)
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	file, err := os.Open(source) // #nosec G703 -- resolveSourcePath validates the
	// resolved path is inside the configured data directory.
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

func (s *rawHandler) loadOrParseFiling(r *http.Request, cik, accession string) (
	*parser.ParsedFiling, error,
) {
	cik, accession, err := normalizeFilingKey(cik, accession)
	if err != nil {
		return nil, err
	}

	filing, err := s.files.loadParsedFiling(r.Context(), cik, accession)
	if err == nil {
		path, err := s.files.resolveSourcePath(r.Context(), filing)
		if errors.Is(err, os.ErrNotExist) {
			// Metadata remains inspectable without the original submission.
			return filing, nil
		}

		if err != nil {
			return nil, err
		}

		matches, err := parser.SourceFingerprintMatches(r.Context(), path)
		if err != nil || matches {
			return filing, err
		}

		return parseRawSource(r.Context(), path, filing)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	path, err := sec.LocalFilingPath(s.files.filingsDir, accession+".txt")
	if err != nil {
		return nil, err
	}

	source := &parser.ParsedFiling{SourceBase: "filings", SourcePath: filepath.Base(path)}

	absolutePath, err := s.files.resolveSourcePath(r.Context(), source)
	if errors.Is(err, os.ErrNotExist) && s.ownership != nil {
		source.SourcePath, err = s.ownership.FilingSourcePath(r.Context(), accession)
		if err != nil {
			return nil, err
		}

		source.SourceBase = "absolute"
		absolutePath, err = s.files.resolveSourcePath(r.Context(), source)
	}

	if err != nil {
		return nil, err
	}

	return parseRawSource(r.Context(), absolutePath, source)
}

func parseRawSource(ctx context.Context, path string, source *parser.ParsedFiling) (*parser.ParsedFiling, error) {
	filing, err := parser.ParseSubmission(ctx, path)
	if err != nil {
		return nil, err
	}

	filing.SourceBase = source.SourceBase
	filing.SourcePath = source.SourcePath

	return filing, nil
}

func (s *rawHandler) writeRawUnavailable(w http.ResponseWriter, r *http.Request) {
	if s.logger != nil {
		s.logger.Debug("raw filing unavailable", "path", r.URL.Path)
	}

	http.Error(w, "raw filing unavailable", http.StatusNotFound)
}
