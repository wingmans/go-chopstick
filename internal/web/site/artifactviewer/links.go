package artifactviewer

import "wingman.com/chopstick/internal/constituents"

// Route is the site path for viewing a retained filing bundle.
const Route = "/viewer/"

// URL returns the viewer path for the supplied filing.
func URL(cik, accession string) string {
	normalized, _ := constituents.NormalizeCIK(cik)

	return Route + normalized + "/" + accession + "/"
}
