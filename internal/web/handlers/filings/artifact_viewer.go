package filings

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"wingman.com/chopstick/internal/edgar/artifacts"
	"wingman.com/chopstick/internal/web/components/artifactviewer"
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

	var exists bool

	exists, err = artifacts.HasManifest(destination)
	if err == nil && !exists {
		_, err = artifacts.Extract(r.Context(), filing, source, destination,
			artifacts.Selection{All: true})
	}
	s.artifactMu.Unlock()

	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	handler, err := artifactviewer.Viewer(destination, filing.Metadata.CIK,
		filing.Metadata.Accession)
	if err != nil {
		writeError(w, r, s.logger, err)

		return
	}

	request := r.Clone(r.Context())
	request.URL.Path = "/" + strings.TrimPrefix(r.URL.Path, basePath)

	handler.ServeHTTP(w, request)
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
