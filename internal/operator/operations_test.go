package operator

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/platform/xerr"
)

func TestClassifyErrorIdentifiesNATSPublishTimeout(t *testing.T) {
	t.Parallel()

	cause := fmt.Errorf("discover stage: %w", &events.PublishAckTimeoutError{
		Subject: "sec.filing.discovered.4",
		Timeout: 10 * time.Second,
	})
	err := ClassifyError(t.Context(), cause)

	var classified *xerr.Error
	if !errors.As(err, &classified) {
		t.Fatalf("ClassifyError() error = %T, want *xerr.Error", err)
	}

	if classified.Code != xerr.Unavailable ||
		classified.Reason != "NATS_PUBLISH_TIMEOUT" ||
		classified.Message != "NATS publication timed out" {
		t.Fatalf("ClassifyError() = %+v", classified)
	}
}
