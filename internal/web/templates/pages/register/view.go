package register

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"wingman.com/chopstick/internal/register"
	"wingman.com/chopstick/internal/web/templates/base"
)

type View struct {
	Query, ISIN, CIK, Date string
	Ready                  bool
	Notice                 string
	Coverage               register.Coverage
	References             []register.Reference
	Batches                []register.BatchStatus
	Results                []Result
	First, Last, Total     int
	Previous, Next         string
}

type Result struct {
	Issuer, Security, Listings, ISIN, Status, URL string
}

func (v *View) SetResults(references []register.Reference, requestedPage string) {
	const pageSize = 25

	v.Total = len(references)
	if v.Total == 0 {
		return
	}

	page, _ := strconv.Atoi(requestedPage)
	lastPage := (v.Total-1)/pageSize + 1
	page = min(max(page, 1), lastPage)
	v.First = (page-1)*pageSize + 1
	v.Last = min(page*pageSize, v.Total)

	if page > 1 {
		v.Previous = v.searchURL(page-1, "")
	}

	if page < lastPage {
		v.Next = v.searchURL(page+1, "")
	}

	for _, ref := range references[v.First-1 : v.Last] {
		v.Results = append(v.Results, resultRow(ref, v.searchURL(page, ref.ISIN)))
	}
}

func (v *View) searchURL(page int, isin string) string {
	query := url.Values{"as_of": {v.Date}}
	if v.Query != "" {
		query.Set("q", v.Query)
	}

	if page > 1 {
		query.Set("page", strconv.Itoa(page))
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

func resultRow(ref register.Reference, href string) Result {
	var issuers []string
	for _, association := range ref.Associations {
		if !slices.Contains(issuers, association.EntityName) {
			issuers = append(issuers, association.EntityName)
		}
	}

	listings := make([]string, 0, len(ref.Listings))
	for _, listing := range ref.Listings {
		listings = append(listings, listing.Ticker+" ("+listing.MIC+")")
	}

	return Result{
		Issuer: strings.Join(issuers, ", "), Security: strings.TrimSpace(ref.Kind + " " + ref.ShareClass),
		Listings: strings.Join(listings, ", "), ISIN: ref.ISIN, Status: ref.Status(), URL: href,
	}
}
