package forex

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"wingmans/chopstick/internal/ingest/forex/internal/ecb"
)

// Config describes an exchange rate series, period, and export format.
type Config struct {
	Noop          bool
	Currency      string
	CurrencyDenom string
	StartPeriod   string
	EndPeriod     string
	Output        string
}

// IsCurrencyCode reports whether a value is a three-letter uppercase code.
func IsCurrencyCode(value string) bool {
	return len(value) == 3 && strings.Trim(value, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

// Validate checks that the configuration contains supported values.
func (cfg Config) Validate() error {
	if !IsCurrencyCode(cfg.Currency) {
		return errors.New("currency must be a three-letter code")
	}

	if !IsCurrencyCode(cfg.CurrencyDenom) {
		return errors.New("currency denomination must be a three-letter code")
	}

	switch cfg.Output {
	case "text", "json", "csv":
	default:
		return fmt.Errorf("invalid output %q: must be text, json, or csv", cfg.Output)
	}

	return cfg.ValidateRange()
}

// ValidateRange checks optional date bounds before a series has been selected.
func (cfg Config) ValidateRange() error {
	var (
		start time.Time
		end   time.Time
		err   error
	)

	if cfg.StartPeriod != "" {
		start, err = time.Parse(time.DateOnly, cfg.StartPeriod)
		if err != nil {
			return fmt.Errorf("invalid start date %q: must use %s", cfg.StartPeriod, time.DateOnly)
		}
	}

	if cfg.EndPeriod != "" {
		end, err = time.Parse(time.DateOnly, cfg.EndPeriod)
		if err != nil {
			return fmt.Errorf("invalid end date %q: must use %s", cfg.EndPeriod, time.DateOnly)
		}
	}

	if !start.IsZero() && !end.IsZero() && start.After(end) {
		return errors.New("start date must be on or before end date")
	}

	return nil
}

func (cfg Config) ecbRequest() ecb.Request {
	return ecb.Request{
		Currency: cfg.Currency, CurrencyDenom: cfg.CurrencyDenom,
		StartPeriod: cfg.StartPeriod, EndPeriod: cfg.EndPeriod,
	}
}
