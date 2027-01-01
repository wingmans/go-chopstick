package startup

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"wingmans/chopstick/internal/operator"
)

func TestLogLevel(t *testing.T) {
	unset(t, "CHOP_LOG_LEVEL")

	if got, err := (Environment{}).LogLevel(nil, false); err != nil || got != "info" {
		t.Errorf("default level = %q", got)
	}

	t.Setenv("CHOP_LOG_LEVEL", "warn")

	if got, err := (Environment{}).LogLevel(nil, false); err != nil || got != "warn" {
		t.Errorf("environment level = %q", got)
	}

	t.Setenv("CHOP_LOG_LEVEL", "oops")

	if _, err := (Environment{}).LogLevel(nil, false); err == nil {
		t.Fatal("invalid environment level accepted")
	}

	level := "error"
	if got, err := (Environment{}).LogLevel(&level, false); err != nil || got != "error" {
		t.Errorf("explicit level = %q", got)
	}

	if got, err := (Environment{}).LogLevel(&level, true); err != nil || got != "debug" {
		t.Errorf("verbose worker level = %q", got)
	}
}

func TestCancellationWithCleanupFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	interrupted := fmt.Errorf("resume history: %w", ctx.Err())
	if !CancellationOnly(operator.ClassifyError(ctx, errors.Join(interrupted, nil))) {
		t.Fatal("ordinary cancellation should exit successfully")
	}

	closeErr := errors.New("close ownership database")
	classified := operator.ClassifyError(ctx, errors.Join(errors.Join(interrupted, closeErr), nil))

	if CancellationOnly(classified) || !errors.Is(classified, closeErr) || !errors.Is(classified, context.Canceled) {
		t.Fatalf("cleanup failure lost during cancellation: %v", classified)
	}

	if CancellationOnly(operator.ClassifyError(ctx, closeErr)) {
		t.Fatal("cancelling the context hid a close failure")
	}
}
