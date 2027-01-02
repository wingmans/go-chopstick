package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
	appconfig "wingmans/chopstick/internal/config"
	"wingmans/chopstick/internal/platform/outbound"
	"wingmans/chopstick/internal/platform/xerr"
)

type (
	DoctorCheck struct{ Level, Component, Message string }
	StoragePath struct {
		Label, Path string
		Bytes       int64
		Err         error
	}
	DoctorReport struct {
		Checks             []DoctorCheck
		Storage            []StoragePath
		Warnings, Failures int
	}
)

func (r *DoctorReport) check(level, component, message string) {
	r.Checks = append(r.Checks, DoctorCheck{level, component, message})
	switch level {
	case "WARN":
		r.Warnings++
	case "FAIL":
		r.Failures++
	}
}

// Diagnose checks the configured resources without applying repairs.
func Diagnose(ctx context.Context, cfg appconfig.Config, gateway outbound.Config,
	gatewayErr error, verbose bool, upstreams []string,
) (DoctorReport, error) {
	var report DoctorReport

	infrastructureErr := CheckInfrastructure(ctx, cfg)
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
		report.check("WARN", "master index", "missing; run './bin/chop index refresh'")
	} else {
		report.check("WARN", "master index", err.Error())
	}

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
		client := outbound.NewClient(gateway, 5*time.Second)
		defer client.CloseIdleConnections()

		ProbeUpstreams(ctx, client, upstreams, cfg.UserAgent, func(probe UpstreamProbe) {
			level := "OK"
			if !probe.OK {
				level = "FAIL"
			}

			report.check(level, "upstream", probe.Detail)
		})
	}

	if verbose {
		storage, err := ScanStorage(ctx, cfg)
		if err != nil {
			return report, err
		}

		report.Storage = storage
		checkConstituentSet(&report, cfg.SetName)
	}

	if infrastructureErr != nil {
		return report, infrastructureErr
	}

	if report.Failures > 0 {
		return report, &xerr.PreflightError{
			Title: "One or more upstream probes failed",
			Hints: []string{"Check the local gateway and its logs:", "  make gateway-status"},
		}
	}

	return report, ctx.Err()
}

func checkConstituentSet(report *DoctorReport, name string) {
	if name == "" {
		report.check("WARN", "constituent set", "not configured; historical backfill requires CHOP_EDGAR_SET")

		return
	}

	report.check("OK", "constituent set", name)
}

// ScanStorage keeps a separate size or error for each configured path.
func ScanStorage(ctx context.Context, cfg appconfig.Config) ([]StoragePath, error) {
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

	result := make([]StoragePath, 0, len(entries))
	for _, entry := range entries {
		size, err := pathSize(ctx, entry.path)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		result = append(result, StoragePath{entry.label, entry.path, size, err})
	}

	return result, nil
}

// pathSize calculates the total size of the given path in bytes. It walks through all files and sums their sizes.
func pathSize(ctx context.Context, path string) (int64, error) {
	var total int64

	err := filepath.WalkDir(path, func(current string, entry os.DirEntry,
		walkErr error,
	) error {
		if err := ctx.Err(); err != nil {
			return err
		}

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
