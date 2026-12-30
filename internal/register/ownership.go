package register

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"unicode"
	"wingmans/chopstick/internal/edgar/calendar"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/platform/ctxlog"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

type ownershipMapping struct {
	CUSIP, Status, Reason               string
	Security                            figiSecurity
	Listing                             secListing
	MIC, IdentifierSource, TickerSource string
	Evidence                            store.MappingEvidence
}

// MapOwnership previews the offline join. Only independently corroborated
// identifiers are eligible for insertion into Register.
func (r Register) MapOwnership(ctx context.Context, cache, ownershipDB string, apply, verbose bool, out io.Writer) error {
	c, err := readMappingCache(ctx, cache)
	if err != nil {
		return err
	}

	db, err := store.OpenReadOnly(ctx, ownershipDB)
	if err != nil {
		return store.SetupError(ownershipDB, err)
	}
	defer func() { _ = db.Close() }()

	evidence, err := db.MappingEvidence(ctx, c.Date)
	if err != nil {
		return err
	}

	rows := c.matchOwnership(evidence)
	if err := r.checkMappings(ctx, c, rows, apply); err != nil {
		return err
	}

	fmt.Fprintf(out, "OpenFIGI %s, SEC submissions %s, %d distinct 13F identifiers\n", c.Date, c.SECDate, len(rows))

	counts := make(map[string]int)

	if verbose {
		fmt.Fprintln(out, "CUSIP\tTicker\tCIK\tType\tShare class FIGI\tStatus\tReason\tSchedule accession")
	}

	verified := 0

	for _, row := range rows {
		if row.Status == Confirmed {
			verified++
		}

		counts[row.Status+" - "+row.Reason]++
		if verbose {
			fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.CUSIP, row.Security.Ticker,
				row.Listing.CIK, row.Security.SecurityType, row.Security.ShareClassFIGI, row.Status, row.Reason, row.Evidence.Accession)
		}
	}

	for _, label := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(out, "%6d  %s\n", counts[label], label)
	}

	if !apply {
		fmt.Fprintln(out, "Preview only. Use --apply to store verified mappings.")
	}

	_, err = fmt.Fprintf(out, "Reviewed %d distinct 13F identifiers, %d verified mappings\n", len(rows), verified)

	return err
}

func (c mappingCache) matchOwnership(evidence []store.MappingEvidence) []ownershipMapping {
	var rows []ownershipMapping

	for len(evidence) > 0 {
		n := 1
		for n < len(evidence) && evidence[n].CUSIP == evidence[0].CUSIP {
			n++
		}

		m := ownershipMapping{CUSIP: evidence[0].CUSIP}
		m.Status, m.Reason = c.matchIdentifier(&m, evidence[:n])
		rows = append(rows, m)
		evidence = evidence[n:]
	}

	// Two distinct identifiers for the same class may indicate a corporate
	// action. Never let input order decide which identifier gets stored.
	classes := make(map[string]int)

	for i, row := range rows {
		if row.Status != Confirmed && row.Status != Candidate {
			continue
		}

		class := row.Security.ShareClassFIGI
		if prev, ok := classes[class]; ok {
			rows[prev].Status, rows[prev].Reason = "conflict", "multiple identifiers for share class"
			rows[i].Status, rows[i].Reason = rows[prev].Status, rows[prev].Reason
		}

		classes[class] = i
	}

	return rows
}

func (c mappingCache) matchIdentifier(m *ownershipMapping, evidence []store.MappingEvidence) (string, string) {
	lookup, ok := c.Identifiers[m.CUSIP]
	switch {
	case !validIdentifier(m.CUSIP, 9) || m.CUSIP == "000000000":
		return Unresolved, "invalid or placeholder identifier"
	case !ok:
		return "uncached", "identifier"
	case len(lookup.Data) == 0:
		return Unresolved, "no US equity result"
	}

	m.IdentifierSource = lookup.Source

	var variant bool

	for _, item := range lookup.Data {
		if !validIdentifier(item.ShareClassFIGI, 12) || !validIdentifier(item.CompositeFIGI, 12) {
			return Unresolved, "missing or invalid FIGI"
		}

		if item.ShareClassFIGI != lookup.Data[0].ShareClassFIGI {
			return "conflict", "multiple share classes"
		}

		listings := c.Listings[item.Ticker]
		if len(listings) == 0 {
			variant = variant || len(c.Listings[strings.ReplaceAll(item.Ticker, "/", "-")]) > 0

			continue
		}

		if len(listings) != 1 || m.Listing.CIK != "" {
			return "conflict", "multiple SEC listings"
		}

		m.Listing, m.Security = listings[0], item
	}

	if m.Listing.CIK == "" {
		if variant {
			return Unresolved, "class spelling requires review"
		}

		if len(lookup.Data) == 1 {
			m.Security = lookup.Data[0]
		}

		return Unresolved, "no exact SEC listing"
	}

	check, ok := c.Tickers[m.Security.Ticker]
	if !ok {
		return "uncached", "ticker"
	}

	if len(check.Data) == 0 {
		return Unresolved, "no ticker result"
	}

	if len(check.Data) != 1 || check.Data[0] != m.Security {
		return "conflict", "ticker and identifier disagree"
	}

	m.TickerSource = check.Source
	m.MIC = listingMIC(m.Listing.Exchange)

	m.Evidence = evidence[0]
	for _, e := range evidence {
		if e.CIK != "" && e.CIK != m.Listing.CIK {
			m.Evidence = e

			return "conflict", "Schedule 13D/G issuer disagrees"
		}
	}

	switch {
	case m.MIC == "":
		return Unresolved, "unrecognized SEC exchange"
	case m.Evidence.CIK == "":
		return Candidate, "no Schedule 13D/G corroboration"
	case !issuerNamesAgree(m.Listing.Name, m.Security.Name):
		return Candidate, "issuer name requires review"
	default:
		return Confirmed, "Schedule 13D/G corroborated"
	}
}

func listingMIC(exchange string) string {
	switch exchange {
	case "Nasdaq":
		return "XNAS"
	case "NYSE":
		return "XNYS"
	case "NYSE American":
		return "XASE"
	case "NYSE Arca":
		return "ARCX"
	case "Cboe BZX":
		return "BATS"
	}

	return ""
}

// Names are a veto, never a way to link two issuers. Allow trailing
// corporate suffixes and class descriptions after two matching words.
func issuerNamesAgree(a, b string) bool {
	first := func(name string) string {
		words := strings.FieldsFunc(normalizeSearchText(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		if len(words) > 0 && words[0] == "the" {
			words = words[1:]
		}

		return strings.Join(words[:min(2, len(words))], " ")
	}
	left, right := first(a), first(b)

	return left != "" && left == right
}

// LoadInstitutionalHolders prepares the same split checks and share counts
// for the terminal and company page. Exact counts need no split history.
func (r Register) LoadInstitutionalHolders(ctx context.Context, db *store.Store, analysis *filingstore.Store,
	parsedDir, cik, quarter string,
) (store.HolderReport, error) {
	report, err := db.LoadInstitutionalHolders(ctx, cik, quarter)
	if err != nil || len(report.Securities) == 0 {
		return report, err
	}

	splits, err := r.CalendarReport(ctx, CalendarFilter{
		Company: report.CIK, Kind: calendar.StockSplit,
	}, 0, math.MaxInt)
	if ctx.Err() != nil {
		return store.HolderReport{}, ctx.Err()
	}

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		ctxlog.FromContext(ctx).WarnContext(ctx, "check holder stock splits", "error", err)

		report.ChangeWarning = "Could not check the split calendar. Share changes withheld."
	} else {
		report.ChangeWarning = splits.HolderChangeWarning(report)
	}

	if report.ChangeWarning != "" {
		for _, security := range report.Securities {
			for i := range security.Holders {
				security.Holders[i].Change = nil
			}
		}
	}

	report.AddOutstanding(ctx, analysis, parsedDir, splits.HolderSplitDates(report.CIK))

	return report, ctx.Err()
}

// HolderSplitDates includes the lookback before the older position date.
// An unavailable calendar is distinct from a calendar with no matching splits.
func (splits CalendarReport) HolderSplitDates(cik string) []string {
	if !splits.HasData {
		return nil
	}

	dates := []string{}

	for _, e := range splits.Entries {
		if e.CIK == cik && e.Status != "cancelled" && e.Status != "postponed" {
			dates = append(dates, e.Date)
		}
	}

	return dates
}

// HolderChangeWarning returns the reason to withhold changes, if any.
func (splits CalendarReport) HolderChangeWarning(r store.HolderReport) string {
	if !splits.HasData {
		return "No local split history. Share changes withheld."
	}

	for _, e := range splits.Entries {
		if e.CIK == r.CIK && e.Date > r.Previous && e.Date <= r.Period && e.Status != "cancelled" && e.Status != "postponed" {
			return fmt.Sprintf("Split requires review (%s). Share changes withheld.", e.Accession)
		}
	}

	return ""
}
