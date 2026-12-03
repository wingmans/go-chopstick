package web

import (
	"net/http"

	"wingman.com/chopstick/internal/web/internal/site/artifactviewer"
)

// ArtifactHandler serves an extracted filing bundle for the operator CLI.
func ArtifactHandler(directory, cik, accession string) (http.Handler, error) {
	return artifactviewer.Viewer(directory, cik, accession)
}
