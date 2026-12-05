package filings

import (
	"net/url"
	"strconv"

	templpkg "github.com/a-h/templ"
	"wingman.com/chopstick/internal/edgar/parser"
)

func filingCompany(filers []parser.SubmissionFiler) string {
	if len(filers) == 0 {
		return "Unknown company"
	}

	return filers[0].Name
}

func rawDocumentURL(cik string, accession string, index int) templpkg.SafeURL {
	return templpkg.SafeURL("/debug/raw/filings/" + cik + "/" + accession +
		"/documents/" + strconv.Itoa(index))
}

func rawInspectorURL(cik string, accession string) templpkg.SafeURL {
	return templpkg.SafeURL("/debug/raw/filings/" + cik + "/" + accession)
}

func valueOrAll(value string) string {
	if value == "" {
		return "All"
	}

	return value
}

func statusClass(status string) string {
	if status == "partial" || status == "failed" {
		return "status-" + status
	}

	return ""
}

func filingDetailURL(filing FilingSummary, returnTo string) templpkg.SafeURL {
	return templpkg.SafeURL("/filings/" + filing.CIK + "/" +
		filing.Accession + "?return_to=" + url.QueryEscape(returnTo))
}
