package edgar

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"wingman.com/chopstick/internal/edgar/events"

	"github.com/nats-io/nats.go"

	"wingman.com/chopstick/internal/constituents"
	filingforms "wingman.com/chopstick/internal/edgar/filing/forms"
	"wingman.com/chopstick/internal/edgar/ownership"
	"wingman.com/chopstick/internal/edgar/sec"
)

// SelectionConfig defines the intentionally small automatic processing scope.
type SelectionConfig struct {
	SetName   string
	CIKs      []string
	FormTypes []string
	Drain     bool
}

// Select observes every discovery and publishes one durable decision. Selected
// decisions are the only input consumed by the download worker.
// RunSelection decides which discovered filings enter the core pipeline.
func RunSelection(ctx context.Context, bus *events.NATS, cfg SelectionConfig,
	logger *slog.Logger,
) error {
	subscription, err := events.Subscribe(bus, events.DiscoverySubject+".>",
		events.SelectionDurable)
	if err != nil {
		return err
	}

	ciks := make(map[string]struct{}, len(cfg.CIKs))
	for _, cik := range cfg.CIKs {
		normalized, normalizeErr := constituents.NormalizeCIK(cik)
		if normalizeErr != nil {
			return normalizeErr
		}

		ciks[normalized] = struct{}{}
	}

	forms := make(map[string]struct{}, len(cfg.FormTypes))
	for _, form := range cfg.FormTypes {
		forms[strings.ToUpper(strings.TrimSpace(form))] = struct{}{}
	}

	return events.Consume(ctx, subscription, logger, events.ConsumeConfig{
		Stage: "selection", Drain: cfg.Drain, MaxAttempts: 1,
		MinFilingYear: sec.EarliestPipelineYear,
	},
		func(message *nats.Msg, event events.Event) (string, error) {
			selected, reason := selectionDecision(event, cfg.SetName, ciks,
				forms)
			event.Selected = &selected
			event.SelectionReason = reason
			event.SelectionMode = "automatic"
			event.SelectionSet = cfg.SetName

			payload, marshalErr := json.Marshal(event)
			if marshalErr != nil {
				return "", marshalErr
			}

			base := events.SkippedSubject
			if selected {
				base = events.SelectedSubject
			}

			subject := events.SubjectFor(base, event.FormType)

			messageID := fmt.Sprintf("filing.selection:%s:%t",
				event.AccessionNumber, selected)
			if publishErr := bus.Publish(ctx, subject, messageID,
				payload); publishErr != nil {
				return "", publishErr
			}

			logger.Debug("filing selection decided",
				"accession", event.AccessionNumber,
				"form_type", event.FormType,
				"selected", selected, "reason", reason)

			outcome := "rejected"
			if selected {
				outcome = "selected"
			}

			return outcome, message.Ack()
		})
}

func selectionDecision(event events.Event, setName string,
	ciks, forms map[string]struct{},
) (bool, string) {
	form := strings.ToUpper(strings.TrimSpace(event.FormType))
	if ownership.RecognizesForm(form) {
		return false, fmt.Sprintf(
			"form type %q is handled by the ownership pipeline", form)
	}

	if !filingforms.SupportsFormType(form) {
		return false, fmt.Sprintf(
			"form type %q is not supported by the financial filing parser",
			form,
		)
	}

	if _, enabled := forms[form]; !enabled {
		return false, fmt.Sprintf(
			"form type %q is not enabled by EDGAR_FORM_TYPES", form)
	}

	if strings.TrimSpace(setName) == "" {
		return false, "EDGAR_SET is not configured"
	}

	cik, err := constituents.NormalizeCIK(event.CIK)
	if err != nil {
		return false, "filing has an invalid CIK"
	}

	if _, included := ciks[cik]; !included {
		return false, "company is outside EDGAR_SET=" + setName
	}

	return true, "supported form and member of EDGAR_SET=" + setName
}
