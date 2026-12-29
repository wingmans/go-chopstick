package register

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

const (
	Confirmed  = "confirmed"
	Candidate  = "candidate"
	Conflict   = "conflicting candidates"
	Unresolved = "unresolved"
)

type Match struct {
	Association

	EntityName   string
	EntitySource string
	LEI          string
}

type filerLink struct {
	id, lei    string
	securities []Reference
	ambiguous  bool
}

func loadFiler(ctx context.Context, queries *dbgen.Queries, asOf, cik string) (Filer, error) {
	rows, err := queries.ListFilerObservationsAsOf(ctx, dbgen.ListFilerObservationsAsOfParams{CIK: cik, AsOf: asOf})
	if err != nil || len(rows) == 0 {
		return Filer{}, err
	}

	filer := filerFromRow(rows[0])

	filer.ID = "edgar-" + filer.CIK
	for _, row := range rows[1:] {
		filer.addObservation(filerFromRow(row))
	}

	profiles, err := listFilerProfileFields(ctx, queries, asOf, []string{cik})
	if err != nil {
		return Filer{}, err
	}

	if len(profiles) > 0 {
		profile := profiles[0]
		if filer.Website.Value != profile.Website {
			filer.Website = FilerValue{Value: profile.Website}
		}

		if filer.IRWebsite.Value != profile.IRWebsite {
			filer.IRWebsite = FilerValue{Value: profile.IRWebsite}
		}

		if filer.FiscalYearEnd.Value != profile.FiscalYearEnd {
			filer.FiscalYearEnd = FilerValue{Value: profile.FiscalYearEnd}
		}
	}

	return filer, nil
}

func filerFromRow(row dbgen.ListFilerObservationsAsOfRow) Filer {
	filer := Filer{
		CIK: row.CIK, Name: row.Name, ObservedOn: row.ObservedOn, Source: row.SourceURL,
		EntityType:    FilerValue{Value: row.EntityType.String},
		Phone:         FilerValue{Value: row.Phone.String},
		Website:       FilerValue{Value: row.Website.String},
		IRWebsite:     FilerValue{Value: row.IRWebsite.String},
		FiscalYearEnd: FilerValue{Value: row.FiscalYearEnd.String},
		SIC:           Industry{Code: row.SICCode.String, FiledTitle: row.SICLabel.String},
		Business: FilerAddress{
			Street1: row.BusinessStreet1.String, Street2: row.BusinessStreet2.String, City: row.BusinessCity.String,
			RegionCode: row.BusinessRegionCode.String, Region: row.BusinessRegion.String,
			PostalCode: row.BusinessPostalCode.String, Country: row.BusinessCountry.String,
		},
		Mailing: FilerAddress{
			Street1: row.MailingStreet1.String, Street2: row.MailingStreet2.String, City: row.MailingCity.String,
			RegionCode: row.MailingRegionCode.String, Region: row.MailingRegion.String,
			PostalCode: row.MailingPostalCode.String, Country: row.MailingCountry.String,
		},
	}
	for _, field := range []*FilerValue{&filer.EntityType, &filer.Phone, &filer.Website, &filer.IRWebsite, &filer.FiscalYearEnd} {
		if field.Value != "" {
			field.ObservedOn = row.ObservedOn
		}
	}

	for _, address := range []*FilerAddress{&filer.Business, &filer.Mailing} {
		if *address != (FilerAddress{}) {
			address.ObservedOn = row.ObservedOn
		}
	}

	if filer.SIC.Code != "" || filer.SIC.FiledTitle != "" {
		filer.SIC.ObservedOn = row.ObservedOn
	}

	return filer
}

func (f *Filer) addObservation(older Filer) {
	if f.Name == "" {
		f.Name = older.Name
	} else if older.Name != f.Name && older.Name != "" {
		f.Names = appendFilerName(f.Names, FilerName{Name: older.Name, ObservedOn: older.ObservedOn})
	}

	if f.EntityType.Value == "" {
		f.EntityType = older.EntityType
	}

	if f.Phone.Value == "" {
		f.Phone = older.Phone
	}

	if f.Website.Value == "" {
		f.Website = older.Website
	}

	if f.IRWebsite.Value == "" {
		f.IRWebsite = older.IRWebsite
	}

	if f.FiscalYearEnd.Value == "" {
		f.FiscalYearEnd = older.FiscalYearEnd
	}

	if f.Business.ObservedOn == "" {
		f.Business = older.Business
	}

	if f.Mailing.ObservedOn == "" {
		f.Mailing = older.Mailing
	}

	if f.SIC.Code == "" && older.SIC.Code != "" || f.SIC.ObservedOn == "" {
		f.SIC = older.SIC
	} else if f.SIC.Code == older.SIC.Code && f.SIC.FiledTitle == "" {
		f.SIC.FiledTitle = older.SIC.FiledTitle
	}
}

type Reference struct {
	Security

	UnderlyingISIN string
	Associations   []Match
	Listings       []Listing
}

func (r Reference) Status() string {
	candidates := make(map[string]string)
	conflict := false

	for _, association := range r.Associations {
		if association.CIK == "" {
			continue
		}

		if association.Status == Confirmed {
			return Confirmed
		}

		key := association.EntityID + ":" + association.CIK
		previous := candidates[association.Role]
		conflict = conflict || previous != "" && previous != key
		candidates[association.Role] = key
	}

	switch {
	case conflict:
		return Conflict
	case len(candidates) > 0:
		return Candidate
	default:
		return Unresolved
	}
}

type Securities struct {
	AsOf       string
	references []Reference
}

type Coverage struct {
	Total, Confirmed, Candidates, Conflicts, Unresolved int
}

func (s Securities) Coverage() Coverage {
	coverage := Coverage{Total: len(s.references)}
	for _, reference := range s.references {
		switch reference.Status() {
		case Confirmed:
			coverage.Confirmed++
		case Candidate:
			coverage.Candidates++
		case Conflict:
			coverage.Conflicts++
		case Unresolved:
			coverage.Unresolved++
		}
	}

	return coverage
}

func (s Securities) confirmedFilers() map[string]filerLink {
	links := make(map[string]filerLink)

	for _, reference := range s.references {
		for _, association := range reference.Associations {
			if association.CIK == "" || association.Status != Confirmed {
				continue
			}

			link := links[association.CIK]
			if link.id == "" {
				link.id, link.lei = association.EntityID, association.LEI
			}

			if link.id != association.EntityID {
				link.ambiguous = true
			}

			if len(link.securities) == 0 || link.securities[len(link.securities)-1].ID != reference.ID {
				link.securities = append(link.securities, reference)
			}

			links[association.CIK] = link
		}
	}

	for cik, link := range links {
		if link.ambiguous {
			delete(links, cik)
		}
	}

	return links
}

func (s Securities) searchTicker(ticker string) []Reference {
	return s.searchListings(func(candidate string) bool { return strings.EqualFold(ticker, candidate) })
}

func (s Securities) searchListings(matchesTicker func(string) bool) []Reference {
	var matches []Reference

	for _, ref := range s.references {
		if slices.ContainsFunc(ref.Listings, func(listing Listing) bool {
			return matchesTicker(listing.Ticker)
		}) {
			matches = append(matches, ref)
		}
	}

	companyName := func(ref Reference) string {
		if len(ref.Associations) == 0 {
			return ""
		}

		return normalizeSearchName(ref.Associations[0].EntityName)
	}

	slices.SortStableFunc(matches, func(a, b Reference) int {
		return strings.Compare(companyName(a), companyName(b))
	})

	return matches
}

// LoadSecurities returns securities and their relationships as of the given date.
func (r Register) LoadSecurities(ctx context.Context, asOfDate string) (Securities, error) {
	asOf, err := AsOf(asOfDate)

	result := Securities{AsOf: asOf}
	if err != nil {
		return result, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database)
	if err != nil {
		return result, setupError(err)
	}

	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}

	defer func() { _ = tx.Rollback() }()

	result, err = loadReferences(ctx, dbgen.New(tx), asOf)
	if err != nil {
		return result, err
	}

	return result, tx.Commit()
}

func loadReferences(ctx context.Context, queries *dbgen.Queries, asOf string) (Securities, error) {
	result := Securities{AsOf: asOf}

	references, err := loadSecurities(ctx, queries, asOf)
	if err != nil {
		return result, err
	}

	index := make(map[string]*Reference, len(references))
	for i := range references {
		index[references[i].ID] = &references[i]
	}

	if err := loadListings(ctx, queries, asOf, index); err != nil {
		return result, err
	}

	if err := loadAssociations(ctx, queries, asOf, index); err != nil {
		return result, err
	}

	result.references = references

	return result, nil
}

func loadSecurities(ctx context.Context, queries *dbgen.Queries, asOf string) ([]Reference, error) {
	rows, err := queries.ListSecuritiesAsOf(ctx, asOf)
	if err != nil {
		return nil, err
	}

	var references []Reference

	for _, row := range rows {
		entry := Reference{
			ID: row.ID, ISIN: row.ISIN.String, CUSIP: row.CUSIP, FIGI: row.FIGI,
			Kind: row.Kind, ShareClass: row.ShareClass, FirstSeen: row.FirstSeenOn, Source: row.Source,
			UnderlyingISIN: row.UnderlyingISIN,
		}
		if row.UnderlyingSecurityID.String != "" {
			entry.Underlying = &Underlying{
				SecurityID: row.UnderlyingSecurityID.String, UnderlyingUnits: int(row.UnderlyingUnits),
				DepositaryUnits: int(row.DepositaryUnits), Source: row.UnderlyingSource,
			}
		}

		references = append(references, entry)
	}

	return references, nil
}

func loadListings(ctx context.Context, queries *dbgen.Queries, asOf string, index map[string]*Reference) error {
	rows, err := queries.ListListingsAsOf(ctx, asOf)
	if err != nil {
		return err
	}

	for _, row := range rows {
		if reference := index[row.SecurityID]; reference != nil {
			reference.Listings = append(reference.Listings, listingFromRow(row))
		}
	}

	return nil
}

func listingFromRow(row dbgen.Listing) Listing {
	return Listing{
		ID: row.ID, SecurityID: row.SecurityID, Ticker: row.Ticker, MIC: row.MIC, FIGI: row.FIGI,
		From: row.ValidFrom, To: row.ValidTo, Source: row.Source, EndSource: row.EndSource,
	}
}

func loadListingHistory(ctx context.Context, queries *dbgen.Queries, asOf string, securities []Reference) ([]Reference, error) {
	history := slices.Clone(securities)
	for i := range history {
		rows, err := queries.ListListingHistoryAsOf(ctx, dbgen.ListListingHistoryAsOfParams{
			SecurityID: history[i].ID, AsOf: asOf,
		})
		if err != nil {
			return nil, err
		}

		history[i].Listings = make([]Listing, 0, len(rows))
		for _, row := range rows {
			history[i].Listings = append(history[i].Listings, listingFromRow(row))
		}
	}

	return history, nil
}

func loadAssociations(ctx context.Context, queries *dbgen.Queries, asOf string, index map[string]*Reference) error {
	rows, err := queries.ListAssociationsAsOf(ctx, asOf)
	if err != nil {
		return err
	}

	for _, row := range rows {
		if reference := index[row.SecurityID]; reference != nil {
			reference.Associations = append(reference.Associations, Match{
				ID: row.ID, SecurityID: row.SecurityID, EntityID: row.EntityID, CIK: row.CIK,
				Role: row.Role, Status: row.Status, VerifiedOn: row.VerifiedOn,
				From: row.ValidFrom, To: row.ValidTo, Source: row.Source, EndSource: row.EndSource,
				EntityName: row.EntityName, LEI: row.LEI, EntitySource: row.EntitySource,
			})
		}
	}

	return nil
}
