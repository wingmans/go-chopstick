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

func project(ctx context.Context, tx *sql.Tx, data batch, progress func()) error {
	if err := applyRows(ctx, tx, data.Entities, insertEntity, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, tx, data.Securities, insertSecurity, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, tx, data.Closures, closePeriod, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, tx, data.Listings, insertListing, progress); err != nil {
		return err
	}

	if err := applyRows(ctx, tx, data.Associations, insertAssociation, progress); err != nil {
		return err
	}

	var invalid string

	err := tx.QueryRowContext(ctx, `
		SELECT s.id FROM register_securities s
		LEFT JOIN register_securities underlying ON underlying.id = s.underlying_id
		WHERE s.underlying_id IS NOT NULL
		  AND (underlying.id IS NULL OR underlying.underlying_id IS NOT NULL)
		LIMIT 1`).Scan(&invalid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	return fmt.Errorf("%w: security %s requires an existing underlying security", errBatch, invalid)
}

func applyRows[T any](ctx context.Context, tx *sql.Tx, items []T,
	insert func(context.Context, *sql.Tx, T) error, progress func(),
) error {
	for index, item := range items {
		err := insert(ctx, tx, item)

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

func insertEntity(ctx context.Context, tx *sql.Tx, entry Entity) error {
	if !internalID(entry.ID) || strings.TrimSpace(entry.Name) == "" ||
		strings.TrimSpace(entry.Source) == "" || !optionalIdentifier(entry.LEI, 20) {
		return fmt.Errorf("%w: entity %q has invalid ID, name, LEI or source", errBatch, entry.ID)
	}

	_, err := tx.ExecContext(ctx, `INSERT INTO register_entities VALUES (?, ?, ?, ?)`,
		entry.ID, entry.Name, entry.LEI, entry.Source)

	return err
}

func insertSecurity(ctx context.Context, tx *sql.Tx, entry Security) error {
	if !internalID(entry.ID) || !validISIN(entry.ISIN) || !optionalIdentifier(entry.FIGI, 12) ||
		!optionalIdentifier(entry.CUSIP, 9) || strings.TrimSpace(entry.Kind) == "" ||
		strings.TrimSpace(entry.Source) == "" || !parseDate(entry.FirstSeen) {
		return fmt.Errorf("%w: security %q has invalid identifiers, type or first date", errBatch, entry.ID)
	}

	var (
		underlyingID any
		underlying   Underlying
	)
	if entry.Underlying != nil {
		underlying = *entry.Underlying
		if !internalID(underlying.SecurityID) || underlying.SecurityID == entry.ID ||
			underlying.UnderlyingUnits <= 0 || underlying.DepositaryUnits <= 0 ||
			strings.TrimSpace(underlying.Source) == "" {
			return fmt.Errorf("%w: security %q has an invalid underlying relationship", errBatch, entry.ID)
		}

		underlyingID = underlying.SecurityID
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO register_securities VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.ID, entry.ISIN, entry.CUSIP, entry.FIGI, entry.Kind, entry.ShareClass, entry.FirstSeen,
		entry.Source, underlyingID, underlying.UnderlyingUnits, underlying.DepositaryUnits, underlying.Source)

	return err
}

func insertListing(ctx context.Context, tx *sql.Tx, entry Listing) error {
	if !internalID(entry.ID) || !entry.valid() || !ident(entry.MIC, 4) ||
		!optionalIdentifier(entry.FIGI, 12) || strings.TrimSpace(entry.Ticker) == "" {
		return fmt.Errorf("%w: listing %q has invalid identifiers or evidence", errBatch, entry.ID)
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO register_listings
			(id, security_id, ticker, mic, figi, valid_from, valid_to, source)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (
			SELECT 1 FROM register_listings
			WHERE ticker = ? AND mic = ?
			  AND (valid_to = '' OR valid_to > ?)
			  AND (? = '' OR valid_from < ?)
		)`, entry.ID, entry.SecurityID, entry.Ticker, entry.MIC, entry.FIGI, entry.From, entry.To,
		entry.Source, entry.Ticker, entry.MIC, entry.From, entry.To, entry.To)

	return requireChange(result, err, "overlapping listings for "+entry.Ticker+" on "+entry.MIC)
}

func insertAssociation(ctx context.Context, tx *sql.Tx, entry Association) error {
	cik, err := normalizeCIK(entry.CIK)
	if err != nil {
		return fmt.Errorf("%w: association %q has an invalid CIK", errBatch, entry.ID)
	}

	if !internalID(entry.ID) || !entry.valid() ||
		(entry.Role != "issuer" && entry.Role != "operating_issuer" && entry.Role != "depositary") ||
		(entry.Status != "confirmed" && entry.Status != "candidate") ||
		(entry.Status == "confirmed" || entry.VerifiedOn != "") && !parseDate(entry.VerifiedOn) {
		return fmt.Errorf("%w: association %q has invalid role, status, dates or source", errBatch, entry.ID)
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO register_associations
			(id, security_id, entity_id, cik, role, status, valid_from, valid_to, verified_on, source)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE ? != 'confirmed' OR NOT EXISTS (
			SELECT 1 FROM register_associations
			WHERE security_id = ? AND role = ? AND status = 'confirmed'
			  AND (entity_id != ? OR (cik != '' AND ? != '' AND cik != ?))
			  AND (valid_to = '' OR valid_to > ?)
			  AND (? = '' OR valid_from < ?)
		)`, entry.ID, entry.SecurityID, entry.EntityID, cik, entry.Role, entry.Status, entry.From,
		entry.To, entry.VerifiedOn, entry.Source, entry.Status, entry.SecurityID, entry.Role,
		entry.EntityID, cik, cik, entry.From, entry.To, entry.To)

	return requireChange(result, err, "conflicting confirmed association for "+entry.SecurityID)
}

func closePeriod(ctx context.Context, tx *sql.Tx, entry closure) error {
	if !internalID(entry.ID) || !parseDate(entry.To) || strings.TrimSpace(entry.Source) == "" {
		return fmt.Errorf("%w: invalid closure for %q", errBatch, entry.ID)
	}

	var statement string

	switch entry.Table {
	case "listing":
		statement = `UPDATE register_listings SET valid_to = ?, end_source = ?
			WHERE id = ? AND valid_from < ? AND (valid_to = '' OR valid_to > ?)`
	case "association":
		statement = `UPDATE register_associations SET valid_to = ?, end_source = ?
			WHERE id = ? AND valid_from < ? AND (valid_to = '' OR valid_to > ?)`
	default:
		return fmt.Errorf("%w: invalid closure record type %q", errBatch, entry.Table)
	}

	result, err := tx.ExecContext(ctx, statement,
		entry.To, entry.Source, entry.ID, entry.To, entry.To)

	return requireChange(result, err, "cannot close "+entry.Table+" "+entry.ID)
}

func requireChange(result sql.Result, err error, message string) error {
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err == nil && rows != 1 {
		return fmt.Errorf("%w: %s", errBatch, message)
	}

	return err
}
