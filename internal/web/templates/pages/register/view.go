package register

import (
	"net/url"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/register"
	"wingmans/chopstick/internal/web/templates/base"
)

type View struct {
	Query, Ticker, SIC, ISIN, CIK, AsOf string
	All                                 bool
	Cleared                             bool
	Notice, LogoURL                     string
	Filer                               *register.Filer
	ProfileTickers                      []string
	FromIndex                           bool
	References                          []register.Reference
	Results                             []register.SearchResult
	Page, First                         int
	Previous, Next                      string
}

func (v View) URL(page int, cik, isin string) string {
	query := url.Values{"as_of": {v.AsOf}}
	if v.Query != "" || v.All {
		query.Set("q", v.Query)
	}

	if v.Ticker != "" {
		query.Set("ticker", v.Ticker)
	}

	if v.SIC != "" {
		query.Set("sic", v.SIC)
	}

	if page > 1 {
		query.Set("page", strconv.Itoa(page))
	}

	if cik != "" {
		query.Set("cik", cik)
	}

	if isin != "" {
		query.Set("isin", isin)
	}

	return base.RegisterPath + "?" + query.Encode()
}

func evidenceURL(source string) string {
	link, err := url.Parse(source)
	if err == nil && link.Scheme == "https" && link.Hostname() != "" && link.User == nil {
		return link.String()
	}

	return ""
}

func websiteURL(value string) string {
	link, err := url.Parse(value)
	if err == nil && (link.Scheme == "https" || link.Scheme == "http") && link.Hostname() != "" && link.User == nil {
		return link.String()
	}

	return ""
}

func listingNames(ref register.Reference) string {
	listings := make([]string, 0, len(ref.Listings))
	for _, listing := range ref.Listings {
		listings = append(listings, listing.Ticker+" ("+listing.MIC+")")
	}

	return strings.Join(listings, ", ")
}

func filerName(filer register.Filer) string {
	if filer.Name != "" {
		return filer.Name
	}

	return filer.CIK
}

func olderObservation(date, profileDate string) string {
	if date != profileDate {
		return date
	}

	return ""
}
