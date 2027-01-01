package events

import (
	"context"
	"encoding/json"
	"errors"
	"wingmans/chopstick/internal/testhelper"

	"log/slog"
	"math"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
)

func TestConsumerReportUsesIntervalActivity(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, time.November, 2, 12, 0, 0, 0, time.UTC)
	stats := consumerStats{lastReport: started}

	report := stats.nextReport(consumerSnapshot{pending: 10}, started)
	if report.level != slog.LevelInfo || report.message != "consumer progress" {
		t.Fatalf("initial report = %+v", report)
	}

	report = stats.nextReport(consumerSnapshot{
		scanned: 4, completed: 4, pending: 6,
	}, started.Add(5*time.Second))
	if report.level != slog.LevelInfo || report.message != "consumer progress" ||
		math.Abs(report.rate-0.8) > 0.0001 {
		t.Fatalf("activity report = %+v", report)
	}

	report = stats.nextReport(consumerSnapshot{
		scanned: 4, completed: 4, pending: 6,
	}, started.Add(10*time.Second))
	if report.level != slog.LevelDebug ||
		report.message != "consumer heartbeat" || report.rate != 0 {
		t.Fatalf("idle report = %+v", report)
	}

	report = stats.nextReport(consumerSnapshot{
		scanned: 10, completed: 10,
	}, started.Add(15*time.Second))
	if report.level != slog.LevelInfo ||
		report.message != "consumer backlog drained" ||
		math.Abs(report.rate-1.2) > 0.0001 {
		t.Fatalf("drained report = %+v", report)
	}
}

func TestIdleConsumerStartsAtDebug(t *testing.T) {
	t.Parallel()

	started := time.Date(2026, time.November, 2, 12, 0, 0, 0, time.UTC)
	stats := consumerStats{lastReport: started}

	report := stats.nextReport(consumerSnapshot{}, started)
	if report.level != slog.LevelDebug ||
		report.message != "consumer heartbeat" || report.rate != 0 {
		t.Fatalf("initial idle report = %+v", report)
	}
}

func TestCanceledConsumerLeavesMixedBacklogForNextRun(t *testing.T) {
	ctx := t.Context()

	url := testhelper.StartJetStream(t, "../../..")
	if err := Provision(ctx, url); err != nil {
		t.Fatal(err)
	}

	bus, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer bus.CloseImmediately()

	sub, err := Subscribe(bus, DiscoverySubject+".>", SelectionDurable)
	if err != nil {
		t.Fatal(err)
	}

	valid, err := json.Marshal(Event{FilingDate: "2025-01-31"})
	if err != nil {
		t.Fatal(err)
	}

	old, err := json.Marshal(Event{FilingDate: "2010-01-31"})
	if err != nil {
		t.Fatal(err)
	}

	for _, data := range [][]byte{valid, []byte("{"), []byte("{}"), old, valid} {
		if err := bus.Publish(ctx, SubjectFor(DiscoverySubject, "10-K"), "", data); err != nil {
			t.Fatal(err)
		}
	}

	run, cancel := context.WithCancel(ctx)
	defer cancel()

	handled := 0
	cfg := ConsumeConfig{Stage: "selection", Drain: true, MinFilingYear: 2016}

	err = Consume(run, sub, slog.New(slog.DiscardHandler), cfg, func(*nats.Msg, Event) (string, error) {
		handled++

		cancel()

		return "done", nil
	})
	if !errors.Is(err, context.Canceled) || handled != 1 {
		t.Errorf("handled %d events: %v", handled, err)
	}

	next, err := Subscribe(bus, DiscoverySubject+".>", SelectionDurable)
	if err != nil {
		t.Fatal(err)
	}

	remaining, err := next.Fetch(4, nats.MaxWait(time.Second))
	if err != nil || len(remaining) != 4 {
		t.Fatalf("next consumer got %d of 4 unstarted messages: %v", len(remaining), err)
	}
}
