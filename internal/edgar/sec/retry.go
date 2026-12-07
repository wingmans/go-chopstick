package sec

import (
	"errors"
	"net/http"
	"time"
)

// WorkRetryDelay schedules another acquisition attempt after a work failure.
func WorkRetryDelay(workErr error, attempts int) time.Duration {
	delay := time.Minute

	upstream, ok := errors.AsType[*HTTPError](workErr)
	if !ok {
		return delay
	}

	throttleDelay := ThrottleDelay(upstream.StatusCode, upstream.RetryAfter)
	if throttleDelay == 0 {
		return delay
	}

	if upstream.StatusCode == http.StatusForbidden {
		return throttleDelay
	}

	exponent := min(max(attempts-1, 0), 4)

	return max(throttleDelay, delay*time.Duration(1<<exponent))
}
