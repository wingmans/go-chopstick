package ingest

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/ingest/edgar"
	"wingmans/chopstick/internal/platform/appdata"
)

// Config selects the discovery scope, acquisition policy and local command endpoint.
type Config struct {
	edgar.DiscoveryConfig

	DataDir        appdata.Dir
	CommandAddress string
	HTTPAddress    string // Reported by the status command, never bound by ingest.
	OwnershipDB    string
	Interval       time.Duration
	MaxAttempts    int
}

// Validate checks acquisition independently of the processing and viewer stores.
func (c Config) Validate() error {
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
