package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"wingmans/chopstick/internal/edgar/sec"

	appconfig "wingmans/chopstick/internal/config"
	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

// configForSet resolves environment settings with an optional set override.
// It returns the resolved values even when a setting fails validation.
func (defaults commandDefaults) configForSet(override *string) (appconfig.Config, error) {
	if override != nil {
		defaults.Set = strings.TrimSpace(*override)
	}

	return defaults.edgarConfig()
}

// Parse only the winning year, after Kong applies any explicit --from-year.
func pipelineYear(raw string) (int, error) {
	year, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New("--from-year or CHOP_EDGAR_FROM_YEAR must be an integer")
	}

	if year < sec.EarliestPipelineYear {
		return 0, fmt.Errorf("--from-year must be %d or later", sec.EarliestPipelineYear)
	}

	return year, nil
}

func (defaults commandDefaults) edgarConfig() (appconfig.Config, error) {
	fromYear, yearErr := pipelineYear(defaults.FromYear)

	config := appconfig.Defaults(defaults.DataDir)

	var formErr error

	if raw, ok := defaults.Env.Lookup("CHOP_EDGAR_FORM_TYPES"); ok {
		config.FormTypes, formErr = filingforms.ValidateSupportedFormTypes(strings.Split(raw, ","))
		if formErr != nil {
			formErr = fmt.Errorf("CHOP_EDGAR_FORM_TYPES: %w", formErr)
		}
	}

	config.CommandAddress = defaults.CommandAddress
	config.NATSURL = defaults.NATSURL
	config.UserAgent = defaults.UserAgent
	config.BaseURL = defaults.BaseURL
	config.HTTPAddress = defaults.HTTPAddress
	config.FromYear = fromYear
	config.SetName = defaults.Set

	setErr := config.LoadConstituentSet(defaults.Set)
	if setErr != nil {
		setErr = fmt.Errorf("constituent set %q: %w", defaults.Set, setErr)
	}

	return config, errors.Join(yearErr, formErr, setErr)
}
