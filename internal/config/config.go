// Package config resolves shared Chopstick paths and EDGAR settings.
package config

import (
	"errors"
	"path/filepath"
	"strings"
	"time"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/platform/appdata"
	"wingmans/chopstick/internal/process"

	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

const (
	DefaultUserAgent = "wingman paul@wingmen.io"
)

// Config collects the settings used by setup and maintenance commands.
type Config struct {
	DataDir           appdata.Dir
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
	OwnershipFrom     time.Time
	MaxAttempts       int
}

// Defaults resolves paths and addresses without loading an ingest scope.
func Defaults(dir appdata.Dir) Config {
	return Config{
		DataDir:           dir,
		NATSURL:           events.DefaultURL,
		CommandAddress:    daemon.DefaultAddress,
		PollingDB:         dir.Path("polling.db"),
		FilingsDirectory:  dir.Path("cache", "filings"),
		ParsedDirectory:   dir.Path("parsed"),
		AnalysisDB:        dir.Path("analysis.db"),
		OwnershipDB:       dir.Path("ownership.db"),
		MasterPath:        dir.Path("cache", "indexes", "master.tsv"),
		IndexDirectory:    dir.Path("cache", "indexes", "quarterly"),
		IndexZipDirectory: dir.Path("cache", "index-zips"),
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

	set, err := constituents.LoadJSON(c.DataDir.Path("sets", name+".json"))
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

	return c.Ingest().Validate()
}

// Ingest selects only the settings used by acquisition and its status endpoint.
func (c *Config) Ingest() ingest.Config {
	return ingest.Config{
		NATSURL: c.NATSURL, PollingDB: c.PollingDB, FilingsDirectory: c.FilingsDirectory,
		MasterPath: c.MasterPath, IndexDirectory: c.IndexDirectory, IndexZipDirectory: c.IndexZipDirectory,
		UserAgent: c.UserAgent, BaseURL: c.BaseURL, FromYear: c.FromYear, OwnershipFrom: c.OwnershipFrom,
		SetName: c.SetName, CIKs: c.CIKs, FormTypes: c.FormTypes,
		DataDir: c.DataDir, CommandAddress: c.CommandAddress, HTTPAddress: c.HTTPAddress,
		OwnershipDB: c.OwnershipDB, Interval: c.Interval, MaxAttempts: c.MaxAttempts,
	}
}

// Processing selects local worker paths and broker settings.
func (c *Config) Processing() process.Config {
	return process.Config{
		DataDir: c.DataDir,
		NATSURL: c.NATSURL, PollingDB: c.PollingDB, OwnershipDB: c.OwnershipDB,
		AnalysisDB: c.AnalysisDB, FilingsDirectory: c.FilingsDirectory,
		ParsedDirectory: c.ParsedDirectory, MaxAttempts: c.MaxAttempts,
	}
}
