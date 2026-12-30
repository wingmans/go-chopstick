package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"github.com/nats-io/nats.go"
)

func Subscribe(bus *NATS, subject, durable string) (*nats.Subscription, error) {
	options := []nats.SubOpt{nats.Bind(StreamName, durable), nats.ManualAck()}
	if bus.allowConsumerCreation {
		options = []nats.SubOpt{
			nats.BindStream(StreamName), nats.ManualAck(), nats.AckExplicit(),
			nats.AckWait(30 * time.Minute), nats.DeliverAll(),
		}
	}

	subscription, err := bus.JetStream().PullSubscribe(subject, durable, options...)
	if err != nil {
		return nil, fmt.Errorf("subscribe %s: %w", subject, err)
	}

	return subscription, nil
}

// ConsumeConfig controls delivery and failure handling for one worker.
type ConsumeConfig struct {
	Priority      *nats.Subscription
	Stage         string
	Drain         bool
	MaxAttempts   int
	Failures      FailureStore
	MinFilingYear int
	RetryDelay    func(workErr error, attempts int) time.Duration
}

const defaultRetryDelay = time.Minute

// Deferred transfers work between queues without resolving a download failure.
const Deferred = "deferred"

// Blocked records a failure that requires operator intervention before retry.
const Blocked = "blocked"

// Consume owns acknowledgement. A handler returns success only after its
// output is durable. A transfer leaves failure resolution to the destination.
func Consume(ctx context.Context, subscription *nats.Subscription,
	logger *slog.Logger, cfg ConsumeConfig,
	handle func(*nats.Msg, Event) (string, error),
) error {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = defaultAttempts
	}

	stats := consumerStats{
		lastReport: time.Now(), outcomes: make(map[string]uint64),
	}
	if err := reportProgress(ctx, subscription, logger, cfg, &stats,
		true); err != nil {
		return err
	}

	for ctx.Err() == nil {
		messages, err := cfg.fetch(subscription)
		if errors.Is(err, nats.ErrTimeout) {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			if cfg.Drain {
				info, infoErr := cfg.backlog(subscription)
				if infoErr != nil {
					return fmt.Errorf("inspect work backlog: %w", infoErr)
				}

				if info.NumPending == 0 && info.NumAckPending == 0 {
					return reportProgress(ctx, subscription, logger, cfg, &stats,
						true)
				}
			}

			if err := reportProgress(ctx, subscription, logger, cfg, &stats,
				false); err != nil {
				return err
			}

			continue
		}

		if err != nil {
			return fmt.Errorf("fetch work: %w", err)
		}

		message := messages[0]
		if err := ctx.Err(); err != nil {
			return errors.Join(err, message.Nak())
		}

		stats.scanned++

		var event Event
		if err := json.Unmarshal(message.Data, &event); err != nil {
			_ = message.Term()
			stats.failed++

			logger.Error("discarding invalid event", "error", err)

			continue
		}

		filed, err := time.Parse(time.DateOnly, event.FilingDate)
		if err != nil {
			_ = message.Term()

			logger.Error("discarding event with invalid filing date",
				"filing_date", event.FilingDate,
				"accession", event.AccessionNumber)

			continue
		}

		if filed.Year() < cfg.MinFilingYear {
			_ = message.Ack()
			stats.skipped++

			logger.Debug("skipping filing before pipeline support boundary",
				"filing_date", event.FilingDate,
				"accession", event.AccessionNumber)

			continue
		}

		outcome, workErr := handle(message, event)
		if workErr != nil && (outcome == Deferred || ctx.Err() != nil) {
			// An interrupted handoff must remain available on the original queue.
			_ = message.Nak()

			return workErr
		}

		if workErr != nil {
			stats.failed++

			attempts := 1
			if cfg.Failures != nil {
				attempts, err = cfg.Failures.RecordWorkFailure(ctx, cfg.Stage,
					event.AccessionNumber, message.Subject, message.Data,
					workErr)
				if err != nil {
					_ = message.NakWithDelay(defaultRetryDelay)

					return err
				}
			}

			if outcome == Blocked || attempts >= cfg.MaxAttempts {
				_ = message.Term()

				logger.Error("event work requires operator retry",
					"error", workErr, "accession", event.AccessionNumber,
					"attempts", attempts)
			} else {
				retryIn := defaultRetryDelay
				if cfg.RetryDelay != nil {
					retryIn = cfg.RetryDelay(workErr, attempts)
				}

				_ = message.NakWithDelay(retryIn)

				logger.Warn("event work failed; retry scheduled",
					"error", workErr, "accession", event.AccessionNumber,
					"attempt", attempts, "max_attempts", cfg.MaxAttempts,
					"retry_in", retryIn)
			}
		} else {
			if cfg.Failures != nil && outcome != Deferred {
				if err := cfg.Failures.ResolveWorkFailure(ctx, cfg.Stage,
					event.AccessionNumber); err != nil {
					// Let the next run retry resolution from the retained filing.
					return errors.Join(err, message.Nak())
				}
			}

			if err := message.Ack(); err != nil {
				return fmt.Errorf("acknowledge %s for %s: %w", cfg.Stage, event.AccessionNumber, err)
			}

			stats.completed++
			if outcome != "" {
				stats.outcomes[outcome]++
			}
		}

		if err := reportProgress(ctx, subscription, logger, cfg, &stats,
			false); err != nil {
			return err
		}
	}

	return ctx.Err()
}

// Pull one message at a time. While idle, wait on the priority queue so
// an interactive request can start without waiting for an automatic pull.
func (cfg ConsumeConfig) fetch(regular *nats.Subscription) ([]*nats.Msg, error) {
	if cfg.Priority == nil {
		return regular.Fetch(1, nats.MaxWait(time.Second))
	}

	const idleWait = 250 * time.Millisecond

	work, err := regular.ConsumerInfo()
	if err != nil {
		return nil, err
	}

	if work.NumPending == 0 && work.NumAckPending == 0 {
		return cfg.Priority.Fetch(1, nats.MaxWait(idleWait))
	}

	requests, err := cfg.Priority.ConsumerInfo()
	if err != nil {
		return nil, err
	}

	if requests.NumPending > 0 {
		return cfg.Priority.Fetch(1, nats.MaxWait(time.Second))
	}

	// Delayed retries count as unacknowledged. Give due retries a turn
	// without blocking the regular queue for the whole retry delay.
	if requests.NumAckPending > 0 {
		messages, err := cfg.Priority.Fetch(1, nats.MaxWait(25*time.Millisecond))
		if !errors.Is(err, nats.ErrTimeout) {
			return messages, err
		}
	}

	return regular.Fetch(1, nats.MaxWait(idleWait))
}

// Progress and finite drains cover both inputs to the same worker.
func (cfg ConsumeConfig) backlog(regular *nats.Subscription) (*nats.ConsumerInfo, error) {
	info, err := regular.ConsumerInfo()
	if err != nil || cfg.Priority == nil {
		return info, err
	}

	requests, err := cfg.Priority.ConsumerInfo()
	if err != nil {
		return nil, err
	}

	info.NumPending += requests.NumPending
	info.NumAckPending += requests.NumAckPending
	info.NumRedelivered += requests.NumRedelivered

	return info, nil
}

type consumerStats struct {
	lastReport time.Time
	scanned    uint64
	completed  uint64
	skipped    uint64
	failed     uint64
	outcomes   map[string]uint64
	previous   consumerSnapshot
	reported   bool
}

type consumerSnapshot struct {
	scanned     uint64
	completed   uint64
	skipped     uint64
	failed      uint64
	pending     uint64
	ackPending  int
	redelivered int
}

type consumerReport struct {
	level   slog.Level
	message string
	rate    float64
}

func reportProgress(ctx context.Context,
	subscription *nats.Subscription,
	logger *slog.Logger,
	cfg ConsumeConfig,
	stats *consumerStats,
	force bool,
) error {
	if !force && time.Since(stats.lastReport) < progressEvery {
		return nil
	}

	info, err := cfg.backlog(subscription)
	if err != nil {
		return fmt.Errorf("inspect %s backlog: %w", cfg.Stage, err)
	}

	now := time.Now()
	report := stats.nextReport(consumerSnapshot{
		scanned: stats.scanned, completed: stats.completed,
		skipped: stats.skipped, failed: stats.failed,
		pending: info.NumPending, ackPending: info.NumAckPending,
		redelivered: info.NumRedelivered,
	}, now)

	attributes := []any{
		"scanned", stats.scanned, "completed", stats.completed,
		"skipped", stats.skipped, "failed", stats.failed,
		"pending", info.NumPending, "ack_pending", info.NumAckPending,
		"redelivered", info.NumRedelivered,
		"rate_per_second", report.rate,
	}

	keys := make([]string, 0, len(stats.outcomes))
	for outcome := range stats.outcomes {
		keys = append(keys, outcome)
	}

	sort.Strings(keys)

	for _, outcome := range keys {
		attributes = append(attributes, outcome, stats.outcomes[outcome])
	}

	logger.Log(ctx, report.level, report.message, attributes...)

	return nil
}

func (s *consumerStats) nextReport(current consumerSnapshot, now time.Time) consumerReport {
	elapsed := now.Sub(s.lastReport)
	delta := current.scanned - s.previous.scanned

	rate := float64(0)
	if elapsed > 0 {
		rate = float64(delta) / elapsed.Seconds()
	}

	queueChanged := current.pending != s.previous.pending ||
		current.ackPending != s.previous.ackPending ||
		current.redelivered != s.previous.redelivered
	countersChanged := current.scanned != s.previous.scanned ||
		current.completed != s.previous.completed ||
		current.skipped != s.previous.skipped ||
		current.failed != s.previous.failed
	backlog := current.pending > 0 || current.ackPending > 0
	previousBacklog := s.previous.pending > 0 || s.previous.ackPending > 0
	drained := !backlog && (previousBacklog || delta > 0)

	level := slog.LevelDebug
	message := "consumer heartbeat"

	if countersChanged || queueChanged || (!s.reported && backlog) {
		level = slog.LevelInfo
		message = "consumer progress"
	}

	if drained {
		level = slog.LevelInfo
		message = "consumer backlog drained"
	}

	s.previous = current
	s.lastReport = now
	s.reported = true

	return consumerReport{level: level, message: message, rate: rate}
}
