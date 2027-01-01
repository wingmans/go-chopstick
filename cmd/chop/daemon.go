package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"wingmans/chopstick/internal/ingest/daemon"
	"wingmans/chopstick/internal/operator"
)

type statusCLI struct {
	CommandAddress string `default:"${command_address}" help:"Ingest command address" placeholder:"host:port"`
}

type failuresCLI struct {
	List  failuresListCLI  `cmd:"" default:"withargs"               help:"List unresolved failures"`
	Retry failuresRetryCLI `cmd:"" help:"Retry unresolved failures"`
}
type failuresListCLI struct {
	CommandAddress string `default:"${command_address}"       help:"Ingest command address"   placeholder:"host:port"`
	Stage          string `help:"Limit failures to one stage" placeholder:"stage"`
	Limit          int    `default:"50"                       help:"Maximum failures to show" placeholder:"count"`
}
type failuresRetryCLI struct {
	Noop           bool   `short:"n" help:"Count unresolved failures without requeuing them"`
	CommandAddress string `default:"${command_address}"      help:"Ingest command address" placeholder:"host:port"`
	Stage          string `enum:"download,process,ownership" help:"Failure stage to retry" placeholder:"stage"     required:""`
}

func (c *statusCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return operator.Status(ctx, os.Stdout, c.CommandAddress, runtime.Verbose)
}

func (c *failuresListCLI) Run(ctx context.Context) error {
	if c.Limit <= 0 || c.Limit > daemon.MaxFailureLimit {
		return fmt.Errorf("--limit must be between 1 and %d", daemon.MaxFailureLimit)
	}

	switch c.Stage {
	case "", "download", "process", "ownership":
	default:
		return errors.New("--stage must be download, process, or ownership")
	}

	rows, err := daemon.ListFailures(ctx, c.CommandAddress, c.Stage, c.Limit)
	if err != nil {
		return err
	}

	return operator.WriteFailures(os.Stdout, rows)
}

func (c *failuresRetryCLI) Run(ctx context.Context) error {
	if c.Noop {
		count, limited, err := daemon.PreviewRetry(ctx, c.CommandAddress, c.Stage)
		if err != nil {
			return err
		}

		qualifier := ""

		if limited {
			qualifier = "at least "
		}

		_, err = fmt.Fprintf(os.Stdout, "Would requeue %s%d %s failure(s)\n", qualifier, count, c.Stage)

		return err
	}

	retried, err := daemon.RetryFailures(ctx, c.CommandAddress, c.Stage)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(os.Stdout, "Requeued %d %s failure(s)\n", retried, c.Stage)

	return err
}
