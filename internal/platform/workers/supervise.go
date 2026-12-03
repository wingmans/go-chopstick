// Package workers manages long-running application workers.
package workers

import (
	"context"
	"log/slog"
	"time"
)

const (
	initialRoleRetryDelay = time.Second
	maximumRoleRetryDelay = 30 * time.Second
	stableRoleRun         = time.Minute
)

// Supervise restarts a worker with bounded backoff until cancellation.
func Supervise(ctx context.Context, role string, logger *slog.Logger,
	run func() error,
) {
	retryDelay := initialRoleRetryDelay
	logger = logger.With("role", role)

	for ctx.Err() == nil {
		started := time.Now()
		err := run()

		if ctx.Err() != nil {
			return
		}

		runDuration := time.Since(started)
		if runDuration >= stableRoleRun {
			retryDelay = initialRoleRetryDelay
		}

		logger.Warn("role stopped; retrying", "error", err,
			"retry_in", retryDelay)

		timer := time.NewTimer(retryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()

			return
		case <-timer.C:
		}

		if runDuration >= stableRoleRun {
			retryDelay = initialRoleRetryDelay
		} else {
			retryDelay = min(retryDelay*2, maximumRoleRetryDelay)
		}
	}
}
