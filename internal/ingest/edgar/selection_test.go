package edgar

import (
	"testing"
	"wingmans/chopstick/internal/edgar/events"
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
