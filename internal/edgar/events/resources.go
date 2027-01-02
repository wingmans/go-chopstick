package events

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/nats-io/nats.go"
)

// ErrIncompatibleResources indicates that existing JetStream resources have
// settings that would prevent Chopstick from delivering or receiving events.
var ErrIncompatibleResources = errors.New("incompatible JetStream configuration")

func consumerConfigs() []nats.ConsumerConfig {
	configs := []nats.ConsumerConfig{
		{Durable: SelectionDurable, FilterSubject: DiscoverySubject + ".>"},
		{Durable: SubmissionDurable, FilterSubject: SelectedSubject + ".>"},
		{Durable: RequestedDurable, FilterSubject: RequestedSubject + ".>"},
		{Durable: OwnershipHistoryDurable, FilterSubject: OwnershipHistorySubject + ".>"},
		{Durable: ExtractionDurable, FilterSubject: DownloadedSubject + ".>"},
		{Durable: OwnershipProcessDurable, FilterSubject: OwnershipAcquiredSubject + ".>"},
	}

	for i := range configs {
		configs[i].AckPolicy = nats.AckExplicitPolicy

		configs[i].DeliverPolicy = nats.DeliverAllPolicy
		configs[i].AckWait = 30 * time.Minute
	}

	return configs
}

// Provision creates the EDGAR stream and any missing durable consumers.
func Provision(ctx context.Context, url string) error {
	bus, err := Connect(ctx, url)
	if err != nil {
		return err
	}
	defer bus.CloseImmediately()

	if err := bus.ensureStream(ctx); err != nil {
		return err
	}

	if err := bus.checkStream(ctx); err != nil {
		return err
	}

	for _, cfg := range consumerConfigs() {
		info, err := bus.jetstream.ConsumerInfo(StreamName, cfg.Durable, nats.Context(ctx))

		if errors.Is(err, nats.ErrConsumerNotFound) {
			info, err = bus.jetstream.AddConsumer(StreamName, &cfg, nats.Context(ctx))
		}

		if err := checkConsumer(info, cfg, err); err != nil {
			return err
		}
	}

	return nil
}

// CheckJetStream checks a service's required resources before its workers start.
func CheckJetStream(ctx context.Context, url, service string, durables ...string) error {
	bus, err := Connect(ctx, url)
	if err != nil {
		return err
	}
	defer bus.CloseImmediately()

	if err := bus.CheckResources(ctx, durables...); err != nil {
		return fmt.Errorf("%s JetStream resources: %w; inspect with ./bin/chop doctor check", service, err)
	}

	return nil
}

// CheckResources verifies the stream and the requested durable consumers.
// An empty list checks every consumer.
func (n *NATS) CheckResources(ctx context.Context, durables ...string) error {
	issues := n.resourceIssues(ctx, durables)
	failures := make([]error, len(issues))

	for index, issue := range issues {
		failures[index] = issue.Err
	}

	return errors.Join(failures...)
}

// ResourceIssue identifies a missing or incompatible JetStream resource.
type ResourceIssue struct {
	Name string
	Err  error
}

// ResourceIssues inspects the configured stream and consumers without making
// any changes.
func (n *NATS) ResourceIssues(ctx context.Context) []ResourceIssue {
	return n.resourceIssues(ctx, nil)
}

func (n *NATS) resourceIssues(ctx context.Context, durables []string) []ResourceIssue {
	if err := n.checkStream(ctx); err != nil {
		return []ResourceIssue{{Name: StreamName, Err: err}}
	}

	var issues []ResourceIssue

	for _, cfg := range consumerConfigs() {
		if len(durables) > 0 && !slices.Contains(durables, cfg.Durable) {
			continue
		}

		info, err := n.jetstream.ConsumerInfo(StreamName, cfg.Durable, nats.Context(ctx))
		if err := checkConsumer(info, cfg, err); err != nil {
			issues = append(issues, ResourceIssue{Name: cfg.Durable, Err: err})
		}
	}

	return issues
}

func (n *NATS) checkStream(ctx context.Context) error {
	info, err := n.jetstream.StreamInfo(StreamName, nats.Context(ctx))
	if err != nil {
		return fmt.Errorf("stream %s: %w", StreamName, err)
	}

	if !slices.Contains(info.Config.Subjects, StreamSubjects) {
		return fmt.Errorf("%w: stream %s captures %v, expected %s",
			ErrIncompatibleResources, StreamName, info.Config.Subjects, StreamSubjects)
	}

	return nil
}

func checkConsumer(info *nats.ConsumerInfo, want nats.ConsumerConfig, err error) error {
	if err != nil {
		return fmt.Errorf("consumer %s: %w", want.Durable, err)
	}

	cfg := info.Config
	if cfg.FilterSubject != want.FilterSubject || cfg.DeliverSubject != "" ||
		cfg.AckPolicy != want.AckPolicy || cfg.DeliverPolicy != want.DeliverPolicy ||
		(want.AckWait > 0 && cfg.AckWait != want.AckWait) {
		return fmt.Errorf("%w: consumer %s delivery settings (filter %q, expected %q)",
			ErrIncompatibleResources, want.Durable, cfg.FilterSubject, want.FilterSubject)
	}

	return nil
}
