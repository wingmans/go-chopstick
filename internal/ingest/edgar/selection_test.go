package edgar

import (
	"encoding/json"
	"log/slog"
	"wingmans/chopstick/internal/testhelper"

	"testing"
	"wingmans/chopstick/internal/edgar/events"

	"github.com/nats-io/nats.go"
)

func TestSelectionDecision(t *testing.T) {
	t.Parallel()

	ciks := map[string]struct{}{"0000320193": {}}
	forms := map[string]struct{}{"10-K": {}, "10-Q": {}, "8-K": {}}

	tests := []struct {
		name     string
		event    events.Event
		selected bool
		reason   string
	}{
		{
			name: "selected", event: events.Event{
				CIK: "320193", FormType: "8-K",
			}, selected: true,
			reason: "supported form and member of CHOP_EDGAR_SET=us-gaap",
		},
		{
			name: "outside set", event: events.Event{
				CIK: "1", FormType: "10-K",
			}, selected: false,
			reason: "company is outside CHOP_EDGAR_SET=us-gaap",
		},
		{
			name: "ownership", event: events.Event{
				CIK: "320193", FormType: "4",
			}, selected: true,
			reason: "form type \"4\" is handled by the ownership pipeline",
		},
		{
			name: "unsupported", event: events.Event{
				CIK: "320193", FormType: "S-1",
			}, selected: false,
			reason: "form type \"S-1\" is not supported by the financial filing parser",
		},
		{
			name: "not enabled", event: events.Event{
				CIK: "320193", FormType: "10-Q",
			}, selected: false,
			reason: "form type \"10-Q\" is not enabled by CHOP_EDGAR_FORM_TYPES",
		},
	}

	delete(forms, "10-Q")

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			selected, reason := selectionDecision(test.event, "us-gaap",
				ciks, forms)
			if selected != test.selected || reason != test.reason {
				t.Fatalf("selected=%t reason=%q, want selected=%t reason=%q",
					selected, reason, test.selected, test.reason)
			}
		})
	}
}

func TestSelectionRedeliversAfterRejectedPublish(t *testing.T) {
	for _, test := range []struct{ form, target string }{
		{"10-K", events.SelectedSubject},
		{"4", events.OwnershipHistorySubject},
	} {
		t.Run(test.form, func(t *testing.T) {
			ctx := t.Context()

			url := testhelper.StartJetStream(t, "../../..")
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

			cfg := SelectionConfig{SetName: "fixture", CIKs: []string{"123"}, FormTypes: []string{"10-K"}, Drain: true}
			logger := slog.New(slog.DiscardHandler)

			if err := RunSelection(ctx, bus, cfg, logger); err == nil {
				t.Error("drain succeeded after a rejected selection")
			}

			if _, err := js.UpdateStream(&info.Config); err != nil {
				t.Fatal(err)
			}

			if err := RunSelection(ctx, bus, cfg, logger); err != nil {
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
