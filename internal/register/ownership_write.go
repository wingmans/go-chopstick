package register

import (
	"context"
	"fmt"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/register/dbgen"
)

// Check and insert in one transaction, after reading the external caches.
func (r Register) checkMappings(ctx context.Context, c mappingCache, rows []ownershipMapping, apply bool) error {
	open := sqlite.OpenReadOnly
	if apply {
		open = sqlite.OpenExisting
	}

	db, err := open(ctx, r.Database)
	if err != nil {
		return setupError(err)
	}

	defer func() { _ = db.Close() }()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	q := dbgen.New(tx)

	existing, err := loadReferences(ctx, q, c.Date)
	if err != nil {
		return err
	}

	for i, m := range rows {
		if m.Status != Confirmed {
			continue
		}

		if status, reason := existing.mappingStatus(m); status != "" {
			rows[i].Status, rows[i].Reason = status, reason

			continue
		}

		if apply {
			if err := c.insertMapping(ctx, q, m); err != nil {
				return fmt.Errorf("store ownership mapping %s: %w", m.CUSIP, err)
			}

			rows[i].Status = "inserted"
		}
	}

	return tx.Commit()
}

func (s Securities) mappingStatus(m ownershipMapping) (string, string) {
	found := false

	for _, ref := range s.references {
		same := ref.CUSIP == m.CUSIP && ref.FIGI == m.Security.ShareClassFIGI && ref.Kind == m.Security.SecurityType
		listed, issuer := false, false

		for _, l := range ref.Listings {
			if l.Ticker == m.Security.Ticker || l.FIGI == m.Security.CompositeFIGI {
				if !same || l.Ticker != m.Security.Ticker || l.MIC != m.MIC || l.FIGI != m.Security.CompositeFIGI {
					return "conflict", "existing Register listing"
				}

				listed = true
			}
		}

		for _, a := range ref.Associations {
			if a.Role != "issuer" {
				continue
			}

			if same && a.CIK != m.Listing.CIK || a.CIK == m.Listing.CIK && a.EntityID != "edgar-"+m.Listing.CIK {
				return "conflict", "existing Register issuer"
			}

			issuer = issuer || a.Status == Confirmed
		}

		if ref.CUSIP == m.CUSIP || ref.FIGI == m.Security.ShareClassFIGI {
			if !same || !listed || !issuer || found {
				return "conflict", "existing Register security"
			}

			found = true
		}
	}

	if found {
		return "unchanged", "already in Register"
	}

	return "", ""
}

func (c mappingCache) insertMapping(ctx context.Context, q *dbgen.Queries, m ownershipMapping) error {
	securityID := "figi-" + m.Security.ShareClassFIGI
	entityID := "edgar-" + m.Listing.CIK
	profile := fmt.Sprintf("register/sec/submissions-%s.zip#CIK%s.json", c.SECDate, m.Listing.CIK)

	if err := q.InsertMappedEntity(ctx, dbgen.InsertMappedEntityParams{
		ID: entityID, Name: m.Listing.Name, Source: profile,
	}); err != nil {
		return err
	}

	if err := q.InsertMappedSecurity(ctx, dbgen.InsertMappedSecurityParams{
		ID: securityID, CUSIP: m.CUSIP, FIGI: m.Security.ShareClassFIGI, Kind: m.Security.SecurityType,
		FirstSeenOn: c.Date, Source: m.IdentifierSource,
	}); err != nil {
		return err
	}

	if err := q.InsertMappedListing(ctx, dbgen.InsertMappedListingParams{
		ID: securityID + "-" + m.Security.CompositeFIGI, SecurityID: securityID, Ticker: m.Security.Ticker,
		MIC: m.MIC, FIGI: m.Security.CompositeFIGI, ValidFrom: c.Date, Source: profile + " + " + m.TickerSource,
	}); err != nil {
		return err
	}

	return q.InsertMappedAssociation(ctx, dbgen.InsertMappedAssociationParams{
		ID: securityID + "-" + entityID, SecurityID: securityID, EntityID: entityID, CIK: m.Listing.CIK,
		ValidFrom: c.Date, Source: "Schedule 13D/G " + m.Evidence.Accession + " filed " + m.Evidence.FilingDate,
	})
}
