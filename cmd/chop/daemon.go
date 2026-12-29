package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/ingest/edgar"
	"wingmans/chopstick/internal/operator"
)

func (c *statusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.Status(ctx, os.Stdout, c.CommandAddress, runtime.Verbose)
}

func (c *failuresListCLI) Run(ctx context.Context) error {
	if c.Limit <= 0 || c.Limit > daemon.MaxFailureLimit {
		return fmt.Errorf("--limit must be between 1 and %d", daemon.MaxFailureLimit)
	}

	if err := validateFailureStage(c.Stage, false); err != nil {
		return err
	}

	rows, err := daemon.ListFailures(ctx, c.CommandAddress, c.Stage, c.Limit)
	if err != nil {
		return err
	}

	return operator.WriteFailures(os.Stdout, rows)
}

func (c *failuresRetryCLI) Run(ctx context.Context) error {
	if err := validateFailureStage(c.Stage, true); err != nil {
		return err
	}

	retried, err := daemon.RetryFailures(ctx, c.CommandAddress, c.Stage)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "Requeued %d %s failure(s)\n", retried, c.Stage)

	return err
}

func (c *indexImportCLI) Run(ctx context.Context) error {
	selection := edgar.Config{
		File: c.File, Latest: c.Latest, Year: c.Year, FromYear: c.FromYear, ToYear: c.ToYear,
	}
	if err := selection.ValidateSelection(); err != nil {
		return err
	}

	file := c.File
	if file != "" {
		absolute, err := filepath.Abs(file)
		if err != nil {
			return fmt.Errorf("resolve index file: %w", err)
		}

		file = absolute
	}

	err := daemon.ImportIndex(ctx, c.CommandAddress, daemon.IndexImportRequest{
		File: file, Latest: c.Latest, Year: c.Year, FromYear: c.FromYear, ToYear: c.ToYear, DryRun: c.DryRun,
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(os.Stdout, "Index import accepted by ingest.\nUse 'chop status' to inspect pipeline progress.")

	return err
}

func (c *indexStatusCLI) Run(ctx context.Context) error {
	status, err := daemon.IndexStatus(ctx, c.CommandAddress)
	if err != nil {
		return err
	}

	return operator.WriteIndexStatus(os.Stdout, *status)
}

func validateFailureStage(stage string, required bool) error {
	if required && stage == "" {
		return errors.New("--stage is required")
	}

	if stage != "" && stage != "download" && stage != "process" &&
		stage != "ownership" {
		return errors.New("--stage must be download, process, or ownership")
	}

	return nil
}
