package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"wingman.com/chopstick/internal/ingest/daemon"
)

func (c *statusCLI) Run(ctx context.Context) error {
	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{Command: daemon.CommandStatus})
	if err != nil {
		return err
	}

	if response.Status == nil {
		return errors.New("chop-ingest returned an empty status")
	}

	status := response.Status

	fmt.Println("Chop status")
	fmt.Println()
	fmt.Printf("  %-22s%s\n", "started", status.StartedAt.Format(time.RFC3339))
	fmt.Printf("  %-22s%s\n", "web URL", httpURL(status.HTTPAddress))
	fmt.Printf("  %-22s%d\n", "accessions", status.Pipeline.Accessions)
	fmt.Printf("  %-22s%d\n", "outbox pending", status.Pipeline.OutboxPending)
	fmt.Printf("  %-22s%d\n", "outbox published", status.Pipeline.OutboxPublished)
	fmt.Printf("  %-22s%d\n", "failures", status.Pipeline.Failures)
	fmt.Printf("  %-22s%d\n", "stream messages", status.StreamMessages)
	fmt.Printf("  %-22s%d\n", "stream bytes", status.StreamBytes)

	if status.IndexImport != nil {
		fmt.Printf("  %-22s%s (%s)\n", "index import",
			status.IndexImport.State, status.IndexImport.Phase)
		fmt.Printf("  %-22sfiles=%d examined=%d queued=%d duplicates=%d\n",
			"import progress",
			status.IndexImport.Files, status.IndexImport.Examined,
			status.IndexImport.Queued, status.IndexImport.Duplicates)
	}

	for _, consumer := range status.Consumers {
		fmt.Printf("  %-22sremaining=%d pending=%d in_flight=%d\n",
			consumer.Name, consumer.Pending+uint64(max(consumer.InFlight, 0)),
			consumer.Pending, consumer.InFlight)
	}

	return nil
}

func (c *failuresListCLI) Run(ctx context.Context) error {
	if c.Limit <= 0 {
		return errors.New("--limit must be positive")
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

	fmt.Printf("Requeued %d %s failure(s)\n", response.Retried, c.Stage)

	return nil
}

func (c *indexImportCLI) Run(ctx context.Context) error {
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
		return errors.New("chop-ingest did not accept the index import")
	}

	fmt.Println("Index import accepted by chop-ingest.")
	fmt.Println("Use 'chop status' to inspect pipeline progress.")

	return nil
}

func (c *indexStatusCLI) Run(ctx context.Context) error {
	response, err := daemon.Send(ctx, c.CommandAddress, daemon.Request{Command: daemon.CommandIndexStatus})
	if err != nil {
		return err
	}

	if response.IndexStatus == nil {
		return errors.New("chop-ingest returned an empty index status")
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
