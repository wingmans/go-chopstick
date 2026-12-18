// Package config resolves shared Chopstick paths and EDGAR settings.
package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/platform/appdata"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

const (
	DefaultUserAgent = "wingman paul@wingmen.io"
)

// Config contains the typed configuration of the long-running application.
type Config struct {
	NATSURL           string
	CommandAddress    string
	PollingDB         string
	FilingsDirectory  string
	ParsedDirectory   string
	AnalysisDB        string
	OwnershipDB       string
	MasterPath        string
	IndexDirectory    string
	IndexZipDirectory string
	UserAgent         string
	BaseURL           string
	HTTPAddress       string
	Interval          time.Duration
	SetName           string
	CIKs              []string
	FormTypes         []string
	FromYear          int
	MaxAttempts       int
}

// Defaults resolves paths and addresses without loading an ingest scope.
func Defaults() Config {
	return Config{
		NATSURL:           events.DefaultURL,
		CommandAddress:    daemon.DefaultAddress,
		PollingDB:         appdata.Path("polling.db"),
		FilingsDirectory:  appdata.Path("cache", "filings"),
		ParsedDirectory:   appdata.Path("parsed"),
		AnalysisDB:        appdata.Path("analysis.db"),
		OwnershipDB:       appdata.Path("ownership.db"),
		MasterPath:        appdata.Path("cache", "indexes", "master.tsv"),
		IndexDirectory:    appdata.Path("cache", "indexes", "quarterly"),
		IndexZipDirectory: appdata.Path("cache", "index-zips"),
		UserAgent:         DefaultUserAgent,
		BaseURL:           "",
		HTTPAddress:       "127.0.0.1:8083",
		Interval:          time.Minute,
		SetName:           "",
		CIKs:              nil,
		FormTypes:         filingforms.SupportedFormTypes(),
		FromYear:          sec.EarliestPipelineYear,
		MaxAttempts:       5,
	}
}

// LoadConstituentSet resolves a logical set name into the service's CIK scope.
func (c *Config) LoadConstituentSet(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		c.SetName = ""
		c.CIKs = nil

		return nil
	}

	if filepath.Base(name) != name || filepath.Ext(name) != "" {
		return errors.New("set must be a name, not a path")
	}

	set, err := constituents.LoadJSON(appdata.Path("sets", name+".json"))
	if err != nil {
		return err
	}

	c.SetName = name
	c.CIKs = set.CIKs()

	return nil
}

// Validate checks service configuration independently of a command parser.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.HTTPAddress) == "" {
		return errors.New("HTTP address is required")
	}

	if strings.TrimSpace(c.ParsedDirectory) == "" {
		return errors.New("parsed directory path is required")
	}

	if strings.TrimSpace(c.AnalysisDB) == "" {
		return errors.New("analysis database path is required")
	}

	return c.ValidateIngest()
}

// ValidateIngest checks acquisition without requiring processing or viewer paths.
func (c *Config) ValidateIngest() error {
	switch {
	case strings.TrimSpace(c.NATSURL) == "":
		return errors.New("NATS URL is required")
	case strings.TrimSpace(c.CommandAddress) == "":
		return errors.New("command address is required")
	case strings.TrimSpace(c.UserAgent) == "":
		return errors.New("SEC user agent is required")
	case c.Interval <= 0:
		return errors.New("poll interval must be positive")
	case c.MaxAttempts <= 0:
		return errors.New("maximum attempts must be positive")
	case c.FromYear < sec.EarliestPipelineYear:
		return fmt.Errorf("from year must be %d or later",
			sec.EarliestPipelineYear)
	case len(c.FormTypes) == 0:
		return errors.New("at least one supported form type is required")
	}

	for name, path := range map[string]string{
		"polling database":   c.PollingDB,
		"filings directory":  c.FilingsDirectory,
		"ownership database": c.OwnershipDB,
		"master index":       c.MasterPath,
	} {
		if strings.TrimSpace(path) == "" {
			return fmt.Errorf("%s path is required", name)
		}
	}

	return nil
}
