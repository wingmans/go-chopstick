// Package register stores sourced security identifiers and dated issuer relationships.
package register

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"wingman.com/chopstick/internal/constituents"
)

var (
	ErrInput = errors.New("invalid register input")
	errBatch = errors.New("invalid register batch")
)

type batch struct {
	Version      int           `json:"version"`
	Entities     []Entity      `json:"entities"`
	Securities   []Security    `json:"securities"`
	Listings     []Listing     `json:"listings"`
	Associations []Association `json:"associations"`
	Closures     []closure     `json:"closures"`
}

type Entity struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	LEI    string `json:"lei"`
	Source string `json:"source"`
}

type Security struct {
	ID         string      `json:"id"`
	ISIN       string      `json:"isin"`
	CUSIP      string      `json:"cusip"`
	FIGI       string      `json:"figi"`
	Kind       string      `json:"kind"`
	ShareClass string      `json:"share_class"`
	FirstSeen  string      `json:"first_seen"`
	Source     string      `json:"source"`
	Underlying *Underlying `json:"underlying"`
}

type Underlying struct {
	SecurityID      string `json:"security_id"`
	UnderlyingUnits int    `json:"underlying_units"`
	DepositaryUnits int    `json:"depositary_units"`
	Source          string `json:"source"`
}

type Listing struct {
	Period

	ID         string `json:"id"`
	SecurityID string `json:"security_id"`
	Ticker     string `json:"ticker"`
	MIC        string `json:"mic"`
	FIGI       string `json:"figi"`
}

type Association struct {
	Period

	ID         string `json:"id"`
	SecurityID string `json:"security_id"`
	EntityID   string `json:"entity_id"`
	CIK        string `json:"cik"`
	Role       string `json:"role"`
	Status     string `json:"status"`
	VerifiedOn string `json:"verified_on"`
}

type Period struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Source    string `json:"source"`
	EndSource string `json:"-"`
}

type closure struct {
	Table  string `json:"record"`
	ID     string `json:"id"`
	To     string `json:"to"`
	Source string `json:"source"`
}

func validDate(value string) bool {
	date, err := time.Parse(time.DateOnly, value)

	return err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value
}

// AsOf validates a lookup date and defaults to the current UTC date.
func AsOf(value string) (string, error) {
	if value == "" {
		return time.Now().UTC().Format(time.DateOnly), nil
	}

	if !validDate(value) {
		return "", fmt.Errorf("%w: expected date YYYY-MM-DD", ErrInput)
	}

	return value, nil
}

func validIdentifier(value string, size int) bool {
	return len(value) == size && strings.Trim(value, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

func validInternalID(value string) bool {
	return value != "" && len(value) <= 120 &&
		strings.Trim(value, "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-_.") == ""
}

func validISIN(value string) bool {
	if !validIdentifier(value, 12) ||
		strings.Trim(value[:2], "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" ||
		value[11] < '0' || value[11] > '9' {
		return false
	}

	var digits []int

	for _, char := range value {
		if char >= 'A' {
			number := int(char-'A') + 10
			digits = append(digits, number/10, number%10)
		} else {
			digits = append(digits, int(char-'0'))
		}
	}

	sum := 0

	for i, digit := range digits {
		if (len(digits)-1-i)%2 == 1 {
			digit *= 2
		}

		sum += digit/10 + digit%10
	}

	return sum%10 == 0
}

func optionalIdentifier(value string, size int) bool {
	return value == "" || validIdentifier(value, size)
}

func normalizeCIK(value string) (string, error) {
	if value == "" {
		return "", nil
	}

	result, err := constituents.NormalizeCIK(value)
	if err != nil || result == "0000000000" {
		return "", fmt.Errorf("%w: expected a positive numeric CIK", ErrInput)
	}

	return result, nil
}

// EvidenceURL returns a clickable URL for supported source references.
func EvidenceURL(source string) string {
	link, err := url.Parse(source)
	if err == nil && link.Scheme == "https" && link.Hostname() != "" && link.User == nil {
		return link.String()
	}

	return ""
}

func (p Period) valid() bool {
	return validDate(p.From) && (p.To == "" || validDate(p.To) && p.From < p.To) &&
		strings.TrimSpace(p.Source) != ""
}
