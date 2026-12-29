package main

import (
	"encoding/json"
	"log/slog"
	"testing"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest/edgar"

	"github.com/nats-io/nats.go"
)

func TestSelectionRedeliversAfterRejectedPublish(t *testing.T) {
	for _, test := range []struct{ form, target string }{
		{"10-K", events.SelectedSubject},
		{"4", events.OwnershipHistorySubject},
	} {
		t.Run(test.form, func(t *testing.T) {
			ctx := t.Context()

			url := startTestJetStream(t)
			if err := events.Provision(ctx, url); err != nil {
				t.Fatal(err)
			}

			bus, err := events.Connect(ctx, url)
			if err != nil {
				t.Fatal(err)
			}
			defer bus.CloseImmediately()

			js := bus.JetStream()

			info, err := js.StreamInfo(events.StreamName)
			if err != nil {
				t.Fatal(err)
			}

			restricted := info.Config
			restricted.MaxMsgs, restricted.Discard = 1, nats.DiscardNew

			if _, err := js.UpdateStream(&restricted); err != nil {
				t.Fatal(err)
			}

			const accession = "0000000123-24-000001"

			data, err := json.Marshal(events.Event{
				AccessionNumber: accession, CIK: "0000000123", FormType: test.form, FilingDate: "2025-01-31", SourceFeed: "BATCH",
			})
			if err != nil {
				t.Fatal(err)
			}

			if err := bus.Publish(ctx, events.SubjectFor(events.DiscoverySubject, test.form), "discovery", data); err != nil {
				t.Fatal(err)
			}

			cfg := edgar.SelectionConfig{SetName: "fixture", CIKs: []string{"123"}, FormTypes: []string{"10-K"}, Drain: true}
			logger := slog.New(slog.DiscardHandler)

			if err := edgar.RunSelection(ctx, bus, cfg, logger); err == nil {
				t.Error("drain succeeded after a rejected selection")
			}

			if _, err := js.UpdateStream(&info.Config); err != nil {
				t.Fatal(err)
			}

			if err := edgar.RunSelection(ctx, bus, cfg, logger); err != nil {
				t.Fatal(err)
			}

			after, err := js.StreamInfo(events.StreamName)
			if err != nil {
				t.Fatal(err)
			}

			if after.State.Msgs != 2 {
				t.Fatalf("want discovery and one selection, got %d messages", after.State.Msgs)
			}

			msg, err := js.GetLastMsg(events.StreamName, events.SubjectFor(test.target, test.form))
			if err != nil {
				t.Fatal(err)
			}

			var selected events.Event

			if err := json.Unmarshal(msg.Data, &selected); err != nil || selected.AccessionNumber != accession ||
				msg.Header.Get(nats.MsgIdHdr) != "filing.selection:"+accession {
				t.Fatalf("selection %+v, header %v, error %v", selected, msg.Header, err)
			}
		})
	}
}
