// Package register stores sourced security identifiers and dated issuer relationships.
package register

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInput = errors.New("invalid register input")
	errBatch = errors.New("invalid register batch")
)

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

func validDate(value string) bool {
	date, err := time.Parse(time.DateOnly, value)

	return err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value
}

// AsOf validates the as-of date and defaults to the current UTC date.
func AsOf(value string) (string, error) {
	if value == "" {
		return time.Now().UTC().Format(time.DateOnly), nil
	}

	if !validDate(value) {
		return "", fmt.Errorf("%w: expected an as-of date in YYYY-MM-DD format", ErrInput)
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
	const width = 10

	if value == "" {
		return "", nil
	}

	value = strings.TrimSpace(value)
	if len(value) > width || strings.TrimLeft(value, "0") == "" ||
		strings.Trim(value, "0123456789") != "" {
		return "", fmt.Errorf("%w: expected a positive numeric CIK", ErrInput)
	}

	return strings.Repeat("0", width-len(value)) + value, nil
}

func (p Period) valid() bool {
	return validDate(p.From) && (p.To == "" || validDate(p.To) && p.From < p.To) &&
		strings.TrimSpace(p.Source) != ""
}
