package operator

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
	appconfig "wingmans/chopstick/internal/config"
	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/operator/maintenance"
)

func Doctor(output io.Writer, cfg appconfig.Config, level string, verbose bool, report maintenance.DoctorReport, checkErr error) error {
	out := bufio.NewWriter(output)
	fmt.Fprintln(out, "Chop doctor")
	fmt.Fprintln(out)

	if verbose {
		fmt.Fprintln(out, "Infrastructure")
	}

	for _, check := range report.Checks {
		if verbose && check.Component == "constituent set" {
			printInfrastructureSettings(out, cfg, level)
			printStorageUsage(out, report.Storage)
			fmt.Fprintln(out, "\nFunctional settings")
		}

		fmt.Fprintf(out, "%-7s %-14s %s\n", "["+check.Level+"]", check.Component, check.Message)
	}

	if verbose {
		printFunctionalSettings(out, cfg)
	}

	fmt.Fprintf(out, "\nResult: %d failure(s), %d warning(s)\n", report.Failures, report.Warnings)

	return errors.Join(checkErr, out.Flush())
}

func printInfrastructureSettings(out io.Writer, cfg appconfig.Config, level string) {
	fmt.Fprintln(out)
	fmt.Fprintf(out, "  NATS              %s\n", maintenance.NATSAddress(cfg.NATSURL))
	fmt.Fprintf(out, "  web URL           %s (served by chop-web)\n", WebURL(cfg.HTTPAddress))
	fmt.Fprintf(out, "  log level         %s\n", level)
}

func printFunctionalSettings(out io.Writer, cfg appconfig.Config) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = sec.DefaultBaseURL
	}

	fmt.Fprintf(out, "  from year         %d\n", cfg.FromYear)
	fmt.Fprintf(out, "  form types        %s\n", strings.Join(cfg.FormTypes, ","))
	fmt.Fprintf(out, "  parser supports   %s\n", strings.Join(filingforms.SupportedFormTypes(), ","))
	fmt.Fprintf(out, "  SEC archives      %s\n", baseURL)
	fmt.Fprintf(out, "  SEC user agent    %s\n", cfg.UserAgent)
}

func printStorageUsage(output io.Writer, entries []maintenance.StoragePath) {
	pathWidth := len("Path")
	for _, entry := range entries {
		pathWidth = max(pathWidth, utf8.RuneCountInString(entry.Path))
	}

	const row = "  %-17s  %-*s  %11s\n"

	fmt.Fprintln(output)
	fmt.Fprintf(output, row, "Storage", pathWidth, "Path", "Size")

	for _, entry := range entries {
		fmt.Fprintf(output, row, entry.Label, pathWidth, entry.Path, storageSize(entry.Bytes, entry.Err))
	}
}

func storageSize(bytes int64, err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "not created"
	case err != nil:
		return "unavailable"
	default:
		return formatBytes(bytes)
	}
}

// formatBytes converts a byte count into a human-readable string with appropriate units.
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	divisor := int64(unit)

	exponent := 0
	for value := bytes / unit; value >= unit && exponent < 4; value /= unit {
		divisor *= unit
		exponent++
	}

	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(divisor),
		"KMGTPE"[exponent])
}
