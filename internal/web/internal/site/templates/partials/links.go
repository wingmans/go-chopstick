package partials

import (
	templpkg "github.com/a-h/templ"
	"wingman.com/chopstick/internal/constituents"
)

const ArtifactViewerRoute = "/viewer/"

func ArtifactViewerURL(cik, accession string) templpkg.SafeURL {
	normalized, _ := constituents.NormalizeCIK(cik)

	return templpkg.SafeURL(ArtifactViewerRoute + normalized + "/" + accession + "/")
}

func ShortAccession(accession string) string {
	if len(accession) <= 10 {
		return accession
	}

	return accession[len(accession)-10:]
}

func DashIfEmpty(value string) string {
	if value == "" {
		return "-"
	}

	return value
}
