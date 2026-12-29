package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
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

	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{
		Command: daemon.CommandListFailures, Stage: c.Stage, Limit: c.Limit,
	})
	if err != nil {
		return err
	}

	if len(response.Failures) == 0 {
		fmt.Println("No unresolved pipeline failures.")

		return nil
	}

	fmt.Printf("%-10s %-22s %-8s %-19s %s\n", "STAGE", "ACCESSION", "ATTEMPTS", "LAST FAILURE", "ERROR")

	for _, row := range response.Failures {
		fmt.Printf("%-10s %-22s %-8d %-19s %s\n", row.Stage,
			row.AccessionNumber, row.Attempts,
			row.LastFailedAt.Format(time.RFC3339), row.LastError)
	}

	return nil
}

func (c *failuresRetryCLI) Run(ctx context.Context) error {
	if err := validateFailureStage(c.Stage, true); err != nil {
		return err
	}

	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{
		Command: daemon.CommandRetryFailures, Stage: c.Stage,
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "Requeued %d %s failure(s)\n", response.Retried, c.Stage)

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

	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{
		Command: daemon.CommandImportIndex,
		IndexImport: &daemon.IndexImportRequest{
			File: file, Latest: c.Latest, Year: c.Year,
			FromYear: c.FromYear, ToYear: c.ToYear, DryRun: c.DryRun,
		},
	})
	if err != nil {
		return err
	}

	if response.IndexImport == nil || !response.IndexImport.Accepted {
		return errors.New("ingest did not accept the index import")
	}

	_, err = fmt.Fprintln(os.Stdout, "Index import accepted by ingest.\nUse 'chop status' to inspect pipeline progress.")
	return err
}

func (c *indexStatusCLI) Run(ctx context.Context) error {
	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{Command: daemon.CommandIndexStatus})
	if err != nil {
		return err
	}

	if response.IndexStatus == nil {
		return errors.New("ingest returned an empty index status")
	}

	renderIndexStatus(*response.IndexStatus)

	return nil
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
