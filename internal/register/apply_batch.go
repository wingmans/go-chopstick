package register

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mattn/go-sqlite3"

	"wingman.com/chopstick/internal/register/dbgen"
)

func decodeBatch(raw []byte) (batch, error) {
	var data batch

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&data); err != nil {
		return data, fmt.Errorf("%w: %w", errBatch, err)
	}

	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return data, fmt.Errorf("%w: expected one JSON object", errBatch)
	}

	if data.Version != 1 || data.count() == 0 {
		return data, fmt.Errorf("%w: expected version 1 with at least one record", errBatch)
	}

	return data, nil
}

func (b batch) count() int {
	return len(b.Entities) + len(b.Securities) + len(b.Listings) +
		len(b.Associations) + len(b.Closures)
}

func applyBatch(ctx context.Context, queries *dbgen.Queries, data batch, progress func()) error {
	if err := applyRows(ctx, queries, data.Entities, insertEntity, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, queries, data.Securities, insertSecurity, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, queries, data.Closures, closePeriod, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, queries, data.Listings, insertListing, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, queries, data.Associations, insertAssociation, progress); err != nil {
		return err
	}

	invalid, err := queries.InvalidUnderlying(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	return fmt.Errorf("%w: security %s requires an existing underlying security", errBatch, invalid)
}

// applyRows iterates over the given items and applies the insert function to each one,
// reporting progress and handling SQLite constraint errors.
func applyRows[T any](ctx context.Context, queries *dbgen.Queries, items []T,
	insert func(context.Context, *dbgen.Queries, T) error, progress func(),
) error {
	for index, item := range items {
		err := insert(ctx, queries, item)

		var sqliteError sqlite3.Error
		if errors.As(err, &sqliteError) && sqliteError.Code == sqlite3.ErrConstraint {
			err = fmt.Errorf("%w: %w", errBatch, err)
		}

		if err != nil {
			return fmt.Errorf("record %d of %T: %w", index+1, item, err)
		}

		progress()
	}

	return nil
}

func insertEntity(ctx context.Context, queries *dbgen.Queries, entry Entity) error {
	if !validInternalID(entry.ID) || strings.TrimSpace(entry.Name) == "" ||
		strings.TrimSpace(entry.Source) == "" || !optionalIdentifier(entry.LEI, 20) {
		return fmt.Errorf("%w: entity %q has invalid ID, name, LEI or source", errBatch, entry.ID)
	}

	return queries.InsertEntity(ctx, dbgen.InsertEntityParams{
		ID: entry.ID, Name: entry.Name, LEI: entry.LEI, Source: entry.Source,
	})
}

func insertSecurity(ctx context.Context, queries *dbgen.Queries, entry Security) error {
	if !validInternalID(entry.ID) || !validISIN(entry.ISIN) || !optionalIdentifier(entry.FIGI, 12) ||
		!optionalIdentifier(entry.CUSIP, 9) || strings.TrimSpace(entry.Kind) == "" ||
		strings.TrimSpace(entry.Source) == "" || !validDate(entry.FirstSeen) {
		return fmt.Errorf("%w: security %q has invalid identifiers, type or first date", errBatch, entry.ID)
	}

	var (
		underlyingID sql.NullString
		underlying   Underlying
	)
	if entry.Underlying != nil {
		underlying = *entry.Underlying
		if !validInternalID(underlying.SecurityID) || underlying.SecurityID == entry.ID ||
			underlying.UnderlyingUnits <= 0 || underlying.DepositaryUnits <= 0 ||
			strings.TrimSpace(underlying.Source) == "" {
			return fmt.Errorf("%w: security %q has an invalid underlying relationship", errBatch, entry.ID)
		}

		underlyingID = sql.NullString{String: underlying.SecurityID, Valid: true}
	}

	return queries.InsertSecurity(ctx, dbgen.InsertSecurityParams{
		ID: entry.ID, ISIN: entry.ISIN, CUSIP: entry.CUSIP, FIGI: entry.FIGI,
		Kind: entry.Kind, ShareClass: entry.ShareClass, FirstSeen: entry.FirstSeen, Source: entry.Source,
		UnderlyingID: underlyingID, UnderlyingUnits: int64(underlying.UnderlyingUnits),
		DepositaryUnits: int64(underlying.DepositaryUnits), UnderlyingSource: underlying.Source,
	})
}

// insertListing inserts a listing into the register_listings table, validating its fields first.
func insertListing(ctx context.Context, queries *dbgen.Queries, entry Listing) error {
	if !validInternalID(entry.ID) || !entry.valid() || !validIdentifier(entry.MIC, 4) ||
		!optionalIdentifier(entry.FIGI, 12) || strings.TrimSpace(entry.Ticker) == "" {
		return fmt.Errorf("%w: listing %q has invalid identifiers or evidence", errBatch, entry.ID)
	}

	rows, err := queries.InsertListing(ctx, dbgen.InsertListingParams{
		ID: entry.ID, SecurityID: entry.SecurityID, Ticker: entry.Ticker, MIC: entry.MIC, FIGI: entry.FIGI,
		ValidFrom: entry.From, ValidTo: entry.To, Source: entry.Source,
	})

	return requireOneRow(rows, err, "overlapping listings for "+entry.Ticker+" on "+entry.MIC)
}

// insertAssociation inserts an association into the register_associations table, validating its fields first.
func insertAssociation(ctx context.Context, queries *dbgen.Queries, entry Association) error {
	cik, err := normalizeCIK(entry.CIK)
	if err != nil {
		return fmt.Errorf("%w: association %q has an invalid CIK", errBatch, entry.ID)
	}

	if !validInternalID(entry.ID) || !entry.valid() ||
		(entry.Role != "issuer" && entry.Role != "operating_issuer" && entry.Role != "depositary") ||
		(entry.Status != "confirmed" && entry.Status != "candidate") ||
		(entry.Status == "confirmed" || entry.VerifiedOn != "") && !validDate(entry.VerifiedOn) {
		return fmt.Errorf("%w: association %q has invalid role, status, dates or source", errBatch, entry.ID)
	}

	rows, err := queries.InsertAssociation(ctx, dbgen.InsertAssociationParams{
		ID: entry.ID, SecurityID: entry.SecurityID, EntityID: entry.EntityID, CIK: cik,
		Role: entry.Role, Status: entry.Status, ValidFrom: entry.From, ValidTo: entry.To,
		VerifiedOn: entry.VerifiedOn, Source: entry.Source,
	})

	return requireOneRow(rows, err, "conflicting confirmed association for "+entry.SecurityID)
}

func closePeriod(ctx context.Context, queries *dbgen.Queries, entry closure) error {
	if !validInternalID(entry.ID) || !validDate(entry.To) || strings.TrimSpace(entry.Source) == "" {
		return fmt.Errorf("%w: invalid closure for %q", errBatch, entry.ID)
	}

	var (
		rows int64
		err  error
	)

	switch entry.Table {
	case "listing":
		rows, err = queries.CloseListing(ctx, dbgen.CloseListingParams{
			ID: entry.ID, ValidTo: entry.To, EndSource: entry.Source,
		})
	case "association":
		rows, err = queries.CloseAssociation(ctx, dbgen.CloseAssociationParams{
			ID: entry.ID, ValidTo: entry.To, EndSource: entry.Source,
		})
	default:
		return fmt.Errorf("%w: invalid closure record type %q", errBatch, entry.Table)
	}

	return requireOneRow(rows, err, "cannot close "+entry.Table+" "+entry.ID)
}

func requireOneRow(rows int64, err error, message string) error {
	if err == nil && rows != 1 {
		return fmt.Errorf("%w: %s", errBatch, message)
	}

	return err
}
