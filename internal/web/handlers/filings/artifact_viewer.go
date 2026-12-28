package filings

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/web/components/artifactviewer"
)

// artifactViewer extracts one retained compound filing into its disposable
// artifact bundle and serves the existing document viewer from that bundle.
func (s *rawHandler) artifactViewer(w http.ResponseWriter, r *http.Request) {
	cik, accession, basePath, ok := artifactViewerTarget(r.URL.Path)
	if !ok {
		http.NotFound(w, r)

		return
	}

	rootPath := strings.TrimSuffix(basePath, "/")
	if r.URL.Path == rootPath {
		w.Header().Set("Location", basePath)
		w.WriteHeader(http.StatusMovedPermanently)

		return
	}

	if !strings.HasPrefix(r.URL.Path, basePath) {
		http.NotFound(w, r)

		return
	}

	filing, err := s.loadOrParseFiling(r, cik, accession)
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		if r.URL.Path == basePath && s.serveCachedSubmission(w, r, accession, err) {
			return
		}

		writeError(w, r, s.logger, err)

		return
	}

	source, err := s.files.resolveSourcePath(r.Context(), filing)
	if errors.Is(err, os.ErrNotExist) {
		s.writeRawUnavailable(w, r)

		return
	}

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	destination := filepath.Join(s.artifactsDir, cik, accession)

	s.artifactMu.Lock()

	handler, err := artifactviewer.Open(r.Context(), destination, filing.Metadata.CIK,
		filing.Metadata.Accession, filing, source)
	s.artifactMu.Unlock()

	if err != nil {
		if r.URL.Path == basePath && s.serveCachedSubmission(w, r, accession, err) {
			return
		}

		writeError(w, r, s.logger, err)

		return
	}

	request := r.Clone(r.Context())
	request.URL.Path = "/" + strings.TrimPrefix(r.URL.Path, basePath)

	handler.ServeHTTP(w, request)
}

func (s *rawHandler) serveCachedSubmission(w http.ResponseWriter, r *http.Request, accession string, cause error) bool {
	if r.Context().Err() != nil {
		return false
	}

	name := accession + ".txt"

	file, err := os.OpenInRoot(s.files.filingsDir, name)
	if err != nil {
		return false
	}

	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return false
	}

	if s.logger != nil {
		s.logger.WarnContext(r.Context(), "serving raw submission after viewer failure",
			"accession", accession, "error", cause)
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, info.ModTime(), file)

	return true
}

func artifactViewerTarget(path string) (string, string, string, bool) {
	parts := strings.SplitN(strings.TrimPrefix(path, artifactviewer.Route), "/", 3)
	if len(parts) < 2 {
		return "", "", "", false
	}

	cik := canonicalCIK(parts[0])

	accession := strings.TrimSpace(parts[1])
	if cik == "" || accession == "" || accession == "." || accession == ".." ||
		filepath.Base(accession) != accession {
		return "", "", "", false
	}

	basePath := artifactviewer.URL(cik, accession)

	return cik, accession, basePath, true
}
