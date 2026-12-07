package register

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type batch struct {
	Version      int           `json:"version"`
	Entities     []Entity      `json:"entities"`
	Securities   []Security    `json:"securities"`
	Listings     []Listing     `json:"listings"`
	Associations []Association `json:"associations"`
	Closures     []closure     `json:"closures"`
}

type closure struct {
	Table  string `json:"record"`
	ID     string `json:"id"`
	To     string `json:"to"`
	Source string `json:"source"`
}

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

func validateEntity(entry Entity) error {
	if !validInternalID(entry.ID) || strings.TrimSpace(entry.Name) == "" ||
		strings.TrimSpace(entry.Source) == "" || !optionalIdentifier(entry.LEI, 20) {
		return fmt.Errorf("%w: entity %q has invalid ID, name, LEI or source", errBatch, entry.ID)
	}

	return nil
}

func validateSecurity(entry Security) error {
	if !validInternalID(entry.ID) || !validISIN(entry.ISIN) || !optionalIdentifier(entry.FIGI, 12) ||
		!optionalIdentifier(entry.CUSIP, 9) || strings.TrimSpace(entry.Kind) == "" ||
		strings.TrimSpace(entry.Source) == "" || !validDate(entry.FirstSeen) {
		return fmt.Errorf("%w: security %q has invalid identifiers, type or first date", errBatch, entry.ID)
	}

	if underlying := entry.Underlying; underlying != nil &&
		(!validInternalID(underlying.SecurityID) || underlying.SecurityID == entry.ID ||
			underlying.UnderlyingUnits <= 0 || underlying.DepositaryUnits <= 0 ||
			strings.TrimSpace(underlying.Source) == "") {
		return fmt.Errorf("%w: security %q has an invalid underlying relationship", errBatch, entry.ID)
	}

	return nil
}

func validateListing(entry Listing) error {
	if !validInternalID(entry.ID) || !entry.valid() || !validIdentifier(entry.MIC, 4) ||
		!optionalIdentifier(entry.FIGI, 12) || strings.TrimSpace(entry.Ticker) == "" {
		return fmt.Errorf("%w: listing %q has invalid identifiers or evidence", errBatch, entry.ID)
	}

	return nil
}

func validateAssociation(entry Association) (string, error) {
	cik, err := normalizeCIK(entry.CIK)
	if err != nil {
		return "", fmt.Errorf("%w: association %q has an invalid CIK", errBatch, entry.ID)
	}

	if !validInternalID(entry.ID) || !entry.valid() ||
		(entry.Role != "issuer" && entry.Role != "operating_issuer" && entry.Role != "depositary") ||
		(entry.Status != "confirmed" && entry.Status != "candidate") ||
		(entry.Status == "confirmed" || entry.VerifiedOn != "") && !validDate(entry.VerifiedOn) {
		return "", fmt.Errorf("%w: association %q has invalid role, status, dates or source", errBatch, entry.ID)
	}

	return cik, nil
}

func validateClosure(entry closure) error {
	if !validInternalID(entry.ID) || !validDate(entry.To) || strings.TrimSpace(entry.Source) == "" {
		return fmt.Errorf("%w: invalid closure for %q", errBatch, entry.ID)
	}

	return nil
}
