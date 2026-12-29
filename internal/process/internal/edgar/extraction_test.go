package edgar

import (
	"errors"
	"testing"
	"time"
	"wingmans/chopstick/internal/edgar/events"
)

func TestProcessingRetriesGrowWithJitterAndStopAtSixteenMinutes(t *testing.T) {
	for _, stage := range []string{"process", events.OwnershipProcessStage} {
		cfg := ExtractionConfig{}.consumer(stage)
		if cfg.RetryDelay == nil {
			t.Errorf("%s uses the fixed one-minute retry delay", stage)

			continue
		}

		err := errors.New("temporary read failure")

		for attempt, minutes := range map[int]int{1: 1, 2: 2, 3: 4, 4: 8, 5: 16, 100: 16} {
			upper := time.Duration(minutes) * time.Minute

			delay := cfg.RetryDelay(err, attempt)
			if delay < upper*3/4 || delay > upper {
				t.Errorf("%s attempt %d: %s, want 75–100%% of %s", stage, attempt, delay, upper)
			}
		}
	}
}
