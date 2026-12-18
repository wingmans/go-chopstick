package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
	"wingmans/chopstick/cmd/internal/startup"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/operator/maintenance"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/xerr"

	appconfig "wingmans/chopstick/internal/config"
	filingforms "wingmans/chopstick/internal/edgar/filing/forms"
)

func (c *doctorCheckCLI) Run(ctx context.Context, runtime *commandRuntime, doctor *doctorCLI) error {
	config, err := runtime.configForSet(doctor.Set)
	if err != nil {
		return maintenance.ConfigurationError(err)
	}

	doctor.applyInfrastructure(&config)

	config.MasterPath = c.Master
	if err := config.Validate(); err != nil {
		return maintenance.ConfigurationError(err)
	}

	return runDoctor(ctx, config, runtime.Env, runtime.Verbose, runtime.LogLevel, c.Upstream)
}

type doctorReport struct {
	warnings int
	failures int
}

// check prints a diagnostic and counts warnings and failures.
func (r *doctorReport) check(level, component, message string) {
	fmt.Printf("%-7s %-14s %s\n", "["+level+"]", component, message)

	switch level {
	case "WARN":
		r.warnings++
	case "FAIL":
		r.failures++
	}
}

func runDoctor(ctx context.Context, cfg appconfig.Config, env startup.Environment, verbose bool, level string, upstreams []string) error {
	fmt.Println("Chop doctor")
	fmt.Println()

	report := doctorReport{}

	if verbose {
		fmt.Println("Infrastructure")
	}

	infrastructureErr := maintenance.CheckInfrastructure(ctx, cfg)
	if infrastructureErr == nil {
		report.check("OK", "infrastructure", "SQLite, NATS, and JetStream are ready")
	} else {
		report.check("FAIL", "infrastructure", "see errors and hints below")
	}

	if !verbose {
		checkConstituentSet(&report, cfg.SetName)
	}

	if _, err := os.Stat(cfg.MasterPath); err == nil {
		detail := cfg.MasterPath
		if verbose {
			detail = "available"
		}

		report.check("OK", "master index", detail)
	} else if errors.Is(err, os.ErrNotExist) {
		report.check("WARN", "master index", "missing; run './bin/chop index'")
	} else {
		report.check("WARN", "master index", err.Error())
	}

	gateway, gatewayErr := env.Gateway(cfg.DataDir)
	if gatewayErr == nil {
		gatewayErr = outbound.CheckGateway(ctx, gateway)
	}

	if gatewayErr != nil {
		report.check("WARN", "gateway", gatewayErr.Error())
	} else {
		report.check("OK", "gateway", "health and credentials verified")
	}

	if len(upstreams) > 0 && gatewayErr != nil {
		report.check("FAIL", "upstream", "gateway unavailable")
	} else if len(upstreams) > 0 {
		maintenance.ProbeUpstreams(ctx, outbound.NewClient(gateway, 5*time.Second), upstreams, cfg.UserAgent, func(probe maintenance.UpstreamProbe) {
			level := "OK"
			if !probe.OK {
				level = "FAIL"
			}

			report.check(level, "upstream", probe.Detail)
		})
	}

	if verbose {
		printInfrastructureSettings(cfg, level)
		printStorageUsage(os.Stdout, cfg)

		fmt.Println()
		fmt.Println("Functional settings")
		checkConstituentSet(&report, cfg.SetName)
		printFunctionalSettings(cfg)
	}

	fmt.Println()
	fmt.Printf("Result: %d failure(s), %d warning(s)\n", report.failures, report.warnings)

	if infrastructureErr != nil {
		return infrastructureErr
	}

	if report.failures > 0 {
		return &xerr.PreflightError{
			Title: "One or more upstream probes failed",
			Hints: []string{"Check the local gateway and its logs:", "  make gateway-status"},
		}
	}

	return ctx.Err()
}

func checkConstituentSet(report *doctorReport, name string) {
	if name == "" {
		report.check("WARN", "constituent set", "not configured; historical backfill requires CHOP_EDGAR_SET")

		return
	}

	report.check("OK", "constituent set", name)
}

func printInfrastructureSettings(cfg appconfig.Config, level string) {
	fmt.Println()
	fmt.Printf("  NATS              %s\n", maintenance.NATSAddress(cfg.NATSURL))
	fmt.Printf("  web URL           %s (served by chop-web)\n", httpURL(cfg.HTTPAddress))
	fmt.Printf("  log level         %s\n", level)
}

func printFunctionalSettings(cfg appconfig.Config) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = sec.DefaultBaseURL
	}

	fmt.Printf("  from year         %d\n", cfg.FromYear)
	fmt.Printf("  form types        %s\n", strings.Join(cfg.FormTypes, ","))
	fmt.Printf("  parser supports   %s\n", strings.Join(filingforms.SupportedFormTypes(), ","))
	fmt.Printf("  SEC archives      %s\n", baseURL)
	fmt.Printf("  SEC user agent    %s\n", cfg.UserAgent)
}

func printStorageUsage(output io.Writer, cfg appconfig.Config) {
	type storagePath struct{ label, path string }

	entries := []storagePath{
		{"data directory", cfg.DataDir.Root()},
		{"filings cache", cfg.FilingsDirectory},
		{"index cache", cfg.DataDir.Path("cache", "indexes")},
		{"master index", cfg.MasterPath},
		{"parsed filings", cfg.ParsedDirectory},
		{"temp artifacts", cfg.DataDir.Path("tmp", "artifacts")},
		{"constituent sets", cfg.DataDir.Path("sets")},
		{"polling DB", cfg.PollingDB},
		{"analysis DB", cfg.AnalysisDB},
		{"ownership DB", cfg.OwnershipDB},
		{"NATS storage", cfg.DataDir.Path("nats")},
		{"logs", cfg.DataDir.Path("logs")},
		{"event log", cfg.DataDir.Path("logs", "sec.log")},
	}

	if cfg.SetName != "" {
		entries = append(entries, storagePath{"selected manifest", cfg.DataDir.Path("sets", cfg.SetName+".json")})
	}

	pathWidth := len("Path")
	for _, entry := range entries {
		pathWidth = max(pathWidth, utf8.RuneCountInString(entry.path))
	}

	const row = "  %-17s  %-*s  %11s\n"

	fmt.Fprintln(output)
	fmt.Fprintf(output, row, "Storage", pathWidth, "Path", "Size")

	for _, entry := range entries {
		fmt.Fprintf(output, row, entry.label, pathWidth, entry.path, storageSize(entry.path))
	}
}

func storageSize(path string) string {
	bytes, err := pathSize(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "not created"
	case err != nil:
		return "unavailable"
	default:
		return formatBytes(bytes)
	}
}

// pathSize calculates the total size of the given path in bytes. It walks through all files and sums their sizes.
func pathSize(path string) (int64, error) {
	var total int64

	err := filepath.WalkDir(path, func(current string, entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("inspect %s: %w", current, err)
		}

		total += info.Size()

		return nil
	})

	return total, err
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

func httpURL(address string) string {
	if strings.HasPrefix(address, "http://") ||
		strings.HasPrefix(address, "https://") {
		return address
	}

	return "http://" + address
}
