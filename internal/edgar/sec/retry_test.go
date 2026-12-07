package sec

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestWorkRetryDelayBacksOffThrottledRequests(t *testing.T) {
	t.Parallel()

	throttled := fmt.Errorf("download: %w", &HTTPError{
		StatusCode: http.StatusTooManyRequests,
	})
	if got := WorkRetryDelay(throttled, 3); got != 4*time.Minute {
		t.Fatalf("retry delay = %s, want 4m", got)
	}

	withHeader := &HTTPError{
		StatusCode: http.StatusTooManyRequests,
		RetryAfter: 10 * time.Minute,
	}
	if got := WorkRetryDelay(withHeader, 2); got != 10*time.Minute {
		t.Fatalf("retry delay = %s, want 10m", got)
	}

	forbidden := &HTTPError{StatusCode: http.StatusForbidden}
	if got := WorkRetryDelay(forbidden, 1); got != 10*time.Minute {
		t.Fatalf("forbidden retry delay = %s, want 10m", got)
	}

	if got := WorkRetryDelay(errors.New("temporary"), 4); got != time.Minute {
		t.Fatalf("ordinary retry delay = %s, want 1m", got)
	}
}
