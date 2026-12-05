package web

import (
	"os"
	"strings"

	"wingman.com/chopstick/internal/platform/appdata"
	"wingman.com/chopstick/internal/platform/transport"
)

// Config contains the web listener, read models, and ingest command endpoint.
type Config struct {
	HTTPAddress     string
	CommandAddress  string
	NewsDB          string
	AnalysisDB      string
	OwnershipDB     string
	ParsedDirectory string
	SetName         string
}

// Defaults resolves the web service's environment settings and local paths.
func Defaults() Config {
	return Config{
		HTTPAddress:     value("127.0.0.1:8083", "EDGAR_HTTP_ADDRESS", "EDGAR_FILINGS_ADDRESS", "EDGAR_NEWS_ADDRESS"),
		CommandAddress:  value(transport.DefaultAddress, "CHOP_COMMAND_ADDRESS"),
		NewsDB:          appdata.Path("feed.db"),
		AnalysisDB:      appdata.Path("analysis.db"),
		OwnershipDB:     appdata.Path("ownership.db"),
		ParsedDirectory: appdata.Path("parsed"),
		SetName:         value("", "EDGAR_SET"),
	}
}

func value(fallback string, names ...string) string {
	for _, name := range names {
		if setting := strings.TrimSpace(os.Getenv(name)); setting != "" {
			return setting
		}
	}

	return fallback
}
