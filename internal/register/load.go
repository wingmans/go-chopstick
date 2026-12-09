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

func (s Securities) searchIdentifiers(query string) []Reference {
	var matches []Reference

	for _, ref := range s.references {
		if strings.EqualFold(query, ref.ISIN) || strings.EqualFold(query, ref.CUSIP) || strings.EqualFold(query, ref.FIGI) ||
			slices.ContainsFunc(ref.Listings, func(listing Listing) bool {
				return strings.EqualFold(query, listing.Ticker) || strings.EqualFold(query, listing.FIGI)
			}) {
			matches = append(matches, ref)
		}
	}

	return matches
}

// Read directly from the cursor to avoid collecting all filer rows in a slice.
const filerObservations = `
SELECT f.cik, f.observed_on, f.name, i.source_url,
       coalesce(f.entity_type, ''), coalesce(f.phone, ''), coalesce(f.website, ''),
       coalesce(f.ir_website, ''), coalesce(f.sic_code, ''), coalesce(f.sic_label, ''),
       coalesce(f.business_street1, ''), coalesce(f.business_street2, ''), coalesce(f.business_city, ''),
       coalesce(f.business_region_code, ''), coalesce(f.business_region, ''),
       coalesce(f.business_postal_code, ''), coalesce(f.business_country, ''),
       coalesce(f.mailing_street1, ''), coalesce(f.mailing_street2, ''), coalesce(f.mailing_city, ''),
       coalesce(f.mailing_region_code, ''), coalesce(f.mailing_region, ''),
       coalesce(f.mailing_postal_code, ''), coalesce(f.mailing_country, '')
FROM filers f
JOIN imports i ON i.source = 'submissions' AND i.observed_on = f.observed_on
WHERE i.imported_at IS NOT NULL AND f.observed_on <= ? AND f.cik BETWEEN ? AND ?
ORDER BY f.cik, f.observed_on DESC`

func loadFilers(ctx context.Context, db *sql.DB, asOf, firstCIK, lastCIK string, visit func(Filer) error) error {
	rows, err := db.QueryContext(ctx, filerObservations, asOf, firstCIK, lastCIK)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	var filer Filer

	for rows.Next() {
		observation, err := scanFiler(rows)
		if err != nil {
			return err
		}

		if filer.CIK != observation.CIK {
			if filer.CIK != "" {
				if err := visit(filer); err != nil {
					return err
				}
			}

			filer = observation
			filer.ID = "edgar-" + filer.CIK

			continue
		}

		filer.addObservation(observation)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if filer.CIK != "" {
		return visit(filer)
	}

	return nil
}

func scanFiler(rows *sql.Rows) (Filer, error) {
	var filer Filer

	business, mailing := &filer.Business, &filer.Mailing

	err := rows.Scan(&filer.CIK, &filer.ObservedOn, &filer.Name, &filer.Source,
		&filer.EntityType.Value, &filer.Phone.Value, &filer.Website.Value, &filer.IRWebsite.Value,
		&filer.SIC.Code, &filer.SIC.FiledTitle,
		&business.Street1, &business.Street2, &business.City, &business.RegionCode,
		&business.Region, &business.PostalCode, &business.Country,
		&mailing.Street1, &mailing.Street2, &mailing.City, &mailing.RegionCode,
		&mailing.Region, &mailing.PostalCode, &mailing.Country)
	if err != nil {
		return Filer{}, err
	}

	for _, field := range []*FilerValue{&filer.EntityType, &filer.Phone, &filer.Website, &filer.IRWebsite} {
		if field.Value != "" {
			field.ObservedOn = filer.ObservedOn
		}
	}

	for _, address := range []*FilerAddress{business, mailing} {
		if *address != (FilerAddress{}) {
			address.ObservedOn = filer.ObservedOn
		}
	}

	if filer.SIC.Code != "" || filer.SIC.FiledTitle != "" {
		filer.SIC.ObservedOn = filer.ObservedOn
	}

	return filer, nil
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

// LoadSecurities returns securities and their relationships as of the given date.
func (r Register) LoadSecurities(ctx context.Context, asOfDate string) (Securities, error) {
	asOf, err := AsOf(asOfDate)

	result := Securities{AsOf: asOf}
	if err != nil {
		return result, err
	}

	db, err := sqlite.OpenReadOnly(ctx, r.Database, schemaVersion)
	if err != nil {
		return result, setupError(err)
	}

	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}

	defer func() { _ = tx.Rollback() }()

	queries := dbgen.New(tx)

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

	return result, tx.Commit()
}

func loadSecurities(ctx context.Context, queries *dbgen.Queries, asOf string) ([]Reference, error) {
	rows, err := queries.SecuritiesAsOf(ctx, asOf)
	if err != nil {
		return nil, err
	}

	var references []Reference

	for _, row := range rows {
		entry := Reference{
			ID: row.ID, ISIN: row.ISIN, CUSIP: row.CUSIP, FIGI: row.FIGI,
			Kind: row.Kind, ShareClass: row.ShareClass, FirstSeen: row.FirstSeen, Source: row.Source,
			UnderlyingISIN: row.UnderlyingISIN,
		}
		if row.UnderlyingID.String != "" {
			entry.Underlying = &Underlying{
				SecurityID: row.UnderlyingID.String, UnderlyingUnits: int(row.UnderlyingUnits),
				DepositaryUnits: int(row.DepositaryUnits), Source: row.UnderlyingSource,
			}
		}

		references = append(references, entry)
	}

	return references, nil
}

func loadListings(ctx context.Context, queries *dbgen.Queries, asOf string, index map[string]*Reference) error {
	rows, err := queries.ListingsAsOf(ctx, asOf)
	if err != nil {
		return err
	}

	for _, row := range rows {
		if reference := index[row.SecurityID]; reference != nil {
			reference.Listings = append(reference.Listings, Listing{
				ID: row.ID, SecurityID: row.SecurityID, Ticker: row.Ticker, MIC: row.MIC, FIGI: row.FIGI,
				From: row.ValidFrom, To: row.ValidTo, Source: row.Source, EndSource: row.EndSource,
			})
		}
	}

	return nil
}

func loadAssociations(ctx context.Context, queries *dbgen.Queries, asOf string, index map[string]*Reference) error {
	rows, err := queries.AssociationsAsOf(ctx, asOf)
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
